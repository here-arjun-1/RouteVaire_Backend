package dto

import (
	"encoding/json"
	"time"
)

type CreateEventRequest struct {
	EventType      string          `json:"event_type" binding:"required,max=100,event_type"`
	IdempotencyKey string          `json:"idempotency_key" binding:"required,max=100,printascii"`
	Payload        json.RawMessage `json:"payload" binding:"required"`
}

type EventResponse struct {
	EventID         string    `json:"event_id"`
	EventType       string    `json:"event_type"`
	IdempotencyKey  string    `json:"idempotency_key"`
	Status          string    `json:"status"`
	RoutedEndpoints []string  `json:"routed_endpoints,omitempty"`
	CreatedAt       time.Time `json:"created_at"`
}
