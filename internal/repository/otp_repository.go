package repository

import (
	"context"
	"encoding/json"
	"time"

	"github.com/redis/go-redis/v9"
)

const (
	otpTTL         = 10 * time.Minute
	otpCooldownTTL = 60 * time.Second
	pendingUserTTL = 30 * time.Minute
	resetTokenTTL  = 10 * time.Minute
)

type PendingUser struct {
	Email        string `json:"email"`
	PasswordHash string `json:"password_hash"`
}

type OTPRepository struct {
	rdb *redis.Client
}

func NewOTPRepository(rdb *redis.Client) *OTPRepository {
	return &OTPRepository{rdb: rdb}
}

func otpKey(purpose, email string) string {
	return "otp:" + purpose + ":" + email
}

func otpAttemptsKey(purpose, email string) string {
	return "otp_attempts:" + purpose + ":" + email
}

func otpCooldownKey(purpose, email string) string {
	return "otp_cooldown:" + purpose + ":" + email
}

func pendingUserKey(email string) string {
	return "pending_user:" + email
}

func (r *OTPRepository) SavePendingUser(ctx context.Context, email, passwordHash string) error {
	data, err := json.Marshal(PendingUser{
		Email:        email,
		PasswordHash: passwordHash,
	})
	if err != nil {
		return err
	}
	return r.rdb.Set(ctx, pendingUserKey(email), data, pendingUserTTL).Err()
}

func (r *OTPRepository) GetPendingUser(ctx context.Context, email string) (*PendingUser, error) {
	raw, err := r.rdb.Get(ctx, pendingUserKey(email)).Bytes()
	if err != nil {
		return nil, err
	}
	var user PendingUser
	if err := json.Unmarshal(raw, &user); err != nil {
		return nil, err
	}
	return &user, nil
}

func (r *OTPRepository) RefreshPendingUser(ctx context.Context, email string) error {
	return r.rdb.Expire(ctx, pendingUserKey(email), pendingUserTTL).Err()
}

func (r *OTPRepository) DeletePendingUser(ctx context.Context, email string) error {
	return r.rdb.Del(ctx, pendingUserKey(email)).Err()
}

func (r *OTPRepository) Save(ctx context.Context, purpose string, email string, otpHash string) error {
	pipe := r.rdb.TxPipeline()
	pipe.Set(ctx, otpKey(purpose, email), otpHash, otpTTL)
	pipe.Del(ctx, otpAttemptsKey(purpose, email))
	pipe.Set(ctx, otpCooldownKey(purpose, email), 1, otpCooldownTTL)
	_, err := pipe.Exec(ctx)
	return err
}

func (r *OTPRepository) Get(ctx context.Context, purpose string, email string) (string, error) {
	return r.rdb.Get(ctx, otpKey(purpose, email)).Result()
}

func (r *OTPRepository) Delete(ctx context.Context, purpose string, email string) error {
	return r.rdb.Del(ctx, otpKey(purpose, email), otpAttemptsKey(purpose, email)).Err()
}

func (r *OTPRepository) IncrementAttempts(ctx context.Context, purpose string, email string) (int64, error) {
	key := otpAttemptsKey(purpose, email)
	pipe := r.rdb.TxPipeline()
	incr := pipe.Incr(ctx, key)
	pipe.Expire(ctx, key, otpTTL)
	if _, err := pipe.Exec(ctx); err != nil {
		return 0, err
	}
	return incr.Val(), nil
}

func (r *OTPRepository) IsOnCooldown(ctx context.Context, purpose string, email string) (bool, error) {
	exists, err := r.rdb.Exists(ctx, otpCooldownKey(purpose, email)).Result()
	if err != nil {
		return false, err
	}
	return exists > 0, nil
}

func (r *OTPRepository) SaveResetToken(ctx context.Context, tokenHash string, userID uint) error {
	return r.rdb.Set(ctx, "reset_token:"+tokenHash, userID, resetTokenTTL).Err()
}

func (r *OTPRepository) GetResetToken(ctx context.Context, tokenHash string) (uint, error) {
	id, err := r.rdb.Get(ctx, "reset_token:"+tokenHash).Uint64()
	return uint(id), err
}

func (r *OTPRepository) DeleteResetToken(ctx context.Context, tokenHash string) error {
	return r.rdb.Del(ctx, "reset_token:"+tokenHash).Err()
}
