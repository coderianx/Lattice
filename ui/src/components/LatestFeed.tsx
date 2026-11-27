import { useEffect, useState } from 'react'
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
                footer={<LikeButton postId={post.id} initialCount={post.like_count} onGone={onGone} />}
              />
            </li>
          ))}
        </ul>
      ) : null}
    </section>
  )
}
