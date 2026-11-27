import { useState } from 'react'
import { useNavigate } from 'react-router-dom'
import { useAuth } from '../../context/AuthContext'

import { login, register } from '../../api/auth'
import Button from '../../components/Button/Button'
import Modal from '../../components/Modal/Modal'

import './Login.css'

function Login() {
  const navigate = useNavigate()
  const { refreshProfile } = useAuth()
  const [email, setEmail] = useState('')
  const [password, setPassword] = useState('')
  const [nickname, setNickname] = useState('')
  const [birthday, setBirthday] = useState('')
  const [isRegister, setIsRegister] = useState(false)
  const [error, setError] = useState('')
  const [isLoading, setIsLoading] = useState(false)

  async function handleSubmit(event) {
    event.preventDefault()

    if (isRegister) {
        const passwordBytes = new TextEncoder().encode(password).length

        if (passwordBytes < 8) {
            setError('Пароль должен содержать минимум 8 символов.')
            return
        }

        if (nickname.trim().length === 0) {
            setError('Введите имя или никнейм.')
            return
        }
    }


    setError('')
    setIsLoading(true)

    try {
        if (isRegister) {
          await register({ email: email.trim(), password, nickname: nickname.trim(), birthday: birthday || null })
        }
        await login({ email: email.trim(), password })
        await refreshProfile()
        navigate('/')
    } catch (error) {
      setError(error.message)
    } finally {
      setIsLoading(false)
    }
  }

  return (
    <main className="login">
      <div className="login__container">
        <h1 className="login__title">{isRegister ? 'Регистрация в WISH' : 'Вход в WISH'}</h1>
        <p className="login__description">{isRegister ? 'Создай аккаунт, чтобы сохранять желания' : 'Войдите, чтобы управлять своими списками желаний'}</p>

        <form className="login__form" onSubmit={handleSubmit}>
          <div className="login__field">
            <label htmlFor="email">Email</label>
            <input
              id="email"
              type="email"
              value={email}
              onChange={(event) => setEmail(event.target.value)}
              placeholder="Введите email"
              required
            />
          </div>

          {isRegister && <>
            <div className="login__field">
              <label htmlFor="nickname">Имя / никнейм</label>
              <input id="nickname" value={nickname} onChange={event => setNickname(event.target.value)} required maxLength={60} />
            </div>
            <div className="login__field">
              <label htmlFor="birthday">Дата рождения (необязательно)</label>
              <input id="birthday" type="date" value={birthday} onChange={event => setBirthday(event.target.value)} />
            </div>
          </>}
          <div className="login__field">
            <label htmlFor="password">Пароль</label>
            <input
              id="password"
              type="password"
              value={password}
              onChange={(event) => setPassword(event.target.value)}
              placeholder="Введите пароль"
              required
            />
          </div>

          {error && (
            <Modal
              title="Ошибка"
              type="error"
              onClose={() => setError('')}
            >
              <p>{error}</p>
            </Modal>
          )}

          <Button type="submit" disabled={isLoading}>
            {isLoading ? 'Подождите...' : isRegister ? 'Зарегистрироваться' : 'Войти'}
          </Button>
        </form>
        <button type="button" className="login__switch" onClick={() => { setIsRegister(value => !value); setError('') }}>
          {isRegister ? 'Уже есть аккаунт? Войти' : 'Нет аккаунта? Зарегистрироваться'}
        </button>
      </div>
    </main>
  )
}

export default Login
