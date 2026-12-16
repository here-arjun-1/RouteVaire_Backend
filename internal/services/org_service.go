package services

import (
	"context"
	"errors"
	"regexp"
	"strings"

	"RouteVaire/internal/dto"
	"RouteVaire/internal/models"
	"RouteVaire/internal/repository"
	"RouteVaire/pkg/apperror"

	"gorm.io/gorm"
)

var slugRegex = regexp.MustCompile(`[^a-z0-9]+`)

type OrgService struct {
	db          *gorm.DB
	orgs        *repository.OrgRepository
	memberships *repository.MembershipRepository
}

func NewOrgService(db *gorm.DB, orgs *repository.OrgRepository, memberships *repository.MembershipRepository) *OrgService {
	return &OrgService{db: db, orgs: orgs, memberships: memberships}
}

func (s *OrgService) Create(ctx context.Context, userID uint, req dto.CreateOrgRequest) (*dto.OrgResponse, error) {
	name := strings.TrimSpace(req.Name)
	slug := strings.Trim(slugRegex.ReplaceAllString(strings.ToLower(name), "-"), "-")
	if slug == "" {
		return nil, apperror.ErrInvalidOrgName
	}

	exists, err := s.orgs.SlugExists(ctx, slug)
	if err != nil {
		return nil, err
	}
	if exists {
		return nil, apperror.ErrOrgNameTaken
	}

	org := &models.Organization{
		Name:        name,
		Slug:        slug,
		Description: strings.TrimSpace(req.Description),
		Website:     strings.TrimSpace(req.Website),
		OwnerID:     userID,
	}

	err = s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := s.orgs.WithTx(tx).Create(ctx, org); err != nil {
			return err
		}
		membership := &models.Membership{
			UserID:         userID,
			OrganizationID: org.ID,
			Role:           "owner",
		}
		return s.memberships.WithTx(tx).Create(ctx, membership)
	})
	if err != nil {
		return nil, err
	}

	return &dto.OrgResponse{
		ID:          org.ID,
		Name:        org.Name,
		Slug:        org.Slug,
		Description: org.Description,
		Website:     org.Website,
		Role:        "owner",
	}, nil
}

func (s *OrgService) ListMyOrgs(ctx context.Context, userID uint) ([]dto.OrgResponse, error) {
	orgs, err := s.memberships.ListOrgsByUser(ctx, userID)
	if err != nil {
		return nil, err
	}

	res := []dto.OrgResponse{}
	for _, org := range orgs {
		res = append(res, dto.OrgResponse{
			ID:          org.ID,
			Name:        org.Name,
			Slug:        org.Slug,
			Description: org.Description,
			Website:     org.Website,
			Role:        org.Role,
		})
	}
	return res, nil
}

func (s *OrgService) ListMembers(ctx context.Context, orgID uint) ([]dto.MemberResponse, error) {
	members, err := s.memberships.ListMembers(ctx, orgID)
	if err != nil {
		return nil, err
	}

	res := []dto.MemberResponse{}
	for _, member := range members {
		res = append(res, dto.MemberResponse{
			UserID:   member.UserID,
			Name:     member.Name,
			Email:    member.Email,
			Role:     member.Role,
			JoinedAt: member.JoinedAt,
		})
	}
	return res, nil
}

func (s *OrgService) UpdateMemberRole(ctx context.Context, myRole string, orgID, userID uint, req dto.UpdateMemberRoleRequest) error {
	member, err := s.findEditableMember(ctx, myRole, orgID, userID)
	if err != nil {
		return err
	}
	if myRole == "admin" && req.Role == "admin" {
		return apperror.ErrForbidden
	}
	return s.memberships.UpdateRole(ctx, member.ID, req.Role)
}

func (s *OrgService) RemoveMember(ctx context.Context, myRole string, orgID, userID uint) error {
	member, err := s.findEditableMember(ctx, myRole, orgID, userID)
	if err != nil {
		return err
	}
	return s.memberships.Delete(ctx, member.ID)
}

func (s *OrgService) findEditableMember(ctx context.Context, myRole string, orgID, userID uint) (*models.Membership, error) {
	member, err := s.memberships.Find(ctx, userID, orgID)
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, apperror.ErrMemberNotFound
	}
	if err != nil {
		return nil, err
	}
	if member.Role == "owner" {
		return nil, apperror.ErrCannotChangeOwner
	}
	if myRole == "admin" && member.Role == "admin" {
		return nil, apperror.ErrForbidden
	}
	return member, nil
}
