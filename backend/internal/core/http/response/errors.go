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
	{core_errors.ErrInvalidJSON, http.StatusBadRequest, ErrorResponse{"invalid_json", "Expected one JSON object with the endpoint fields"}},
	{core_errors.ErrInvalidRequest, http.StatusBadRequest, ErrorResponse{Code: "invalid_request"}},
	{core_domain.ErrInvalidRegistration, http.StatusBadRequest, ErrorResponse{Code: "invalid_registration"}},
	{core_domain.ErrInvalidCredentials, http.StatusUnauthorized, ErrorResponse{"invalid_credentials", "Invalid email or password"}},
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
