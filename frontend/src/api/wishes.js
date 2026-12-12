import { apiRequest } from './client'

export function createWish(wishlistId, wishData) {
  return apiRequest(`/wishlists/${wishlistId}/wishes`, { method: 'POST', body: JSON.stringify(wishData) })
}
export function updateWish(wishId, wishData) {
  return apiRequest(`/wishes/${wishId}`, { method: 'PATCH', body: JSON.stringify(wishData) })
}
export function deleteWish(wishId) {
  return apiRequest(`/wishes/${wishId}`, { method: 'DELETE' })
}
export function bookWish(wishId, itemIds, shareToken) {
  const query = shareToken ? `?share_token=${encodeURIComponent(shareToken)}` : ''
  return apiRequest(`/wishes/${wishId}/bookings${query}`, { method: 'POST', body: JSON.stringify({ item_ids: itemIds }) })
}
export function cancelWishBooking(wishId, itemIds, shareToken) {
  const query = shareToken ? `?share_token=${encodeURIComponent(shareToken)}` : ''
  return apiRequest(`/wishes/${wishId}/bookings${query}`, { method: 'DELETE', body: JSON.stringify({ item_ids: itemIds }) })
}

// Пустой объект означает бронирование всех пунктов желания.
export function bookAllWish(wishId, shareToken) {
  const query = shareToken ? `?share_token=${encodeURIComponent(shareToken)}` : ''
  return apiRequest(`/wishes/${wishId}/bookings${query}`, {
    method: 'POST',
    body: JSON.stringify({})
  })
}

export function cancelAllWishBooking(wishId, shareToken) {
  const query = shareToken ? `?share_token=${encodeURIComponent(shareToken)}` : ''
  return apiRequest(`/wishes/${wishId}/bookings${query}`, {
    method: 'DELETE',
    body: JSON.stringify({})
  })
}
