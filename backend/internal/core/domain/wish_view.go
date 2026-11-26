package core_domain

func NewWishView(wish Wish, items []WishItem, owner ID, mode BookingVisibilityMode, viewer *ID) WishView {
	view := WishView{ID: wish.ID, WishFields: wish.WishFields, Items: make([]WishItemView, 0, len(items))}
	hidden := viewer != nil && *viewer == owner && mode == BookingVisibilityHidden
	status := BookingBooked
	for _, item := range items {
		v := WishItemView{ID: item.ID, Title: item.Title, Position: item.Position}
		if !hidden {
			s := BookingBooked
			if item.BookedBy == nil {
				s = BookingFree
				status = BookingFree
			}
			v.BookingStatus = &s
			if viewer != nil && *viewer != owner {
				mine := item.BookedBy != nil && *item.BookedBy == *viewer
				v.IsBookedByMe = &mine
			}
		}
		view.Items = append(view.Items, v)
	}
	if !hidden {
		view.BookingStatus = &status
	}
	return view
}
