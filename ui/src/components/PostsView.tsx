import { useCallback, useEffect, useState } from 'react'
import { Navigate } from 'react-router-dom'
import LatestFeed from './LatestFeed'
import NewPostDialog from './NewPostDialog'
import PostMenu from './PostMenu'
import PostRow from './PostRow'
import { asString, callApi, parsePosts, type Post } from '../lib/api'
import { clearTokens } from '../lib/auth'
import { messageFor } from '../lib/messages'

const PlusIcon = (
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
    <path d="M12 5v14M5 12h14" />
  </svg>
)

export default function PostsView() {
  const [posts, setPosts] = useState<Post[] | null>(null)
  const [loadError, setLoadError] = useState(false)
  const [gone, setGone] = useState(false)

  const [myName, setMyName] = useState('')
  const [myUsername, setMyUsername] = useState('')
  const [myAvatarUrl, setMyAvatarUrl] = useState('')

  useEffect(() => {
    void (async () => {
      const response = await callApi('/api/v1/users/me', { auth: true })

      if (response.status === 200 && response.data !== null) {
        setMyName(asString(response.data.name))
        setMyUsername(asString(response.data.username))
        setMyAvatarUrl(asString(response.data.avatar_url))
      }
    })()
  }, [])

  const [composeOpen, setComposeOpen] = useState(false)
  const [actionError, setActionError] = useState<string | null>(null)

  const handleGone = useCallback(() => setGone(true), [])

  async function loadPosts() {
    const response = await callApi('/api/v1/posts', { auth: true })

    if (response.status === 200) {
      setPosts(parsePosts(response.data))

      return
    }

    // 401: the token expired or the account is gone; either way the
    // session is over.
    if (response.status === 401 || response.status === 404) {
      clearTokens()
      setGone(true)

      return
    }

    setLoadError(true)
  }

  useEffect(() => {
    void loadPosts()
  }, [])

  async function handleDelete(id: number) {
    setActionError(null)

    const response = await callApi(`/api/v1/posts/${id}`, {
      method: 'DELETE',
      auth: true,
    })

    // 404: already gone -- remove it from the list either way.
    if (response.status === 200 || response.status === 404) {
      setPosts((previous) => (previous ?? []).filter((post) => post.id !== id))

      return
    }

    // 401: the session is over.
    if (response.status === 401) {
      clearTokens()
      setGone(true)

      return
    }

    setActionError(messageFor(response.errorCode))
  }

  if (gone) {
    return <Navigate to="/login" replace />
  }

  if (posts === null) {
    return loadError ? (
      <p className="text-base text-destructive">Could not load your posts. Please try again.</p>
    ) : (
      <p className="text-base text-muted-foreground">Loading…</p>
    )
  }

  return (
    <div className="mx-auto w-full max-w-4xl">
      <header className="flex flex-wrap items-end justify-between gap-4">
        <div>
          <h1 className="text-3xl font-extrabold tracking-tight md:text-4xl">Posts</h1>
          <p className="mt-1 text-sm text-muted-foreground">
            Share an update and keep up with everyone.
          </p>
        </div>

        <button
          type="button"
          onClick={() => setComposeOpen(true)}
          aria-haspopup="dialog"
          className="flex cursor-pointer items-center gap-1.5 rounded-md bg-primary px-4 py-2 text-sm font-semibold text-on-primary outline-none transition-opacity duration-150 hover:opacity-90 focus-visible:ring-2 focus-visible:ring-ring focus-visible:ring-offset-2 focus-visible:ring-offset-background"
        >
          {PlusIcon}
          New post
        </button>
      </header>

      <NewPostDialog
        open={composeOpen}
        myName={myName}
        myUsername={myUsername}
        myAvatarUrl={myAvatarUrl}
        onClose={() => setComposeOpen(false)}
        onGone={handleGone}
        onPublished={loadPosts}
      />

      <div className="mt-8 grid gap-6 pb-10 lg:grid-cols-[minmax(0,1fr)_20rem] lg:items-start">
        <LatestFeed onGone={handleGone} />

        <aside className="lg:sticky lg:top-8">
          <section
            aria-labelledby="your-posts"
            className="overflow-hidden rounded-xl border border-border bg-surface"
          >
            <header className="flex items-baseline justify-between gap-3 border-b border-border px-4 py-3">
              <h2 id="your-posts" className="text-sm font-semibold">
                Your posts
              </h2>
              <span className="text-xs text-muted-foreground">
                {posts.length} {posts.length === 1 ? 'post' : 'posts'}
              </span>
            </header>

            {actionError !== null ? (
              <p role="alert" className="border-b border-border px-4 py-3 text-sm text-destructive">
                {actionError}
              </p>
            ) : null}

            {posts.length === 0 ? (
              <div className="px-4 py-10 text-center">
                <p className="text-sm font-medium">Nothing here yet</p>
                <p className="mt-1 text-sm text-muted-foreground">Create your first post above.</p>
              </div>
            ) : (
              <ul className="divide-y divide-border">
                {posts.map((post) => (
                  <li key={post.id}>
                    <PostRow
                      post={post}
                      authorName={myName}
                      authorAvatarUrl={myAvatarUrl}
                      variant="compact"
                      action={<PostMenu onDelete={() => void handleDelete(post.id)} />}
                    />
                  </li>
                ))}
              </ul>
            )}
          </section>
        </aside>
      </div>
    </div>
  )
}
