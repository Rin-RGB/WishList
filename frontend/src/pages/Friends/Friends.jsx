import { useState, useEffect, useCallback } from 'react'
import { useAuth } from '../../context/AuthContext'
import { Link } from 'react-router-dom'

import {
  getFriendships,
  getPublicProfile,
  sendFriendRequest,
  acceptFriendRequest,
  deleteFriendship
} from '../../api/friendships'

import Button from '../../components/Button/Button'
import './Friends.css'

function Friends() {
  const { user } = useAuth()

  const [friendships, setFriendships] = useState([])
  const [profiles, setProfiles] = useState({})

  const [friendId, setFriendId] = useState('')
  const [isLoading, setIsLoading] = useState(true)
  const [isSubmitting, setIsSubmitting] = useState(false)
  const [processingId, setProcessingId] = useState(null)
  const [error, setError] = useState('')
  const [success, setSuccess] = useState('')
  const [copyMessage, setCopyMessage] = useState('')

  const loadFriendships = useCallback(async () => {
    setError('')

    try {
      const data = await getFriendships()

      if (!Array.isArray(data)) {
        throw new Error('Сервер вернул данные в неожиданном формате')
      }

      setFriendships(data)

      const userIds = [
        ...new Set(
          data.map(friendship =>
            friendship.user_id === user.id
              ? friendship.friend_id
              : friendship.user_id
          )
        )
      ]

      const profileResults = await Promise.allSettled(
        userIds.map(id => getPublicProfile(id))
      )

      const profilesMap = {}

      profileResults.forEach((result, index) => {
        if (result.status === 'fulfilled') {
          profilesMap[userIds[index]] = result.value
        }
      })

      setProfiles(profilesMap)
    } catch (error) {
      setError(error.message)
    } finally {
      setIsLoading(false)
    }
  }, [user?.id])

  useEffect(() => {
    if (user?.id) {
      loadFriendships()
    }
  }, [loadFriendships, user?.id])

  const incomingRequests = friendships.filter(
    friendship =>
      friendship.status === 'applied' &&
      friendship.friend_id === user?.id
  )

  const outgoingRequests = friendships.filter(
    friendship =>
      friendship.status === 'applied' &&
      friendship.user_id === user?.id
  )

  const friends = friendships.filter(
    friendship => friendship.status === 'accepted'
  )

  function getOtherUserId(friendship) {
    return friendship.user_id === user?.id
      ? friendship.friend_id
      : friendship.user_id
  }

  function getDisplayName(userId) {
    return profiles[userId]?.nickname || userId
  }

  async function handleSendRequest(event) {
    event.preventDefault()

    const trimmedId = friendId.trim()

    if (!trimmedId) {
      setError('Введи UUID пользователя')
      return
    }

    setError('')
    setSuccess('')
    setIsSubmitting(true)

    try {
      await sendFriendRequest(trimmedId)

      setFriendId('')
      setSuccess('Заявка отправлена!')

      await loadFriendships()
    } catch (error) {
      setError(error.message)
    } finally {
      setIsSubmitting(false)
    }
  }

  async function handleAccept(friendshipId) {
    setError('')
    setSuccess('')
    setProcessingId(friendshipId)

    try {
      await acceptFriendRequest(friendshipId)

      setSuccess('Заявка принята!')
      await loadFriendships()
    } catch (error) {
      setError(error.message)
    } finally {
      setProcessingId(null)
    }
  }

  async function handleDelete(friendshipId) {
    const confirmed = window.confirm(
      'Ты действительно хочешь удалить эту заявку или дружбу?'
    )

    if (!confirmed) return

    setError('')
    setSuccess('')
    setProcessingId(friendshipId)

    try {
      await deleteFriendship(friendshipId)

      setSuccess('Связь удалена')
      await loadFriendships()
    } catch (error) {
      setError(error.message)
    } finally {
      setProcessingId(null)
    }
  }

  if (isLoading) {
    return <p className="friends__loading">Загружаем друзей...</p>
  }

  return (
    <main className="main">
      <div className="main__container">
        <div className="main__heading">
          <h1>Друзья</h1>
          <p>Общайся и делись своими желаниями</p>
        </div>

        {error && (
          <p className="friends__message friends__message--error" role="alert">
            {error}
          </p>
        )}

        {success && (
          <p className="friends__message friends__message--success">
            {success}
          </p>
        )}

        <section className="friends__section friends__my-id">
          <div>
            <h2>Мой ID</h2>
            <p className="friends__hint">Отправь этот ID другу, чтобы он мог добавить тебя.</p>
          </div>
          <div className="friends__id-row">
            <code>{user?.id || 'ID недоступен'}</code>
            <Button
              type="button"
              disabled={!user?.id}
              onClick={async () => {
                try {
                  await navigator.clipboard.writeText(user.id)
                  setCopyMessage('ID скопирован')
                } catch {
                  setCopyMessage('Не удалось скопировать ID — выдели его и скопируй вручную')
                }
              }}
            >
              Скопировать ID
            </Button>
          </div>
          {copyMessage && <p className="friends__hint" role="status">{copyMessage}</p>}
        </section>

        <section className="friends__section">
          <h2>Добавить друга</h2>

          <form
            className="friends__add-form"
            onSubmit={handleSendRequest}
          >
            <input
              type="text"
              value={friendId}
              onChange={event => setFriendId(event.target.value)}
              placeholder="Введи UUID пользователя"
              disabled={isSubmitting}
            />

            <Button type="submit" disabled={isSubmitting}>
              {isSubmitting ? 'Отправляем...' : 'Отправить заявку'}
            </Button>
          </form>

          <p className="friends__hint">
            Для отправки заявки нужен UUID пользователя.
          </p>
        </section>

        <section className="friends__section">
          <h2>
            Входящие заявки ({incomingRequests.length})
          </h2>

          {incomingRequests.length === 0 ? (
            <p className="friends__empty">
              Пока нет входящих заявок
            </p>
          ) : (
            <div className="friends__list">
              {incomingRequests.map(friendship => {
                const otherUserId = getOtherUserId(friendship)

                return (
                  <article
                    className="friends__card"
                    key={friendship.id}
                  >
                    <div className="friends__user">
                      <h3>{getDisplayName(otherUserId)}</h3>
                    </div>

                    <div className="friends__actions">
                      <Button
                        onClick={() => handleAccept(friendship.id)}
                        disabled={processingId === friendship.id}
                      >
                        Принять
                      </Button>

                      <Button
                        variant="danger"
                        onClick={() => handleDelete(friendship.id)}
                        disabled={processingId === friendship.id}
                      >
                        Отклонить
                      </Button>
                    </div>
                  </article>
                )
              })}
            </div>
          )}
        </section>

        <section className="friends__section">
          <h2>
            Исходящие заявки ({outgoingRequests.length})
          </h2>

          {outgoingRequests.length === 0 ? (
            <p className="friends__empty">
              Ты пока никому не отправляла заявку
            </p>
          ) : (
            <div className="friends__list">
              {outgoingRequests.map(friendship => {
                const otherUserId = getOtherUserId(friendship)

                return (
                  <article
                    className="friends__card"
                    key={friendship.id}
                  >
                    <div className="friends__user">
                      <h3>{getDisplayName(otherUserId)}</h3>
                      <span className="friends__status">
                        Ожидает принятия
                      </span>
                    </div>

                    <Button
                      variant="danger"
                      onClick={() => handleDelete(friendship.id)}
                      disabled={processingId === friendship.id}
                    >
                      Отменить заявку
                    </Button>
                  </article>
                )
              })}
            </div>
          )}
        </section>

        <section className="friends__section">
          <h2>Мои друзья ({friends.length})</h2>

          {friends.length === 0 ? (
            <p className="friends__empty">
              Здесь пока никого нет. Самое время найти друзей!
            </p>
          ) : (
            <div className="friends__list">
              {friends.map(friendship => {
                const otherUserId = getOtherUserId(friendship)

                return (
                  <article
                    className="friends__card"
                    key={friendship.id}
                  >
                    <div className="friends__user">
                      <h3>{getDisplayName(otherUserId)}</h3>
                      <Link className="friends__wishlist-link" to={`/friends/${otherUserId}/wishlists`}>
                        Посмотреть вишлисты
                      </Link>
                    </div>

                    <Button
                      variant="danger"
                      onClick={() => handleDelete(friendship.id)}
                      disabled={processingId === friendship.id}
                    >
                      Удалить из друзей
                    </Button>
                  </article>
                )
              })}
            </div>
          )}
        </section>
      </div>
    </main>
  )
}

export default Friends
