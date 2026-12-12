package handlers_dto

import (
	"time"

	"Wishlist/internal/core/domain"
)

type AdProductRequest struct {
	Title        string   `json:"title" validate:"required"`
	Description  string   `json:"description"`
	Image        *string  `json:"image"`
	ReferralLink string   `json:"referral_link" validate:"required"`
	Price        *Money   `json:"price"`
	Categories   []string `json:"categories" validate:"required,min=1,dive,required"`
}

func (r AdProductRequest) Fields() core_domain.WishFields {
	f := core_domain.WishFields{Title: r.Title, Description: r.Description, Image: r.Image, ProductLink: &r.ReferralLink}
	if r.Price != nil {
		f.Price = &core_domain.Money{AmountMinor: r.Price.AmountMinor, Currency: r.Price.Currency}
	}
	return f
}

type CreateCategoryRequest struct {
	Title string `json:"title" validate:"required"`
}

type CategoryResponse struct {
	ID    core_domain.ID `json:"id"`
	Title string         `json:"title"`
}

type ProductResponse struct {
	ID           core_domain.ID     `json:"id"`
	Title        string             `json:"title"`
	Description  string             `json:"description"`
	Image        *string            `json:"image"`
	ReferralLink string             `json:"referral_link"`
	Price        *Money             `json:"price"`
	Categories   []CategoryResponse `json:"categories"`
}

func ProductFromDomain(p core_domain.AdProduct) ProductResponse {
	out := ProductResponse{ID: p.ID, Title: p.Title, Description: p.Description, Image: p.Image, ReferralLink: *p.ProductLink}
	if p.Price != nil {
		out.Price = &Money{AmountMinor: p.Price.AmountMinor, Currency: p.Price.Currency}
	}
	for _, c := range p.Categories {
		out.Categories = append(out.Categories, CategoryResponse{ID: c.ID, Title: c.Title})
	}
	return out
}

type ProductIDResponse struct {
	ID core_domain.ID `json:"id"`
}

type AddProductRequest struct {
	WishlistID core_domain.ID `json:"wishlist_id" validate:"required,uuid"`
}

type CommentRequest struct {
	Text string `json:"text" validate:"required,max=4000"`
}

type CommentResponse struct {
	ID        core_domain.ID `json:"id"`
	Text      string         `json:"text"`
	IsOwner   bool           `json:"is_owner"`
	CreatedAt time.Time      `json:"created_at"`
}

func CommentFromDomain(c core_domain.Comment) CommentResponse {
	return CommentResponse{c.ID, c.Text, c.IsOwner, c.CreatedAt}
}

type NotificationResponse struct {
	ID             core_domain.ID  `json:"id"`
	Kind           string          `json:"kind" enums:"friend_request,comment,birthday"`
	FriendshipID   *core_domain.ID `json:"friendship_id,omitempty"`
	WishID         *core_domain.ID `json:"wish_id,omitempty"`
	CommentID      *core_domain.ID `json:"comment_id,omitempty"`
	BirthdayUserID *core_domain.ID `json:"birthday_user_id,omitempty"`
	BirthdayDate   *string         `json:"birthday_date,omitempty"`
	CreatedAt      time.Time       `json:"created_at"`
	IsRead         bool            `json:"is_read"`
}

type InboxResponse struct {
	Enabled       bool                   `json:"enabled"`
	Notifications []NotificationResponse `json:"notifications"`
}

type NotificationSettingsRequest struct {
	Enabled *bool `json:"enabled" validate:"required"`
}
