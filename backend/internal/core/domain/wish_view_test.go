package core_domain

import "testing"

func TestBookingVisibility(t *testing.T) {
	owner, booker := ID("owner"), ID("booker")
	items := []WishItem{{ID: "one", BookedBy: &booker}, {ID: "two"}}
	for _, tc := range []struct {
		name         string
		viewer       *ID
		mode         BookingVisibilityMode
		hidden, mine bool
	}{
		{"owner hidden", &owner, BookingVisibilityHidden, true, false},
		{"owner visible", &owner, BookingVisibilityVisible, false, false},
		{"booker", &booker, BookingVisibilityHidden, false, true},
		{"guest", nil, BookingVisibilityHidden, false, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			v := NewWishView(Wish{}, items, owner, tc.mode, tc.viewer)
			if (v.BookingStatus == nil) != tc.hidden || (!tc.hidden && *v.BookingStatus != BookingFree) {
				t.Fatalf("unexpected card status: %v", v.BookingStatus)
			}
			for n, item := range v.Items {
				if (item.BookingStatus == nil) != tc.hidden {
					t.Fatal("incorrect item visibility")
				}
				if !tc.hidden && ((*item.BookingStatus == BookingBooked) != (n == 0)) {
					t.Fatal("incorrect item status")
				}
				if (item.IsBookedByMe != nil) != tc.mine || (tc.mine && *item.IsBookedByMe != (n == 0)) {
					t.Fatal("incorrect personal booking flag")
				}
			}
		})
	}
}
