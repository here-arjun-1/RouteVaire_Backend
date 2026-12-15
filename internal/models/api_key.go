package models

import (
	"time"

	"gorm.io/gorm"
)

type APIKey struct {
	gorm.Model
	ApplicationID uint   `gorm:"not null;index"`
	CreatedBy     uint   `gorm:"not null"`
	Name          string `gorm:"size:100;not null"`
	KeyPrefix     string `gorm:"size:20;not null"`
	KeyHash       string `gorm:"size:64;uniqueIndex;not null"`
	Permissions   string `gorm:"size:100;not null"`
	LastUsedAt    *time.Time
	RevokedAt     *time.Time
}
