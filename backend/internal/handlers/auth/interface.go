package handlers_auth

import (
	"context"

	"Wishlist/internal/core/domain"
)

type authService interface {
	Register(ctx context.Context, registration core_domain.Registration) (core_domain.User, error)
	Login(ctx context.Context, credentials core_domain.Credentials) (core_domain.AccessToken, error)
}
