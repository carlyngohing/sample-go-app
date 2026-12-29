import { useState } from 'react'
import { ApiError, errorMessage } from '../api/client'
import type { Post, PostInput } from '../types/post'
import { PostForm } from './PostForm'
import { PostInfo } from './PostInfo'

type Props = {
  post: Post
  onUpdate?: (id: number, input: PostInput) => Promise<void>
  onDelete?: (id: number) => Promise<void>
}

export function PostCard({ post, onUpdate, onDelete }: Props) {
  const [mode, setMode] = useState<'view' | 'edit' | 'delete'>('view')
  const [deleting, setDeleting] = useState(false)
  const [error, setError] = useState<string | null>(null)

  async function remove() {
    if (!onDelete) return
    setDeleting(true)
    setError(null)
    try {
      await onDelete(post.id)
    } catch (error) {
      setError(error instanceof ApiError && error.status === 403
        ? 'You no longer have permission to delete this post.'
        : errorMessage(error, 'Could not delete this post. Please try again.'))
    } finally {
      setDeleting(false)
    }
  }

  return (
    <article className="panel post-card" aria-labelledby={`post-${post.id}`}>
      <h3 id={`post-${post.id}`}>{post.title}</h3>
      <PostInfo post={post} />
      {mode === 'edit' && onUpdate ? (
        <PostForm initialValue={post} onCancel={() => setMode('view')}
          onSubmit={async (input) => {
            await onUpdate(post.id, input)
            setMode('view')
          }} />
      ) : (
        <p className="post-body">{post.body}</p>
      )}
      {mode === 'view' && (onUpdate || onDelete) && (
        <div className="post-controls actions">
          {onUpdate && <button type="button" className="secondary" onClick={() => setMode('edit')}>Edit post</button>}
          {onDelete && <button type="button" className="danger secondary" onClick={() => setMode('delete')}>Delete post</button>}
        </div>
      )}
      {mode === 'delete' && onDelete && (
        <div className="post-controls">
          <p>Delete this post and its comments?</p>
          <div className="actions">
            <button type="button" className="danger" disabled={deleting} onClick={remove}>
              {deleting ? 'Deleting…' : 'Confirm delete'}
            </button>
            <button type="button" className="secondary" disabled={deleting}
              onClick={() => { setMode('view'); setError(null) }}>Keep post</button>
          </div>
          {error && <p className="error" role="alert">{error}</p>}
        </div>
      )}
    </article>
  )
}
