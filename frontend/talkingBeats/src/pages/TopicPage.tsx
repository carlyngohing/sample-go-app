import { useEffect, useState } from 'react'
import { Link, useParams } from 'react-router'
import { apiRequest, errorMessage } from '../api/client'
import { useAuthenticatedRequest } from '../auth/auth-context'
import { PostList } from '../components/PostList'
import { TopicInfo } from '../components/TopicInfo'
import type { Post } from '../types/post'
import type { Topic } from '../types/topic'

export default function TopicPage() {
  const { topicID } = useParams()

  return (
    <>
      <Link className="topic-link back-link" to="/">← Back to topics</Link>
      {topicID && /^[1-9]\d*$/.test(topicID) ? (
        <TopicDetails key={topicID} topicID={topicID} />
      ) : (
        <p className="error" role="alert">Invalid topic ID</p>
      )}
    </>
  )
}

function TopicDetails({ topicID }: { topicID: string }) {
  const authenticatedRequest = useAuthenticatedRequest()
  const [topic, setTopic] = useState<Topic | null>(null)
  const [loading, setLoading] = useState(true)
  const [error, setError] = useState<string | null>(null)

  useEffect(() => {
    const controller = new AbortController()
    const { signal } = controller

    apiRequest<Topic>(`/api/topics/${topicID}`, { signal })
      .then((data) => {
        if (!signal.aborted) setTopic(data)
      })
      .catch((error: unknown) => {
        if (!signal.aborted) setError(errorMessage(error, 'Could not load topic.'))
      })
      .finally(() => {
        if (!signal.aborted) setLoading(false)
      })

    return () => controller.abort()
  }, [topicID])

  if (loading) return <p role="status">Loading topic…</p>
  if (error || !topic) return <p className="error" role="alert">{error ?? 'Topic not found'}</p>

  return (
    <>
      <article className="panel" aria-labelledby="topic-heading">
        <h2 id="topic-heading">{topic.title}</h2>
        <TopicInfo topic={topic} />
        <p className="topic-description">{topic.description}</p>
      </article>

      <PostList
        topicID={topic.id}
        onCreate={(input) => authenticatedRequest<Post>(`/api/topics/${topic.id}/posts`, 'POST', input)}
        onUpdate={(id, input) => authenticatedRequest<Post>(`/api/posts/${id}`, 'PUT', input)}
        onDelete={(id) => authenticatedRequest<void>(`/api/posts/${id}`, 'DELETE')}
      />
    </>
  )
}
