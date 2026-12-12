import { useCallback, useEffect, useState } from 'react'
import { Link } from 'react-router-dom'
import { useAuth } from '../../context/AuthContext'
import { createWishComment, getWishComments } from '../../api/comments'
import Button from '../Button/Button'
import './WishComments.css'

function WishComments({ wishId, shareToken }) {
  const { user } = useAuth()
  const [comments, setComments] = useState([])
  const [text, setText] = useState('')
  const [isOpen, setIsOpen] = useState(false)
  const [isLoading, setIsLoading] = useState(false)
  const [isSending, setIsSending] = useState(false)
  const [error, setError] = useState('')

  const loadComments = useCallback(async () => {
    setIsLoading(true)
    setError('')
    try {
      const result = await getWishComments(wishId, shareToken)
      setComments(Array.isArray(result) ? result : [])
    } catch (err) {
      setError(err.message)
    } finally {
      setIsLoading(false)
    }
  }, [wishId, shareToken])

  useEffect(() => {
    if (isOpen) loadComments()
  }, [isOpen, loadComments])

  async function handleSubmit(event) {
    event.preventDefault()
    const value = text.trim()
    if (!value) return
    setIsSending(true)
    setError('')
    try {
      await createWishComment(wishId, value, shareToken)
      setText('')
      await loadComments()
    } catch (err) {
      setError(err.message)
    } finally {
      setIsSending(false)
    }
  }

  return (
    <section className="wish-comments">
      <button
        type="button"
        className="wish-comments__toggle"
        onClick={() => setIsOpen(value => !value)}
        aria-expanded={isOpen}
      >
        {isOpen ? 'Скрыть комментарии' : 'Комментарии и вопросы'}
      </button>

      {isOpen && (
        <div className="wish-comments__panel">
          {isLoading ? <p>Загружаем комментарии...</p> : comments.length === 0 ? (
            <p className="wish-comments__empty">Пока нет комментариев. Можно задать первый вопрос.</p>
          ) : (
            <div className="wish-comments__list">
              {comments.map(comment => (
                <article className={`wish-comments__comment${comment.is_owner ? ' wish-comments__comment--owner' : ''}`} key={comment.id}>
                  <div className="wish-comments__meta">
                    <strong>{comment.is_owner ? 'Владелец вишлиста' : 'Анонимно'}</strong>
                    <time dateTime={comment.created_at}>
                      {new Date(comment.created_at).toLocaleString('ru-RU', { dateStyle: 'short', timeStyle: 'short' })}
                    </time>
                  </div>
                  <p>{comment.text}</p>
                </article>
              ))}
            </div>
          )}

          {user ? (
            <form className="wish-comments__form" onSubmit={handleSubmit}>
              <label htmlFor={`comment-${wishId}`}>Оставить комментарий или задать вопрос</label>
              <textarea
                id={`comment-${wishId}`}
                value={text}
                onChange={event => setText(event.target.value)}
                maxLength={4000}
                rows={3}
                placeholder="Текст сообщения..."
              />
              <Button type="submit" disabled={isSending || !text.trim()}>
                {isSending ? 'Отправляем...' : 'Отправить анонимно'}
              </Button>
            </form>
          ) : (
            <p className="wish-comments__login">Чтобы оставить комментарий, <Link to="/login">войдите в аккаунт</Link>. Имя автора другим пользователям не показывается.</p>
          )}
          {error && <p className="wish-comments__error" role="alert">{error}</p>}
        </div>
      )}
    </section>
  )
}

export default WishComments
