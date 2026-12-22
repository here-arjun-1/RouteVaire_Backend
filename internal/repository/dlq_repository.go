package repository

import (
	"context"
	"encoding/json"
	"time"

	"RouteVaire/internal/models"
	"RouteVaire/pkg/apperror"

	"gorm.io/gorm"
)

type DLQEntry struct {
	ID             uint
	DLQID          string
	DeliveryID     uint
	EventID        string
	EventType      string
	EndpointID     string
	EndpointURL    string
	EndpointExists bool
	EndpointActive bool
	Status         string
	Attempts       int
	ResponseCode   int
	LastError      string
	FailedAt       time.Time
	RetriedAt      *time.Time
	RecoveredAt    *time.Time
}

type DLQDetail struct {
	DLQEntry
	IdempotencyKey string
	Payload        json.RawMessage
	ResponseBody   string
	RetriedBy      *uint
}

type DLQRepository struct {
	db *gorm.DB
}

func NewDLQRepository(db *gorm.DB) *DLQRepository {
	return &DLQRepository{db: db}
}

func (r *DLQRepository) ListByApp(ctx context.Context, applicationID uint, statusFilter string, limit, offset int) ([]DLQEntry, error) {
	var entries []DLQEntry
	q := r.db.WithContext(ctx).Table("dead_letters").
		Select("dead_letters.id, dead_letters.dlq_id, dead_letters.delivery_id, events.event_id, events.event_type, COALESCE(webhook_endpoints.endpoint_id, '') AS endpoint_id, COALESCE(webhook_endpoints.url, '') AS endpoint_url, webhook_endpoints.id IS NOT NULL AS endpoint_exists, COALESCE(webhook_endpoints.is_active, false) AS endpoint_active, dead_letters.status, dead_letters.attempts, dead_letters.response_code, dead_letters.last_error, dead_letters.failed_at, dead_letters.retried_at, dead_letters.recovered_at").
		Joins("JOIN events ON events.id = dead_letters.event_id").
		Joins("LEFT JOIN webhook_endpoints ON webhook_endpoints.id = dead_letters.endpoint_id AND webhook_endpoints.deleted_at IS NULL").
		Where("dead_letters.application_id = ? AND dead_letters.deleted_at IS NULL", applicationID)

	if statusFilter != "" {
		q = q.Where("dead_letters.status = ?", statusFilter)
	}

	err := q.Order("dead_letters.failed_at DESC, dead_letters.id DESC").
		Limit(limit).
		Offset(offset).
		Scan(&entries).Error
	return entries, err
}

func (r *DLQRepository) FindDetailsByDLQID(ctx context.Context, applicationID uint, dlqID string) (*DLQDetail, error) {
	var detail DLQDetail
	err := r.db.WithContext(ctx).Table("dead_letters").
		Select("dead_letters.id, dead_letters.dlq_id, dead_letters.delivery_id, events.event_id, events.event_type, COALESCE(webhook_endpoints.endpoint_id, '') AS endpoint_id, COALESCE(webhook_endpoints.url, '') AS endpoint_url, webhook_endpoints.id IS NOT NULL AS endpoint_exists, COALESCE(webhook_endpoints.is_active, false) AS endpoint_active, dead_letters.status, dead_letters.attempts, dead_letters.response_code, dead_letters.last_error, dead_letters.failed_at, dead_letters.retried_at, dead_letters.recovered_at, events.idempotency_key, events.payload, dead_letters.response_body, dead_letters.retried_by").
		Joins("JOIN events ON events.id = dead_letters.event_id").
		Joins("LEFT JOIN webhook_endpoints ON webhook_endpoints.id = dead_letters.endpoint_id AND webhook_endpoints.deleted_at IS NULL").
		Where("dead_letters.application_id = ? AND dead_letters.dlq_id = ? AND dead_letters.deleted_at IS NULL", applicationID, dlqID).
		Take(&detail).Error
	return &detail, err
}

func (r *DLQRepository) PrepareManualRetry(ctx context.Context, dlqID string, deliveryID, userID uint) error {
	now := time.Now()
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		res := tx.Model(&models.DeadLetter{}).
			Where("dlq_id = ? AND status = ?", dlqID, "unresolved").
			Updates(map[string]any{
				"status":     "requeued",
				"retried_by": userID,
				"retried_at": now,
			})
		if res.Error != nil {
			return res.Error
		}
		if res.RowsAffected == 0 {
			return apperror.ErrDLQAlreadyRecovered
		}

		return tx.Model(&models.Delivery{}).
			Where("id = ? AND status = ?", deliveryID, "dlq").
			Updates(map[string]any{
				"status":        "pending",
				"max_attempts":  gorm.Expr("attempts + max_attempts"),
				"next_retry_at": nil,
			}).Error
	})
}
