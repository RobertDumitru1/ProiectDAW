import { createContext, useCallback, useContext, useEffect, useState } from 'react'
import * as authApi from '../api/auth'

const AuthContext = createContext(null)

export const useAuth = () => useContext(AuthContext)

// Ține minte utilizatorul curent pentru toată aplicația.
// Cookie-ul de sesiune este HttpOnly, deci JavaScript nu îl poate citi:
// singurul mod de a afla cine este autentificat este întrebarea GET /me.
export function AuthProvider({ children }) {
  const [me, setMe] = useState(null)
  const [ready, setReady] = useState(false)
  const [serverError, setServerError] = useState('')

  const refresh = useCallback(async () => {
    try {
      setMe(await authApi.getMe())
      setServerError('')
    } catch (error) {
      setMe(null)
      setServerError(error.status === 401 ? '' : error.message)
    }
    setReady(true)
  }, [])

  useEffect(() => {
    refresh()
    const onExpired = () => setMe(null)
    window.addEventListener('session-expired', onExpired)
    return () => window.removeEventListener('session-expired', onExpired)
  }, [refresh])

  async function login(email, password) {
    await authApi.login(email, password)
    await refresh()
  }

  async function logout() {
    await authApi.logout()
    setMe(null)
  }

  return (
    <AuthContext value={{ me, ready, serverError, login, logout, refresh, setMe }}>
      {children}
    </AuthContext>
  )
}
