package models

import (
	"time"

	"gorm.io/gorm"
)

type OrgInvite struct {
	gorm.Model
	OrganizationID uint   `gorm:"not null;index"`
	Code           string `gorm:"uniqueIndex;not null"`
	Email          string
	Role           string
	CreatedBy      uint      `gorm:"not null"`
	ExpiresAt      time.Time `gorm:"not null"`
	AcceptedAt     *time.Time
	Revoked        bool `gorm:"default:false"`
}
