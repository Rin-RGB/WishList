package repository_wishes

import "Wishlist/internal/core/domain"

type wishRow struct {
	id, list, title, description string
	image, link                  *string
	amount                       *int64
	currency                     *string
}

func (row wishRow) domain() core_domain.Wish {
	w := core_domain.Wish{ID: core_domain.ID(row.id), WishlistID: core_domain.ID(row.list), WishFields: core_domain.WishFields{Title: row.title, Description: row.description, Image: row.image, ProductLink: row.link}}
	if row.amount != nil {
		w.Price = &core_domain.Money{AmountMinor: *row.amount, Currency: *row.currency}
	}
	return w
}

func priceColumns(price *core_domain.Money) (*int64, *string) {
	if price == nil {
		return nil, nil
	}
	return &price.AmountMinor, &price.Currency
}
