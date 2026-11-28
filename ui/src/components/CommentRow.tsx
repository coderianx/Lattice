import type { ReactNode } from 'react'
import { Link } from 'react-router-dom'
import Avatar from './Avatar'
import { formatShortDate } from '../lib/format'
import type { Comment } from '../lib/api'

type CommentRowProps = {
  comment: Comment
  authorName: string
  authorAvatarUrl: string
  // True when the row answers another comment: the avatar shrinks and
  // the parent draws the thread connector line along the reply block.
  isReply: boolean
  // Provided only on comments that can be replied to. The backend
  // allows one level of nesting, so replies themselves carry none.
  onReply?: () => void
  // The delete menu, mounted only for the signed-in user's own
  // comments.
  action?: ReactNode
}

const ReplyIcon = (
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

// CommentRow is a single row of the thread under a post: author
// identity with avatar, untruncated text, and a quiet reply action.
// The parent decides the shape -- roots sit flush, replies indent
// under the connector line -- and owns the grouping, so the row stays
// a pure function of its comment.
export default function CommentRow({
  comment,
  authorName,
  authorAvatarUrl,
  isReply,
  onReply,
  action,
}: CommentRowProps) {
  const displayName = authorName !== '' ? authorName : comment.username
  const hasAction = action !== undefined

  return (
    <div className="relative">
      <div className={`flex gap-2.5 px-4 ${isReply ? 'py-2.5' : 'py-3'} ${hasAction ? 'pr-12' : ''}`}>
        <Avatar
          name={authorName}
          username={comment.username}
          src={authorAvatarUrl}
          size={isReply ? 'sm' : 'md'}
        />

        <div className="min-w-0 flex-1">
          <p className="flex flex-wrap items-baseline gap-x-1.5">
            <Link
              to={`/@${comment.username}`}
              className="truncate rounded-sm text-sm font-semibold outline-none transition-colors duration-150 hover:text-secondary focus-visible:ring-2 focus-visible:ring-ring"
            >
              {displayName}
            </Link>
            <span className="truncate text-xs text-muted-foreground">@{comment.username}</span>
            <span aria-hidden="true" className="text-xs text-muted-foreground">
              ·
            </span>
            <time dateTime={comment.created_at} className="text-xs text-muted-foreground">
              {formatShortDate(comment.created_at)}
            </time>
          </p>

          <p className="mt-1 whitespace-pre-wrap text-sm leading-relaxed">{comment.content}</p>

          {onReply !== undefined ? (
            <button
              type="button"
              onClick={onReply}
              className="mt-1.5 flex cursor-pointer items-center gap-1.5 rounded-full px-2 py-1 text-xs font-semibold text-muted-foreground outline-none transition-colors duration-150 hover:bg-secondary/10 hover:text-secondary focus-visible:ring-2 focus-visible:ring-ring focus-visible:ring-offset-2 focus-visible:ring-offset-surface active:scale-95"
            >
              {ReplyIcon}
              Reply
            </button>
          ) : null}
        </div>
      </div>

      {hasAction ? <div className="absolute right-1 top-1.5">{action}</div> : null}
    </div>
  )
}
