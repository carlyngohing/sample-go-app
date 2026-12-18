import { useId, useState } from 'react'
import type { FormEvent } from 'react'
import { ApiError, errorMessage } from '../api/client'
import type { TopicInput } from '../types/topic'

type Props = {
  initialValue?: TopicInput
  onSubmit: (input: TopicInput) => Promise<void>
  onCancel?: () => void
  submitLabel: string
}

export function TopicForm({ initialValue, onSubmit, onCancel, submitLabel }: Props) {
  const id = useId()
  const [title, setTitle] = useState(initialValue?.title ?? '')
  const [description, setDescription] = useState(initialValue?.description ?? '')
  const [pending, setPending] = useState(false)
  const [error, setError] = useState<string | null>(null)

  async function submit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault()
    setError(null)
    const input = { title: title.trim(), description: description.trim() }
    if (!input.title || Array.from(input.title).length > 200 || !input.description || Array.from(input.description).length > 10000) {
      setError('Use 1–200 characters for the title and 1–10000 for the description.')
      return
    }
    setPending(true)
    try {
      await onSubmit(input)
      if (!initialValue) {
        setTitle('')
        setDescription('')
      }
    } catch (error) {
      setError(error instanceof ApiError && error.status === 403
        ? 'You no longer have permission to change this topic.'
        : errorMessage(error, 'Could not save this topic. Please try again.'))
    } finally {
      setPending(false)
    }
  }

  return (
    <form onSubmit={(event) => void submit(event)}>
      <fieldset disabled={pending}>
        <label htmlFor={`${id}-title`}>Title</label>
        <input id={`${id}-title`} value={title} onChange={(event) => setTitle(event.target.value)} required />
        <label htmlFor={`${id}-description`}>Description</label>
        <textarea id={`${id}-description`} value={description} onChange={(event) => setDescription(event.target.value)} required rows={4} />
        <div className="actions">
          <button type="submit">{pending ? 'Saving…' : submitLabel}</button>
          {onCancel && <button type="button" className="secondary" onClick={onCancel}>Cancel</button>}
        </div>
      </fieldset>
      {error && <p className="error" role="alert">{error}</p>}
    </form>
  )
}
