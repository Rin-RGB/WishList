package service_wishes

import (
	"context"

	"Wishlist/internal/core/domain"
)

type wishRepository interface {
	Create(ctx context.Context, owner, list core_domain.ID, fields core_domain.WishFields) (core_domain.ID, core_domain.BookingVisibilityMode, error)
	Lock(ctx context.Context, id, actor core_domain.ID, token *core_domain.ID) (core_domain.Wish, core_domain.ID, core_domain.BookingVisibilityMode, error)
	Update(ctx context.Context, wish core_domain.Wish) error
	Delete(ctx context.Context, id core_domain.ID) error
}

type itemRepository interface {
	List(ctx context.Context, wish core_domain.ID) ([]core_domain.WishItem, error)
	Replace(ctx context.Context, wish core_domain.ID, items []core_domain.WishItemDraft) ([]core_domain.WishItem, error)
	SetBooking(ctx context.Context, wish core_domain.ID, ids []string, booker *core_domain.ID) error
}

type txManager interface {
	WithinTx(context.Context, func(context.Context) error) error
}
