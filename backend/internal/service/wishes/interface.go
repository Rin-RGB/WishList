package service_wishes

import (
	"context"

	"Wishlist/internal/core/domain"
)

type wishlistRepository interface {
	GetByID(ctx context.Context, wishlistID core_domain.ID) (core_domain.Wishlist, error)
}

type wishRepository interface {
	Create(ctx context.Context, wish core_domain.Wish) (core_domain.Wish, error)
	GetForUpdate(ctx context.Context, wishID core_domain.ID) (core_domain.Wish, error)
	Update(ctx context.Context, wish core_domain.Wish) (core_domain.Wish, error)
	Delete(ctx context.Context, wishID core_domain.ID) error
}

type wishItemRepository interface {
	ListByWish(ctx context.Context, wishID core_domain.ID) ([]core_domain.WishItem, error)
	Replace(ctx context.Context, wishID core_domain.ID, items []core_domain.WishItemDraft) ([]core_domain.WishItem, error)
	BookAvailable(ctx context.Context, wishID, userID core_domain.ID, itemIDs []core_domain.ID) (int64, error)
	ClearBookings(ctx context.Context, wishID, userID core_domain.ID, itemIDs []core_domain.ID) error
}

type friendshipRepository interface {
	AreFriends(ctx context.Context, firstUserID, secondUserID core_domain.ID) (bool, error)
}

type txManager interface {
	WithinTx(ctx context.Context, fn func(txCtx context.Context) error) error
}
