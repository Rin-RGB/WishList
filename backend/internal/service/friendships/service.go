package service_friendships

import (
	"context"
	"fmt"

	"Wishlist/internal/core/domain"
	"Wishlist/internal/core/errors"
)

type Service struct {
	friendships friendshipRepository
}

func NewService(friendships friendshipRepository) *Service {
	return &Service{friendships: friendships}
}

func (s *Service) List(ctx context.Context, userID core_domain.ID) ([]core_domain.Friendship, error) {
	return s.friendships.ListByUser(ctx, userID)
}

func (s *Service) SendRequest(ctx context.Context, senderID, recipientID core_domain.ID) (core_domain.Friendship, error) {
	if senderID == recipientID {
		return core_domain.Friendship{}, fmt.Errorf("%w: cannot send a friend request to yourself", core_errors.ErrInvalidRequest)
	}
	return s.friendships.CreateRequest(ctx, senderID, recipientID)
}

func (s *Service) AcceptRequest(ctx context.Context, friendshipID, userID core_domain.ID) (core_domain.Friendship, error) {
	return s.friendships.AcceptRequest(ctx, friendshipID, userID)
}

func (s *Service) DeleteFriendship(ctx context.Context, friendshipID, userID core_domain.ID) error {
	return s.friendships.DeleteForUser(ctx, friendshipID, userID)
}
