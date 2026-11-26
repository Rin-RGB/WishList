package handlers_dto

import "Wishlist/internal/core/domain"

type CreateFriendshipRequest struct {
	FriendID string `json:"friend_id" validate:"required"`
}

type UpdateFriendshipRequest struct {
	Status core_domain.FriendshipStatus `json:"status" validate:"required,oneof=accepted"`
}

type FriendshipResponse struct {
	ID       core_domain.ID               `json:"id"`
	UserID   core_domain.ID               `json:"user_id"`
	FriendID core_domain.ID               `json:"friend_id"`
	Status   core_domain.FriendshipStatus `json:"status"`
}

func FriendshipFromDomain(friendship core_domain.Friendship) FriendshipResponse {
	return FriendshipResponse{
		ID:       friendship.ID,
		UserID:   friendship.UserID,
		FriendID: friendship.FriendID,
		Status:   friendship.Status,
	}
}
