import { useEffect, useState } from 'react'
import { clearToken, getMe, getToken, saveToken } from '../api/auth'
import type { AuthData, User } from '../types'

export function useAuth() {
  const [user, setUser] = useState<User | null>(null)
  const [loading, setLoading] = useState(Boolean(getToken()))

  useEffect(() => {
    if (!getToken()) { setLoading(false); return }
    getMe().then(setUser).catch(() => { clearToken(); setUser(null) }).finally(() => setLoading(false))
  }, [])

  return {
    user,
    loading,
    isAuthenticated: Boolean(user && getToken()),
    onAuthSuccess: (data: AuthData) => { saveToken(data.access_token); setUser(data.user) },
    logout: () => { clearToken(); setUser(null) },
    setUser,
  }
}
