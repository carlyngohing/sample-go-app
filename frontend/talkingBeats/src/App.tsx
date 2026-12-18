import { useCallback, useEffect, useRef, useState } from 'react'
import { ApiError, apiRequest, errorMessage } from './api/client'
import { useAuth } from './auth/auth-context'
import { AuthPanel } from './components/AuthPanel'
import { TopicCard } from './components/TopicCard'
import { TopicForm } from './components/TopicForm'
import type { Topic, TopicInput } from './types/topic'
import './App.css'

export default function App() {
  const auth = useAuth()
  const [topics, setTopics] = useState<Topic[]>([])
  const [loading, setLoading] = useState(true)
  const [error, setError] = useState<string | null>(null)
  const [notice, setNotice] = useState<string | null>(null)
  const topicDialog = useRef<HTMLDialogElement>(null)
  const revision = useRef(0)

  const loadTopics = useCallback((signal?: AbortSignal) => {
    const current = ++revision.current
    return apiRequest<Topic[]>('/api/topics', { signal }).then((data) => {
      if (!signal?.aborted && current === revision.current) {
        setTopics(data)
        setError(null)
      }
    }).catch((error: unknown) => {
      if (!signal?.aborted && current === revision.current) {
        setError(errorMessage(error, 'Could not load topics. Please try again.'))
      }
    }).finally(() => {
      if (!signal?.aborted && current === revision.current) setLoading(false)
    })
  }, [])

  useEffect(() => {
    const controller = new AbortController()
    void loadTopics(controller.signal)
    return () => controller.abort()
  }, [loadTopics])

  async function refresh() {
    setLoading(true)
    setError(null)
    await loadTopics()
  }

  async function authenticatedRequest<T>(path: string, method: string, json?: TopicInput) {
    setNotice(null)
    try {
      return await apiRequest<T>(path, { method, json })
    } catch (error) {
      if (error instanceof ApiError && error.status === 401) auth.expireSession()
      throw error
    }
  }

  function finishMutation(message: string) {
    // An older list request must not overwrite a completed mutation.
    ++revision.current
    setLoading(false)
    setError(null)
    setNotice(message)
  }

  async function createTopic(input: TopicInput) {
    const created = await authenticatedRequest<Topic>('/api/topics', 'POST', input)
    setTopics((previous) => [...previous.filter((topic) => topic.id !== created.id), created].sort((a, b) => a.id - b.id))
    finishMutation('Topic published.')
    topicDialog.current?.close()
  }

  async function updateTopic(id: number, input: TopicInput) {
    const updated = await authenticatedRequest<Topic>(`/api/topics/${id}`, 'PUT', input)
    setTopics((previous) => previous.map((topic) => topic.id === id ? updated : topic))
    finishMutation('Topic updated.')
  }

  async function deleteTopic(id: number) {
    await authenticatedRequest<void>(`/api/topics/${id}`, 'DELETE')
    setTopics((previous) => previous.filter((topic) => topic.id !== id))
    finishMutation('Topic deleted.')
  }

  return (
    <>
      <header className="site-header">
        <div className="app-shell header-content">
          <div className="site-title">
            {/*<p className="eyebrow">Music brings us together</p>*/}
            <h1>talkingBeats</h1>
            <p>don't beat the music, talk about it!</p>
          </div>
          <AuthPanel />
        </div>
      </header>
      <main className="app-shell">
        <section className="topics" aria-labelledby="topics-heading">
          <div className="section-heading">
            <h2 id="topics-heading">Topics</h2>
            <div className="actions">
              <button type="button" className="secondary" disabled={loading} onClick={() => void refresh()}>Refresh topics</button>
              {auth.user && (
                <button type="button" aria-haspopup="dialog" onClick={() => topicDialog.current?.showModal()}>Start a topic</button>
              )}
            </div>
          </div>
          {auth.user && (
            <dialog ref={topicDialog} className="topic-dialog" aria-labelledby="new-topic-heading">
              <h2 id="new-topic-heading">Start a topic</h2>
              <TopicForm key={auth.user.id} onSubmit={createTopic} submitLabel="Publish topic"
                onCancel={() => topicDialog.current?.close()} />
            </dialog>
          )}
          {notice && <p className="notice" role="status">{notice}</p>}
          {loading && <p role="status">Loading topics…</p>}
          {error && (
            <div className="panel">
              <p className="error" role="alert">{error}</p>
              <button type="button" onClick={() => void refresh()}>Retry topics</button>
            </div>
          )}
          {!loading && !error && topics.length === 0 && (
            <div className="panel empty-state"><h3>No topics yet</h3><p>{auth.user ? 'Start the first conversation.' : 'Sign in to start the first conversation.'}</p></div>
          )}
          <div className="topic-list">
            {topics.map((topic) => (
              <TopicCard key={`${topic.id}:${auth.user?.id ?? 'guest'}`} topic={topic}
                canManage={auth.user?.id === topic.author_id} onUpdate={updateTopic} onDelete={deleteTopic} />
            ))}
          </div>
        </section>
      </main>
    </>
  )
}
