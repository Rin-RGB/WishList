package service_users

import (
	"context"
	"errors"

	"Wishlist/internal/core/domain"
	"Wishlist/internal/core/errors"
)

type Service struct {
	users userRepository
}

func NewService(users userRepository) *Service {
	return &Service{users: users}
}

func (s *Service) GetUser(ctx context.Context, userID core_domain.ID) (core_domain.User, error) {
	return s.users.GetUserByID(ctx, userID)
}

func (s *Service) DeleteAccount(ctx context.Context, userID core_domain.ID) error {
	err := s.users.DeleteUser(ctx, userID)
	if errors.Is(err, core_domain.ErrUserNotFound) {
		return core_errors.ErrNotAuthorized
	}
	return err
}
