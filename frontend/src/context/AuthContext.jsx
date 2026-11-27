import {
  createContext,
  useContext,
  useEffect,
  useState
} from 'react'

import { useNavigate } from 'react-router-dom'

import {
  getCurrentProfile,
  logout as logoutRequest
} from '../api/auth'

import { getToken } from '../api/client'

const AuthContext = createContext(null)

export function AuthProvider({ children }) {
  const [user, setUser] = useState(null)
  const [isLoading, setIsLoading] = useState(true)

  const navigate = useNavigate()

  async function refreshProfile() {
    if (!getToken()) {
      setUser(null)
      setIsLoading(false)
      return null
    }

    setIsLoading(true)

    try {
      const profile = await getCurrentProfile()
      setUser(profile)
      return profile
    } catch (error) {
      setUser(null)
      throw error
    } finally {
      setIsLoading(false)
    }
  }

  function handleLogout() {
    logoutRequest()
    setUser(null)
  }

  useEffect(() => {
    function handleUnauthorized() {
      setUser(null)
      setIsLoading(false)
      navigate('/login', { replace: true })
    }

    window.addEventListener(
      'auth:unauthorized',
      handleUnauthorized
    )

    return () => {
      window.removeEventListener(
        'auth:unauthorized',
        handleUnauthorized
      )
    }
  }, [navigate])

  useEffect(() => {
    refreshProfile().catch(() => {})
  }, [])

  return (
    <AuthContext.Provider
      value={{
        user,
        isLoading,
        refreshProfile,
        logout: handleLogout
      }}
    >
      {children}
    </AuthContext.Provider>
  )
}

export function useAuth() {
  return useContext(AuthContext)
}