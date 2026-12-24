package repository

import (
	"context"
	"time"

	"RouteVaire/internal/models"

	"gorm.io/gorm"
)

type InviteRepository struct {
	db *gorm.DB
}

func NewInviteRepository(db *gorm.DB) *InviteRepository {
	return &InviteRepository{db: db}
}

func (r *InviteRepository) WithTx(tx *gorm.DB) *InviteRepository {
	return &InviteRepository{db: tx}
}

func (r *InviteRepository) Create(ctx context.Context, invite *models.OrgInvite) error {
	return r.db.WithContext(ctx).Create(invite).Error
}

func (r *InviteRepository) ListPending(ctx context.Context, orgID uint) ([]models.OrgInvite, error) {
	var invites []models.OrgInvite
	err := r.db.WithContext(ctx).
		Where("organization_id = ? AND accepted_at IS NULL AND revoked = ? AND expires_at > ?", orgID, false, time.Now()).
		Order("created_at DESC").
		Find(&invites).Error
	return invites, err
}

func (r *InviteRepository) FindByCodeHash(ctx context.Context, hash string) (*models.OrgInvite, error) {
	var invite models.OrgInvite
	err := r.db.WithContext(ctx).Where("code = ?", hash).First(&invite).Error
	return &invite, err
}

func (r *InviteRepository) Revoke(ctx context.Context, orgID, inviteID uint) (bool, error) {
	res := r.db.WithContext(ctx).Model(&models.OrgInvite{}).
		Where("id = ? AND organization_id = ? AND accepted_at IS NULL AND revoked = ?", inviteID, orgID, false).
		Update("revoked", true)
	return res.RowsAffected > 0, res.Error
}

func (r *InviteRepository) RevokePendingByEmail(ctx context.Context, orgID uint, email string) error {
	return r.db.WithContext(ctx).Model(&models.OrgInvite{}).
		Where("organization_id = ? AND email = ? AND accepted_at IS NULL AND revoked = ?", orgID, email, false).
		Update("revoked", true).Error
}

func (r *InviteRepository) MarkAccepted(ctx context.Context, id uint) (bool, error) {
	now := time.Now()
	res := r.db.WithContext(ctx).Model(&models.OrgInvite{}).
		Where("id = ? AND accepted_at IS NULL AND revoked = ? AND expires_at > ?", id, false, now).
		Update("accepted_at", now)
	return res.RowsAffected > 0, res.Error
}
