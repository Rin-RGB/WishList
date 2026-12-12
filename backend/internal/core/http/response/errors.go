package core_response

import (
	"errors"
	"net/http"

	"Wishlist/internal/core/domain"
	"Wishlist/internal/core/errors"
)

type ErrorResponse struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

type errorMapping struct {
	target error
	status int
	body   ErrorResponse
}

var errorMappings = []errorMapping{
	{core_domain.ErrAdminRequired, http.StatusForbidden, ErrorResponse{"admin_required", "Administrator access required"}},
	{core_domain.ErrCategoryExists, http.StatusConflict, ErrorResponse{"category_exists", "Category title already exists"}},
	{core_domain.ErrProductNotFound, http.StatusNotFound, ErrorResponse{"product_not_found", "Advertised product not found"}},
	{core_domain.ErrNotificationNotFound, http.StatusNotFound, ErrorResponse{"notification_not_found", "Notification not found"}},
	{core_domain.ErrBookingConflict, http.StatusConflict, ErrorResponse{"booking_conflict", "Selected booking is unavailable"}},
	{core_domain.ErrOwnBooking, http.StatusForbidden, ErrorResponse{"own_wish", "Cannot book your own wish"}},
	{core_domain.ErrConfirmHiddenEdit, http.StatusConflict, ErrorResponse{"confirm_hidden_edit", "Booking statuses are hidden. Confirm before editing"}},
	{core_domain.ErrWishBooked, http.StatusConflict, ErrorResponse{"wish_booked", "A booked wish cannot be changed"}},
	{core_domain.ErrWishNotFound, http.StatusNotFound, ErrorResponse{"wish_not_found", "Wish not found"}},
	{core_errors.ErrInvalidJSON, http.StatusBadRequest, ErrorResponse{"invalid_json", "Expected one JSON object with the endpoint fields"}},
	{core_errors.ErrInvalidRequest, http.StatusBadRequest, ErrorResponse{Code: "invalid_request"}},
	{core_domain.ErrInvalidRegistration, http.StatusBadRequest, ErrorResponse{Code: "invalid_registration"}},
	{core_domain.ErrInvalidCredentials, http.StatusUnauthorized, ErrorResponse{"invalid_credentials", "Invalid email or password"}},
	{core_domain.ErrWishlistNotFound, http.StatusNotFound, ErrorResponse{"wishlist_not_found", "Wishlist not found"}},
	{core_domain.ErrUserNotFound, http.StatusNotFound, ErrorResponse{"user_not_found", "User not found"}},
	{core_domain.ErrEmailTaken, http.StatusConflict, ErrorResponse{"email_taken", "Email already registered"}},
	{core_domain.ErrFriendshipExists, http.StatusConflict, ErrorResponse{"friendship_exists", "A friendship or friend request already exists"}},
	{core_domain.ErrFriendshipNotFound, http.StatusNotFound, ErrorResponse{"friendship_not_found", "Friendship not found"}},
	{core_domain.ErrFriendRequestAcceptForbidden, http.StatusForbidden, ErrorResponse{"friend_request_accept_forbidden", "Only the recipient can accept a friend request"}},
	{core_errors.ErrNotAuthorized, http.StatusUnauthorized, ErrorResponse{"unauthorized", "Valid access token required"}},
	{core_errors.ErrInvalidToken, http.StatusUnauthorized, ErrorResponse{"unauthorized", "Valid access token required"}},
}

func mapError(err error) (int, ErrorResponse) {
	var limit *http.MaxBytesError
	if errors.As(err, &limit) {
		return http.StatusRequestEntityTooLarge, ErrorResponse{"request_too_large", "Request body is too large"}
	}
	for _, mapping := range errorMappings {
		if errors.Is(err, mapping.target) {
			body := mapping.body
			if body.Message == "" {
				body.Message = err.Error()
			}
			return mapping.status, body
		}
	}
	return http.StatusInternalServerError, ErrorResponse{"internal_error", "Internal server error"}
}
