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

	"github.com/redis/go-redis/v9"
	"gorm.io/gorm"
)

const maxOTPAttempts int64 = 5

type OTPEmailEnqueuer interface {
	EnqueueSendOTP(ctx context.Context, email, otp string) error
}

type AuthService struct {
	db         *gorm.DB
	users      *repository.UserRepository
	tokens     *repository.TokenRepository
	otps       *repository.OTPRepository
	emailQueue OTPEmailEnqueuer
	jwtSecret  string
}

func NewAuthService(db *gorm.DB, users *repository.UserRepository, tokens *repository.TokenRepository, otps *repository.OTPRepository, emailQueue OTPEmailEnqueuer, jwtSecret string) *AuthService {
	return &AuthService{db: db, users: users, tokens: tokens, otps: otps, emailQueue: emailQueue, jwtSecret: jwtSecret}
}

func (s *AuthService) Register(ctx context.Context, req dto.RegisterRequest) error {
	email := strings.ToLower(strings.TrimSpace(req.Email))

	existing, err := s.users.FindByEmail(ctx, email)
	if err == nil {
		if existing.IsVerified {
			return apperror.ErrEmailExists
		}
		return s.sendOTP(ctx, "verify", email)
	}
	if !errors.Is(err, gorm.ErrRecordNotFound) {
		return err
	}

	hash, err := security.HashPassword(req.Password)
	if err != nil {
		return err
	}

	user := models.User{Email: email, PasswordHash: hash}
	if err := s.users.Create(ctx, &user); err != nil {
		return err
	}
	return s.sendOTP(ctx, "verify", email)
}

func (s *AuthService) VerifyEmail(ctx context.Context, req dto.VerifyOTPRequest) (*dto.AuthResponse, error) {
	email := strings.ToLower(strings.TrimSpace(req.Email))

	if err := s.checkOTP(ctx, "verify", email, req.OTP); err != nil {
		return nil, err
	}

	var res *dto.AuthResponse
	err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		user, err := s.users.WithTx(tx).FindByEmail(ctx, email)
		if err != nil {
			return apperror.ErrInvalidOTP
		}
		if err := s.users.WithTx(tx).MarkVerified(ctx, user.ID); err != nil {
			return err
		}
		res, err = s.generateTokens(ctx, s.tokens.WithTx(tx), user)
		return err
	})
	if err != nil {
		return nil, err
	}
	return res, nil
}

func (s *AuthService) ResendOTP(ctx context.Context, email string) error {
	email = strings.ToLower(strings.TrimSpace(email))

	user, err := s.users.FindByEmail(ctx, email)
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil
	}
	if err != nil {
		return err
	}
	if user.IsVerified {
		return nil
	}
	return s.sendOTP(ctx, "verify", email)
}

func (s *AuthService) Login(ctx context.Context, req dto.LoginRequest) (*dto.AuthResponse, error) {
	user, err := s.users.FindByEmail(ctx, strings.ToLower(strings.TrimSpace(req.Email)))
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, apperror.ErrInvalidCredentials
	}
	if err != nil {
		return nil, err
	}
	if !security.CheckPassword(user.PasswordHash, req.Password) {
		return nil, apperror.ErrInvalidCredentials
	}
	if !user.IsVerified {
		return nil, apperror.ErrEmailNotVerified
	}
	return s.generateTokens(ctx, s.tokens, user)
}

func (s *AuthService) ForgotPassword(ctx context.Context, email string) error {
	email = strings.ToLower(strings.TrimSpace(email))

	user, err := s.users.FindByEmail(ctx, email)
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil
	}
	if err != nil {
		return err
	}
	if !user.IsVerified {
		return nil
	}
	return s.sendOTP(ctx, "reset", email)
}

func (s *AuthService) VerifyResetOTP(ctx context.Context, req dto.VerifyOTPRequest) (string, error) {
	email := strings.ToLower(strings.TrimSpace(req.Email))

	if err := s.checkOTP(ctx, "reset", email, req.OTP); err != nil {
		return "", err
	}

	user, err := s.users.FindByEmail(ctx, email)
	if err != nil {
		return "", apperror.ErrInvalidOTP
	}

	resetToken, err := security.GenerateRefreshToken()
	if err != nil {
		return "", err
	}
	if err := s.otps.SaveResetToken(ctx, security.HashToken(resetToken), user.ID); err != nil {
		return "", err
	}
	return resetToken, nil
}

func (s *AuthService) ResetPassword(ctx context.Context, req dto.ResetPasswordRequest) error {
	tokenHash := security.HashToken(req.ResetToken)

	userID, err := s.otps.GetResetToken(ctx, tokenHash)
	if errors.Is(err, redis.Nil) {
		return apperror.ErrInvalidToken
	}
	if err != nil {
		return err
	}

	hash, err := security.HashPassword(req.NewPassword)
	if err != nil {
		return err
	}
	err = s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := s.users.WithTx(tx).UpdatePassword(ctx, userID, hash); err != nil {
			return err
		}
		return s.tokens.WithTx(tx).RevokeAllForUser(ctx, userID)
	})
	if err != nil {
		return err
	}
	return s.otps.DeleteResetToken(ctx, tokenHash)
}

func (s *AuthService) Refresh(ctx context.Context, refreshToken string) (*dto.AuthResponse, error) {
	var res *dto.AuthResponse
	err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		txTokens := s.tokens.WithTx(tx)
		txUsers := s.users.WithTx(tx)

		token, err := txTokens.FindValidByHashForUpdate(ctx, security.HashToken(refreshToken))
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return apperror.ErrInvalidToken
		}
		if err != nil {
			return err
		}
		if time.Now().After(token.ExpiresAt) {
			return apperror.ErrInvalidToken
		}

		if err := txTokens.Revoke(ctx, token.ID); err != nil {
			return err
		}

		user, err := txUsers.FindByID(ctx, token.UserID)
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return apperror.ErrInvalidToken
		}
		if err != nil {
			return err
		}
		res, err = s.generateTokens(ctx, txTokens, user)
		return err
	})
	if err != nil {
		return nil, err
	}
	return res, nil
}

func (s *AuthService) Logout(ctx context.Context, refreshToken string) error {
	token, err := s.tokens.FindValidByHash(ctx, security.HashToken(refreshToken))
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return apperror.ErrInvalidToken
	}
	if err != nil {
		return err
	}
	return s.tokens.Revoke(ctx, token.ID)
}

func (s *AuthService) GetUser(ctx context.Context, id uint) (*models.User, error) {
	return s.users.FindByID(ctx, id)
}

func (s *AuthService) sendOTP(ctx context.Context, purpose string, email string) error {
	onCooldown, err := s.otps.IsOnCooldown(ctx, purpose, email)
	if err != nil {
		return err
	}
	if onCooldown {
		return apperror.ErrOTPCooldown
	}

	otp, err := security.GenerateOTP()
	if err != nil {
		return err
	}
	if err := s.otps.Save(ctx, purpose, email, security.HashToken(otp)); err != nil {
		return err
	}
	return s.emailQueue.EnqueueSendOTP(ctx, email, otp)
}

func (s *AuthService) checkOTP(ctx context.Context, purpose string, email string, otp string) error {
	savedHash, err := s.otps.Get(ctx, purpose, email)
	if errors.Is(err, redis.Nil) {
		return apperror.ErrInvalidOTP
	}
	if err != nil {
		return err
	}
	if savedHash != security.HashToken(otp) {
		attempts, err := s.otps.IncrementAttempts(ctx, purpose, email)
		if err != nil {
			return err
		}
		if attempts >= maxOTPAttempts {
			_ = s.otps.Delete(ctx, purpose, email)
			return apperror.ErrOTPMaxAttempts
		}
		return apperror.ErrInvalidOTP
	}
	return s.otps.Delete(ctx, purpose, email)
}

func (s *AuthService) generateTokens(ctx context.Context, tokens *repository.TokenRepository, user *models.User) (*dto.AuthResponse, error) {
	accessToken, err := security.GenerateAccessToken(s.jwtSecret, user.ID, user.PasswordVersion)
	if err != nil {
		return nil, err
	}

	refreshToken, err := security.GenerateRefreshToken()
	if err != nil {
		return nil, err
	}

	err = tokens.Create(ctx, &models.RefreshToken{
		UserID:    user.ID,
		TokenHash: security.HashToken(refreshToken),
		ExpiresAt: time.Now().Add(7 * 24 * time.Hour),
	})
	if err != nil {
		return nil, err
	}

	return &dto.AuthResponse{AccessToken: accessToken, RefreshToken: refreshToken}, nil
}
