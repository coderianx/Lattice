export function formatShortDate(iso: string): string {
  const date = new Date(iso)

  if (Number.isNaN(date.getTime())) return ''

  return date.toLocaleDateString(undefined, {
    day: 'numeric',
    month: 'short',
    year: 'numeric',
  })
}

// formatFullDate renders a post timestamp the way a timeline does: the
// time first, then the date.
export function formatFullDate(iso: string): string {
  const date = new Date(iso)

  if (Number.isNaN(date.getTime())) return ''

  const time = date.toLocaleTimeString(undefined, { hour: 'numeric', minute: '2-digit' })
  const day = date.toLocaleDateString(undefined, {
    day: 'numeric',
    month: 'short',
    year: 'numeric',
  })

  return `${time} · ${day}`
}

// formatJoinedLabel renders a profile's "Joined …" line: the month and
// year only, or null when the timestamp is missing or unparsable.
export function formatJoinedLabel(createdAt: string | null): string | null {
  if (createdAt === null) return null

  const date = new Date(createdAt)

  if (Number.isNaN(date.getTime())) return null

  return date.toLocaleDateString(undefined, { month: 'long', year: 'numeric' })
}
