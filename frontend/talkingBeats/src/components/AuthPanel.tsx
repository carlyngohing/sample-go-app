import { useId, useLayoutEffect, useRef, useState } from 'react'
import type { FormEvent } from 'react'
import { errorMessage } from '../api/client'
import { useAuth } from '../auth/auth-context'

type AuthMode = 'login' | 'register'

export function AuthPanel() {
  const auth = useAuth()
  const [mode, setMode] = useState<AuthMode | null>(null)
  const [error, setError] = useState<string | null>(null)

  async function logout() {
    setError(null)
    try {
      await auth.logout()
    } catch (error) {
      setError(errorMessage(error, 'Could not sign out. Please try again.'))
    }
  }

  return (
    <section className="auth-panel" aria-label="Your account">
      {auth.notice && <p className="notice" role="status">{auth.notice}</p>}
      {auth.status === 'loading' && <p role="status">Checking your session…</p>}
      {auth.status === 'error' && (
        <>
          <p className="error" role="alert">{auth.error}</p>
          <button type="button" onClick={() => void auth.retrySession()}>Retry session</button>
        </>
      )}
      {auth.status === 'ready' && (auth.user ? (
        <>
          <p>Signed in as <strong>{auth.user.username}</strong></p>
          <button type="button" className="secondary" disabled={auth.busy} onClick={() => void logout()}>
            {auth.busy ? 'Signing out…' : 'Sign out'}
          </button>
          {error && <p className="error" role="alert">{error}</p>}
        </>
      ) : (
        <>
          <button type="button" className="secondary" aria-haspopup="dialog" onClick={() => setMode('login')}>Sign in</button>
          <button type="button" aria-haspopup="dialog" onClick={() => setMode('register')}>Register</button>
          {mode && <AuthDialog mode={mode} onClose={() => setMode(null)} />}
        </>
      ))}
    </section>
  )
}

function AuthDialog({ mode, onClose }: { mode: AuthMode, onClose: () => void }) {
  const auth = useAuth()
  const dialog = useRef<HTMLDialogElement>(null)
  const id = useId()
  const [username, setUsername] = useState('')
  const [password, setPassword] = useState('')
  const [error, setError] = useState<string | null>(null)

  useLayoutEffect(() => {
    const element = dialog.current
    if (!element) return
    element.showModal()
    return () => element.close()
  }, [])

  async function submit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault()
    setError(null)
    const length = Array.from(password).length
    if (length > 128 || (mode === 'register' && length < 15)) {
      setError(mode === 'register' ? 'Password must contain 15–128 characters.' : 'Password must contain at most 128 characters.')
      return
    }
    try {
      await auth[mode]({ username, password })
      onClose()
    } catch (error) {
      setError(errorMessage(error, 'Could not reach the server. Please try again.'))
    }
  }

  return (
    <dialog ref={dialog} aria-labelledby={`${id}-heading`}
      onCancel={(event) => auth.busy ? event.preventDefault() : onClose()}>
      <h2 id={`${id}-heading`}>{mode === 'register' ? 'Register' : 'Sign in'}</h2>
      <form onSubmit={(event) => void submit(event)}>
        <fieldset disabled={auth.busy}>
          <label htmlFor={`${id}-username`}>Username</label>
          <input id={`${id}-username`} autoComplete="username" value={username}
            onChange={(event) => setUsername(event.target.value)} required maxLength={30}
            pattern={mode === 'register' ? '[A-Za-z0-9_]{3,30}' : undefined}
            aria-describedby={mode === 'register' ? `${id}-username-help` : undefined} />
          {mode === 'register' && <p className="field-help" id={`${id}-username-help`}>3–30 letters, numbers, or underscores. Case-sensitive.</p>}
          <label htmlFor={`${id}-password`}>Password</label>
          <input id={`${id}-password`} type="password" required value={password}
            autoComplete={mode === 'register' ? 'new-password' : 'current-password'}
            onChange={(event) => setPassword(event.target.value)}
            aria-describedby={mode === 'register' ? `${id}-password-help` : undefined} />
          {mode === 'register' && <p className="field-help" id={`${id}-password-help`}>15–128 characters. Spaces and case are preserved.</p>}
          <div className="actions">
            <button type="submit">{auth.busy ? 'Please wait…' : mode === 'register' ? 'Create account' : 'Continue'}</button>
            <button type="button" className="secondary" onClick={onClose}>Cancel</button>
          </div>
        </fieldset>
        {error && <p className="error" role="alert">{error}</p>}
      </form>
    </dialog>
  )
}
