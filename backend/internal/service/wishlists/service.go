package service_wishlists

import (
	"context"
	"fmt"
	"strings"

	"Wishlist/internal/core/domain"
	"Wishlist/internal/core/errors"
)

type Service struct {
	wishlists wishlistRepository
	wishes    wishReader
	tx        txManager
}

func NewService(wishlists wishlistRepository, wishes wishReader, tx txManager) *Service {
	return &Service{wishlists: wishlists, wishes: wishes, tx: tx}
}

func (s *Service) Create(ctx context.Context, ownerID core_domain.ID, draft core_domain.WishlistDraft) (core_domain.Wishlist, error) {
	draft.Title = strings.TrimSpace(draft.Title)
	if draft.Title == "" {
		return core_domain.Wishlist{}, fmt.Errorf("%w: title is required", core_errors.ErrInvalidRequest)
	}
	if draft.BookingVisibilityMode == "" {
		draft.BookingVisibilityMode = core_domain.BookingVisibilityHidden
	}
	return s.wishlists.Create(ctx, ownerID, draft)
}

func (s *Service) Update(ctx context.Context, ownerID, wishlistID core_domain.ID, patch core_domain.WishlistPatch) (core_domain.Wishlist, error) {
	if patch.Title == nil && patch.Description == nil && patch.BookingVisibilityMode == nil {
		return core_domain.Wishlist{}, fmt.Errorf("%w: provide a field to update", core_errors.ErrInvalidRequest)
	}
	if patch.Title != nil {
		title := strings.TrimSpace(*patch.Title)
		if title == "" {
			return core_domain.Wishlist{}, fmt.Errorf("%w: title is required", core_errors.ErrInvalidRequest)
		}
		patch.Title = &title
	}
	return s.wishlists.Update(ctx, ownerID, wishlistID, patch)
}

func (s *Service) Delete(ctx context.Context, ownerID, wishlistID core_domain.ID) error {
	return s.wishlists.Delete(ctx, ownerID, wishlistID)
}

func (s *Service) ListWishlists(ctx context.Context, viewerID, ownerID core_domain.ID) ([]core_domain.Wishlist, error) {
	return s.wishlists.ListWishlists(ctx, viewerID, ownerID)
}

func (s *Service) GetWishlist(ctx context.Context, wishlistID core_domain.ID, access core_domain.WishlistAccess) (core_domain.WishlistDetails, error) {
	if access.ViewerID == nil && access.ShareToken == nil {
		return core_domain.WishlistDetails{}, core_errors.ErrNotAuthorized
	}
	var details core_domain.WishlistDetails
	err := s.tx.WithinTx(ctx, func(ctx context.Context) error {
		list, err := s.wishlists.GetWishlist(ctx, wishlistID, access)
		if err != nil {
			return err
		}
		views, err := s.wishes.ListViews(ctx, list, access.ViewerID)
		if err != nil {
			return err
		}
		details = core_domain.WishlistDetails{Wishlist: list, Wishes: views}
		return nil
	})
	return details, err
}
