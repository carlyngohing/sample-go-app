import type { Topic } from '../types/topic'

export function TopicInfo({ topic }: { topic: Topic }) {
  const dateTime = topic.date_created.replace(' ', 'T') + 'Z'
  const date = new Date(dateTime)

  return (
    <p className="topic-info">
      By {topic.author} ·{' '}
      {Number.isNaN(date.getTime()) ? topic.date_created : (
        <time dateTime={dateTime}>{date.toLocaleDateString()}</time>
      )}
    </p>
  )
}
