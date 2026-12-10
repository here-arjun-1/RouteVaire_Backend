package services

import (
	"RouteVaire/internal/dto"
	"RouteVaire/internal/models"
	"RouteVaire/internal/repository"
	"RouteVaire/internal/security"
	"context"
	"errors"
	"strings"
	"time"

	"gorm.io/gorm"
)

var ErrEmailAlreadyExists = errors.New("email already registered")

type AuthConfig struct {
	AccessSecret  string
	RefreshSecret string
	Issuer        string
	AccessTTL     time.Duration
	RefreshTTL    time.Duration
}

type AuthService struct {
	db        *gorm.DB
	userRepo  *repository.UserRepository
	tokenRepo *repository.TokenRepository
	cfg       AuthConfig
}

func NewAuthService(db *gorm.DB, userRepo *repository.UserRepository, tokenRepo *repository.TokenRepository, cfg AuthConfig) *AuthService {
	return &AuthService{
		db:        db,
		userRepo:  userRepo,
		tokenRepo: tokenRepo,
		cfg:       cfg,
	}
}

func (s *AuthService) SignUp(ctx context.Context, req dto.SignUpRequest) (dto.UserResponse, string, string, error) {
	email := strings.ToLower(strings.TrimSpace(req.Email))

	exists, err := s.userRepo.ExistsByEmail(ctx, email)
	if err != nil {
		return dto.UserResponse{}, "", "", err
	}
	if exists {
		return dto.UserResponse{}, "", "", ErrEmailAlreadyExists
	}

	passwordHash, err := security.HashPassword(req.Password)
	if err != nil {
		return dto.UserResponse{}, "", "", err
	}

	var user models.User
	var accessToken string
	var refreshToken string

	err = s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		user = models.User{
			Email:        email,
			PasswordHash: passwordHash,
			IsActive:     true,
		}
		if err := s.userRepo.WithTx(tx).Create(ctx, &user); err != nil {
			return err
		}

		var err error
		accessToken, err = security.GenerateAccessToken(user.ID, s.cfg.AccessSecret, s.cfg.Issuer, s.cfg.AccessTTL)
		if err != nil {
			return err
		}

		refreshToken, err = security.GenerateRefreshToken(user.ID, s.cfg.RefreshSecret, s.cfg.Issuer, s.cfg.RefreshTTL)
		if err != nil {
			return err
		}

		refreshRecord := &models.RefreshToken{
			UserID:    user.ID,
			TokenHash: security.HashRefreshToken(refreshToken),
			ExpiresAt: time.Now().Add(s.cfg.RefreshTTL),
		}
		return s.tokenRepo.WithTx(tx).Create(ctx, refreshRecord)
	})
	if err != nil {
		return dto.UserResponse{}, "", "", err
	}

	return dto.UserResponse{
		ID:        user.ID,
		Email:     user.Email,
		CreatedAt: user.CreatedAt,
	}, accessToken, refreshToken, nil
}
