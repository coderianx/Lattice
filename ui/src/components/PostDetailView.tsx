import { useCallback, useEffect, useState } from 'react'
import { Link, Navigate, useParams } from 'react-router-dom'
import Avatar from './Avatar'
import CommentsSection from './CommentsSection'
import LikeButton from './LikeButton'
import { asNumber, asString, asStringArray, callApi, type Post } from '../lib/api'
import { clearTokens } from '../lib/auth'
import { formatFullDate } from '../lib/format'

type Author = {
  name: string
  avatarUrl: string
}

const emptyAuthor: Author = { name: '', avatarUrl: '' }

const ArrowLeftIcon = (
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
    <path d="M19 12H5" />
    <path d="m12 19-7-7 7-7" />
  </svg>
)

function PostHeader() {
  return (
    <div className="flex items-center gap-2">
      <Link
        to="/dashboard/posts"
        aria-label="Back to posts"
        className="flex h-8 w-8 items-center justify-center rounded-md text-muted-foreground outline-none transition-colors duration-150 hover:bg-muted hover:text-foreground focus-visible:ring-2 focus-visible:ring-ring focus-visible:ring-offset-2 focus-visible:ring-offset-background"
      >
        {ArrowLeftIcon}
      </Link>
      <h1 className="text-lg font-semibold">Post</h1>
    </div>
  )
}

// PostDetailView is the Twitter-style single-post page reached from a
// feed row: author identity with avatar, full untruncated content, tags
// and timestamp, with the like action in a footer bar, all inside one
// quiet card.
export default function PostDetailView() {
  const { id } = useParams<{ id: string }>()

  const [post, setPost] = useState<Post | null>(null)
  const [author, setAuthor] = useState<Author>(emptyAuthor)
  const [state, setState] = useState<'loading' | 'ready' | 'error' | 'missing' | 'gone'>('loading')

  // A stable identity for the comment section's load effect: an inline
  // arrow here would re-run the whole comments fetch on every state
  // change of this view.
  const handleGone = useCallback(() => setState('gone'), [])

  useEffect(() => {
    void (async () => {
      const response = await callApi(`/api/v1/posts/${id}`, { auth: true })

      if (response.status === 200 && response.data !== null) {
        const data = response.data

        setPost({
          id: asNumber(data.id),
          user_id: asNumber(data.user_id),
          username: asString(data.username),
          content: asString(data.content),
          tags: asStringArray(data.tags),
          created_at: asString(data.created_at),
          like_count: asNumber(data.like_count),
          comment_count: asNumber(data.comment_count),
        })
        setAuthor(emptyAuthor)
        setState('ready')

        return
      }

      // 400/404: the id is malformed or the post is unknown; that is a
      // content state, not a session problem, so keep the session.
      if (response.status === 400 || response.status === 404) {
        setState('missing')

        return
      }

      // 401: the token expired or the account is gone; either way the
      // session is over.
      if (response.status === 401) {
        clearTokens()
        setState('gone')

        return
      }

      setState('error')
    })()
  }, [id])

  // The post response carries no avatar or display name, so fetch the
  // author profile separately. Until it lands (or if it fails) the row
  // falls back to the username and initials.
  useEffect(() => {
    if (post === null) return

    const username = post.username

    void (async () => {
      const response = await callApi(`/api/v1/users/${encodeURIComponent(username)}`, {
        auth: true,
      })

      if (response.status === 200 && response.data !== null) {
        setAuthor({
          name: asString(response.data.name),
          avatarUrl: asString(response.data.avatar_url),
        })
      }
    })()
  }, [post])

  if (state === 'gone') {
    return <Navigate to="/login" replace />
  }

  if (state === 'loading') {
    return (
      <div className="mx-auto w-full max-w-2xl">
        <PostHeader />
        <p className="mt-6 text-sm text-muted-foreground">Loading post…</p>
      </div>
    )
  }

  if (state === 'missing') {
    return (
      <div className="mx-auto w-full max-w-2xl">
        <PostHeader />
        <div className="mt-6 rounded-xl border border-border bg-surface px-6 py-12 text-center">
          <p className="text-base font-semibold">Post not found</p>
          <p className="mt-1 text-sm text-muted-foreground">It may have been deleted.</p>
        </div>
      </div>
    )
  }

  if (state === 'error' || post === null) {
    return (
      <div className="mx-auto w-full max-w-2xl">
        <PostHeader />
        <div className="mt-6 rounded-xl border border-border bg-surface px-6 py-12 text-center">
          <p className="text-base font-semibold text-destructive">Could not load this post</p>
          <p className="mt-1 text-sm text-muted-foreground">Please try again in a moment.</p>
        </div>
      </div>
    )
  }

  const authorName = author.name !== '' ? author.name : post.username

  return (
    <div className="mx-auto w-full max-w-2xl">
      <PostHeader />

      <article className="mt-6 overflow-hidden rounded-xl border border-border bg-surface">
        <header className="flex items-start gap-3 p-4 md:p-5">
          <Avatar name={author.name} username={post.username} src={author.avatarUrl} size="lg" />

          <div className="min-w-0 flex-1 pt-0.5">
            <p className="flex flex-wrap items-baseline gap-x-1.5">
              <Link
                to={`/@${post.username}`}
                className="truncate rounded-sm font-semibold outline-none transition-colors duration-150 hover:text-secondary focus-visible:ring-2 focus-visible:ring-ring"
              >
                {authorName}
              </Link>
              <span className="truncate text-sm text-muted-foreground">@{post.username}</span>
            </p>
            <p className="mt-0.5 text-sm text-muted-foreground">
              <time dateTime={post.created_at}>{formatFullDate(post.created_at)}</time>
            </p>
          </div>
        </header>

        <div className="px-4 pb-5 md:px-5">
          <p className="whitespace-pre-wrap text-[17px] leading-relaxed">{post.content}</p>

          {post.tags.length > 0 ? (
            <ul className="mt-4 flex flex-wrap gap-1.5" aria-label="Tags">
              {post.tags.map((tag, index) => (
                <li
                  key={`${tag}-${index}`}
                  className="rounded-full bg-muted px-2.5 py-1 text-xs font-medium text-secondary"
                >
                  #{tag}
                </li>
              ))}
            </ul>
          ) : null}
        </div>

        <footer className="flex items-center border-t border-border px-4 py-3 md:px-5">
          <LikeButton
            postId={post.id}
            initialCount={post.like_count}
            size="md"
            onGone={handleGone}
          />
        </footer>
      </article>

      <CommentsSection postId={post.id} onGone={handleGone} />
    </div>
  )
}
