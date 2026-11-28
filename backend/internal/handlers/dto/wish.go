package handlers_dto

import (
	"bytes"
	"encoding/json"

	"Wishlist/internal/core/domain"
)

type Money struct {
	AmountMinor int64  `json:"amount_minor"`
	Currency    string `json:"currency"`
}

type ItemDraft struct {
	ID    *core_domain.ID `json:"id" validate:"omitempty,uuid"`
	Title string          `json:"title" validate:"required"`
}

func itemDrafts(input []ItemDraft) []core_domain.WishItemDraft {
	out := make([]core_domain.WishItemDraft, 0, len(input))
	for _, i := range input {
		out = append(out, core_domain.WishItemDraft{ID: i.ID, Title: i.Title})
	}
	return out
}

type CreateWishRequest struct {
	Title       string      `json:"title" validate:"required"`
	Description string      `json:"description"`
	Image       *string     `json:"image"`
	ProductLink *string     `json:"product_link"`
	Price       *Money      `json:"price"`
	Items       []ItemDraft `json:"items" validate:"required,min=1,max=20,dive"`
}

func (r CreateWishRequest) Draft() core_domain.WishDraft {
	f := core_domain.WishFields{Title: r.Title, Description: r.Description, Image: r.Image, ProductLink: r.ProductLink}
	if r.Price != nil {
		f.Price = &core_domain.Money{AmountMinor: r.Price.AmountMinor, Currency: r.Price.Currency}
	}
	return core_domain.WishDraft{WishFields: f, Items: itemDrafts(r.Items)}
}

type OptionalField[T any] struct {
	Present bool
	Value   *T
}

func (o *OptionalField[T]) UnmarshalJSON(data []byte) error {
	o.Present = true
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.DisallowUnknownFields()
	return decoder.Decode(&o.Value)
}

type UpdateWishRequest struct {
	Title             *string               `json:"title"`
	Description       *string               `json:"description"`
	Image             OptionalField[string] `json:"image" swaggertype:"string"`
	ProductLink       OptionalField[string] `json:"product_link" swaggertype:"string"`
	Price             OptionalField[Money]  `json:"price" swaggertype:"object"`
	Items             *[]ItemDraft          `json:"items" validate:"omitempty,min=1,max=20,dive"`
	ConfirmHiddenEdit bool                  `json:"confirm_hidden_edit"`
}

func (r UpdateWishRequest) Patch() core_domain.WishPatch {
	p := core_domain.WishPatch{Title: r.Title, Description: r.Description, ConfirmHiddenEdit: r.ConfirmHiddenEdit,
		Image: core_domain.NullablePatch[string]{Set: r.Image.Present, Value: r.Image.Value}, ProductLink: core_domain.NullablePatch[string]{Set: r.ProductLink.Present, Value: r.ProductLink.Value}}
	p.Price.Set = r.Price.Present
	if r.Price.Value != nil {
		p.Price.Value = &core_domain.Money{AmountMinor: r.Price.Value.AmountMinor, Currency: r.Price.Value.Currency}
	}
	if r.Items != nil {
		items := itemDrafts(*r.Items)
		p.Items = &items
	}
	return p
}

type BookingRequest struct {
	ItemIDs OptionalField[[]core_domain.ID] `json:"item_ids" swaggertype:"array,string"`
}

type WishItemResponse struct {
	ID            core_domain.ID             `json:"id"`
	Title         string                     `json:"title"`
	Position      int                        `json:"position"`
	BookingStatus *core_domain.BookingStatus `json:"booking_status"`
	IsBookedByMe  *bool                      `json:"is_booked_by_me,omitempty"`
}

type WishResponse struct {
	ID            core_domain.ID             `json:"id"`
	Title         string                     `json:"title"`
	Description   string                     `json:"description"`
	Image         *string                    `json:"image"`
	ProductLink   *string                    `json:"product_link"`
	Price         *Money                     `json:"price"`
	BookingStatus *core_domain.BookingStatus `json:"booking_status"`
	Items         []WishItemResponse         `json:"items"`
}

func WishFromDomain(v core_domain.WishView) WishResponse {
	out := WishResponse{ID: v.ID, Title: v.Title, Description: v.Description, Image: v.Image, ProductLink: v.ProductLink, BookingStatus: v.BookingStatus, Items: make([]WishItemResponse, 0, len(v.Items))}
	if v.Price != nil {
		out.Price = &Money{AmountMinor: v.Price.AmountMinor, Currency: v.Price.Currency}
	}
	for _, i := range v.Items {
		out.Items = append(out.Items, WishItemResponse{ID: i.ID, Title: i.Title, Position: i.Position, BookingStatus: i.BookingStatus, IsBookedByMe: i.IsBookedByMe})
	}
	return out
}

type WishlistDetailsResponse struct {
	WishlistResponse
	Wishes []WishResponse `json:"wishes"`
}
