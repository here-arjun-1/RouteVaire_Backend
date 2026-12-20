package repository

import (
	"context"
	"encoding/json"
	"time"

	"RouteVaire/internal/models"

	"gorm.io/gorm"
)

type DeliveryJob struct {
	EventID   string
	EventType string
	Payload   json.RawMessage
	URL       string
	Secret    string
	IsActive  bool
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
		Select("events.event_id, events.event_type, events.payload, webhook_endpoints.url, webhook_endpoints.secret, webhook_endpoints.is_active").
		Joins("JOIN events ON events.id = deliveries.event_id").
		Joins("JOIN webhook_endpoints ON webhook_endpoints.id = deliveries.endpoint_id").
		Where("deliveries.id = ? AND deliveries.status = ?", id, "pending").
		Take(&job).Error
	return &job, err
}

func (r *DeliveryRepository) MarkDelivered(ctx context.Context, id uint, code int) error {
	return r.db.WithContext(ctx).Model(&models.Delivery{}).Where("id = ? AND status = ?", id, "pending").
		Updates(map[string]any{
			"status":        "delivered",
			"attempts":      gorm.Expr("attempts + 1"),
			"response_code": code,
			"delivered_at":  time.Now(),
		}).Error
}

func (r *DeliveryRepository) MarkFailed(ctx context.Context, id uint, code int, reason string) error {
	return r.db.WithContext(ctx).Model(&models.Delivery{}).Where("id = ? AND status = ?", id, "pending").
		Updates(map[string]any{
			"status":        "failed",
			"attempts":      gorm.Expr("attempts + 1"),
			"response_code": code,
			"last_error":    gorm.Expr("LEFT(?, 500)", reason),
		}).Error
}
