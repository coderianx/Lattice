import type { ReactNode } from 'react'
import { Link } from 'react-router-dom'
import Avatar from './Avatar'
import { formatShortDate } from '../lib/format'
import type { Post } from '../lib/api'

type PostRowProps = {
  post: Post
  authorName: string
  authorAvatarUrl: string
  variant?: 'feed' | 'compact'
  action?: ReactNode
  footer?: ReactNode
}

// PostRow is the Twitter-style feed row shared by the "Latest" feed and
// the compact "Your posts" sidebar. The content links to the post page,
// long content is clamped instead of stretching the card, and an optional
// footer row (feed variant only) carries post actions -- indented to
// line up with the content column and rendered outside the link so its
// buttons stay independently clickable.
export default function PostRow({
  post,
  authorName,
  authorAvatarUrl,
  variant = 'feed',
  action,
  footer,
}: PostRowProps) {
  const displayName = authorName !== '' ? authorName : post.username
  const compact = variant === 'compact'
  const hasAction = action !== undefined

  return (
    <div className="relative">
      <Link
        to={`/dashboard/posts/${post.id}`}
        className={
          compact
            ? `flex gap-2.5 px-4 py-3 ${hasAction ? 'pr-12' : ''} outline-none transition-colors duration-150 hover:bg-muted focus-visible:ring-2 focus-visible:ring-inset focus-visible:ring-ring`
            : 'flex gap-3 px-4 py-4 pr-14 outline-none transition-colors duration-150 hover:bg-muted focus-visible:ring-2 focus-visible:ring-inset focus-visible:ring-ring'
        }
      >
        <Avatar
          name={authorName}
          username={post.username}
          src={authorAvatarUrl}
          size={compact ? 'sm' : 'md'}
        />

        {compact ? (
          <span className="min-w-0 flex-1">
            <span className="flex items-baseline justify-between gap-2">
              <span className="truncate text-sm font-semibold">{displayName}</span>
              <time dateTime={post.created_at} className="shrink-0 text-xs text-muted-foreground">
                {formatShortDate(post.created_at)}
              </time>
            </span>

            <span className="mt-1 line-clamp-2 text-sm leading-snug">{post.content}</span>
          </span>
        ) : (
          <span className="min-w-0 flex-1">
            <span className="flex flex-wrap items-baseline gap-x-1.5">
              <span className="truncate font-semibold">{displayName}</span>
              <span className="truncate text-sm text-muted-foreground">@{post.username}</span>
              <span aria-hidden="true" className="text-sm text-muted-foreground">
                ·
              </span>
              <time dateTime={post.created_at} className="text-sm text-muted-foreground">
                {formatShortDate(post.created_at)}
              </time>
            </span>

            <span className="mt-1 line-clamp-3 whitespace-pre-wrap text-[15px] leading-relaxed">
              {post.content}
            </span>

            {post.tags.length > 0 ? (
              <span className="mt-2 flex flex-wrap gap-1.5">
                {post.tags.map((tag, index) => (
                  <span
                    key={`${tag}-${index}`}
                    className="rounded-full bg-muted px-2 py-0.5 text-xs font-medium text-secondary"
                  >
                    #{tag}
                  </span>
                ))}
              </span>
            ) : null}
          </span>
        )}
      </Link>

      {footer !== undefined && !compact ? (
        <div className="flex pb-3 pl-[4.25rem] pr-4">{footer}</div>
      ) : null}

      {hasAction ? <div className="absolute right-1 top-2">{action}</div> : null}
    </div>
  )
}
