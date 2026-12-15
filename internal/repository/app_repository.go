package repository

import (
	"context"

	"RouteVaire/internal/models"

	"gorm.io/gorm"
)

type AppRepository struct {
	db *gorm.DB
}

func NewAppRepository(db *gorm.DB) *AppRepository {
	return &AppRepository{db: db}
}

func (r *AppRepository) WithTx(tx *gorm.DB) *AppRepository {
	if tx == nil {
		return r
	}
	return &AppRepository{db: tx}
}

func (r *AppRepository) ExistsByNameAndEnv(ctx context.Context, orgID uint, name, env string) (bool, error) {
	var count int64
	err := r.db.WithContext(ctx).Unscoped().Model(&models.Application{}).
		Where("organization_id = ? AND LOWER(name) = LOWER(?) AND environment = ?", orgID, name, env).
		Count(&count).Error
	return count > 0, err
}

func (r *AppRepository) Create(ctx context.Context, app *models.Application) error {
	return r.db.WithContext(ctx).Create(app).Error
}

func (r *AppRepository) FindByAppID(ctx context.Context, orgID uint, appID string) (*models.Application, error) {
	var app models.Application
	err := r.db.WithContext(ctx).Where("organization_id = ? AND app_id = ?", orgID, appID).First(&app).Error
	return &app, err
}
