package service_wishlists

import (
	"context"

	"Wishlist/internal/core/domain"
)

type wishlistRepository interface {
	ListWishlists(ctx context.Context, viewerID, ownerID core_domain.ID) ([]core_domain.Wishlist, error)
	GetWishlist(ctx context.Context, wishlistID core_domain.ID, access core_domain.WishlistAccess) (core_domain.Wishlist, error)
	Create(ctx context.Context, ownerID core_domain.ID, draft core_domain.WishlistDraft) (core_domain.Wishlist, error)
	Update(ctx context.Context, ownerID, wishlistID core_domain.ID, patch core_domain.WishlistPatch) (core_domain.Wishlist, error)
	Delete(ctx context.Context, ownerID, wishlistID core_domain.ID) error
}

type wishReader interface {
	ListViews(context.Context, core_domain.Wishlist, *core_domain.ID) ([]core_domain.WishView, error)
}
type txManager interface {
	WithinTx(context.Context, func(context.Context) error) error
}
