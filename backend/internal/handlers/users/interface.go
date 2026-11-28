package handlers_users

import (
	"context"

	"Wishlist/internal/core/domain"
)

type userService interface {
	GetUser(ctx context.Context, userID core_domain.ID) (core_domain.User, error)
	DeleteAccount(ctx context.Context, userID core_domain.ID) error
}
