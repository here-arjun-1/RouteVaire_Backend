package repository

import (
	"RouteVaire/internal/models"

	"gorm.io/gorm"
)

type UserRepository struct {
	db *gorm.DB
}

func NewUserRepository(db *gorm.DB) *UserRepository {
	return &UserRepository{db: db}
}

func (r *UserRepository) WithTx(tx *gorm.DB) *UserRepository {
	if tx == nil {
		return r
	}
	return &UserRepository{db: tx}
}

func (r *UserRepository) Create(user *models.User) error {
	return r.db.Create(user).Error
}

func (r *UserRepository) FindByEmail(email string) (*models.User, error) {
	var user models.User
	err := r.db.Where("email = ?", email).First(&user).Error
	return &user, err
}

func (r *UserRepository) MarkVerified(id uint) error {
	return r.db.Model(&models.User{}).Where("id = ?", id).Update("is_verified", true).Error
}

func (r *UserRepository) UpdatePassword(id uint, hash string) error {
	return r.db.Model(&models.User{}).Where("id = ?", id).Updates(map[string]any{
		"password_hash":    hash,
		"password_version": gorm.Expr("password_version + 1"),
	}).Error
}

func (r *UserRepository) GetPasswordVersion(id uint) (uint, error) {
	var user models.User
	err := r.db.Select("password_version").First(&user, id).Error
	return user.PasswordVersion, err
}

func (r *UserRepository) FindByID(id uint) (*models.User, error) {
	var user models.User
	err := r.db.First(&user, id).Error
	return &user, err
}
