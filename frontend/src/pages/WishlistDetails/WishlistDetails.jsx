import { useState, useEffect, useCallback } from 'react'
import { useParams, useSearchParams } from 'react-router-dom'
import { useAuth } from '../../context/AuthContext'

import { getWishlist } from '../../api/wishlists'

import {
  createWish,
  updateWish,
  deleteWish,
  bookWish,
  cancelWishBooking
} from '../../api/wishes'

import WishCard from '../../components/WishCard/WishCard'
import WishForm from '../../components/WishForm/WishForm'
import Button from '../../components/Button/Button'

import './WishlistDetails.css'

function WishlistDetails() {
  const { id } = useParams()
  const [searchParams] = useSearchParams()
  const shareToken = searchParams.get('share_token')
  const { user } = useAuth()

  const [wishlist, setWishlist] = useState(null)
  const [isLoading, setIsLoading] = useState(true)
  const [isSaving, setIsSaving] = useState(false)
  const [bookingItemId, setBookingItemId] = useState(null)

  const [error, setError] = useState('')
  const [isFormOpen, setIsFormOpen] = useState(false)
  const [editingWish, setEditingWish] = useState(null)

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

    if (editingWish) {
      if (wishlist.booking_visibility_mode === 'hidden') {
        const confirmed = window.confirm(
          'В этом вишлисте скрыто бронирование. ' +
          'Ты действительно хочешь изменить желание?'
        )

        if (!confirmed) return
      }
    }

    setIsSaving(true)

    try {
      if (editingWish) {
        await updateWish(editingWish.id, {
          ...wishData,
          confirm_hidden_edit:
            wishlist.booking_visibility_mode === 'hidden'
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
    const confirmed = window.confirm(
      'Ты действительно хочешь удалить это желание?'
    )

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

  if (isLoading) {
    return <p>Загружаем вишлист...</p>
  }

  if (error && !wishlist) {
    return <p role="alert">{error}</p>
  }

  if (!wishlist) {
    return <p>Вишлист не найден</p>
  }

  const isOwner = user?.id === wishlist.user_id
  const canBook = Boolean(user && !isOwner)

  return (
    <main className="main">
      <div className="main__container">
        <div className="main__heading">
          <h1>{wishlist.title}</h1>
          <p>
            {wishlist.description || 'Описание отсутствует'}
          </p>
        </div>

        {isOwner && wishlist.share_token && (
          <p className="wishlist-details__share">
            Ссылка для друзей: <button type="button" onClick={() => navigator.clipboard?.writeText(`${window.location.origin}/wishlist/${wishlist.id}?share_token=${wishlist.share_token}`)}>Скопировать ссылку</button>
          </p>
        )}
        <section className="wishlist-details__wishes">
          <div className="wishlist-details__heading">
            <h2>Желания</h2>

            {isOwner && (
              <Button onClick={handleOpenCreateForm}>
                Добавить желание
              </Button>
            )}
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

          {wishlist.wishes.length === 0 ? (
            <p>
              В этом вишлисте пока нет желаний.
              {isOwner && ' Добавь первое!'}
            </p>
          ) : (
            <div className="wish-grid">
              {wishlist.wishes.map(wish => (
                <WishCard
                  key={wish.id}
                  wish={wish}
                  canBook={canBook}
                  bookingItemId={bookingItemId}
                  onBookItem={handleBookItem}
                  onCancelBooking={handleCancelBooking}
                  onEdit={
                    isOwner
                      ? () => handleOpenEditForm(wish)
                      : undefined
                  }
                  onDelete={
                    isOwner
                      ? () => handleDeleteWish(wish.id)
                      : undefined
                  }
                />
              ))}
            </div>
          )}
        </section>
      </div>
    </main>
  )
}

export default WishlistDetails