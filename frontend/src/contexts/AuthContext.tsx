import { useState, type ReactNode } from 'react'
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