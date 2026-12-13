package repository

import (
	"context"

	"RouteVaire/internal/models"

	"gorm.io/gorm"
)

type UserOrg struct {
	ID          uint
	Name        string
	Slug        string
	Description string
	Website     string
	Role        string
}

type MembershipRepository struct {
	db *gorm.DB
}

func NewMembershipRepository(db *gorm.DB) *MembershipRepository {
	return &MembershipRepository{db: db}
}

func (r *MembershipRepository) WithTx(tx *gorm.DB) *MembershipRepository {
	if tx == nil {
		return r
	}
	return &MembershipRepository{db: tx}
}

func (r *MembershipRepository) Create(ctx context.Context, membership *models.Membership) error {
	return r.db.WithContext(ctx).Create(membership).Error
}

func (r *MembershipRepository) Find(ctx context.Context, userID, orgID uint) (*models.Membership, error) {
	var membership models.Membership
	err := r.db.WithContext(ctx).Where("user_id = ? AND organization_id = ?", userID, orgID).First(&membership).Error
	return &membership, err
}

func (r *MembershipRepository) ListOrgsByUser(ctx context.Context, userID uint) ([]UserOrg, error) {
	var orgs []UserOrg
	err := r.db.WithContext(ctx).Table("memberships").
		Select("organizations.id, organizations.name, organizations.slug, organizations.description, organizations.website, memberships.role").
		Joins("JOIN organizations ON organizations.id = memberships.organization_id").
		Where("memberships.user_id = ?", userID).
		Where("memberships.deleted_at IS NULL AND organizations.deleted_at IS NULL").
		Order("organizations.created_at DESC").
		Scan(&orgs).Error
	return orgs, err
}
