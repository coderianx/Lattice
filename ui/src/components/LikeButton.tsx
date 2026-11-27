import { useCallback, useEffect, useRef, useState } from 'react'
import { asBoolean, callApi } from '../lib/api'
import { clearTokens } from '../lib/auth'

type LikeButtonProps = {
  postId: number
  // The like count as fetched together with the post; it already
  // includes the caller's own like when they had one.
  initialCount: number
  size?: 'sm' | 'md'
  onGone?: () => void
}

const heartClassName = {
  sm: 'h-[18px] w-[18px]',
  md: 'h-5 w-5',
}

const countClassName = {
  sm: 'text-xs',
  md: 'text-sm',
}

function HeartIcon({ filled, size }: { filled: boolean; size: 'sm' | 'md' }) {
  return (
    <svg
      xmlns="http://www.w3.org/2000/svg"
      viewBox="0 0 24 24"
      fill={filled ? 'currentColor' : 'none'}
      stroke="currentColor"
      strokeWidth="2"
      strokeLinecap="round"
      strokeLinejoin="round"
      className={heartClassName[size]}
      aria-hidden="true"
    >
      <path d="M19 14c1.49-1.46 3-3.21 3-5.5A5.5 5.5 0 0 0 16.5 3c-1.76 0-3 .5-4.5 2-1.5-1.5-2.74-2-4.5-2A5.5 5.5 0 0 0 2 8.5c0 2.3 1.5 4.05 3 5.5l7 7Z" />
    </svg>
  )
}

// LikeButton is the Twitter-style heart toggle with its live count.
// The fetched count may already include the caller's like, so the
// button stores the base -- the count without the caller's like -- and
// derives what it shows from the liked state alone:
// base + (liked ? 1 : 0). Every optimistic flip and every server
// reconciliation then lands on the right number with no extra state.
//
// The toggle answers immediately with a one-shot pop, then reconciles
// with the server: a 409 adopts the server's state (the like already
// exists or is already gone), a 404 quietly reverts (the post was
// deleted), and a 401 ends the session through onGone, like every
// other view.
export default function LikeButton({ postId, initialCount, size = 'sm', onGone }: LikeButtonProps) {
  const [liked, setLiked] = useState(false)

  // Each like bumps the counter; the keyed span remounts and the pop
  // replays. Unliking never bumps -- the fill fades quietly instead.
  const [burst, setBurst] = useState(0)

  // Settled once the mount status (or a 409) reveals whether the
  // fetched count included the caller's own like. It starts at the
  // fetched count, the honest number while the heart is still
  // outline.
  const [baseCount, setBaseCount] = useState(Math.max(0, initialCount))

  // The mount status is only trustworthy until the user acts: after a
  // toggle, applying it would clobber the optimistic state with a
  // stale answer.
  const adoptOnMountRef = useRef(true)

  const busyRef = useRef(false)

  // adoptServerState reconciles both halves of the display with one
  // batched render; stable while initialCount is, so the mount fetch
  // effect depends on it safely.
  const adoptServerState = useCallback(
    (serverLiked: boolean) => {
      setBaseCount(Math.max(0, initialCount - (serverLiked ? 1 : 0)))
      setLiked(serverLiked)
    },
    [initialCount],
  )

  useEffect(() => {
    void (async () => {
      const response = await callApi(`/api/v1/posts/${postId}/like`, { auth: true })

      if (response.status === 200 && response.data !== null && adoptOnMountRef.current) {
        adoptServerState(asBoolean(response.data.liked))
      }
    })()
  }, [postId, adoptServerState])

  async function toggle() {
    // One request at a time: two racing toggles would leave the heart
    // disagreeing with the server.
    if (busyRef.current) return
    busyRef.current = true

    // The user has spoken; a late mount status no longer gets a say.
    adoptOnMountRef.current = false

    const next = !liked

    setLiked(next)
    if (next) setBurst((count) => count + 1)

    try {
      const response = await callApi(`/api/v1/posts/${postId}/like`, {
        method: next ? 'POST' : 'DELETE',
        auth: true,
      })

      if (response.status === 200) return

      // 401: the token expired or the account is gone; either way the
      // session is over.
      if (response.status === 401) {
        clearTokens()
        onGone?.()

        return
      }

      // 409: the server already holds the opposite state; adopt it.
      if (response.status === 409) {
        adoptServerState(response.errorCode === 'post_already_liked')

        return
      }

      // 404 and everything else: the optimistic flip was wrong, undo it.
      setLiked(!next)
    } finally {
      busyRef.current = false
    }
  }

  const count = baseCount + (liked ? 1 : 0)
  const action = liked ? 'Unlike post' : 'Like post'
  const ariaLabel =
    count > 0 ? `${action}, ${count} ${count === 1 ? 'like' : 'likes'}` : action

  return (
    <button
      type="button"
      aria-pressed={liked}
      aria-label={ariaLabel}
      onClick={() => void toggle()}
      className={`flex cursor-pointer items-center gap-1.5 rounded-full px-2.5 py-1.5 font-medium outline-none transition-colors duration-150 hover:bg-primary/10 focus-visible:ring-2 focus-visible:ring-ring focus-visible:ring-offset-2 focus-visible:ring-offset-surface active:scale-95 ${
        liked ? 'text-primary' : 'text-muted-foreground hover:text-primary'
      }`}
    >
      <span key={burst} className={burst > 0 ? 'inline-flex animate-heart-pop' : 'inline-flex'}>
        <HeartIcon filled={liked} size={size} />
      </span>
      {count > 0 ? <span className={countClassName[size]}>{count}</span> : null}
    </button>
  )
}
