package handlers_wishlists

import (
	"context"

	"Wishlist/internal/core/domain"
)

type wishlistService interface {
	ListWishlists(ctx context.Context, viewerID, ownerID core_domain.ID) ([]core_domain.Wishlist, error)
	GetWishlist(ctx context.Context, wishlistID core_domain.ID, access core_domain.WishlistAccess) (core_domain.WishlistDetails, error)
	Create(ctx context.Context, ownerID core_domain.ID, draft core_domain.WishlistDraft) (core_domain.Wishlist, error)
	Update(ctx context.Context, ownerID, wishlistID core_domain.ID, patch core_domain.WishlistPatch) (core_domain.Wishlist, error)
	Delete(ctx context.Context, ownerID, wishlistID core_domain.ID) error
}
