package dto

import (
	"encoding/json"
	"time"
)

type DLQAttemptResponse struct {
	AttemptNumber int       `json:"attempt_number"`
	Status        string    `json:"status"`
	ResponseCode  int       `json:"response_code"`
	ResponseBody  string    `json:"response_body,omitempty"`
	ErrorMessage  string    `json:"error_message,omitempty"`
	DurationMs    int64     `json:"duration_ms"`
	AttemptedAt   time.Time `json:"attempted_at"`
}

type DLQResponse struct {
	DLQID        string     `json:"dlq_id"`
	DeliveryID   uint       `json:"delivery_id"`
	EventID      string     `json:"event_id"`
	EventType    string     `json:"event_type"`
	EndpointID   string     `json:"endpoint_id"`
	EndpointURL  string     `json:"endpoint_url"`
	Status       string     `json:"status"`
	Attempts     int        `json:"attempts"`
	ResponseCode int        `json:"response_code"`
	LastError    string     `json:"last_error"`
	FailedAt     time.Time  `json:"failed_at"`
	RetriedAt    *time.Time `json:"retried_at"`
	RecoveredAt  *time.Time `json:"recovered_at"`
}

type DLQDetailResponse struct {
	DLQResponse
	IdempotencyKey  string               `json:"idempotency_key"`
	Payload         json.RawMessage      `json:"payload"`
	ResponseBody    string               `json:"response_body"`
	RetriedBy       *uint                `json:"retried_by"`
	AttemptsHistory []DLQAttemptResponse `json:"attempts_history"`
}
