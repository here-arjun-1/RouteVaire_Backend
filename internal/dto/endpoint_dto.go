package dto

import "time"

type RegisterEndpointRequest struct {
	URL         string `json:"url" binding:"required,http_url,max=500"`
	Description string `json:"description" binding:"max=500"`
}

type UpdateEndpointRequest struct {
	URL         *string `json:"url" binding:"omitempty,http_url,max=500"`
	Description *string `json:"description" binding:"omitempty,max=500"`
	IsActive    *bool   `json:"is_active"`
}

type EndpointResponse struct {
	ID            uint      `json:"id"`
	EndpointID    string    `json:"endpoint_id"`
	ApplicationID uint      `json:"application_id"`
	URL           string    `json:"url"`
	Description   string    `json:"description"`
	Secret        string    `json:"secret,omitempty"`
	IsActive      bool      `json:"is_active"`
	CreatedAt     time.Time `json:"created_at"`
}
