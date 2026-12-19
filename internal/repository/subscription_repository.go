package repository

import (
	"context"
	"time"

	"RouteVaire/internal/models"

	"gorm.io/gorm"
)

type SubscriptionDetails struct {
	ID             uint
	SubscriptionID string
	EndpointID     string
	EndpointURL    string
	EventType      string
	RetryEnabled   bool
	IsActive       bool
	CreatedAt      time.Time
}

type RoutingTarget struct {
	SubscriptionID    string
	WebhookEndpointID uint
	EndpointID        string
	URL               string
	Secret            string
	RetryEnabled      bool
}

type SubscriptionRepository struct {
	db *gorm.DB
}

func NewSubscriptionRepository(db *gorm.DB) *SubscriptionRepository {
	return &SubscriptionRepository{db: db}
}

func (r *SubscriptionRepository) WithTx(tx *gorm.DB) *SubscriptionRepository {
	if tx == nil {
		return r
	}
	return &SubscriptionRepository{db: tx}
}

func (r *SubscriptionRepository) Exists(ctx context.Context, applicationID, endpointID uint, eventType string) (bool, error) {
	var count int64
	err := r.db.WithContext(ctx).Unscoped().Model(&models.Subscription{}).
		Where("application_id = ? AND endpoint_id = ? AND event_type = ?", applicationID, endpointID, eventType).
		Count(&count).Error
	return count > 0, err
}

func (r *SubscriptionRepository) Create(ctx context.Context, subscription *models.Subscription) error {
	return r.db.WithContext(ctx).Create(subscription).Error
}

func (r *SubscriptionRepository) ListByApp(ctx context.Context, applicationID uint) ([]SubscriptionDetails, error) {
	var subs []SubscriptionDetails
	err := r.db.WithContext(ctx).Table("subscriptions").
		Select("subscriptions.id, subscriptions.subscription_id, webhook_endpoints.endpoint_id, webhook_endpoints.url AS endpoint_url, subscriptions.event_type, subscriptions.retry_enabled, subscriptions.is_active, subscriptions.created_at").
		Joins("JOIN webhook_endpoints ON webhook_endpoints.id = subscriptions.endpoint_id").
		Where("subscriptions.application_id = ?", applicationID).
		Where("subscriptions.deleted_at IS NULL AND webhook_endpoints.deleted_at IS NULL").
		Order("subscriptions.created_at DESC").
		Scan(&subs).Error
	return subs, err
}

func (r *SubscriptionRepository) FindBySubscriptionID(ctx context.Context, applicationID uint, subscriptionID string) (*models.Subscription, error) {
	var sub models.Subscription
	err := r.db.WithContext(ctx).Where("application_id = ? AND subscription_id = ?", applicationID, subscriptionID).First(&sub).Error
	return &sub, err
}

func (r *SubscriptionRepository) FindDetailsBySubscriptionID(ctx context.Context, applicationID uint, subscriptionID string) (*SubscriptionDetails, error) {
	var sub SubscriptionDetails
	err := r.db.WithContext(ctx).Table("subscriptions").
		Select("subscriptions.id, subscriptions.subscription_id, webhook_endpoints.endpoint_id, webhook_endpoints.url AS endpoint_url, subscriptions.event_type, subscriptions.retry_enabled, subscriptions.is_active, subscriptions.created_at").
		Joins("JOIN webhook_endpoints ON webhook_endpoints.id = subscriptions.endpoint_id").
		Where("subscriptions.application_id = ? AND subscriptions.subscription_id = ?", applicationID, subscriptionID).
		Where("subscriptions.deleted_at IS NULL AND webhook_endpoints.deleted_at IS NULL").
		Take(&sub).Error
	return &sub, err
}

func (r *SubscriptionRepository) Save(ctx context.Context, subscription *models.Subscription) error {
	return r.db.WithContext(ctx).Save(subscription).Error
}

func (r *SubscriptionRepository) Delete(ctx context.Context, id uint) error {
	return r.db.WithContext(ctx).Unscoped().Delete(&models.Subscription{}, id).Error
}

func (r *SubscriptionRepository) FindActiveRoutingTargets(ctx context.Context, applicationID uint, eventType string) ([]RoutingTarget, error) {
	var targets []RoutingTarget
	err := r.db.WithContext(ctx).Table("subscriptions").
		Select("subscriptions.subscription_id, webhook_endpoints.id AS webhook_endpoint_id, webhook_endpoints.endpoint_id, webhook_endpoints.url, webhook_endpoints.secret, subscriptions.retry_enabled").
		Joins("JOIN webhook_endpoints ON webhook_endpoints.id = subscriptions.endpoint_id").
		Where("subscriptions.application_id = ? AND subscriptions.event_type = ?", applicationID, eventType).
		Where("subscriptions.is_active = ? AND webhook_endpoints.is_active = ?", true, true).
		Where("subscriptions.deleted_at IS NULL AND webhook_endpoints.deleted_at IS NULL").
		Order("subscriptions.id ASC").
		Scan(&targets).Error
	return targets, err
}
