package service_wishes

import (
	"context"
	"fmt"
	"regexp"
	"strings"

	"Wishlist/internal/core/domain"
	"Wishlist/internal/core/errors"
)

type Service struct {
	wishes wishRepository
	items  itemRepository
	tx     txManager
}

func NewService(w wishRepository, i itemRepository, t txManager) *Service { return &Service{w, i, t} }

func invalid(message string) error {
	return fmt.Errorf("%w: %s", core_errors.ErrInvalidRequest, message)
}

var currency = regexp.MustCompile("^[A-Z]{3}$")

func validateFields(f *core_domain.WishFields) error {
	f.Title = strings.TrimSpace(f.Title)
	if f.Title == "" {
		return invalid("title is required")
	}
	if f.Price != nil && (f.Price.AmountMinor < 0 || !currency.MatchString(f.Price.Currency)) {
		return invalid("invalid price")
	}
	return nil
}

func validateItems(items []core_domain.WishItemDraft, existing []core_domain.WishItem) error {
	if len(items) < 1 || len(items) > 20 {
		return invalid("provide 1 to 20 items")
	}
	allowed := make(map[core_domain.ID]bool, len(existing))
	for _, item := range existing {
		allowed[item.ID] = true
	}
	for n := range items {
		item := &items[n]
		item.Title = strings.TrimSpace(item.Title)
		item.Position = n + 1
		if item.Title == "" {
			return invalid("item title is required")
		}
		if item.ID != nil {
			if !allowed[*item.ID] {
				return invalid("unknown or duplicate item id")
			}
			delete(allowed, *item.ID)
		}
	}
	return nil
}

func (s *Service) Create(ctx context.Context, owner, list core_domain.ID, draft core_domain.WishDraft) (view core_domain.WishView, err error) {
	if err = validateFields(&draft.WishFields); err != nil {
		return
	}
	if err = validateItems(draft.Items, nil); err != nil {
		return
	}
	err = s.tx.WithinTx(ctx, func(ctx context.Context) error {
		id, mode, err := s.wishes.Create(ctx, owner, list, draft.WishFields)
		if err != nil {
			return err
		}
		items, err := s.items.Replace(ctx, id, draft.Items)
		if err != nil {
			return err
		}
		view = core_domain.NewWishView(core_domain.Wish{ID: id, WishlistID: list, WishFields: draft.WishFields}, items, owner, mode, &owner)
		return nil
	})
	return
}

func (s *Service) Update(ctx context.Context, owner, id core_domain.ID, p core_domain.WishPatch) (view core_domain.WishView, err error) {
	if p.Title == nil && p.Description == nil && !p.Image.Set && !p.ProductLink.Set && !p.Price.Set && p.Items == nil {
		return view, invalid("provide a field to update")
	}
	err = s.tx.WithinTx(ctx, func(ctx context.Context) error {
		wish, actualOwner, mode, err := s.wishes.Lock(ctx, id, owner, nil)
		if err != nil {
			return err
		}
		if actualOwner != owner {
			return core_domain.ErrWishNotFound
		}
		if mode == core_domain.BookingVisibilityHidden && !p.ConfirmHiddenEdit {
			return core_domain.ErrConfirmHiddenEdit
		}
		items, err := s.editableItems(ctx, id)
		if err != nil {
			return err
		}
		if p.Title != nil {
			wish.Title = *p.Title
		}
		if p.Description != nil {
			wish.Description = *p.Description
		}
		if p.Image.Set {
			wish.Image = p.Image.Value
		}
		if p.ProductLink.Set {
			wish.ProductLink = p.ProductLink.Value
		}
		if p.Price.Set {
			wish.Price = p.Price.Value
		}
		if err := validateFields(&wish.WishFields); err != nil {
			return err
		}
		if p.Items != nil {
			if err := validateItems(*p.Items, items); err != nil {
				return err
			}
			items, err = s.items.Replace(ctx, id, *p.Items)
			if err != nil {
				return err
			}
		}
		if err := s.wishes.Update(ctx, wish); err != nil {
			return err
		}
		view = core_domain.NewWishView(wish, items, owner, mode, &owner)
		return nil
	})
	return
}

func (s *Service) editableItems(ctx context.Context, id core_domain.ID) ([]core_domain.WishItem, error) {
	items, err := s.items.List(ctx, id)
	if err != nil {
		return nil, err
	}
	for _, item := range items {
		if item.BookedBy != nil {
			return nil, core_domain.ErrWishBooked
		}
	}
	return items, nil
}

func (s *Service) Delete(ctx context.Context, owner, id core_domain.ID) error {
	return s.tx.WithinTx(ctx, func(ctx context.Context) error {
		_, actual, _, err := s.wishes.Lock(ctx, id, owner, nil)
		if err != nil {
			return err
		}
		if actual != owner {
			return core_domain.ErrWishNotFound
		}
		if _, err = s.editableItems(ctx, id); err != nil {
			return err
		}
		return s.wishes.Delete(ctx, id)
	})
}

func (s *Service) Book(ctx context.Context, id, actor core_domain.ID, token *core_domain.ID, selection core_domain.BookingSelection) error {
	return s.changeBooking(ctx, id, actor, token, selection, true)
}

func (s *Service) CancelBooking(ctx context.Context, id, actor core_domain.ID, token *core_domain.ID, selection core_domain.BookingSelection) error {
	return s.changeBooking(ctx, id, actor, token, selection, false)
}

func (s *Service) changeBooking(ctx context.Context, id, actor core_domain.ID, token *core_domain.ID, selection core_domain.BookingSelection, book bool) error {
	return s.tx.WithinTx(ctx, func(ctx context.Context) error {
		_, owner, _, err := s.wishes.Lock(ctx, id, actor, token)
		if err != nil {
			return err
		}
		if owner == actor {
			return core_domain.ErrOwnBooking
		}
		items, err := s.items.List(ctx, id)
		if err != nil {
			return err
		}
		whole := selection.ItemIDs == nil
		selected := map[core_domain.ID]bool{}
		if !whole && len(selection.ItemIDs) == 0 {
			return invalid("empty item_ids")
		}
		for _, id := range selection.ItemIDs {
			if selected[id] {
				return invalid("duplicate item id")
			}
			selected[id] = true
		}
		var ids []string
		for _, item := range items {
			if !whole && !selected[item.ID] {
				continue
			}
			delete(selected, item.ID)
			if book && item.BookedBy != nil && *item.BookedBy != actor {
				return core_domain.ErrBookingConflict
			}
			if !book && (item.BookedBy == nil || *item.BookedBy != actor) {
				if whole {
					continue
				}
				return core_domain.ErrBookingConflict
			}
			ids = append(ids, string(item.ID))
		}
		if len(selected) > 0 {
			return invalid("item does not belong to this wish")
		}
		var booker *core_domain.ID
		if book {
			booker = &actor
		}
		return s.items.SetBooking(ctx, id, ids, booker)
	})
}
