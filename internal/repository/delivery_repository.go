package repository

import (
	"context"

	"RouteVaire/internal/models"

	"gorm.io/gorm"
)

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
