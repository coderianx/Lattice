import { useEffect, useState } from 'react'
import LikeButton from './LikeButton'
import PostRow from './PostRow'
import { callApi, parsePosts, type Post } from '../lib/api'
import { clearTokens } from '../lib/auth'

type ProfilePostsProps = {
  // null lists the signed-in user's own posts; a name lists that user's
  // public posts.
  username: string | null
  authorName: string
  authorAvatarUrl: string
  onGone: () => void
}

// ProfilePosts is the "Posts" tab of a profile page: the signed-in
// user's own posts when username is null, otherwise the named user's
// posts, newest first, as feed rows with the like footer. It owns its
// loading and error states so the profile header above renders
// independently of the posts fetch.
export default function ProfilePosts({
  username,
  authorName,
  authorAvatarUrl,
  onGone,
}: ProfilePostsProps) {
  const [posts, setPosts] = useState<Post[] | null>(null)
  const [error, setError] = useState(false)

  useEffect(() => {
    void (async () => {
      const path =
        username === null
          ? '/api/v1/posts'
          : `/api/v1/posts/user/${encodeURIComponent(username)}`

      const response = await callApi(path, { auth: true })

      if (response.status === 200) {
        setPosts(parsePosts(response.data))

        return
      }

      // 401: the token expired or the account is gone; either way the
      // session is over.
      if (response.status === 401) {
        clearTokens()
        onGone()

        return
      }

      // 404 on the own-posts endpoint means the account is gone; on
      // the by-username endpoint the user vanished mid-view, which is
      // a load failure, not a session problem.
      if (response.status === 404 && username === null) {
        clearTokens()
        onGone()

        return
      }

      setError(true)
    })()
  }, [username, onGone])

  return (
    <section className="overflow-hidden rounded-xl border border-border bg-surface">
      {error ? (
        <p className="px-4 py-10 text-center text-sm text-destructive">
          Could not load these posts. Please try again.
        </p>
      ) : posts === null ? (
        <p className="px-4 py-10 text-center text-sm text-muted-foreground">Loading…</p>
      ) : posts.length === 0 ? (
        <div className="px-4 py-10 text-center">
          <p className="text-sm font-medium">Nothing here yet</p>
          <p className="mt-1 text-sm text-muted-foreground">Posts will appear here.</p>
        </div>
      ) : (
        <ul className="divide-y divide-border">
          {posts.map((post) => (
            <li key={post.id}>
              <PostRow
                post={post}
                authorName={authorName}
                authorAvatarUrl={authorAvatarUrl}
                footer={<LikeButton postId={post.id} initialCount={post.like_count} onGone={onGone} />}
              />
            </li>
          ))}
        </ul>
      )}
    </section>
  )
}
