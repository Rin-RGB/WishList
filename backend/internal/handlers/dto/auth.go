package handlers_dto

import "time"

type LoginRequest struct {
	Email    string `json:"email" validate:"required"`
	Password string `json:"password" validate:"required"`
}

type RegisterRequest struct {
	LoginRequest
	Nickname string  `json:"nickname" validate:"required"`
	Birthday *string `json:"birthday" validate:"omitempty,datetime=2006-01-02"`
}

type LoginResponse struct {
	AccessToken string    `json:"access_token"`
	TokenType   string    `json:"token_type"`
	ExpiresAt   time.Time `json:"expires_at"`
}
