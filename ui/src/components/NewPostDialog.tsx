import { useEffect, useRef, useState, type FormEvent } from 'react'
import Avatar from './Avatar'
import { callApi } from '../lib/api'
import { clearTokens } from '../lib/auth'
import { messageFor } from '../lib/messages'

const maxContentLength = 1000

const CloseIcon = (
  <svg
    xmlns="http://www.w3.org/2000/svg"
    viewBox="0 0 24 24"
    fill="none"
    stroke="currentColor"
    strokeWidth="2"
    strokeLinecap="round"
    strokeLinejoin="round"
    className="h-4 w-4"
    aria-hidden="true"
  >
    <path d="M18 6 6 18M6 6l12 12" />
  </svg>
)

type NewPostDialogProps = {
  open: boolean
  myName: string
  myUsername: string
  myAvatarUrl: string
  onClose: () => void
  onGone: () => void
  onPublished: () => Promise<void>
}

// NewPostDialog is the shadcn-style composer modal. It uses a native
// <dialog>, so focus trapping, Escape and returning focus to the trigger
// come from the platform. The draft survives closing and reopening
// because the component stays mounted while the dialog element hides.
export default function NewPostDialog({
  open,
  myName,
  myUsername,
  myAvatarUrl,
  onClose,
  onGone,
  onPublished,
}: NewPostDialogProps) {
  const dialogRef = useRef<HTMLDialogElement>(null)
  const textareaRef = useRef<HTMLTextAreaElement>(null)

  const [content, setContent] = useState('')
  const [tags, setTags] = useState('')
  const [fieldErrors, setFieldErrors] = useState<{ content?: string; tags?: string }>({})
  const [formError, setFormError] = useState<string | null>(null)
  const [publishing, setPublishing] = useState(false)

  useEffect(() => {
    const dialog = dialogRef.current

    if (dialog === null) return

    if (open && !dialog.open) {
      dialog.showModal()
      textareaRef.current?.focus()
    } else if (!open && dialog.open) {
      dialog.close()
    }
  }, [open])

  // The native dialog makes the page inert but some browsers still scroll
  // the document behind the backdrop; lock it while the modal is open.
  useEffect(() => {
    if (!open) return

    const previousOverflow = document.body.style.overflow
    document.body.style.overflow = 'hidden'

    return () => {
      document.body.style.overflow = previousOverflow
    }
  }, [open])

  async function handleSubmit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault()

    setPublishing(true)
    setFieldErrors({})
    setFormError(null)

    const tagList = tags
      .split(',')
      .map((tag) => tag.trim())
      .filter((tag) => tag !== '')

    const response = await callApi('/api/v1/posts', {
      method: 'POST',
      auth: true,
      body: { content, tags: tagList },
    })

    setPublishing(false)

    if (response.status === 201) {
      setContent('')
      setTags('')
      onClose()
      await onPublished()

      return
    }

    // 401: the token expired or the account is gone; either way the
    // session is over.
    if (response.status === 401 || response.status === 404) {
      clearTokens()
      onGone()

      return
    }

    if (response.errorCode === 'invalid_content') {
      setFieldErrors({ content: messageFor('invalid_content') })

      return
    }

    if (response.errorCode === 'invalid_tag') {
      setFieldErrors({ tags: messageFor('invalid_tag') })

      return
    }

    setFormError(messageFor(response.errorCode))
  }

  return (
    <dialog
      ref={dialogRef}
      onClose={onClose}
      onClick={(event) => {
        if (event.target === event.currentTarget) onClose()
      }}
      aria-labelledby="new-post-title"
      aria-describedby="new-post-description"
      className="m-auto max-h-[calc(100dvh-2rem)] w-[calc(100%-2rem)] max-w-lg overflow-y-auto rounded-xl border border-border bg-surface p-0 text-foreground shadow-2xl backdrop:bg-black/70"
    >
      <form onSubmit={handleSubmit} noValidate>
        <header className="flex items-start justify-between gap-4 px-5 pt-5">
          <div>
            <h2 id="new-post-title" className="text-lg font-semibold">
              New post
            </h2>
            <p id="new-post-description" className="mt-1 text-sm text-muted-foreground">
              Share an update with everyone.
            </p>
          </div>

          <button
            type="button"
            onClick={onClose}
            aria-label="Close"
            className="flex h-8 w-8 shrink-0 cursor-pointer items-center justify-center rounded-md text-muted-foreground outline-none transition-colors duration-150 hover:bg-muted hover:text-foreground focus-visible:ring-2 focus-visible:ring-ring focus-visible:ring-offset-2 focus-visible:ring-offset-background"
          >
            {CloseIcon}
          </button>
        </header>

        <div className="flex gap-3 px-5 py-4">
          <Avatar name={myName} username={myUsername} src={myAvatarUrl} />

          <div className="min-w-0 flex-1">
            <label htmlFor="new-post-content" className="sr-only">
              Post content
            </label>
            <textarea
              ref={textareaRef}
              id="new-post-content"
              rows={5}
              value={content}
              placeholder="What's on your mind?"
              aria-invalid={fieldErrors.content !== undefined}
              aria-describedby={
                fieldErrors.content !== undefined ? 'new-post-content-error' : undefined
              }
              onChange={(event) => setContent(event.target.value)}
              className="w-full resize-none bg-transparent text-base leading-relaxed text-foreground caret-primary outline-none placeholder:text-muted-foreground"
            />
            {fieldErrors.content !== undefined ? (
              <p id="new-post-content-error" role="alert" className="mt-1 text-sm text-destructive">
                {fieldErrors.content}
              </p>
            ) : null}

            <div className="mt-3 border-t border-border pt-3">
              <label htmlFor="new-post-tags" className="sr-only">
                Tags
              </label>
              <input
                id="new-post-tags"
                type="text"
                value={tags}
                placeholder="Tags (comma separated, optional)"
                aria-invalid={fieldErrors.tags !== undefined}
                aria-describedby={fieldErrors.tags !== undefined ? 'new-post-tags-error' : undefined}
                onChange={(event) => setTags(event.target.value)}
                className="w-full bg-transparent text-sm text-foreground outline-none placeholder:text-muted-foreground"
              />
              {fieldErrors.tags !== undefined ? (
                <p id="new-post-tags-error" role="alert" className="mt-1 text-sm text-destructive">
                  {fieldErrors.tags}
                </p>
              ) : null}
            </div>

            {formError !== null ? (
              <p role="alert" className="mt-3 text-sm text-destructive">
                {formError}
              </p>
            ) : null}
          </div>
        </div>

        <footer className="flex items-center justify-between gap-3 border-t border-border px-5 py-4">
          <span
            className={
              content.length > maxContentLength
                ? 'text-xs text-destructive'
                : 'text-xs text-muted-foreground'
            }
          >
            {content.length}/{maxContentLength}
          </span>

          <div className="flex items-center gap-2">
            <button
              type="button"
              onClick={onClose}
              className="cursor-pointer rounded-md px-4 py-2 text-sm font-semibold text-muted-foreground outline-none transition-colors duration-150 hover:bg-muted hover:text-foreground focus-visible:ring-2 focus-visible:ring-ring focus-visible:ring-offset-2 focus-visible:ring-offset-background"
            >
              Cancel
            </button>

            <button
              type="submit"
              disabled={publishing}
              className="flex cursor-pointer items-center gap-1.5 rounded-md bg-primary px-4 py-2 text-sm font-semibold text-on-primary outline-none transition-opacity duration-150 hover:opacity-90 focus-visible:ring-2 focus-visible:ring-ring focus-visible:ring-offset-2 focus-visible:ring-offset-background disabled:cursor-default disabled:opacity-60"
            >
              {publishing ? 'Publishing…' : 'Publish'}
            </button>
          </div>
        </footer>
      </form>
    </dialog>
  )
}
