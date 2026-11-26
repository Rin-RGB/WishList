package core_domain

import "errors"

var (
	ErrFriendshipExists             = errors.New("friendship already exists")
	ErrFriendshipNotFound           = errors.New("friendship not found")
	ErrFriendRequestAcceptForbidden = errors.New("only the recipient can accept a friend request")
)

type FriendshipStatus string

const (
	FriendshipApplied  FriendshipStatus = "applied"
	FriendshipAccepted FriendshipStatus = "accepted"
)

type Friendship struct {
	ID       ID
	UserID   ID // Request sender.
	FriendID ID // Request recipient.
	Status   FriendshipStatus
}
