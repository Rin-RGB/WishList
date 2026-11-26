package service_wishlists

import (
	"context"

	"Wishlist/internal/core/domain"
)

type wishlistRepository interface {
	Create(ctx context.Context, wishlist core_domain.Wishlist) (core_domain.Wishlist, error)
	GetByID(ctx context.Context, wishlistID core_domain.ID) (core_domain.Wishlist, error)
	ListByOwner(ctx context.Context, ownerID core_domain.ID) ([]core_domain.Wishlist, error)
	Update(ctx context.Context, wishlist core_domain.Wishlist) (core_domain.Wishlist, error)
	Delete(ctx context.Context, wishlistID core_domain.ID) error
}

type wishRepository interface {
	ListByWishlist(ctx context.Context, wishlistID core_domain.ID) ([]core_domain.Wish, error)
}

type wishItemRepository interface {
	ListByWishIDs(ctx context.Context, wishIDs []core_domain.ID) ([]core_domain.WishItem, error)
}

type friendshipRepository interface {
	AreFriends(ctx context.Context, firstUserID, secondUserID core_domain.ID) (bool, error)
}
