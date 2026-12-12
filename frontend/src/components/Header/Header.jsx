import { useEffect, useState } from 'react'
import { Link, useNavigate } from 'react-router-dom'
import { getNotifications } from '../../api/notifications'
import { useAuth } from '../../context/AuthContext'
import './Header.css'

function Header() {
  const { user, logout } = useAuth()
  const navigate = useNavigate()
  const [unreadCount, setUnreadCount] = useState(0)

  useEffect(() => {
    if (!user?.id) {
      setUnreadCount(0)
      return
    }

    let active = true
    const loadUnread = async () => {
      try {
        const data = await getNotifications()
        if (active) {
          const unread = (data.notifications || []).filter(item => !item.is_read).length
          setUnreadCount(unread)
        }
      } catch {
      }
    }

    loadUnread()
    const intervalId = window.setInterval(loadUnread, 30000)
    const handleFocus = () => loadUnread()
    const handleNotificationsUpdated = () => loadUnread()
    window.addEventListener('focus', handleFocus)
    window.addEventListener('notifications:updated', handleNotificationsUpdated)

    return () => {
      active = false
      window.clearInterval(intervalId)
      window.removeEventListener('focus', handleFocus)
      window.removeEventListener('notifications:updated', handleNotificationsUpdated)
    }
  }, [user?.id])

  function handleLogout() {
    logout()
    navigate('/login')
  }

  return (
    <header className="header">
      <div className="header__container">
        <Link to="/" className="header__logo">WISH<span> ⟡</span></Link>
        <nav className="header__navigation">
         {user && <Link to="/" className="header__link">Мои вишлисты</Link>} 
          {user && <Link to="/friends" className="header__link">Друзья</Link>}
          {user && <Link to="/ideas" className="header__link">Идеи подарков</Link>}
          {user && (
            <Link to="/notifications" className="header__link">
              Уведомления
              {unreadCount > 0 && <span className="header__notification-count">{unreadCount > 99 ? '99+' : unreadCount}</span>}
            </Link>
          )}
        </nav>
        <div className="header__profile">
          {user ? (
            <>
              <div className="header__avatar">{(user.nickname || user.email || '?').slice(0, 1).toUpperCase()}</div>
              <span className="header__username">{user.nickname || user.email}</span>
              <button type="button" className="header__link" onClick={handleLogout}>Выйти</button>
            </>
          ) : <Link className="header__link" to="/login">Войти</Link>}
        </div>
      </div>
    </header>
  )
}
export default Header
