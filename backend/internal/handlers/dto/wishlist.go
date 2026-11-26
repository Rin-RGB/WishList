package handlers_dto

import "Wishlist/internal/core/domain"

type CreateWishlistRequest struct {
	Title                 string                            `json:"title" validate:"required"`
	Description           string                            `json:"description"`
	BookingVisibilityMode core_domain.BookingVisibilityMode `json:"booking_visibility_mode" validate:"omitempty,oneof=hidden visible"`
}
type UpdateWishlistRequest struct {
	Title                 *string                            `json:"title"`
	Description           *string                            `json:"description"`
	BookingVisibilityMode *core_domain.BookingVisibilityMode `json:"booking_visibility_mode" validate:"omitempty,oneof=hidden visible"`
}
type WishlistResponse struct {
	ID                    core_domain.ID                    `json:"id"`
	UserID                core_domain.ID                    `json:"user_id"`
	Title                 string                            `json:"title"`
	Description           string                            `json:"description"`
	ShareToken            core_domain.ID                    `json:"share_token,omitempty"`
	BookingVisibilityMode core_domain.BookingVisibilityMode `json:"booking_visibility_mode"`
}

func WishlistFromDomain(list core_domain.Wishlist) WishlistResponse {
	return WishlistResponse{
		ID: list.ID, UserID: list.UserID, Title: list.Title, Description: list.Description, ShareToken: list.ShareToken, BookingVisibilityMode: list.BookingVisibilityMode,
	}
}
