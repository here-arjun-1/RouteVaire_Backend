package models

import "gorm.io/gorm"

type Membership struct {
	gorm.Model
	UserID         uint   `gorm:"not null;uniqueIndex:idx_user_org"`
	OrganizationID uint   `gorm:"not null;uniqueIndex:idx_user_org"`
	Role           string `gorm:"not null"`
}
