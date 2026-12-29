import type { Post } from '../types/post'

export function PostInfo({ post }: { post: Post }) {
  // SQLite's CURRENT_TIMESTAMP is UTC.
  const dateTime = post.created_at.replace(' ', 'T') + 'Z'
  const date = new Date(dateTime)

  return (
    <p className="post-info">
      By {post.author} ·{' '}
      {Number.isNaN(date.getTime()) ? post.created_at : (
        <time dateTime={dateTime}>{date.toLocaleDateString()}</time>
      )}
    </p>
  )
}
