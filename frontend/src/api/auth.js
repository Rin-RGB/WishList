import { apiRequest, saveToken, removeToken } from './client'

export async function login(credentials) {
  const data = await apiRequest('/login', {
    method: 'POST',
    body: JSON.stringify(credentials)
  })

  saveToken(data.access_token)

  return data
}

export async function register(userData) {
  return apiRequest('/register', {
    method: 'POST',
    body: JSON.stringify(userData)
  })
}

export function logout() {
  removeToken()
}

export function getCurrentProfile() {
  return apiRequest('/me')
}
