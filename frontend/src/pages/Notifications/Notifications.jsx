import { useCallback, useEffect, useState } from 'react'
import { useNavigate } from 'react-router-dom'
import { getNotifications, markNotificationRead, setNotificationsEnabled } from '../../api/notifications'
import { getWishlists, getWishlist } from '../../api/wishlists'
import Button from '../../components/Button/Button'
import './Notifications.css'

function notificationText(item) {
  if (item.kind === 'friend_request') return 'Тебе отправили заявку в друзья.'
  if (item.kind === 'comment') return 'Кто-то оставил новый комментарий к желанию.'
  if (item.kind === 'birthday') {
    const date = item.birthday_date
      ? new Date(`${item.birthday_date}T00:00:00`).toLocaleDateString('ru-RU', { day: 'numeric', month: 'long' })
      : 'скоро'
    return `Скоро день рождения у твоего друга — ${date}. Не забудь поздравить!`
  }
  return 'Новое уведомление.'
}

function Notifications() {
  const navigate = useNavigate()
  const [notifications, setNotifications] = useState([])
  const [enabled, setEnabled] = useState(true)
  const [loading, setLoading] = useState(true)
  const [error, setError] = useState('')
  const [savingSettings, setSavingSettings] = useState(false)
  const [openingNotificationId, setOpeningNotificationId] = useState(null)

  const load = useCallback(async () => {
    setError('')
    try {
      const data = await getNotifications()
      setNotifications(Array.isArray(data.notifications) ? data.notifications : [])
      setEnabled(data.enabled !== false)
    } catch (err) {
      setError(err.message)
    } finally {
      setLoading(false)
    }
  }, [])

  useEffect(() => { load() }, [load])

  async function toggleEnabled() {
    const next = !enabled
    setSavingSettings(true)
    setError('')
    try {
      await setNotificationsEnabled(next)
      setEnabled(next)
    } catch (err) {
      setError(err.message)
    } finally {
      setSavingSettings(false)
    }
  }

  async function openNotification(item) {
    // Mark as read independently: this request must never block navigation.
    if (!item.is_read) {
      setNotifications(current => current.map(n => n.id === item.id ? { ...n, is_read: true } : n))
      markNotificationRead(item.id)
        .then(() => window.dispatchEvent(new Event('notifications:updated')))
        .catch(err => console.warn('Не удалось отметить уведомление прочитанным:', err))
    }

    if (item.kind === 'friend_request') {
      navigate('/friends')
      return
    }

    if (item.kind === 'birthday' && item.birthday_user_id) {
      navigate(`/friends/${item.birthday_user_id}/wishlists`)
      return
    }

    if (item.kind !== 'comment') return

    // API notifications provide wish_id (not wishlist_id). The existing API
    // has no endpoint to resolve a wish's parent wishlist, so find it among
    // the current user's lists using the already available wishlist details.
    if (!item.wish_id) {
      setError('В уведомлении нет идентификатора желания, поэтому не удалось найти вишлист.')
      return
    }

    setOpeningNotificationId(item.id)
    setError('')
    try {
      const listsResponse = await getWishlists()
      const lists = Array.isArray(listsResponse)
        ? listsResponse
        : Array.isArray(listsResponse?.wishlists) ? listsResponse.wishlists : []

      const details = await Promise.all(lists.map(async list => {
        try {
          return await getWishlist(list.id)
        } catch {
          return null
        }
      }))

      const matchingWishlist = details.find(list =>
        Array.isArray(list?.wishes) && list.wishes.some(wish => wish.id === item.wish_id)
      )

      if (!matchingWishlist) {
        setError('Не удалось найти вишлист для этого комментария. Возможно, желание уже удалено.')
        return
      }

      navigate(`/wishlist/${matchingWishlist.id}`)
    } catch (err) {
      setError(err.message || 'Не удалось открыть вишлист из уведомления.')
    } finally {
      setOpeningNotificationId(null)
    }
  }

  return (
    <main className="main">
      <div className="main__container notifications-page">
        <div className="main__heading">
          <h1>Уведомления</h1>
          <p>Заявки в друзья, новые комментарии и напоминания о днях рождения.</p>
        </div>

        <section className="notifications-settings">
          <div>
            <strong>Получать уведомления</strong>
            <p>Включает заявки в друзья, комментарии и напоминания о днях рождения за неделю.</p>
          </div>
          <Button variant={enabled ? 'primary' : 'accent'} onClick={toggleEnabled} disabled={savingSettings}>
            {savingSettings ? 'Сохраняем...' : enabled ? 'Уведомления включены' : 'Уведомления выключены'}
          </Button>
        </section>

        {error && <p className="notifications-error" role="alert">{error}</p>}
        {loading ? <p>Загружаем уведомления...</p> : notifications.length === 0 ? (
          <p className="notifications-empty">Пока уведомлений нет.</p>
        ) : (
          <div className="notifications-list">
            {notifications.map(item => (
              <button
                type="button"
                key={item.id}
                className={`notification${item.is_read ? '' : ' notification--unread'}`}
                onClick={() => openNotification(item)}
                disabled={openingNotificationId === item.id}
              >
                <span className="notification__dot" />
                <span className="notification__content">
                  <strong>{openingNotificationId === item.id ? 'Открываем...' : item.kind === 'friend_request' ? 'Заявка в друзья' : item.kind === 'comment' ? 'Новый комментарий' : 'День рождения'}</strong>
                  <span>{notificationText(item)}</span>
                  <time dateTime={item.created_at}>{new Date(item.created_at).toLocaleString('ru-RU')}</time>
                </span>
                {!item.is_read && <span className="notification__new">Новое</span>}
              </button>
            ))}
          </div>
        )}
      </div>
    </main>
  )
}

export default Notifications
