import { useEffect, useState } from 'react'
import { Link } from 'react-router-dom'
import LikeButton from './LikeButton'
import PostRow from './PostRow'
import { asString, callApi, parsePosts, type Post } from '../lib/api'
import { clearTokens } from '../lib/auth'

type AuthorInfo = {
  name: string
  avatarUrl: string
}

type LatestFeedProps = {
  onGone: () => void
}

const BubbleIcon = (
  <svg
    xmlns="http://www.w3.org/2000/svg"
    viewBox="0 0 24 24"
    fill="none"
    stroke="currentColor"
    strokeWidth="2"
    strokeLinecap="round"
    strokeLinejoin="round"
    className="h-[18px] w-[18px]"
    aria-hidden="true"
  >
    <path d="M7.9 20A9 9 0 1 0 4 16.1L2 22Z" />
  </svg>
)

// CommentLink is the feed's comment affordance: a speech bubble with
// the live count that navigates to the post's thread, mirroring how
// Twitter's reply icon opens the post page instead of acting inline.
function CommentLink({ postId, count }: { postId: number; count: number }) {
  const label = count > 0 ? `Comments, ${count} ${count === 1 ? 'comment' : 'comments'}` : 'Comments'

  return (
    <Link
      to={`/dashboard/posts/${postId}`}
      aria-label={label}
      className="flex items-center gap-1.5 rounded-full px-2.5 py-1.5 font-medium text-muted-foreground outline-none transition-colors duration-150 hover:bg-secondary/10 hover:text-secondary focus-visible:ring-2 focus-visible:ring-ring focus-visible:ring-offset-2 focus-visible:ring-offset-surface active:scale-95"
    >
      {BubbleIcon}
      {count > 0 ? <span className="text-xs">{count}</span> : null}
    </Link>
  )
}

// LatestFeed is the narrow sidebar card with the newest posts from
// everyone. Posts render with a compact row; each author's profile is
// fetched once after the feed loads, and a missing profile falls back to
// initials without blocking the list.
export default function LatestFeed({ onGone }: LatestFeedProps) {
  const [posts, setPosts] = useState<Post[] | null>(null)
  const [profiles, setProfiles] = useState<Record<string, AuthorInfo>>({})
  const [error, setError] = useState(false)

  useEffect(() => {
    void (async () => {
      const response = await callApi('/api/v1/posts/latest', { auth: true })

      if (response.status === 200) {
        setPosts(parsePosts(response.data))

        return
      }

      // 401: the token expired or the account is gone; either way the
      // session is over.
      if (response.status === 401 || response.status === 404) {
        clearTokens()
        onGone()

        return
      }

      setError(true)
    })()
  }, [onGone])

  useEffect(() => {
    if (posts === null || posts.length === 0) return

    const usernames = [...new Set(posts.map((post) => post.username))]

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
  }, [posts])

  return (
    <section className="overflow-hidden rounded-xl border border-border bg-surface">
      <header className="flex items-baseline justify-between gap-3 border-b border-border px-4 py-3">
        <h2 className="text-sm font-semibold">Latest</h2>
        <span className="text-xs text-muted-foreground">From everyone</span>
      </header>

      {error ? (
        <p className="px-4 py-8 text-center text-sm text-destructive">
          Could not load the latest posts.
        </p>
      ) : null}

      {!error && posts === null ? (
        <p className="px-4 py-8 text-center text-sm text-muted-foreground">Loading…</p>
      ) : null}

      {!error && posts !== null && posts.length === 0 ? (
        <p className="px-4 py-8 text-center text-sm text-muted-foreground">No posts yet.</p>
      ) : null}

      {posts !== null && posts.length > 0 ? (
        <ul className="divide-y divide-border">
          {posts.map((post) => (
            <li key={post.id}>
              <PostRow
                post={post}
                authorName={profiles[post.username]?.name ?? ''}
                authorAvatarUrl={profiles[post.username]?.avatarUrl ?? ''}
                footer={
                  <div className="flex items-center gap-1">
                    <CommentLink postId={post.id} count={post.comment_count} />
                    <LikeButton postId={post.id} initialCount={post.like_count} onGone={onGone} />
                  </div>
                }
              />
            </li>
          ))}
        </ul>
      ) : null}
    </section>
  )
}
