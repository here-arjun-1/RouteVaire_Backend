package dto

import "time"

type CreateSubscriptionRequest struct {
	EndpointID   string `json:"endpoint_id" binding:"required"`
	EventType    string `json:"event_type" binding:"required,max=100,event_type"`
	RetryEnabled *bool  `json:"retry_enabled"`
}

type UpdateSubscriptionRequest struct {
	IsActive     *bool `json:"is_active"`
	RetryEnabled *bool `json:"retry_enabled"`
}

type SubscriptionResponse struct {
	ID              uint      `json:"id"`
	SubscriptionID  string    `json:"subscription_id"`
	AppID           string    `json:"app_id"`
	ApplicationName string    `json:"application_name"`
	EndpointID      string    `json:"endpoint_id"`
	EndpointURL     string    `json:"endpoint_url"`
	EventType       string    `json:"event_type"`
	RetryEnabled    bool      `json:"retry_enabled"`
	IsActive        bool      `json:"is_active"`
	CreatedAt       time.Time `json:"created_at"`
}
