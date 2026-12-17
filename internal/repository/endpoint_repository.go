package repository

import (
	"context"

	"RouteVaire/internal/models"

	"gorm.io/gorm"
)

type EndpointRepository struct {
	db *gorm.DB
}

func NewEndpointRepository(db *gorm.DB) *EndpointRepository {
	return &EndpointRepository{db: db}
}

func (r *EndpointRepository) WithTx(tx *gorm.DB) *EndpointRepository {
	if tx == nil {
		return r
	}
	return &EndpointRepository{db: tx}
}

func (r *EndpointRepository) ExistsByAppAndURL(ctx context.Context, applicationID uint, url string) (bool, error) {
	var count int64
	err := r.db.WithContext(ctx).Unscoped().Model(&models.WebhookEndpoint{}).
		Where("application_id = ? AND url = ?", applicationID, url).
		Count(&count).Error
	return count > 0, err
}

func (r *EndpointRepository) Create(ctx context.Context, endpoint *models.WebhookEndpoint) error {
	return r.db.WithContext(ctx).Create(endpoint).Error
}

func (r *EndpointRepository) ListByApp(ctx context.Context, applicationID uint) ([]models.WebhookEndpoint, error) {
	var endpoints []models.WebhookEndpoint
	err := r.db.WithContext(ctx).Where("application_id = ?", applicationID).Order("created_at DESC").Find(&endpoints).Error
	return endpoints, err
}

func (r *EndpointRepository) FindByEndpointID(ctx context.Context, applicationID uint, endpointID string) (*models.WebhookEndpoint, error) {
	var endpoint models.WebhookEndpoint
	err := r.db.WithContext(ctx).Where("application_id = ? AND endpoint_id = ?", applicationID, endpointID).First(&endpoint).Error
	return &endpoint, err
}

func (r *EndpointRepository) Save(ctx context.Context, endpoint *models.WebhookEndpoint) error {
	return r.db.WithContext(ctx).Save(endpoint).Error
}

func (r *EndpointRepository) Delete(ctx context.Context, id uint) error {
	return r.db.WithContext(ctx).Unscoped().Delete(&models.WebhookEndpoint{}, id).Error
}
