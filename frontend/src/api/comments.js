import { apiRequest } from './client'

function query(shareToken) {
  return shareToken ? `?share_token=${encodeURIComponent(shareToken)}` : ''
}

export function getWishComments(wishId, shareToken) {
  return apiRequest(`/wishes/${wishId}/comments${query(shareToken)}`)
}

export function createWishComment(wishId, text, shareToken) {
  return apiRequest(`/wishes/${wishId}/comments${query(shareToken)}`, {
    method: 'POST',
    body: JSON.stringify({ text })
  })
}
