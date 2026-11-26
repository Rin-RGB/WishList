package service_wishlists

type Service struct {
	wishlists   wishlistRepository
	wishes      wishRepository
	items       wishItemRepository
	friendships friendshipRepository
}
