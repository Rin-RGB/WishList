import { Link, useNavigate } from 'react-router-dom'
import { useAuth } from '../../context/AuthContext'
import './Header.css'

function Header() {
  const { user, logout } = useAuth()
  const navigate = useNavigate()

  function handleLogout() {
    logout()
    navigate('/login')
  }

  return (
    <header className="header">
      <div className="header__container">
        <Link to="/" className="header__logo">WISH<span> ⟡</span></Link>
        <nav className="header__navigation">
          <Link to="/" className="header__link">Мои вишлисты</Link>
          {user && <Link to="/friends" className="header__link">Друзья</Link>}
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
