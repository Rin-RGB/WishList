package service_comments

import (
	"context"

	"Wishlist/internal/core/domain"
)

type comments interface {
	WishlistID(context.Context, core_domain.ID) (core_domain.ID, error)
	List(context.Context, core_domain.ID, core_domain.ID) ([]core_domain.Comment, error)
	Create(context.Context, core_domain.ID, core_domain.ID, core_domain.ID, string) (core_domain.Comment, error)
}

type wishlists interface {
	GetWishlist(context.Context, core_domain.ID, core_domain.WishlistAccess) (core_domain.Wishlist, error)
}

type transactions interface {
	WithinTx(context.Context, func(context.Context) error) error
}
