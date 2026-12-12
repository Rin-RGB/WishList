import { useState, useEffect, useCallback } from 'react'
import { Link, useParams, useSearchParams } from 'react-router-dom'
import { useAuth } from '../../context/AuthContext'

import { getWishlist, updateWishlist } from '../../api/wishlists'
import { getPublicProfile } from '../../api/friendships'

import {
  createWish,
  updateWish,
  deleteWish,
  bookWish,
  cancelWishBooking,
  bookAllWish,
  cancelAllWishBooking
} from '../../api/wishes'

import WishCard from '../../components/WishCard/WishCard'
import WishForm from '../../components/WishForm/WishForm'
import Button from '../../components/Button/Button'
import WishComments from '../../components/WishComments/WishComments'

import './WishlistDetails.css'

function WishlistDetails() {
  const { id } = useParams()
  const [searchParams] = useSearchParams()
  const shareToken = searchParams.get('share_token')
  const { user } = useAuth()

  // Сохраняем токен ссылки, чтобы позже открыть этот же вишлист из уведомления.
  useEffect(() => {
    if (!id || !shareToken) return
    try {
      window.localStorage.setItem(`wish_share_token_${id}`, shareToken)
    } catch {
      // Если хранилище недоступно, вишлист всё равно откроется по текущей ссылке.
    }
  }, [id, shareToken])

  const [wishlist, setWishlist] = useState(null)
  const [ownerProfile, setOwnerProfile] = useState(null)
  const [isLoading, setIsLoading] = useState(true)
  const [isSaving, setIsSaving] = useState(false)
  const [bookingItemId, setBookingItemId] = useState(null)
  const [bookingWishId, setBookingWishId] = useState(null)
  const [error, setError] = useState('')
  const [isFormOpen, setIsFormOpen] = useState(false)
  const [editingWish, setEditingWish] = useState(null)
  const [shareCopied, setShareCopied] = useState(false)
  const [shareCopyError, setShareCopyError] = useState('')

  const loadWishlist = useCallback(async () => {
    setError('')
    try {
      const data = await getWishlist(id, shareToken)
      setWishlist(data)
    } catch (error) {
      setError(error.message)
    } finally {
      setIsLoading(false)
    }
  }, [id, shareToken])

  useEffect(() => {
    loadWishlist()
  }, [loadWishlist])

  useEffect(() => {
    if (!wishlist?.user_id || !user || wishlist.user_id === user.id) {
      setOwnerProfile(null)
      return
    }

    let active = true
    getPublicProfile(wishlist.user_id)
      .then(profile => { if (active) setOwnerProfile(profile) })
      .catch(() => { if (active) setOwnerProfile(null) })

    return () => { active = false }
  }, [wishlist?.user_id, user])


  async function handleCopyShareLink() {
    setShareCopyError('')
    const shareUrl = `${window.location.origin}/wishlist/${wishlist.id}?share_token=${wishlist.share_token}`
    try {
      await navigator.clipboard.writeText(shareUrl)
      setShareCopied(true)
      setShareCopyError('')
    } catch {
      setShareCopied(false)
      setShareCopyError('Не удалось скопировать ссылку. Скопируй её вручную.')
    }
  }

  useEffect(() => {
    if (!shareCopied) return undefined
    const timeoutId = window.setTimeout(() => setShareCopied(false), 2500)
    return () => window.clearTimeout(timeoutId)
  }, [shareCopied])

  function handleOpenCreateForm() {
    setEditingWish(null)
    setIsFormOpen(true)
  }

  function handleOpenEditForm(wish) {
    setEditingWish(wish)
    setIsFormOpen(true)
  }

  function handleCloseForm() {
    setIsFormOpen(false)
    setEditingWish(null)
  }

  async function handleWishSubmit(wishData) {
    setError('')
    if (editingWish && wishlist.booking_visibility_mode === 'hidden') {
      const confirmed = window.confirm(
        'В этом вишлисте скрыто бронирование. Ты действительно хочешь изменить желание?'
      )
      if (!confirmed) return
    }

    setIsSaving(true)
    try {
      if (editingWish) {
        await updateWish(editingWish.id, {
          ...wishData,
          confirm_hidden_edit: wishlist.booking_visibility_mode === 'hidden'
        })
      } else {
        await createWish(id, wishData)
      }
      handleCloseForm()
      await loadWishlist()
    } catch (error) {
      setError(error.message)
      throw error
    } finally {
      setIsSaving(false)
    }
  }

  async function handleDeleteWish(wishId) {
    const confirmed = window.confirm('Ты действительно хочешь удалить это желание?')
    if (!confirmed) return
    setError('')
    try {
      await deleteWish(wishId)
      await loadWishlist()
    } catch (error) {
      setError(error.message)
    }
  }

  async function handleBooking(wishId, itemId, action) {
    setError('')
    setBookingItemId(itemId)
    try {
      await action(wishId, [itemId], shareToken)
      await loadWishlist()
    } catch (error) {
      setError(error.message)
    } finally {
      setBookingItemId(null)
    }
  }

  function handleBookItem(wishId, itemId) {
    return handleBooking(wishId, itemId, bookWish)
  }

  function handleCancelBooking(wishId, itemId) {
    return handleBooking(wishId, itemId, cancelWishBooking)
  }

  async function handleBulkBooking(wishId, action) {
    setError('')
    setBookingWishId(wishId)
    try {
      await action(wishId, shareToken)
      await loadWishlist()
    } catch (error) {
      setError(error.message)
    } finally {
      setBookingWishId(null)
    }
  }

  function handleBookAll(wishId) {
    return handleBulkBooking(wishId, bookAllWish)
  }

  function handleCancelAll(wishId) {
    return handleBulkBooking(wishId, cancelAllWishBooking)
  }

  async function handleToggleSurpriseMode() {
    const isHidden = wishlist.booking_visibility_mode === 'hidden'
    if (isHidden) {
      const confirmed = window.confirm(
        'Вы точно хотите увидеть, какие подарки забронированы?'
      )
      if (!confirmed) return
    }

    setError('')
    try {
      await updateWishlist(id, {
        booking_visibility_mode: isHidden ? 'visible' : 'hidden'
      })
      await loadWishlist()
    } catch (error) {
      setError(error.message)
    }
  }

  if (isLoading) return <p>Загружаем вишлист...</p>
  if (error && !wishlist) return <p role="alert">{error}</p>
  if (!wishlist) return <p>Вишлист не найден</p>

  const isOwner = user?.id === wishlist.user_id
  const canBook = Boolean(user && !isOwner)
  const wishes = Array.isArray(wishlist.wishes) ? wishlist.wishes : []

  return (
    <main className="main">
      <div className="main__container">
        {!isOwner && (
          <Link className="friend-wishlists__back" to={`/friends/${wishlist.user_id}/wishlists`}>
            ← Назад к вишлистам
          </Link>
        )}

        <div className="main__heading">
          <h1>
            {wishlist.title}
            {!isOwner && ownerProfile?.nickname ? ` — ${ownerProfile.nickname}` : ''}
          </h1>
          <p>{wishlist.description}</p>
        </div>

        {isOwner && (
          <div className="wishlist-details__surprise">
            <p>
              Режим сюрприза: {wishlist.booking_visibility_mode === 'hidden' ? 'включён' : 'выключен'}
            </p>
            <Button variant="accent" onClick={handleToggleSurpriseMode}>
              {wishlist.booking_visibility_mode === 'hidden'
                ? 'Показать забронированные подарки'
                : 'Скрыть бронирования (режим сюрприза)'}
            </Button>
          </div>
        )}

        {isOwner && wishlist.share_token && (
          <div className="wishlist-details__share">
            <span>Ссылка для друзей:</span>
            <button
              type="button"
              className={shareCopied ? 'is-copied' : ''}
              onClick={handleCopyShareLink}
            >
              {shareCopied ? 'Ссылка скопирована ✓' : 'Скопировать ссылку'}
            </button>
            {shareCopyError && <span className="wishlist-details__share-error" role="alert">{shareCopyError}</span>}
            {shareCopied && <span className="wishlist-details__share-success" role="status">Теперь можно отправить её друзьям.</span>}
          </div>
        )}

        <section className="wishlist-details__wishes">
          <div className="wishlist-details__heading">
            <h2>Желания</h2>
            {isOwner && <Button onClick={handleOpenCreateForm}>Добавить желание</Button>}
          </div>

          {error && <p role="alert">{error}</p>}

          {isFormOpen && (
            <WishForm
              key={editingWish?.id || 'new-wish'}
              wish={editingWish}
              onSubmit={handleWishSubmit}
              onCancel={handleCloseForm}
              isSaving={isSaving}
            />
          )}

          {wishes.length === 0 ? (
            <p>В этом вишлисте пока нет желаний.{isOwner && ' Добавь первое!'}</p>
          ) : (
            <div className="wish-grid">
              {wishes.map(wish => (
                <div className="wishlist-details__wish-entry" key={wish.id}>
                  <WishCard
                    wish={wish}
                    canBook={canBook}
                    bookingItemId={bookingItemId}
                    bookingWishId={bookingWishId}
                    onBookItem={handleBookItem}
                    onCancelBooking={handleCancelBooking}
                    onBookAll={handleBookAll}
                    onCancelAll={handleCancelAll}
                    onEdit={isOwner ? () => handleOpenEditForm(wish) : undefined}
                    onDelete={isOwner ? () => handleDeleteWish(wish.id) : undefined}
                  />
                  <WishComments wishId={wish.id} shareToken={shareToken} />
                </div>
              ))}
            </div>
          )}
        </section>
      </div>
    </main>
  )
}

export default WishlistDetails
