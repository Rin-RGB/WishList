package service_users

import (
	"context"

	"Wishlist/internal/core/domain"
)

type userRepository interface {
	GetUserByID(ctx context.Context, userID core_domain.ID) (core_domain.User, error)
	DeleteUser(ctx context.Context, userID core_domain.ID) error
}
