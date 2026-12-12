package service_auth

import (
	"context"

	"Wishlist/internal/core/domain"
)

type userRepository interface {
	CreateUser(ctx context.Context, user core_domain.User, passwordHash string) (core_domain.User, error)
	VerifyCredentials(ctx context.Context, credentials core_domain.Credentials) (core_domain.Identity, error)
}

type passwordHasher interface {
	HashPassword(password string) (string, error)
}

type accessTokenGenerator interface {
	GenerateAccessToken(ctx context.Context, identity core_domain.Identity) (core_domain.AccessToken, error)
}
