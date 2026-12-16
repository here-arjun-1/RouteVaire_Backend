package models

import (
	"time"

	"gorm.io/gorm"
)

type WebhookEndpoint struct {
	gorm.Model
	EndpointID    string `gorm:"size:32;uniqueIndex;not null"`
	ApplicationID uint   `gorm:"not null;index;uniqueIndex:idx_app_webhook_url"`
	CreatedBy     uint   `gorm:"not null;index"`
	URL           string `gorm:"size:500;not null;uniqueIndex:idx_app_webhook_url"`
	Description   string `gorm:"size:500"`
	Secret        string `gorm:"size:128" json:"-"`
	IsActive      bool   `gorm:"default:true;not null"`
	DisabledAt    *time.Time
}
