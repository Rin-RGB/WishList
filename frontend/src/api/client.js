const API_URL = '/api/v1'
const TOKEN_KEY = 'wish_access_token'

export function getToken() {
  return sessionStorage.getItem(TOKEN_KEY)
}
export function saveToken(token) {
  sessionStorage.setItem(TOKEN_KEY, token)
}
export function removeToken() {
  sessionStorage.removeItem(TOKEN_KEY)
}

export async function apiRequest(endpoint, options = {}) {
  const token = getToken()
  const headers = { Accept: 'application/json', ...options.headers }
  if (options.body != null && !(options.body instanceof FormData)) {
    headers['Content-Type'] = 'application/json'
  }
  if (token) headers.Authorization = `Bearer ${token}`

  const response = await fetch(`${API_URL}${endpoint}`, {
    ...options,
    headers
  })

  if (response.status === 401 && token) {
    removeToken()

    window.dispatchEvent(
      new Event('auth:unauthorized')
    )
  }
  if (response.status === 204) {
    if (!response.ok) throw new Error('Ошибка запроса')
    return null
  }

  const contentType = response.headers.get('content-type') || ''
  const data = contentType.includes('application/json')
    ? await response.json()
    : await response.text()

  
    const errorMessages = {
    invalid_registration: 'Проверьте правильность введённых данных.',
    invalid_credentials: 'Неверный email или пароль.',
    email_taken: 'Пользователь с таким email уже зарегистрирован.',
    invalid_request: 'Некорректно заполнены данные.',
    invalid_json: 'Ошибка отправки данных.',
    unauthorized: 'Необходимо войти в аккаунт.',
    admin_required: 'Управление рекламным каталогом доступно только администратору.',
    wishlist_not_found: 'Вишлист не найден.',
    wish_not_found: 'Желание не найдено.',
    user_not_found: 'Пользователь не найден.',
    booking_conflict: 'Это желание уже забронировано.',
    own_wish: 'Нельзя бронировать собственные желания.',
    friendship_exists: 'Заявка или дружба с этим пользователем уже существует.',
    friendship_not_found: 'Дружба не найдена.',
    friend_request_accept_forbidden: 'Вы не можете принять эту заявку.',
    internal_error: 'Внутренняя ошибка сервера. Попробуйте позже.',
    request_too_large: 'Слишком большой объём отправляемых данных.'
    }

    if (!response.ok) {
    const code = typeof data === 'object' && data ? data.code : null

    throw new Error(
        errorMessages[code] ||
        'Произошла ошибка. Попробуйте ещё раз.'
    )
    }

  return data
}
