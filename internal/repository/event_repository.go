package repository

import (
	"context"

	"RouteVaire/internal/models"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type EventRepository struct {
	db *gorm.DB
}

func NewEventRepository(db *gorm.DB) *EventRepository {
	return &EventRepository{db: db}
}

func (r *EventRepository) Create(ctx context.Context, event *models.Event) (bool, error) {
	res := r.db.WithContext(ctx).Clauses(clause.OnConflict{DoNothing: true}).Create(event)
	return res.RowsAffected > 0, res.Error
}

func (r *EventRepository) FindByIdempotencyKey(ctx context.Context, applicationID uint, key string) (*models.Event, error) {
	var event models.Event
	err := r.db.WithContext(ctx).Where("application_id = ? AND idempotency_key = ?", applicationID, key).First(&event).Error
	return &event, err
}

func (r *EventRepository) UpdateStatus(ctx context.Context, id uint, status string) error {
	return r.db.WithContext(ctx).Model(&models.Event{}).Where("id = ?", id).Update("status", status).Error
}
