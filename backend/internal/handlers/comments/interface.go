package handlers_comments

import (
	"context"

	"Wishlist/internal/core/domain"
)

type service interface {
	List(context.Context, core_domain.ID, core_domain.WishlistAccess) ([]core_domain.Comment, error)
	Create(context.Context, core_domain.ID, core_domain.WishlistAccess, string) (core_domain.Comment, error)
}
