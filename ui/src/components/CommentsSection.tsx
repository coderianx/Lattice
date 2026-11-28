import { useCallback, useEffect, useRef, useState, type FormEvent } from 'react'
import { Link } from 'react-router-dom'
import Avatar from './Avatar'
import CommentRow from './CommentRow'
import PostMenu from './PostMenu'
import { asNumber, asString, callApi, parseComments, type Comment } from '../lib/api'
import { clearTokens } from '../lib/auth'
import { messageFor } from '../lib/messages'

const maxCommentLength = 1000

// The backend caps the comment list at 50 per page, so a longer
// thread arrives through the incremental "show more" button.
const pageLimit = 50

// The comment composer is a separate surface from the post composer,
// so it maps the shared invalid_content code to its own wording
// instead of the posts-oriented message in messages.ts.
const commentContentError = 'Comments are 1 to 1000 characters.'

type AuthorInfo = {
  name: string
  avatarUrl: string
}

type CommentGroup = {
  root: Comment
  // True when the backend would accept a reply to the root: a genuine
  // top-level comment. A reply stranded by a page boundary renders as
  // a root but keeps its parent id, so the backend would reject it --
  // the row then shows no reply action.
  canReply: boolean
  // The root's replies in conversation order, oldest first.
  replies: Comment[]
}

// groupComments arranges the flat newest-first page into the thread
// shape Twitter shows: roots stay in fetch order, each followed by its
// replies oldest-first so the exchange reads top-down. A reply whose
// parent sits on another page renders as a root instead of being
// dropped -- a deleted parent would already be null on the server, so
// a stale id here only means the page boundary cut the thread.
function groupComments(comments: Comment[]): CommentGroup[] {
  const knownIds = new Set(comments.map((comment) => comment.id))

  const repliesByParent = new Map<number, Comment[]>()

  for (const comment of comments) {
    if (comment.parent_comment_id === null || !knownIds.has(comment.parent_comment_id)) continue

    const bucket = repliesByParent.get(comment.parent_comment_id)

    if (bucket === undefined) {
      repliesByParent.set(comment.parent_comment_id, [comment])
    } else {
      bucket.push(comment)
    }
  }

  const groups: CommentGroup[] = []

  for (const comment of comments) {
    // Grouped replies appear under their parent, not as roots.
    if (comment.parent_comment_id !== null && knownIds.has(comment.parent_comment_id)) continue

    // The page arrives newest-first; a thread reads oldest-first.
    const replies = [...(repliesByParent.get(comment.id) ?? [])].reverse()

    groups.push({ root: comment, canReply: comment.parent_comment_id === null, replies })
  }

  return groups
}

type CommentsSectionProps = {
  postId: number
  onGone: () => void
}

// CommentsSection is the thread under a post: the inline composer
// (Twitter's "post your reply" box), the grouped one-level replies
// with their connector line, incremental "show more" pages, and
// ownership-based deletion. It owns the signed-in identity and the
// comment authors' profiles; the post page only hands over the post id
// and the session-gone callback, so a stable onGone identity keeps the
// load effect from re-running.
export default function CommentsSection({ postId, onGone }: CommentsSectionProps) {
  const textareaRef = useRef<HTMLTextAreaElement>(null)

  const [comments, setComments] = useState<Comment[] | null>(null)
  const [loadError, setLoadError] = useState(false)
  const [hasMore, setHasMore] = useState(false)
  const [loadingMore, setLoadingMore] = useState(false)
  const [actionError, setActionError] = useState<string | null>(null)

  const [myUserId, setMyUserId] = useState(0)
  const [myName, setMyName] = useState('')
  const [myUsername, setMyUsername] = useState('')
  const [myAvatarUrl, setMyAvatarUrl] = useState('')

  const [profiles, setProfiles] = useState<Record<string, AuthorInfo>>({})

  const [content, setContent] = useState('')
  const [replyTarget, setReplyTarget] = useState<Comment | null>(null)
  const [fieldError, setFieldError] = useState<string | null>(null)
  const [posting, setPosting] = useState(false)

  const load = useCallback(
    async (offset: number) => {
      const response = await callApi(
        `/api/v1/posts/${postId}/comments?limit=${pageLimit}&offset=${offset}`,
        { auth: true },
      )

      if (response.status === 200) {
        const page = parseComments(response.data)

        // Offset 0 replaces the list (also the after-post refresh); any
        // other offset appends the next page.
        setComments((previous) => (previous === null || offset === 0 ? page : [...previous, ...page]))
        setHasMore(page.length === pageLimit)
        setLoadError(false)

        return
      }

      // 401: the token expired or the account is gone; either way the
      // session is over.
      if (response.status === 401) {
        clearTokens()
        onGone()

        return
      }

      // 404 (the post was deleted while the page stayed open) and
      // every other failure share the generic error state: the detail
      // view above is already stale, and retrying cannot resurrect a
      // deleted post.
      setLoadError(true)
    },
    [postId, onGone],
  )

  useEffect(() => {
    setComments(null)
    setLoadError(false)
    setHasMore(false)

    void load(0)
  }, [load])

  // The composer avatar and the delete authority need the signed-in
  // identity; the section owns it so the post page stays read-only.
  useEffect(() => {
    void (async () => {
      const response = await callApi('/api/v1/users/me', { auth: true })

      if (response.status === 200 && response.data !== null) {
        setMyUserId(asNumber(response.data.id))
        setMyName(asString(response.data.name))
        setMyUsername(asString(response.data.username))
        setMyAvatarUrl(asString(response.data.avatar_url))
      }
    })()
  }, [])

  // Comment authors get their display names and photos the same way
  // the feeds do: one profile fetch per distinct username, with a
  // quiet fallback to the username and initials.
  useEffect(() => {
    if (comments === null || comments.length === 0) return

    const usernames = [...new Set(comments.map((comment) => comment.username))]

    void (async () => {
      const entries = await Promise.all(
        usernames.map(async (username): Promise<[string, AuthorInfo]> => {
          const response = await callApi(`/api/v1/users/${encodeURIComponent(username)}`, {
            auth: true,
          })

          if (response.status === 200 && response.data !== null) {
            return [
              username,
              {
                name: asString(response.data.name),
                avatarUrl: asString(response.data.avatar_url),
              },
            ]
          }

          return [username, { name: '', avatarUrl: '' }]
        }),
      )

      setProfiles(Object.fromEntries(entries))
    })()
  }, [comments])

  async function handleSubmit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault()

    setPosting(true)
    setFieldError(null)

    const body =
      replyTarget === null
        ? { content: content.trim() }
        : { content: content.trim(), parent_comment_id: replyTarget.id }

    const response = await callApi(`/api/v1/posts/${postId}/comments`, {
      method: 'POST',
      auth: true,
      body,
    })

    setPosting(false)

    if (response.status === 201) {
      setContent('')
      setReplyTarget(null)

      // Reload the first page so the new comment lands in its group
      // with the server's exact ordering and promotion state.
      await load(0)

      return
    }

    // 401: the token expired or the account is gone; either way the
    // session is over.
    if (response.status === 401) {
      clearTokens()
      onGone()

      return
    }

    if (response.errorCode === 'invalid_content') {
      setFieldError(commentContentError)

      return
    }

    if (response.errorCode === 'invalid_parent_comment_id') {
      // The parent vanished between listing and posting. Drop the
      // reply context -- the draft survives, and the user decides
      // whether it still makes sense as a top-level comment.
      setReplyTarget(null)
      setFieldError(messageFor('invalid_parent_comment_id'))

      return
    }

    setFieldError(messageFor(response.errorCode))
  }

  async function handleDelete(commentId: number) {
    setActionError(null)

    const response = await callApi(`/api/v1/posts/${postId}/comments/${commentId}`, {
      method: 'DELETE',
      auth: true,
    })

    // 404: already gone -- drop the row either way. A deleted root
    // keeps its replies: mirror the server's SET NULL promotion locally
    // so they immediately act as top-level comments.
    if (response.status === 200 || response.status === 404) {
      setComments((previous) => {
        if (previous === null) return previous

        const remaining = previous.filter((comment) => comment.id !== commentId)

        return remaining.map((comment) =>
          comment.parent_comment_id === commentId ? { ...comment, parent_comment_id: null } : comment,
        )
      })

      return
    }

    // 401: the session is over.
    if (response.status === 401) {
      clearTokens()
      onGone()

      return
    }

    setActionError(messageFor(response.errorCode))
  }

  async function handleShowMore() {
    if (comments === null || loadingMore) return

    setLoadingMore(true)
    await load(comments.length)
    setLoadingMore(false)
  }

  const total = comments?.length ?? 0

  return (
    <section
      aria-labelledby="comments-heading"
      className="mt-4 overflow-hidden rounded-xl border border-border bg-surface"
    >
      <header className="flex items-baseline justify-between gap-3 border-b border-border px-4 py-3">
        <h2 id="comments-heading" className="text-sm font-semibold">
          Comments
        </h2>
        {comments !== null ? (
          <span className="text-xs text-muted-foreground">
            {total} {total === 1 ? 'comment' : 'comments'}
          </span>
        ) : null}
      </header>

      <form onSubmit={handleSubmit} noValidate className="border-b border-border">
        <div className="flex gap-3 px-4 py-4">
          <Avatar name={myName} username={myUsername} src={myAvatarUrl} />

          <div className="min-w-0 flex-1">
            {replyTarget !== null ? (
              <p className="mb-1 flex flex-wrap items-baseline gap-x-1.5 text-sm text-muted-foreground">
                Replying to
                <Link
                  to={`/@${replyTarget.username}`}
                  className="rounded-sm font-semibold text-secondary outline-none transition-colors duration-150 hover:underline focus-visible:ring-2 focus-visible:ring-ring"
                >
                  @{replyTarget.username}
                </Link>
                <button
                  type="button"
                  onClick={() => setReplyTarget(null)}
                  className="cursor-pointer rounded-sm font-semibold text-muted-foreground outline-none transition-colors duration-150 hover:text-foreground focus-visible:ring-2 focus-visible:ring-ring"
                >
                  Cancel
                </button>
              </p>
            ) : null}

            <label htmlFor="comment-content" className="sr-only">
              Comment
            </label>
            <textarea
              ref={textareaRef}
              id="comment-content"
              rows={2}
              value={content}
              placeholder={replyTarget === null ? 'Post your reply' : `Reply to @${replyTarget.username}`}
              aria-invalid={fieldError !== null}
              aria-describedby={fieldError !== null ? 'comment-content-error' : undefined}
              onChange={(event) => setContent(event.target.value)}
              className="w-full resize-none bg-transparent text-base leading-relaxed text-foreground caret-primary outline-none placeholder:text-muted-foreground"
            />

            {fieldError !== null ? (
              <p id="comment-content-error" role="alert" className="mt-1 text-sm text-destructive">
                {fieldError}
              </p>
            ) : null}
          </div>
        </div>

        <div className="flex items-center justify-between gap-3 border-t border-border px-4 py-3">
          <span
            className={
              content.length > maxCommentLength
                ? 'text-xs text-destructive'
                : 'text-xs text-muted-foreground'
            }
          >
            {content.length}/{maxCommentLength}
          </span>

          <button
            type="submit"
            disabled={posting}
            className="flex cursor-pointer items-center gap-1.5 rounded-md bg-primary px-4 py-2 text-sm font-semibold text-on-primary outline-none transition-opacity duration-150 hover:opacity-90 focus-visible:ring-2 focus-visible:ring-ring focus-visible:ring-offset-2 focus-visible:ring-offset-background disabled:cursor-default disabled:opacity-60"
          >
            {posting ? 'Posting…' : replyTarget === null ? 'Comment' : 'Reply'}
          </button>
        </div>
      </form>

      {actionError !== null ? (
        <p role="alert" className="border-b border-border px-4 py-3 text-sm text-destructive">
          {actionError}
        </p>
      ) : null}

      {loadError ? (
        <p className="px-4 py-8 text-center text-sm text-destructive">Could not load the comments.</p>
      ) : null}

      {!loadError && comments === null ? (
        <p className="px-4 py-8 text-center text-sm text-muted-foreground">Loading…</p>
      ) : null}

      {!loadError && comments !== null && comments.length === 0 ? (
        <p className="px-4 py-8 text-center text-sm text-muted-foreground">
          No comments yet. Be the first to reply.
        </p>
      ) : null}

      {comments !== null && comments.length > 0 ? (
        <ul className="divide-y divide-border">
          {groupComments(comments).map((group) => (
            <li key={group.root.id}>
              <CommentRow
                comment={group.root}
                authorName={profiles[group.root.username]?.name ?? ''}
                authorAvatarUrl={profiles[group.root.username]?.avatarUrl ?? ''}
                isReply={false}
                onReply={
                  group.canReply
                    ? () => {
                        setReplyTarget(group.root)
                        textareaRef.current?.focus()
                      }
                    : undefined
                }
                action={
                  group.root.user_id === myUserId ? (
                    <PostMenu
                      actionsLabel="Comment actions"
                      deleteLabel="Delete comment"
                      onDelete={() => void handleDelete(group.root.id)}
                    />
                  ) : undefined
                }
              />

              {group.replies.length > 0 ? (
                <ul
                  aria-label={`Replies to @${group.root.username}`}
                  className="ml-9 border-l border-border"
                >
                  {group.replies.map((reply) => (
                    <li key={reply.id}>
                      <CommentRow
                        comment={reply}
                        authorName={profiles[reply.username]?.name ?? ''}
                        authorAvatarUrl={profiles[reply.username]?.avatarUrl ?? ''}
                        isReply
                        action={
                          reply.user_id === myUserId ? (
                            <PostMenu
                              actionsLabel="Comment actions"
                              deleteLabel="Delete comment"
                              onDelete={() => void handleDelete(reply.id)}
                            />
                          ) : undefined
                        }
                      />
                    </li>
                  ))}
                </ul>
              ) : null}
            </li>
          ))}
        </ul>
      ) : null}

      {comments !== null && hasMore ? (
        <button
          type="button"
          onClick={() => void handleShowMore()}
          disabled={loadingMore}
          className="w-full cursor-pointer border-t border-border px-4 py-3 text-sm font-semibold text-secondary outline-none transition-colors duration-150 hover:bg-muted focus-visible:ring-2 focus-visible:ring-inset focus-visible:ring-ring disabled:cursor-default disabled:opacity-60"
        >
          {loadingMore ? 'Loading…' : 'Show more comments'}
        </button>
      ) : null}
    </section>
  )
}
