import { apiRequest } from './client'

export function getWishlists(userId) {
  return apiRequest(`/wishlists${userId ? `?user_id=${encodeURIComponent(userId)}` : ''}`)
}
export function createWishlist(wishlistData) {
  return apiRequest('/wishlists', { method: 'POST', body: JSON.stringify(wishlistData) })
}
export function updateWishlist(id, wishlistData) {
  return apiRequest(`/wishlists/${id}`, { method: 'PATCH', body: JSON.stringify(wishlistData) })
}
export function deleteWishlist(id) {
  return apiRequest(`/wishlists/${id}`, { method: 'DELETE' })
}
export function getWishlist(id, shareToken) {
  const query = shareToken ? `?share_token=${encodeURIComponent(shareToken)}` : ''
  return apiRequest(`/wishlists/${id}${query}`)
}
