package dto

import "time"

type RegisterAppRequest struct {
	Name        string `json:"name" binding:"required,min=2,max=100"`
	Description string `json:"description" binding:"max=500"`
	Environment string `json:"environment" binding:"required,oneof=development production"`
	URL         string `json:"url" binding:"omitempty,http_url,max=255"`
}

type AppResponse struct {
	ID             uint      `json:"id"`
	AppID          string    `json:"app_id"`
	OrganizationID uint      `json:"organization_id"`
	Name           string    `json:"name"`
	Description    string    `json:"description"`
	Environment    string    `json:"environment"`
	URL            string    `json:"url"`
	CreatedAt      time.Time `json:"created_at"`
}
