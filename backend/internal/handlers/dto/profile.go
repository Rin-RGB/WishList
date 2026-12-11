package handlers_dto

import (
	"time"

	"Wishlist/internal/core/domain"
)

type PublicProfileResponse struct {
	ID       core_domain.ID `json:"id"`
	Nickname string         `json:"nickname"`
}

type ProfileResponse struct {
	ID       core_domain.ID `json:"id"`
	Email    string         `json:"email"`
	Nickname string         `json:"nickname"`
	Birthday *string        `json:"birthday"`
}

type CurrentProfileResponse struct {
	ProfileResponse
	Role core_domain.UserRole `json:"role"`
}

func ProfileFromDomain(user core_domain.User) ProfileResponse {
	response := ProfileResponse{
		ID: user.ID, Email: user.Email, Nickname: user.Nickname,
	}
	if user.Birthday != nil {
		birthday := user.Birthday.Format(time.DateOnly)
		response.Birthday = &birthday
	}
	return response
}
