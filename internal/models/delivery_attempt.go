package models

import (
	"time"

	"gorm.io/gorm"
)

type DeliveryAttempt struct {
	gorm.Model
	DeliveryID    uint   `gorm:"not null;index"`
	AttemptNumber int    `gorm:"not null"`
	Status        string `gorm:"size:20;not null"`
	ResponseCode  int
	ResponseBody  string `gorm:"size:1000"`
	ErrorMessage  string `gorm:"size:500"`
	DurationMs    int64
	AttemptedAt   time.Time `gorm:"not null"`
}
