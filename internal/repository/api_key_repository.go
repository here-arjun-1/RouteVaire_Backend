package repository

import (
	"context"
	"time"

	"RouteVaire/internal/models"

	"gorm.io/gorm"
)

type APIKeyRepository struct {
	db *gorm.DB
}

func NewAPIKeyRepository(db *gorm.DB) *APIKeyRepository {
	return &APIKeyRepository{db: db}
}

func (r *APIKeyRepository) WithTx(tx *gorm.DB) *APIKeyRepository {
	if tx == nil {
		return r
	}
	return &APIKeyRepository{db: tx}
}

func (r *APIKeyRepository) Create(ctx context.Context, key *models.APIKey) error {
	return r.db.WithContext(ctx).Create(key).Error
}

func (r *APIKeyRepository) ListByApp(ctx context.Context, applicationID uint) ([]models.APIKey, error) {
	var keys []models.APIKey
	err := r.db.WithContext(ctx).Where("application_id = ?", applicationID).Order("created_at DESC").Find(&keys).Error
	return keys, err
}

func (r *APIKeyRepository) FindActive(ctx context.Context, applicationID, keyID uint) (*models.APIKey, error) {
	var key models.APIKey
	err := r.db.WithContext(ctx).Where("id = ? AND application_id = ? AND revoked_at IS NULL", keyID, applicationID).First(&key).Error
	return &key, err
}

func (r *APIKeyRepository) Revoke(ctx context.Context, applicationID, keyID uint) (bool, error) {
	res := r.db.WithContext(ctx).Model(&models.APIKey{}).
		Where("id = ? AND application_id = ? AND revoked_at IS NULL", keyID, applicationID).
		Update("revoked_at", time.Now())
	return res.RowsAffected > 0, res.Error
}

func (r *APIKeyRepository) FindActiveByHash(ctx context.Context, hash string) (*models.APIKey, error) {
	var key models.APIKey
	err := r.db.WithContext(ctx).Where("key_hash = ? AND revoked_at IS NULL", hash).First(&key).Error
	return &key, err
}

func (r *APIKeyRepository) UpdateLastUsed(ctx context.Context, id uint) error {
	return r.db.WithContext(ctx).Model(&models.APIKey{}).Where("id = ?", id).Update("last_used_at", time.Now()).Error
}
