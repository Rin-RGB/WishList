import { apiRequest } from './client'

export function getFriendships() {
  return apiRequest('/friendships')
}

export function getPublicProfile(userId) {
  return apiRequest(`/users/${userId}`)
}

export function sendFriendRequest(friendId) {
  return apiRequest('/friendships', {
    method: 'POST',
    body: JSON.stringify({
      friend_id: friendId
    })
  })
}

export function acceptFriendRequest(friendshipId) {
  return apiRequest(`/friendships/${friendshipId}`, {
    method: 'PATCH',
    body: JSON.stringify({
      status: 'accepted'
    })
  })
}

export function deleteFriendship(friendshipId) {
  return apiRequest(`/friendships/${friendshipId}`, {
    method: 'DELETE'
  })
}
