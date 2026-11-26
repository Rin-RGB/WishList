package core_middleware

import (
	"context"

	"Wishlist/internal/core/domain"
)

type accessTokenVerifier interface {
	VerifyAccessToken(value string) (core_domain.ID, error)
}

type userGetter interface {
	GetUser(ctx context.Context, userID core_domain.ID) (core_domain.User, error)
}
