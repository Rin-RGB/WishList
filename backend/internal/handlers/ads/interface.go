package handlers_ads

import (
	"context"

	"Wishlist/internal/core/domain"
)

type service interface {
	List(context.Context, *core_domain.ID) ([]core_domain.AdProduct, error)
	Categories(context.Context) ([]core_domain.AdCategory, error)
	CreateCategory(context.Context, string) (core_domain.AdCategory, error)
	Save(context.Context, *core_domain.ID, core_domain.WishFields, []string) (core_domain.ID, error)
	Delete(context.Context, core_domain.ID) error
	AddToWishlist(context.Context, core_domain.ID, core_domain.ID, core_domain.ID) (core_domain.WishView, error)
}
