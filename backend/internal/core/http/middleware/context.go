package core_middleware

import (
	"context"

	"Wishlist/internal/core/domain"
)

type identityKey struct{}

func CurrentIdentity(ctx context.Context) (core_domain.Identity, bool) {
	user, ok := ctx.Value(identityKey{}).(core_domain.Identity)
	return user, ok
}
