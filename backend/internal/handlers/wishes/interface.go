package handlers_wishes

import (
	"context"

	"Wishlist/internal/core/domain"
)

type wishService interface {
	Create(ctx context.Context, ownerID, wishlistID core_domain.ID, draft core_domain.WishDraft) (core_domain.WishView, error)
	Update(ctx context.Context, ownerID, wishID core_domain.ID, patch core_domain.WishPatch) (core_domain.WishView, error)
	Delete(ctx context.Context, ownerID, wishID core_domain.ID) error
	Book(ctx context.Context, wishID, actorID core_domain.ID, shareToken *core_domain.ID, selection core_domain.BookingSelection) error
	CancelBooking(ctx context.Context, wishID, actorID core_domain.ID, shareToken *core_domain.ID, selection core_domain.BookingSelection) error
}

type bookingAction func(context.Context, core_domain.ID, core_domain.ID, *core_domain.ID, core_domain.BookingSelection) error
