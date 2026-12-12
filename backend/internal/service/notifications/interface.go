package service_notifications

import (
	"context"

	"Wishlist/internal/core/domain"
)

type inbox interface {
	Inbox(context.Context, core_domain.ID) (bool, []core_domain.Notification, error)
	SetEnabled(context.Context, core_domain.ID, bool) error
	MarkRead(context.Context, core_domain.ID, core_domain.ID) error
	GenerateBirthdayReminders(context.Context) error
}
