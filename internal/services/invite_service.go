package services

import (
	"context"
	"errors"
	"strings"
	"time"

	"RouteVaire/internal/dto"
	"RouteVaire/internal/models"
	"RouteVaire/internal/repository"
	"RouteVaire/internal/security"
	"RouteVaire/pkg/apperror"

	"gorm.io/gorm"
)

type InviteEmailEnqueuer interface {
	EnqueueSendInvite(ctx context.Context, email, orgName, role, code string) error
}

type InviteService struct {
	db          *gorm.DB
	invites     *repository.InviteRepository
	orgs        *repository.OrgRepository
	users       *repository.UserRepository
	memberships *repository.MembershipRepository
	emailQueue  InviteEmailEnqueuer
}

func NewInviteService(db *gorm.DB, invites *repository.InviteRepository, orgs *repository.OrgRepository, users *repository.UserRepository, memberships *repository.MembershipRepository, emailQueue InviteEmailEnqueuer) *InviteService {
	return &InviteService{db: db, invites: invites, orgs: orgs, users: users, memberships: memberships, emailQueue: emailQueue}
}

func (s *InviteService) Create(ctx context.Context, myRole string, userID, orgID uint, req dto.CreateInviteRequest) (*dto.InviteResponse, error) {
	if myRole == "admin" && req.Role == "admin" {
		return nil, apperror.ErrForbidden
	}
	email := strings.ToLower(strings.TrimSpace(req.Email))

	org, err := s.orgs.FindByID(ctx, orgID)
	if err != nil {
		return nil, err
	}

	user, err := s.users.FindByEmail(ctx, email)
	if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, err
	}
	if err == nil {
		if err := s.checkNotMember(ctx, user.ID, orgID); err != nil {
			return nil, err
		}
	}

	code, err := security.GeneratePrefixedID("inv_", 32)
	if err != nil {
		return nil, err
	}

	invite := &models.OrgInvite{
		OrganizationID: orgID,
		Code:           security.HashToken(code),
		Email:          email,
		Role:           req.Role,
		CreatedBy:      userID,
		ExpiresAt:      time.Now().Add(7 * 24 * time.Hour),
	}
	err = s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		txInvites := s.invites.WithTx(tx)
		if err := txInvites.RevokePendingByEmail(ctx, orgID, email); err != nil {
			return err
		}
		return txInvites.Create(ctx, invite)
	})
	if err != nil {
		return nil, err
	}

	if err := s.emailQueue.EnqueueSendInvite(ctx, email, org.Name, req.Role, code); err != nil {
		return nil, err
	}

	res := toInviteResponse(*invite)
	return &res, nil
}

func (s *InviteService) List(ctx context.Context, orgID uint) ([]dto.InviteResponse, error) {
	invites, err := s.invites.ListPending(ctx, orgID)
	if err != nil {
		return nil, err
	}

	res := []dto.InviteResponse{}
	for _, invite := range invites {
		res = append(res, toInviteResponse(invite))
	}
	return res, nil
}

func (s *InviteService) Revoke(ctx context.Context, orgID, inviteID uint) error {
	revoked, err := s.invites.Revoke(ctx, orgID, inviteID)
	if err != nil {
		return err
	}
	if !revoked {
		return apperror.ErrInviteNotFound
	}
	return nil
}

func (s *InviteService) Accept(ctx context.Context, userID uint, code string) error {
	invite, err := s.invites.FindByCodeHash(ctx, security.HashToken(strings.TrimSpace(code)))
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return apperror.ErrInvalidInvite
	}
	if err != nil {
		return err
	}

	user, err := s.users.FindByID(ctx, userID)
	if err != nil {
		return err
	}
	if !strings.EqualFold(user.Email, invite.Email) {
		return apperror.ErrInvalidInvite
	}
	if err := s.checkNotMember(ctx, userID, invite.OrganizationID); err != nil {
		return err
	}

	return s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		accepted, err := s.invites.WithTx(tx).MarkAccepted(ctx, invite.ID)
		if err != nil {
			return err
		}
		if !accepted {
			return apperror.ErrInvalidInvite
		}
		return s.memberships.WithTx(tx).Create(ctx, &models.Membership{
			UserID:         userID,
			OrganizationID: invite.OrganizationID,
			Role:           invite.Role,
		})
	})
}

func (s *InviteService) checkNotMember(ctx context.Context, userID, orgID uint) error {
	_, err := s.memberships.Find(ctx, userID, orgID)
	if err == nil {
		return apperror.ErrAlreadyMember
	}
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil
	}
	return err
}

func toInviteResponse(invite models.OrgInvite) dto.InviteResponse {
	return dto.InviteResponse{
		ID:        invite.ID,
		Email:     invite.Email,
		Role:      invite.Role,
		ExpiresAt: invite.ExpiresAt,
		CreatedAt: invite.CreatedAt,
	}
}
