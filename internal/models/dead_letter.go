package models

import (
	"time"

	"gorm.io/gorm"
)

type DeadLetter struct {
	gorm.Model
	DLQID         string `gorm:"size:32;uniqueIndex;not null"`
	DeliveryID    uint   `gorm:"uniqueIndex;not null"`
	ApplicationID uint   `gorm:"not null;index"`
	EventID       uint   `gorm:"not null;index"`
	EndpointID    uint   `gorm:"not null;index"`
	Status        string `gorm:"size:20;not null;index"`
	Attempts      int    `gorm:"not null"`
	ResponseCode  int
	ResponseBody  string    `gorm:"size:1000"`
	LastError     string    `gorm:"size:500"`
	FailedAt      time.Time `gorm:"not null"`
	RetriedBy     *uint
	RetriedAt     *time.Time
	RecoveredAt   *time.Time
}
