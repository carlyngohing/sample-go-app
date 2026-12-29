import { useId, useState } from 'react'
import type { FormEvent } from 'react'
import { ApiError, errorMessage } from '../api/client'
import type { PostInput } from '../types/post'

type Props = {
  initialValue?: PostInput
  dialogTitle?: string
  onSubmit: (input: PostInput) => Promise<void>
  onCancel: () => void
}

function openDialog(dialog: HTMLDialogElement | null) {
  if (!dialog) return
  dialog.showModal()
  return () => dialog.close()
}

export function PostForm({ initialValue, dialogTitle, onSubmit, onCancel }: Props) {
  const id = useId()
  const [title, setTitle] = useState(initialValue?.title ?? '')
  const [body, setBody] = useState(initialValue?.body ?? '')
  const [pending, setPending] = useState(false)
  const [error, setError] = useState<string | null>(null)

  async function submit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault()
    const input = { title: title.trim(), body: body.trim() }
    if (!input.title || Array.from(input.title).length > 200) {
      setError('Use 1–200 characters for the title.')
      return
    }
    if (!input.body || Array.from(input.body).length > 10000) {
      setError('Use 1–10,000 characters for the body.')
      return
    }
    setError(null)
    setPending(true)
    try {
      await onSubmit(input)
    } catch (error) {
      setError(error instanceof ApiError && error.status === 403
        ? 'You no longer have permission to change this post.'
        : errorMessage(error, 'Could not save this post. Please try again.'))
    } finally {
      setPending(false)
    }
  }

  const form = (
    <form onSubmit={submit}>
      <fieldset disabled={pending}>
        <label htmlFor={`${id}-title`}>Title</label>
        <input id={`${id}-title`} value={title} onChange={(event) => setTitle(event.target.value)} required />
        <label htmlFor={`${id}-body`}>Body</label>
        <textarea id={`${id}-body`} value={body} onChange={(event) => setBody(event.target.value)} rows={5} required />
        <div className="actions">
          <button type="submit">{pending ? 'Saving…' : initialValue ? 'Save changes' : 'Publish post'}</button>
          <button type="button" className="secondary" onClick={onCancel}>Cancel</button>
        </div>
      </fieldset>
      {error && <p className="error" role="alert">{error}</p>}
    </form>
  )

  if (!dialogTitle) return form

  return (
    <dialog className="post-dialog" aria-labelledby={`${id}-heading`} ref={openDialog}
      onCancel={(event) => pending ? event.preventDefault() : onCancel()}>
      <h2 id={`${id}-heading`}>{dialogTitle}</h2>
      {form}
    </dialog>
  )
}
