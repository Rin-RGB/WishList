package service_friendships

import (
	"context"

	"Wishlist/internal/core/domain"
)

type friendshipRepository interface {
	ListByUser(ctx context.Context, userID core_domain.ID) ([]core_domain.Friendship, error)
	CreateRequest(ctx context.Context, senderID, recipientID core_domain.ID) (core_domain.Friendship, error)
	AcceptRequest(ctx context.Context, friendshipID, userID core_domain.ID) (core_domain.Friendship, error)
	DeleteForUser(ctx context.Context, friendshipID, userID core_domain.ID) error
}
