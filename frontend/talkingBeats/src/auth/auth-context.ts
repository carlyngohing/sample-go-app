import { createContext, useContext } from 'react'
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
