package repository

import (
	"RouteVaire/internal/models"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type TokenRepository struct {
	db *gorm.DB
}

func NewTokenRepository(db *gorm.DB) *TokenRepository {
	return &TokenRepository{db: db}
}

func (r *TokenRepository) WithTx(tx *gorm.DB) *TokenRepository {
	if tx == nil {
		return r
	}
	return &TokenRepository{db: tx}
}

func (r *TokenRepository) Create(token *models.RefreshToken) error {
	return r.db.Create(token).Error
}

func (r *TokenRepository) FindValidByHash(hash string) (*models.RefreshToken, error) {
	var token models.RefreshToken
	err := r.db.Where("token_hash = ? AND revoked = ?", hash, false).First(&token).Error
	return &token, err
}

func (r *TokenRepository) FindValidByHashForUpdate(hash string) (*models.RefreshToken, error) {
	var token models.RefreshToken
	err := r.db.Clauses(clause.Locking{Strength: "UPDATE"}).Where("token_hash = ? AND revoked = ?", hash, false).First(&token).Error
	return &token, err
}

func (r *TokenRepository) Revoke(id uint) error {
	return r.db.Model(&models.RefreshToken{}).Where("id = ?", id).Update("revoked", true).Error
}

func (r *TokenRepository) RevokeAllForUser(userID uint) error {
	return r.db.Model(&models.RefreshToken{}).Where("user_id = ?", userID).Update("revoked", true).Error
}
