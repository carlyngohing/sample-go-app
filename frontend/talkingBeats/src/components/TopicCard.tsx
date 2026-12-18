import { useState } from 'react'
import { ApiError, errorMessage } from '../api/client'
import type { Topic, TopicInput } from '../types/topic'
import { TopicForm } from './TopicForm'

type Props = {
  topic: Topic
  canManage: boolean
  onUpdate: (id: number, input: TopicInput) => Promise<void>
  onDelete: (id: number) => Promise<void>
}

export function TopicCard({ topic, canManage, onUpdate, onDelete }: Props) {
  const [editing, setEditing] = useState(false)
  const [confirming, setConfirming] = useState(false)
  const [pending, setPending] = useState(false)
  const [error, setError] = useState<string | null>(null)
  const dateTime = topic.date_created.replace(' ', 'T') + 'Z'
  const date = new Date(dateTime)

  async function remove() {
    setPending(true)
    setError(null)
    try {
      await onDelete(topic.id)
    } catch (error) {
      setError(error instanceof ApiError && error.status === 403
        ? 'You no longer have permission to delete this topic.'
        : errorMessage(error, 'Could not delete this topic. Please try again.'))
    } finally {
      setPending(false)
    }
  }

  return (
    <article className="panel topic-card" aria-labelledby={`topic-${topic.id}`}>
      <h3 id={`topic-${topic.id}`}>{topic.title}</h3>
      <p className="topic-meta">By {topic.author} · <time dateTime={dateTime}>{Number.isNaN(date.getTime()) ? topic.date_created : date.toLocaleDateString()}</time></p>
      {canManage && editing ? (
        <TopicForm initialValue={topic} submitLabel="Save changes" onCancel={() => setEditing(false)}
          onSubmit={async (input) => { await onUpdate(topic.id, input); setEditing(false) }} />
      ) : <p className="topic-description">{topic.description}</p>}
      {canManage && !editing && (
        <div className="topic-controls">
          {confirming ? (
            <>
              <p>Delete this topic and its posts and comments?</p>
              <div className="actions">
                <button type="button" className="danger" disabled={pending} onClick={() => void remove()}>{pending ? 'Deleting…' : 'Confirm delete'}</button>
                <button type="button" className="secondary" disabled={pending} onClick={() => { setConfirming(false); setError(null) }}>Keep topic</button>
              </div>
            </>
          ) : (
            <div className="actions">
              <button type="button" className="secondary" onClick={() => { setEditing(true); setError(null) }}>Edit topic</button>
              <button type="button" className="danger secondary" onClick={() => setConfirming(true)}>Delete topic</button>
            </div>
          )}
        </div>
      )}
      {error && <p className="error" role="alert">{error}</p>}
    </article>
  )
}
