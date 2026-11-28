package core_middleware

import (
	"context"

	"Wishlist/internal/core/domain"
)

type currentUserKey struct{}

func CurrentUser(ctx context.Context) (core_domain.User, bool) {
	user, ok := ctx.Value(currentUserKey{}).(core_domain.User)
	return user, ok
}
