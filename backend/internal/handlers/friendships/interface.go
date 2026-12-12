package handlers_friendships

import (
	"context"

	"Wishlist/internal/core/domain"
)

type friendshipService interface {
	List(ctx context.Context, userID core_domain.ID) ([]core_domain.Friendship, error)
	SendRequest(ctx context.Context, senderID, recipientID core_domain.ID) (core_domain.Friendship, error)
	AcceptRequest(ctx context.Context, friendshipID, userID core_domain.ID) (core_domain.Friendship, error)
	DeleteFriendship(ctx context.Context, friendshipID, userID core_domain.ID) error
}
