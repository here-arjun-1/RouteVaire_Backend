package repository

import (
	"context"
	"time"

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

type OrgMember struct {
	UserID   uint
	Name     string
	Email    string
	Role     string
	JoinedAt time.Time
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

func (r *MembershipRepository) ListMembers(ctx context.Context, orgID uint) ([]OrgMember, error) {
	var members []OrgMember
	err := r.db.WithContext(ctx).Table("memberships").
		Select("users.id AS user_id, users.name, users.email, memberships.role, memberships.created_at AS joined_at").
		Joins("JOIN users ON users.id = memberships.user_id").
		Where("memberships.organization_id = ?", orgID).
		Where("memberships.deleted_at IS NULL AND users.deleted_at IS NULL").
		Order("memberships.created_at").
		Scan(&members).Error
	return members, err
}

func (r *MembershipRepository) UpdateRole(ctx context.Context, id uint, role string) error {
	return r.db.WithContext(ctx).Model(&models.Membership{}).Where("id = ?", id).Update("role", role).Error
}

func (r *MembershipRepository) Delete(ctx context.Context, id uint) error {
	return r.db.WithContext(ctx).Unscoped().Delete(&models.Membership{}, id).Error
}
