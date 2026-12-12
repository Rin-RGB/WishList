import { useEffect, useState } from 'react'
import { Link, useParams } from 'react-router-dom'
import { getPublicProfile } from '../../api/friendships'
import { getWishlists } from '../../api/wishlists'
import './FriendWishlists.css'

function FriendWishlists() {
  const { userId } = useParams()
  const [profile, setProfile] = useState(null)
  const [wishlists, setWishlists] = useState([])
  const [loading, setLoading] = useState(true)
  const [error, setError] = useState('')

  useEffect(() => {
    let active = true
    async function load() {
      setLoading(true)
      setError('')
      try {
        const [person, lists] = await Promise.all([
          getPublicProfile(userId),
          getWishlists(userId)
        ])
        if (!active) return
        setProfile(person)
        setWishlists(Array.isArray(lists) ? lists : [])
      } catch (e) {
        if (active) setError(e.message || 'Не удалось загрузить вишлисты')
      } finally {
        if (active) setLoading(false)
      }
    }
    load()
    return () => { active = false }
  }, [userId])

  return (
    <main className="main">
      <div className="main__container">
        <Link className="friend-wishlists__back" to="/friends">← К друзьям</Link>
        <div className="main__heading">
          <h1>Вишлисты {profile?.nickname || 'друга'}</h1>
          <p>Выбери желание и забронируй подарок, чтобы другие не подарили то же самое.</p>
        </div>
        {loading ? <p>Загружаем вишлисты...</p> :
          error ? <p className="friend-wishlists__message" role="alert">{error}</p> :
          wishlists.length === 0 ? <p className="friend-wishlists__empty">У этого пользователя пока нет доступных вишлистов.</p> :
          <div className="wishlist-grid">
            {wishlists.map(list => (
              <article className="wishlist-card" key={list.id}>
                <Link className="wishlist-card__link" to={`/wishlist/${list.id}`}>
                  <div className="wishlist-card__content">
                    <h2 className="wishlist-card__title">{list.title}</h2>
                    <p className="wishlist-card__description">{list.description || 'Описание отсутствует'}</p>
                    <span className="friend-wishlists__open">Посмотреть желания →</span>
                  </div>
                </Link>
              </article>
            ))}
          </div>
        }
      </div>
    </main>
  )
}
export default FriendWishlists
