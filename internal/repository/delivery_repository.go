package repository

import (
	"context"
	"encoding/json"
	"time"

	"RouteVaire/internal/models"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type DeliveryJob struct {
	ApplicationID  uint
	EventRowID     uint
	EndpointID     uint
	EndpointExists bool
	EventID        string
	EventType      string
	Payload        json.RawMessage
	URL            string
	Secret         string
	IsActive       bool
	Attempts       int
	MaxAttempts    int
	RetryEnabled   bool
}

type AttemptInput struct {
	AttemptNumber int
	Status        string
	ResponseCode  int
	ResponseBody  string
	ErrorMessage  string
	DurationMs    int64
	AttemptedAt   time.Time
}

type DeliveryRepository struct {
	db *gorm.DB
}

func NewDeliveryRepository(db *gorm.DB) *DeliveryRepository {
	return &DeliveryRepository{db: db}
}

func (r *DeliveryRepository) WithTx(tx *gorm.DB) *DeliveryRepository {
	return &DeliveryRepository{db: tx}
}

func (r *DeliveryRepository) CreateMany(ctx context.Context, deliveries []models.Delivery) error {
	return r.db.WithContext(ctx).Create(&deliveries).Error
}

func (r *DeliveryRepository) ListPendingIDs(ctx context.Context) ([]uint, error) {
	var ids []uint
	err := r.db.WithContext(ctx).Model(&models.Delivery{}).Where("status = ?", "pending").Order("id").Pluck("id", &ids).Error
	return ids, err
}

func (r *DeliveryRepository) FindPendingJob(ctx context.Context, id uint) (*DeliveryJob, error) {
	var job DeliveryJob
	err := r.db.WithContext(ctx).Table("deliveries").
		Select("events.application_id, deliveries.event_id AS event_row_id, deliveries.endpoint_id, webhook_endpoints.id IS NOT NULL AS endpoint_exists, events.event_id, events.event_type, events.payload, webhook_endpoints.url, webhook_endpoints.secret, webhook_endpoints.is_active, deliveries.attempts, deliveries.max_attempts, deliveries.retry_enabled").
		Joins("JOIN events ON events.id = deliveries.event_id").
		Joins("LEFT JOIN webhook_endpoints ON webhook_endpoints.id = deliveries.endpoint_id AND webhook_endpoints.deleted_at IS NULL").
		Where("deliveries.id = ? AND deliveries.status = ?", id, "pending").
		Take(&job).Error
	return &job, err
}

func (r *DeliveryRepository) RecordSuccess(ctx context.Context, deliveryID uint, attempt AttemptInput) error {
	updates := map[string]any{
		"status":          "delivered",
		"attempts":        gorm.Expr("attempts + 1"),
		"response_code":   attempt.ResponseCode,
		"last_error":      "",
		"last_attempt_at": attempt.AttemptedAt,
		"delivered_at":    attempt.AttemptedAt,
		"next_retry_at":   nil,
	}
	return r.recordOutcome(ctx, deliveryID, attempt, updates, func(tx *gorm.DB) error {
		return tx.Model(&models.DeadLetter{}).
			Where("delivery_id = ? AND status != ?", deliveryID, "recovered").
			Updates(map[string]any{
				"status":       "recovered",
				"recovered_at": attempt.AttemptedAt,
			}).Error
	})
}

func (r *DeliveryRepository) ScheduleRetry(ctx context.Context, deliveryID uint, nextRetryAt time.Time, attempt AttemptInput) error {
	return r.recordOutcome(ctx, deliveryID, attempt, map[string]any{
		"status":          "retrying",
		"attempts":        gorm.Expr("attempts + 1"),
		"response_code":   attempt.ResponseCode,
		"last_error":      truncateRunes(attempt.ErrorMessage, 500),
		"last_attempt_at": attempt.AttemptedAt,
		"next_retry_at":   nextRetryAt,
	}, nil)
}

func (r *DeliveryRepository) MoveToDLQ(ctx context.Context, deliveryID uint, attempt AttemptInput, dlqID string, appID, eventID, endpointID uint) error {
	updates := map[string]any{
		"status":          "dlq",
		"attempts":        gorm.Expr("attempts + 1"),
		"response_code":   attempt.ResponseCode,
		"last_error":      truncateRunes(attempt.ErrorMessage, 500),
		"last_attempt_at": attempt.AttemptedAt,
		"next_retry_at":   nil,
	}
	return r.recordOutcome(ctx, deliveryID, attempt, updates, func(tx *gorm.DB) error {
		entry := &models.DeadLetter{
			DLQID:         dlqID,
			DeliveryID:    deliveryID,
			ApplicationID: appID,
			EventID:       eventID,
			EndpointID:    endpointID,
			Status:        "unresolved",
			Attempts:      attempt.AttemptNumber,
			ResponseCode:  attempt.ResponseCode,
			ResponseBody:  truncateRunes(attempt.ResponseBody, 1000),
			LastError:     truncateRunes(attempt.ErrorMessage, 500),
			FailedAt:      attempt.AttemptedAt,
		}
		return tx.Clauses(clause.OnConflict{
			Columns:   []clause.Column{{Name: "delivery_id"}},
			DoUpdates: clause.AssignmentColumns([]string{"status", "attempts", "response_code", "response_body", "last_error", "failed_at", "updated_at"}),
		}).Create(entry).Error
	})
}

func (r *DeliveryRepository) ClaimDueRetries(ctx context.Context, limit int) ([]uint, error) {
	var ids []uint
	err := r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Model(&models.Delivery{}).
			Clauses(clause.Locking{Strength: "UPDATE", Options: "SKIP LOCKED"}).
			Where("status = ? AND next_retry_at <= ?", "retrying", time.Now()).
			Order("next_retry_at ASC, id ASC").
			Limit(limit).
			Pluck("id", &ids).Error; err != nil {
			return err
		}
		if len(ids) == 0 {
			return nil
		}
		return tx.Model(&models.Delivery{}).
			Where("id IN ?", ids).
			Updates(map[string]any{
				"status":        "pending",
				"next_retry_at": nil,
			}).Error
	})
	return ids, err
}

func (r *DeliveryRepository) RequeueRetry(ctx context.Context, id uint, nextRetryAt time.Time) error {
	return r.db.WithContext(ctx).Model(&models.Delivery{}).
		Where("id = ? AND status = ?", id, "pending").
		Updates(map[string]any{
			"status":        "retrying",
			"next_retry_at": nextRetryAt,
		}).Error
}

func (r *DeliveryRepository) ListAttemptsByDelivery(ctx context.Context, deliveryID uint) ([]models.DeliveryAttempt, error) {
	var attempts []models.DeliveryAttempt
	err := r.db.WithContext(ctx).Where("delivery_id = ?", deliveryID).Order("attempt_number ASC").Find(&attempts).Error
	return attempts, err
}

func (r *DeliveryRepository) recordOutcome(ctx context.Context, deliveryID uint, attempt AttemptInput, updates map[string]any, after func(*gorm.DB) error) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		res := tx.Model(&models.Delivery{}).
			Where("id = ? AND status = ?", deliveryID, "pending").
			Updates(updates)
		if res.Error != nil {
			return res.Error
		}
		if res.RowsAffected == 0 {
			return nil
		}

		record := &models.DeliveryAttempt{
			DeliveryID:    deliveryID,
			AttemptNumber: attempt.AttemptNumber,
			Status:        attempt.Status,
			ResponseCode:  attempt.ResponseCode,
			ResponseBody:  truncateRunes(attempt.ResponseBody, 1000),
			ErrorMessage:  truncateRunes(attempt.ErrorMessage, 500),
			DurationMs:    attempt.DurationMs,
			AttemptedAt:   attempt.AttemptedAt,
		}
		if err := tx.Create(record).Error; err != nil {
			return err
		}
		if after != nil {
			return after(tx)
		}
		return nil
	})
}

func truncateRunes(s string, max int) string {
	runes := []rune(s)
	if len(runes) <= max {
		return s
	}
	return string(runes[:max])
}
