package core_domain

import "errors"

var ErrWishlistNotFound = errors.New("wishlist not found")

type BookingVisibilityMode string

const (
	BookingVisibilityHidden  BookingVisibilityMode = "hidden"
	BookingVisibilityVisible BookingVisibilityMode = "visible"
)

type Wishlist struct {
	ID                    ID
	UserID                ID
	Title                 string
	Description           string
	ShareToken            ID
	BookingVisibilityMode BookingVisibilityMode
}

type WishlistDraft struct {
	Title                 string
	Description           string
	BookingVisibilityMode BookingVisibilityMode
}

type WishlistPatch struct {
	Title                 *string
	Description           *string
	BookingVisibilityMode *BookingVisibilityMode
}

type WishlistAccess struct {
	ViewerID   *ID
	ShareToken *ID
}

type WishlistView struct {
	ID                    ID
	UserID                ID
	Title                 string
	Description           string
	BookingVisibilityMode BookingVisibilityMode
	ShareToken            *ID
}

type WishlistDetails struct {
	Wishlist
	Wishes []WishView
}
