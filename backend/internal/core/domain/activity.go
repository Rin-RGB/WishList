package core_domain

import (
	"errors"
	"time"
)

var ErrAdminRequired = errors.New("administrator required")
var ErrCategoryExists = errors.New("advertised product category already exists")
var ErrProductNotFound = errors.New("advertised product not found")
var ErrNotificationNotFound = errors.New("notification not found")

type AdCategory struct {
	ID    ID
	Title string
}

type AdProduct struct {
	ID ID
	WishFields
	Categories []AdCategory
}

type Comment struct {
	ID        ID
	Text      string
	IsOwner   bool
	CreatedAt time.Time
}

type Notification struct {
	ID                                              ID
	Kind                                            string
	FriendshipID, WishID, CommentID, BirthdayUserID *ID
	BirthdayDate                                    *string
	CreatedAt                                       time.Time
	IsRead                                          bool
}
