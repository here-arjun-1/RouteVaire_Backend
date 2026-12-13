package repository

import (
	"context"

	"RouteVaire/internal/models"

	"gorm.io/gorm"
)

type OrgRepository struct {
	db *gorm.DB
}

func NewOrgRepository(db *gorm.DB) *OrgRepository {
	return &OrgRepository{db: db}
}

func (r *OrgRepository) WithTx(tx *gorm.DB) *OrgRepository {
	if tx == nil {
		return r
	}
	return &OrgRepository{db: tx}
}

func (r *OrgRepository) Create(ctx context.Context, org *models.Organization) error {
	return r.db.WithContext(ctx).Create(org).Error
}

func (r *OrgRepository) FindByID(ctx context.Context, id uint) (*models.Organization, error) {
	var org models.Organization
	err := r.db.WithContext(ctx).First(&org, id).Error
	return &org, err
}

func (r *OrgRepository) SlugExists(ctx context.Context, slug string) (bool, error) {
	var count int64
	err := r.db.WithContext(ctx).Unscoped().Model(&models.Organization{}).Where("slug = ?", slug).Count(&count).Error
	return count > 0, err
}
