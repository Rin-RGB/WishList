import { apiRequest } from './client'

export function getNotifications() {
  return apiRequest('/notifications')
}

export function markNotificationRead(id) {
  return apiRequest(`/notifications/${id}/read`, { method: 'PATCH' })
}

export function setNotificationsEnabled(enabled) {
  return apiRequest('/me/notification-settings', {
    method: 'PATCH',
    body: JSON.stringify({ enabled })
  })
}
