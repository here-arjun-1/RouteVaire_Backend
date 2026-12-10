package services

import (
	"time"

	"RouteVaire/internal/dto"
	"RouteVaire/internal/models"
	"RouteVaire/internal/repository"
	"RouteVaire/internal/security"
	"RouteVaire/pkg/apperror"
)

type AuthService struct {
	users     *repository.UserRepository
	tokens    *repository.TokenRepository
	jwtSecret string
}

func NewAuthService(users *repository.UserRepository, tokens *repository.TokenRepository, jwtSecret string) *AuthService {
	return &AuthService{users: users, tokens: tokens, jwtSecret: jwtSecret}
}

func (s *AuthService) Register(req dto.RegisterRequest) (*dto.AuthResponse, error) {
	if _, err := s.users.FindByEmail(req.Email); err == nil {
		return nil, apperror.ErrEmailExists
	}

	hash, err := security.HashPassword(req.Password)
	if err != nil {
		return nil, err
	}

	user := models.User{
		Name:         req.Name,
		Email:        req.Email,
		PasswordHash: hash,
	}
	if err := s.users.Create(&user); err != nil {
		return nil, err
	}
	return s.generateTokens(&user)
}

func (s *AuthService) Login(req dto.LoginRequest) (*dto.AuthResponse, error) {
	user, err := s.users.FindByEmail(req.Email)
	if err != nil {
		return nil, apperror.ErrInvalidCredentials
	}
	if !security.CheckPassword(user.PasswordHash, req.Password) {
		return nil, apperror.ErrInvalidCredentials
	}
	return s.generateTokens(user)
}

func (s *AuthService) Refresh(refreshToken string) (*dto.AuthResponse, error) {
	token, err := s.tokens.FindValidByHash(security.HashToken(refreshToken))
	if err != nil || time.Now().After(token.ExpiresAt) {
		return nil, apperror.ErrInvalidToken
	}

	if err := s.tokens.Revoke(token.ID); err != nil {
		return nil, err
	}

	user, err := s.users.FindByID(token.UserID)
	if err != nil {
		return nil, apperror.ErrInvalidToken
	}
	return s.generateTokens(user)
}

func (s *AuthService) Logout(refreshToken string) error {
	token, err := s.tokens.FindValidByHash(security.HashToken(refreshToken))
	if err != nil {
		return apperror.ErrInvalidToken
	}
	return s.tokens.Revoke(token.ID)
}

func (s *AuthService) GetUser(id uint) (*models.User, error) {
	return s.users.FindByID(id)
}

func (s *AuthService) generateTokens(user *models.User) (*dto.AuthResponse, error) {
	accessToken, err := security.GenerateAccessToken(s.jwtSecret, user.ID)
	if err != nil {
		return nil, err
	}

	refreshToken, err := security.GenerateRefreshToken()
	if err != nil {
		return nil, err
	}

	err = s.tokens.Create(&models.RefreshToken{
		UserID:    user.ID,
		TokenHash: security.HashToken(refreshToken),
		ExpiresAt: time.Now().Add(7 * 24 * time.Hour),
	})
	if err != nil {
		return nil, err
	}

	return &dto.AuthResponse{AccessToken: accessToken, RefreshToken: refreshToken}, nil
}
