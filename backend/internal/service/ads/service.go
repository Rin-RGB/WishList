package service_ads

import (
	"context"
	"fmt"
	"net/url"
	"regexp"
	"sort"
	"strings"

	"Wishlist/internal/core/domain"
	"Wishlist/internal/core/errors"
)

type Service struct {
	repo   catalog
	wishes wishCreator
	tx     transactions
}

func NewService(repo catalog, wishes wishCreator, tx transactions) *Service {
	return &Service{repo, wishes, tx}
}

func (s *Service) List(ctx context.Context, category *core_domain.ID) ([]core_domain.AdProduct, error) {
	return s.repo.Products(ctx, category, nil)
}

func (s *Service) Categories(ctx context.Context) ([]core_domain.AdCategory, error) {
	return s.repo.Categories(ctx)
}

func (s *Service) CreateCategory(ctx context.Context, title string) (core_domain.AdCategory, error) {
	title = strings.TrimSpace(title)
	if title == "" {
		return core_domain.AdCategory{}, fmt.Errorf("%w: title is required", core_errors.ErrInvalidRequest)
	}
	return s.repo.CreateCategory(ctx, title)
}

var currencyPattern = regexp.MustCompile("^[A-Z]{3}$")

func (s *Service) Save(ctx context.Context, id *core_domain.ID, f core_domain.WishFields, categories []string) (saved core_domain.ID, err error) {
	err = s.tx.WithinTx(ctx, func(ctx context.Context) error {
		f.Title = strings.TrimSpace(f.Title)
		if f.Title == "" || len(categories) == 0 {
			return fmt.Errorf("%w: title and categories required", core_errors.ErrInvalidRequest)
		}
		if f.ProductLink == nil {
			return fmt.Errorf("%w: referral_link required", core_errors.ErrInvalidRequest)
		}
		link, err := url.Parse(*f.ProductLink)
		if err != nil || link.Hostname() == "" || (link.Scheme != "http" && link.Scheme != "https") {
			return fmt.Errorf("%w: invalid referral_link", core_errors.ErrInvalidRequest)
		}
		if f.Price != nil && (f.Price.AmountMinor < 0 || !currencyPattern.MatchString(f.Price.Currency)) {
			return fmt.Errorf("%w: invalid price", core_errors.ErrInvalidRequest)
		}
		seen := map[string]bool{}
		for i, name := range categories {
			name = strings.TrimSpace(name)
			if name == "" || seen[name] {
				return fmt.Errorf("%w: supply distinct nonempty categories", core_errors.ErrInvalidRequest)
			}
			categories[i] = name
			seen[name] = true
		}
		sort.Strings(categories)
		saved, err = s.repo.SaveProduct(ctx, id, f, categories)
		return err
	})
	return
}

func (s *Service) Delete(ctx context.Context, id core_domain.ID) error {
	return s.repo.DeleteProduct(ctx, id)
}

func (s *Service) AddToWishlist(ctx context.Context, actor, list, product core_domain.ID) (core_domain.WishView, error) {
	products, err := s.repo.Products(ctx, nil, &product)
	if err != nil {
		return core_domain.WishView{}, err
	}
	if len(products) == 0 {
		return core_domain.WishView{}, core_domain.ErrProductNotFound
	}
	p := products[0]
	return s.wishes.Create(ctx, actor, list, core_domain.WishDraft{WishFields: p.WishFields, Items: []core_domain.WishItemDraft{{Title: p.Title}}})
}
