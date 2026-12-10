package repository

import (
	"context"
	"time"

	"github.com/redis/go-redis/v9"
)

type OTPRepository struct {
	rdb *redis.Client
}

func NewOTPRepository(rdb *redis.Client) *OTPRepository {
	return &OTPRepository{rdb: rdb}
}

func (r *OTPRepository) Save(ctx context.Context, purpose string, email string, otpHash string) error {
	return r.rdb.Set(ctx, "otp:"+purpose+":"+email, otpHash, 10*time.Minute).Err()
}

func (r *OTPRepository) Get(ctx context.Context, purpose string, email string) (string, error) {
	return r.rdb.Get(ctx, "otp:"+purpose+":"+email).Result()
}

func (r *OTPRepository) Delete(ctx context.Context, purpose string, email string) error {
	return r.rdb.Del(ctx, "otp:"+purpose+":"+email).Err()
}

func (r *OTPRepository) SaveResetToken(ctx context.Context, tokenHash string, userID uint) error {
	return r.rdb.Set(ctx, "reset_token:"+tokenHash, userID, 10*time.Minute).Err()
}

func (r *OTPRepository) GetResetToken(ctx context.Context, tokenHash string) (uint, error) {
	id, err := r.rdb.Get(ctx, "reset_token:"+tokenHash).Uint64()
	return uint(id), err
}

func (r *OTPRepository) DeleteResetToken(ctx context.Context, tokenHash string) error {
	return r.rdb.Del(ctx, "reset_token:"+tokenHash).Err()
}
