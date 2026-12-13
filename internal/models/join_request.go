package models

import "gorm.io/gorm"

type JoinRequest struct {
	gorm.Model
	UserID         uint   `gorm:"not null;index"`
	OrganizationID uint   `gorm:"not null;index"`
	Status         string `gorm:"not null;default:pending"`
}
