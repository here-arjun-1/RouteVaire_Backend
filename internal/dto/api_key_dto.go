package dto

import "time"

type CreateAPIKeyRequest struct {
	Name string `json:"name" binding:"required,min=2,max=100"`
}

type APIKeyResponse struct {
	ID          uint       `json:"id"`
	Name        string     `json:"name"`
	Key         string     `json:"key,omitempty"`
	KeyPrefix   string     `json:"key_prefix"`
	Permissions string     `json:"permissions"`
	RevokedAt   *time.Time `json:"revoked_at"`
	CreatedAt   time.Time  `json:"created_at"`
}
