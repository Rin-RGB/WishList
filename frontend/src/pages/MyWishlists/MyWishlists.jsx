import { useState, useEffect, useCallback } from 'react'

import WishlistCard from '../../components/WishlistCard/WishlistCard'
import Button from '../../components/Button/Button'
import Modal from '../../components/Modal/Modal'
import Toast from '../../components/Toast/Toast'
import './MyWishlists.css'


import {
  getWishlists,
  createWishlist,
  updateWishlist,
  deleteWishlist
} from '../../api/wishlists'

function MyWishlists() {
  const [wishlists, setWishlists] = useState([])

  const [isLoading, setIsLoading] = useState(true)
  const [isSaving, setIsSaving] = useState(false)
  const [error, setError] = useState('')
  const [deletingWishlistId, setDeletingWishlistId] = useState(null)

  const [isFormOpen, setIsFormOpen] = useState(false)
  const [editingWishlistId, setEditingWishlistId] = useState(null)
  const [toast, setToast] = useState(null)

  const [title, setTitle] = useState('')
  const [description, setDescription] = useState('')
  const [bookingVisibilityMode, setBookingVisibilityMode] = useState('hidden')

  const loadWishlists = useCallback(async () => {
    setError('')

    try {
      const data = await getWishlists()

      const wishlistList = Array.isArray(data)
        ? data
        : data.wishlists

      if (!Array.isArray(wishlistList)) {
        throw new Error('Сервер вернул данные в неожиданном формате')
      }

      setWishlists(wishlistList)
    } catch (error) {
      setError(error.message)
    } finally {
      setIsLoading(false)
    }
  }, [])

  useEffect(() => {
    loadWishlists()
  }, [loadWishlists])

  function handleOpenCreateForm() {
    setEditingWishlistId(null)
    setTitle('')
    setDescription('')
    setBookingVisibilityMode('hidden')
    setIsFormOpen(true)
  }

  function handleEditWishlist(wishlist) {
    setEditingWishlistId(wishlist.id)
    setTitle(wishlist.title)
    setDescription(wishlist.description || '')
    setBookingVisibilityMode(wishlist.booking_visibility_mode || 'hidden')
    setIsFormOpen(true)
  }

  async function handleSubmit(event) {
    event.preventDefault()

    const isEditing = editingWishlistId !== null

    const trimmedTitle = title.trim()
    const trimmedDescription = description.trim()

    if (!trimmedTitle) {
      setError('Название вишлиста не может быть пустым')
      return
    }

    setError('')
    setIsSaving(true)

    try {
      if (editingWishlistId !== null) {
        await updateWishlist(editingWishlistId, {
          title: trimmedTitle,
          description: trimmedDescription,
          booking_visibility_mode: bookingVisibilityMode
        })
      } else {
        await createWishlist({
          title: trimmedTitle,
          description: trimmedDescription,
          booking_visibility_mode: bookingVisibilityMode
        })
      }

      handleCloseForm()
      await loadWishlists()
      setToast({
        message: editingWishlistId !== null
          ? 'Изменения успешно сохранены!'
          : 'Вишлист успешно создан!',
        type: 'success'
      })
    } catch (error) {
      setError(error.message)
    } finally {
      setIsSaving(false)
    }
  }

  async function handleDeleteWishlist(id) {
    const confirmed = window.confirm(
      'Ты действительно хочешь удалить этот вишлист?'
    )

    if (!confirmed) {
      return
    }

    setError('')

    try {
      await deleteWishlist(id)
      await loadWishlists()
    } catch (error) {
      setError(error.message)
    }
  }

  function handleCloseForm() {
    setIsFormOpen(false)
    setEditingWishlistId(null)
    setTitle('')
    setDescription('')
    setBookingVisibilityMode('hidden')
  }

  return (
    <main className="main">
      <div className="main__container">

        <div className="main__heading">
          <h1>Мои вишлисты</h1>
          <p>
            Собирай желания, делись ими с друзьями и получай подарки!
          </p>
        </div>

        <div className="wishlist-create">
          <Button onClick={handleOpenCreateForm}>
            Создать вишлист
          </Button>
        </div>

        {error && (
          <p role="alert">
            {error}
          </p>
        )}

        
        {isFormOpen && (
          <Modal
            title={
              editingWishlistId !== null
                ? 'Редактирование вишлиста'
                : 'Создание вишлиста'
            }
            onClose={handleCloseForm}
          >
            <form onSubmit={handleSubmit} className="wishlist-form">

              {error && (
                <p className="wishlist-form__error" role="alert">
                  {error}
                </p>
              )}

              <label>
                Название
                <input
                  type="text"
                  value={title}
                  onChange={e => setTitle(e.target.value)}
                  placeholder="Например, День рождения"
                  maxLength={100}
                  required
                />
              </label>

              <label>
                Описание
                <textarea
                  value={description}
                  onChange={e => setDescription(e.target.value)}
                  placeholder="Расскажи о своём вишлисте"
                  maxLength={500}
                />
              </label>

              <label>
                Видимость бронирования
                <select
                  value={bookingVisibilityMode}
                  onChange={e => setBookingVisibilityMode(e.target.value)}
                >
                  <option value="hidden">Скрыто от владельца</option>
                  <option value="visible">Показывать бронирования</option>
                </select>
              </label>

              <div className="wishlist-form__actions">
                <Button
                  type="submit"
                  disabled={isSaving}
                >
                  {isSaving ? 'Сохраняем...' : 'Сохранить'}
                </Button>

                <Button
                  type="button"
                  variant="accent"
                  onClick={handleCloseForm}
                  disabled={isSaving}
                >
                  Отмена
                </Button>
              </div>
            </form>
          </Modal>
        )}

        {isLoading ? (
          <p>Загружаем вишлисты...</p>
        ) : wishlists.length === 0 ? (
          <p>У тебя пока нет вишлистов. Создай первый!</p>
        ) : (
          <div className="wishlist-grid">
            {wishlists.map(wishlist => (
              <WishlistCard
                id={wishlist.id}
                key={wishlist.id}
                title={wishlist.title}
                description={wishlist.description}
                onEdit={() => handleEditWishlist(wishlist)}
                onDelete={() => setDeletingWishlistId(wishlist.id)}
              />
            ))}
          </div>
        )}

        {deletingWishlistId && (
          <Modal
            title="Удалить вишлист?"
            onClose={() => setDeletingWishlistId(null)}
          >
            <p>Ты действительно хочешь удалить этот вишлист?</p>

            <div className="modal__actions">
              <Button
                variant="accent"
                onClick={() => setDeletingWishlistId(null)}
              >
                Отмена
              </Button>

              <Button
                variant="danger"
                onClick={async () => {
                  const id = deletingWishlistId
                  setDeletingWishlistId(null)
                  await handleDeleteWishlist(id)
                }}
              >
                Да, удалить
              </Button>
            </div>
          </Modal>
        )}

        {toast && (
          <Toast
            message={toast.message}
            type={toast.type}
            onClose={() => setToast(null)}
          />
        )}

      </div>
    </main>
  )
}

export default MyWishlists
