package models

import (
	"time"

	"gorm.io/gorm"
)

type Subscription struct {
	gorm.Model
	SubscriptionID   string `gorm:"size:32;uniqueIndex;not null"`
	ApplicationID    uint   `gorm:"not null;index;uniqueIndex:idx_app_endpoint_event_type"`
	EndpointID       uint   `gorm:"not null;index;uniqueIndex:idx_app_endpoint_event_type"`
	CreatedBy        uint   `gorm:"not null;index"`
	EventType        string `gorm:"size:100;not null;index;uniqueIndex:idx_app_endpoint_event_type"`
	RetryEnabled     bool   `gorm:"not null"`
	MaxAttempts      *int
	RetryIntervalSec *int
	IsActive         bool `gorm:"default:true;not null"`
	DisabledAt       *time.Time
}
