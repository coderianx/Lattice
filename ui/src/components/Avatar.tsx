type AvatarProps = {
  name: string
  username: string
  src: string
  size?: 'sm' | 'md' | 'lg' | 'xl'
}

const sizeClassName = {
  sm: 'h-8 w-8 text-[11px]',
  md: 'h-10 w-10 text-sm',
  lg: 'h-12 w-12 text-base',
  xl: 'h-20 w-20 text-2xl',
}

function initials(name: string, username: string): string {
  const words = name
    .trim()
    .split(/\s+/)
    .filter((word) => word !== '')

  if (words.length > 0) {
    return words
      .slice(0, 2)
      .map((word) => word[0])
      .join('')
      .toUpperCase()
  }

  return (username[0] ?? '?').toUpperCase()
}

// Avatar renders a circular profile photo, falling back to the user's
// initials on the brand accent when no photo is set. It is decorative:
// the adjacent name always carries the accessible label.
export default function Avatar({ name, username, src, size = 'md' }: AvatarProps) {
  const dimensions = sizeClassName[size]

  if (src !== '') {
    return <img src={src} alt="" className={`${dimensions} shrink-0 rounded-full object-cover`} />
  }

  return (
    <span
      aria-hidden="true"
      className={`${dimensions} flex shrink-0 select-none items-center justify-center rounded-full bg-primary font-semibold text-on-primary`}
    >
      {initials(name, username)}
    </span>
  )
}
