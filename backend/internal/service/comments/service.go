package service_comments

import (
	"context"
	"fmt"
	"strings"

	"Wishlist/internal/core/domain"
	"Wishlist/internal/core/errors"
)

type Service struct {
	repo  comments
	lists wishlists
	tx    transactions
}

func NewService(repo comments, lists wishlists, tx transactions) *Service {
	return &Service{repo, lists, tx}
}

func (s *Service) withAccess(ctx context.Context, wish core_domain.ID, access core_domain.WishlistAccess, action func(context.Context, core_domain.ID) error) error {
	return s.tx.WithinTx(ctx, func(ctx context.Context) error {
		list, err := s.repo.WishlistID(ctx, wish)
		if err != nil {
			return err
		}
		w, err := s.lists.GetWishlist(ctx, list, access)
		if err != nil {
			return err
		}
		return action(ctx, w.UserID)
	})
}

func (s *Service) List(ctx context.Context, wish core_domain.ID, access core_domain.WishlistAccess) (items []core_domain.Comment, err error) {
	err = s.withAccess(ctx, wish, access, func(ctx context.Context, owner core_domain.ID) error {
		var err error
		items, err = s.repo.List(ctx, wish, owner)
		return err
	})
	return
}

func (s *Service) Create(ctx context.Context, wish core_domain.ID, access core_domain.WishlistAccess, text string) (comment core_domain.Comment, err error) {
	if access.ViewerID == nil {
		return comment, core_errors.ErrNotAuthorized
	}
	text = strings.TrimSpace(text)
	if text == "" {
		return comment, fmt.Errorf("%w: empty comment", core_errors.ErrInvalidRequest)
	}
	err = s.withAccess(ctx, wish, access, func(ctx context.Context, owner core_domain.ID) error {
		var err error
		comment, err = s.repo.Create(ctx, wish, *access.ViewerID, owner, text)
		return err
	})
	return
}
