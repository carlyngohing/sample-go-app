import { useEffect, useState } from 'react'
import { apiRequest, errorMessage } from '../api/client'
import { useAuth } from '../auth/auth-context'
import type { Post, PostInput } from '../types/post'
import { PostCard } from './PostCard'
import { PostForm } from './PostForm'

type Props = {
  topicID: number
  onCreate?: (input: PostInput) => Promise<Post>
  onUpdate?: (id: number, input: PostInput) => Promise<Post>
  onDelete?: (id: number) => Promise<void>
}

export function PostList(props: Props) {
  return <TopicPosts key={props.topicID} {...props} />
}

function TopicPosts({ topicID, onCreate, onUpdate, onDelete }: Props) {
  const { user } = useAuth()
  const [posts, setPosts] = useState<Post[]>([])
  const [loading, setLoading] = useState(true)
  const [error, setError] = useState<string | null>(null)
  const [attempt, setAttempt] = useState(0)

  useEffect(() => {
    const controller = new AbortController()
    const { signal } = controller

    apiRequest<Post[]>(`/api/topics/${topicID}/posts`, { signal })
      .then((data) => {
        if (!signal.aborted) setPosts(data)
      })
      .catch((error: unknown) => {
        if (!signal.aborted) setError(errorMessage(error, 'Could not load posts. Please try again.'))
      })
      .finally(() => {
        if (!signal.aborted) setLoading(false)
      })
    return () => controller.abort()
  }, [topicID, attempt])

  function retry() {
    setError(null)
    setLoading(true)
    setAttempt((previous) => previous + 1)
  }

  async function updatePost(id: number, input: PostInput) {
    if (!onUpdate) return
    const saved = await onUpdate(id, input)
    setPosts((previous) => previous.map((post) => post.id === id ? saved : post))
  }

  async function deletePost(id: number) {
    if (!onDelete) return
    await onDelete(id)
    setPosts((previous) => previous.filter((post) => post.id !== id))
  }

  return (
    <section className="posts" aria-labelledby="posts-heading">
      <div className="section-heading">
        <h2 id="posts-heading">Posts</h2>
        {user && onCreate && !loading && !error && (
          <CreatePost key={user.id} onSubmit={async (input) => {
            const created = await onCreate(input)
            setPosts((previous) => [created, ...previous])
          }} />
        )}
      </div>
      {loading && <p role="status">Loading posts…</p>}
      {error && (
        <div className="panel">
          <p className="error" role="alert">{error}</p>
          <button type="button" onClick={retry}>Retry posts</button>
        </div>
      )}
      {!loading && !error && posts.length === 0 && (
        <div className="panel empty-state"><p>No posts yet.</p></div>
      )}
      <div className="post-list">
        {posts.map((post) => {
          const isAuthor = user?.id === post.author_id
          return (
            <PostCard key={`${post.id}:${user?.id ?? 'guest'}`} post={post}
              onUpdate={isAuthor && onUpdate ? updatePost : undefined}
              onDelete={isAuthor && onDelete ? deletePost : undefined} />
          )
        })}
      </div>
    </section>
  )
}

function CreatePost({ onSubmit }: { onSubmit: (input: PostInput) => Promise<void> }) {
  const [open, setOpen] = useState(false)

  return (
    <>
      <button type="button" aria-haspopup="dialog" onClick={() => setOpen(true)}>Create a post</button>
      {open && (
        <PostForm dialogTitle="Create a post" onCancel={() => setOpen(false)}
          onSubmit={async (input) => {
            await onSubmit(input)
            setOpen(false)
          }} />
      )}
    </>
  )
}
