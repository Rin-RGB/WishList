package core_domain

type Wish struct {
	ID         ID
	WishlistID ID
	WishFields
}

type WishFields struct {
	Title       string
	Description string
	Image       *string
	ProductLink *string
	Price       *Money
}

type Money struct {
	AmountMinor int64
	Currency    string
}

type WishItem struct {
	ID       ID
	WishID   ID
	Title    string
	Position int
	BookedBy *ID
}

type WishItemDraft struct {
	ID       *ID
	Title    string
	Position int
}

type WishDraft struct {
	WishFields
	Items []WishItemDraft
}

// NullablePatch distinguishes an omitted field from one explicitly cleared.
type NullablePatch[T any] struct {
	Set   bool
	Value *T
}

type WishPatch struct {
	Title             *string
	Description       *string
	Image             NullablePatch[string]
	ProductLink       NullablePatch[string]
	Price             NullablePatch[Money]
	Items             *[]WishItemDraft
	ConfirmHiddenEdit bool
}

type BookingStatus string

const (
	BookingFree   BookingStatus = "free"
	BookingBooked BookingStatus = "booked"
)

type WishView struct {
	ID ID
	WishFields
	BookingStatus *BookingStatus // nil when hidden from the viewer.
	Items         []WishItemView
}

type WishItemView struct {
	ID            ID
	Title         string
	Position      int
	BookingStatus *BookingStatus
	IsBookedByMe  *bool // nil for guests and when the status is hidden.
}

// BookingSelection selects the entire wish when ItemIDs is nil.
type BookingSelection struct {
	ItemIDs []ID
}
