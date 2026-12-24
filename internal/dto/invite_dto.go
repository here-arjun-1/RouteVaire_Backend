package dto

import "time"

type CreateInviteRequest struct {
	Email string `json:"email" binding:"required,email,max=254,email_regex"`
	Role  string `json:"role" binding:"required,oneof=admin developer viewer"`
}

type AcceptInviteRequest struct {
	Code string `json:"code" binding:"required,max=100"`
}

type InviteResponse struct {
	ID        uint      `json:"id"`
	Email     string    `json:"email"`
	Role      string    `json:"role"`
	ExpiresAt time.Time `json:"expires_at"`
	CreatedAt time.Time `json:"created_at"`
}
