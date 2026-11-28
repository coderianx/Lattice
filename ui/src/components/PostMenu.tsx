import { useEffect, useRef, useState } from 'react'

const KebabIcon = (
  <svg
    xmlns="http://www.w3.org/2000/svg"
    viewBox="0 0 24 24"
    fill="currentColor"
    stroke="none"
    className="h-4 w-4"
    aria-hidden="true"
  >
    <circle cx="5" cy="12" r="1.6" />
    <circle cx="12" cy="12" r="1.6" />
    <circle cx="19" cy="12" r="1.6" />
  </svg>
)

const TrashIcon = (
  <svg
    xmlns="http://www.w3.org/2000/svg"
    viewBox="0 0 24 24"
    fill="none"
    stroke="currentColor"
    strokeWidth="1.8"
    strokeLinecap="round"
    strokeLinejoin="round"
    className="h-4 w-4"
    aria-hidden="true"
  >
    <path d="M3 6h18" />
    <path d="M19 6v14a2 2 0 0 1-2 2H7a2 2 0 0 1-2-2V6" />
    <path d="M8 6V4a2 2 0 0 1 2-2h4a2 2 0 0 1 2 2v2" />
    <line x1="10" x2="10" y1="11" y2="17" />
    <line x1="14" x2="14" y1="11" y2="17" />
  </svg>
)

type PostMenuProps = {
  onDelete: () => void
  // The trigger announcement and the item wording keep the menu
  // reusable beyond posts -- a comment row passes its own labels.
  // Omitted, they fall back to the original post wording.
  actionsLabel?: string
  deleteLabel?: string
}

// PostMenu is a small dropdown in the shadcn context-menu idiom: a ghost
// kebab trigger opens a menu with a single destructive action, and the
// delete needs a second confirmation click so a stray tap never removes
// content. Escape and outside clicks close it.
export default function PostMenu({
  onDelete,
  actionsLabel = 'Post actions',
  deleteLabel = 'Delete post',
}: PostMenuProps) {
  const [open, setOpen] = useState(false)
  const [confirming, setConfirming] = useState(false)
  const containerRef = useRef<HTMLDivElement>(null)
  const triggerRef = useRef<HTMLButtonElement>(null)
  const itemRef = useRef<HTMLButtonElement>(null)

  useEffect(() => {
    if (!open) {
      setConfirming(false)

      return
    }

    itemRef.current?.focus()

    function handlePointerDown(event: MouseEvent | TouchEvent) {
      if (containerRef.current !== null && !containerRef.current.contains(event.target as Node)) {
        setOpen(false)
      }
    }

    function handleKeyDown(event: KeyboardEvent) {
      if (event.key === 'Escape') {
        setOpen(false)
        triggerRef.current?.focus()
      }
    }

    document.addEventListener('mousedown', handlePointerDown)
    document.addEventListener('touchstart', handlePointerDown)
    document.addEventListener('keydown', handleKeyDown)

    return () => {
      document.removeEventListener('mousedown', handlePointerDown)
      document.removeEventListener('touchstart', handlePointerDown)
      document.removeEventListener('keydown', handleKeyDown)
    }
  }, [open])

  function handleDeleteClick() {
    // First click arms the action; the second click deletes.
    if (!confirming) {
      setConfirming(true)

      return
    }

    setConfirming(false)
    setOpen(false)
    onDelete()
  }

  return (
    <div ref={containerRef} className="relative">
      <button
        ref={triggerRef}
        type="button"
        aria-label={actionsLabel}
        aria-haspopup="menu"
        aria-expanded={open}
        onClick={() => setOpen((current) => !current)}
        className="flex h-8 w-8 cursor-pointer items-center justify-center rounded-md text-muted-foreground outline-none transition-colors duration-150 hover:bg-border hover:text-foreground focus-visible:ring-2 focus-visible:ring-ring focus-visible:ring-offset-2 focus-visible:ring-offset-background"
      >
        {KebabIcon}
      </button>

      {open ? (
        <div
          role="menu"
          aria-label={actionsLabel}
          className="absolute right-0 top-9 z-20 w-44 rounded-lg border border-border bg-surface p-1 shadow-lg shadow-black/30"
        >
          <button
            ref={itemRef}
            type="button"
            role="menuitem"
            onClick={handleDeleteClick}
            className="flex w-full cursor-pointer items-center gap-2 rounded-md px-2 py-1.5 text-left text-sm text-destructive outline-none transition-colors duration-150 hover:bg-destructive/10 focus-visible:bg-destructive/10"
          >
            {TrashIcon}
            {confirming ? 'Confirm delete' : deleteLabel}
          </button>
        </div>
      ) : null}
    </div>
  )
}
