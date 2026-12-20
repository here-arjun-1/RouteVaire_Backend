package models

import (
	"time"

	"gorm.io/gorm"
)

type Delivery struct {
	gorm.Model
	EventID       uint   `gorm:"not null;uniqueIndex:idx_event_endpoint"`
	EndpointID    uint   `gorm:"not null;index;uniqueIndex:idx_event_endpoint"`
	Status        string `gorm:"size:20;not null;index"`
	RetryEnabled  bool   `gorm:"not null"`
	Attempts      int    `gorm:"not null"`
	MaxAttempts   int    `gorm:"not null;default:1"`
	ResponseCode  int
	LastError     string     `gorm:"size:500"`
	NextRetryAt   *time.Time `gorm:"index"`
	LastAttemptAt *time.Time
	DeliveredAt   *time.Time
}
