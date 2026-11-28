package core_domain

import "errors"

var (
	ErrWishNotFound      = errors.New("wish not found")
	ErrWishBooked        = errors.New("wish contains booked items")
	ErrConfirmHiddenEdit = errors.New("confirm editing with hidden booking statuses")
	ErrOwnBooking        = errors.New("cannot book your own wish")
	ErrBookingConflict   = errors.New("selected booking is unavailable")
)
