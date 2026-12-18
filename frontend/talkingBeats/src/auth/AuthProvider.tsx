import { useCallback, useEffect, useRef, useState } from 'react'
import type { ReactNode } from 'react'
import { ApiError, apiRequest, errorMessage } from '../api/client'
import type { Credentials, User } from '../types/user'
import { AuthContext } from './auth-context'
import type { AuthSession } from './auth-context'

const signedOut: AuthSession = { user: null, status: 'ready', error: null, notice: null }

export function AuthProvider({ children }: { children: ReactNode }) {
  const [session, setSession] = useState<AuthSession>({ ...signedOut, status: 'loading' })
  const [busy, setBusy] = useState(false)
  const revision = useRef(0)
  const pending = useRef(false)

  const loadSession = useCallback((signal?: AbortSignal) => {
    const current = ++revision.current
    return apiRequest<User>('/api/auth/me', { signal }).then((user) => {
      if (!signal?.aborted && current === revision.current) {
        setSession({ ...signedOut, user })
      }
    }).catch((error: unknown) => {
      if (signal?.aborted || current !== revision.current) return
      if (error instanceof ApiError && error.status === 401) {
        setSession(signedOut)
      } else {
        setSession({
          ...signedOut,
          status: 'error',
          error: errorMessage(error, 'Could not check your session. Please try again.'),
        })
      }
    })
  }, [])

  useEffect(() => {
    const controller = new AbortController()
    void loadSession(controller.signal)
    return () => controller.abort()
  }, [loadSession])

  async function authenticate(endpoint: 'login' | 'register', credentials: Credentials) {
    if (pending.current) return
    pending.current = true
    setBusy(true)
    const current = ++revision.current
    try {
      const user = await apiRequest<User>(`/api/auth/${endpoint}`, { method: 'POST', json: credentials })
      if (current === revision.current) setSession({ ...signedOut, user })
    } finally {
      pending.current = false
      setBusy(false)
    }
  }

  async function logout() {
    if (pending.current) return
    pending.current = true
    setBusy(true)
    const current = ++revision.current
    try {
      await apiRequest<void>('/api/auth/logout', { method: 'POST' })
      if (current === revision.current) setSession(signedOut)
    } finally {
      pending.current = false
      setBusy(false)
    }
  }

  async function retrySession() {
    setSession({ ...signedOut, status: 'loading' })
    await loadSession()
  }

  function expireSession() {
    ++revision.current
    setSession({ ...signedOut, notice: 'Your session has expired. Sign in to continue.' })
  }

  return (
    <AuthContext.Provider value={{
      ...session,
      busy,
      login: (credentials) => authenticate('login', credentials),
      register: (credentials) => authenticate('register', credentials),
      logout,
      retrySession,
      expireSession,
    }}>
      {children}
    </AuthContext.Provider>
  )
}
