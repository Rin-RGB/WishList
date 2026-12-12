import { apiRequest } from './client'

export function getAdProducts(categoryId) {
  return apiRequest(`/ads/products${categoryId ? `?category_id=${encodeURIComponent(categoryId)}` : ''}`)
}

export function getAdCategories() {
  return apiRequest('/ads/categories')
}

export function createAdProduct(data) {
  return apiRequest('/ads/products', { method: 'POST', body: JSON.stringify(data) })
}

export function updateAdProduct(id, data) {
  return apiRequest(`/ads/products/${id}`, { method: 'PUT', body: JSON.stringify(data) })
}

export function deleteAdProduct(id) {
  return apiRequest(`/ads/products/${id}`, { method: 'DELETE' })
}

export function addAdProductToWishlist(productId, wishlistId) {
  return apiRequest(`/ads/products/${productId}/wishes`, {
    method: 'POST',
    body: JSON.stringify({ wishlist_id: wishlistId })
  })
}

export function createAdCategory(title) {
  return apiRequest('/ads/categories', {
    method: 'POST',
    body: JSON.stringify({ title })
  })
}