import { useEffect, useState, type ReactNode } from 'react'
import { watchDemoReset } from '../utils/demoReset'
import { authService } from '../services/auth'
import { AuthContext, type User } from './session'

function userFromSession(): User | null {
  const payload = authService.getCurrentUser()
  return payload ? {
    id: payload.UserId || payload.sub || payload.id,
    username: payload.username,
    name: payload.name,
  } : null
}

export function AuthProvider({ children }: { children: ReactNode }) {
  const [user, setUser] = useState<User | null>(userFromSession)

  useEffect(() => {
    if (!user) return
    const active = localStorage.getItem('token')
    return watchDemoReset(() => {
      // 另一标签页可能已经用重置后的新账号登录。
      if (localStorage.getItem('token') === active) localStorage.removeItem('token')
      setUser(null)
    })
  }, [user])

  const login = async (username: string, password: string) => {
    const response = await authService.login({ username, password })
    setUser(response.user)
  }

  const register = async (username: string, password: string, name?: string) => {
    const response = await authService.register({ username, password, name })
    setUser(response.user)
  }

  const logout = async () => {
    await authService.logout()
    setUser(null)
  }

  return (
    <AuthContext.Provider value={{ user, login, register, logout }}>
      {children}
    </AuthContext.Provider>
  )
}