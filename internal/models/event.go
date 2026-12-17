package models

import (
	"encoding/json"

	"gorm.io/gorm"
)

type Event struct {
	gorm.Model
	EventID        string          `gorm:"size:32;uniqueIndex;not null"`
	ApplicationID  uint            `gorm:"not null;uniqueIndex:idx_app_idempotency_key"`
	EventType      string          `gorm:"size:100;not null;index"`
	IdempotencyKey string          `gorm:"size:100;not null;uniqueIndex:idx_app_idempotency_key"`
	Payload        json.RawMessage `gorm:"type:json;not null"`
	Status         string          `gorm:"size:20;not null"`
}
