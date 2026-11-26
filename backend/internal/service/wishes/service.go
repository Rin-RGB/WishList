package service_wishes

type Service struct {
	wishlists   wishlistRepository
	wishes      wishRepository
	items       wishItemRepository
	friendships friendshipRepository
	tx          txManager
}
