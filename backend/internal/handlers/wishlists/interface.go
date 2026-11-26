package handlers_wishlists

import (
	"context"

	"Wishlist/internal/core/domain"
)

type wishlistService interface {
	List(ctx context.Context, viewerID core_domain.ID, ownerID *core_domain.ID) ([]core_domain.WishlistView, error)
	Get(ctx context.Context, wishlistID core_domain.ID, access core_domain.WishlistAccess) (core_domain.WishlistDetails, error)
	Create(ctx context.Context, ownerID core_domain.ID, draft core_domain.WishlistDraft) (core_domain.WishlistView, error)
	Update(ctx context.Context, ownerID, wishlistID core_domain.ID, patch core_domain.WishlistPatch) (core_domain.WishlistView, error)
	Delete(ctx context.Context, ownerID, wishlistID core_domain.ID) error
}
