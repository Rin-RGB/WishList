package service_ads

import (
	"context"

	"Wishlist/internal/core/domain"
)

type catalog interface {
	Products(context.Context, *core_domain.ID, *core_domain.ID) ([]core_domain.AdProduct, error)
	Categories(context.Context) ([]core_domain.AdCategory, error)
	CreateCategory(context.Context, string) (core_domain.AdCategory, error)
	SaveProduct(context.Context, *core_domain.ID, core_domain.WishFields, []string) (core_domain.ID, error)
	DeleteProduct(context.Context, core_domain.ID) error
}

type wishCreator interface {
	Create(context.Context, core_domain.ID, core_domain.ID, core_domain.WishDraft) (core_domain.WishView, error)
}

type transactions interface {
	WithinTx(context.Context, func(context.Context) error) error
}
