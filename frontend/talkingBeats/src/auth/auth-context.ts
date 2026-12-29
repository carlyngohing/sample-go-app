import { createContext, useContext } from 'react'
import { ApiError, apiRequest } from '../api/client'
import type { Credentials, User } from '../types/user'

export type AuthSession = {
  user: User | null
  status: 'loading' | 'ready' | 'error'
  error: string | null
  notice: string | null
}

export type AuthContextValue = AuthSession & {
  busy: boolean
  login: (credentials: Credentials) => Promise<void>
  register: (credentials: Credentials) => Promise<void>
  logout: () => Promise<void>
  retrySession: () => Promise<void>
  expireSession: () => void
}

export const AuthContext = createContext<AuthContextValue | null>(null)

export function useAuth(): AuthContextValue {
  const auth = useContext(AuthContext)
  if (!auth) throw new Error('useAuth must be used inside AuthProvider')
  return auth
}

export function useAuthenticatedRequest() {
  const { expireSession } = useAuth()

  return async function authenticatedRequest<T>(path: string, method: 'POST' | 'PUT' | 'DELETE', json?: unknown) {
    try {
      return await apiRequest<T>(path, { method, json })
    } catch (error) {
      if (error instanceof ApiError && error.status === 401) expireSession()
      throw error
    }
  }
}
