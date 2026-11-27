import { NavLink, useNavigate } from 'react-router-dom'
import { clearTokens } from '../lib/auth'

const ProfileIcon = (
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
    <path d="M19 21v-2a4 4 0 0 0-4-4H9a4 4 0 0 0-4 4v2" />
    <circle cx="12" cy="7" r="4" />
  </svg>
)

const PostsIcon = (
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
    <path d="M12 20h9" />
    <path d="M16.5 3.5a2.1 2.1 0 0 1 3 3L7 19l-4 1 1-4Z" />
  </svg>
)

function navClassName({ isActive }: { isActive: boolean }): string {
  const base =
    'flex items-center gap-2.5 rounded-md px-3 py-2 text-sm font-semibold transition-colors duration-200'

  return isActive
    ? `${base} bg-muted text-foreground`
    : `${base} text-muted-foreground hover:bg-muted hover:text-foreground`
}

export default function Sidebar() {
  const navigate = useNavigate()

  function handleLogOut() {
    clearTokens()
    navigate('/login', { replace: true })
  }

  return (
    <aside className="flex items-center justify-between border-b border-border bg-surface px-4 py-3 md:h-screen md:w-60 md:flex-col md:items-stretch md:justify-start md:gap-0 md:border-b-0 md:border-r md:py-6">
      <p className="flex items-center gap-2 text-base font-extrabold tracking-tight">
        <img src="/lattice-logo.png" alt="Lattice logo" className="h-7 w-7" />
        Lattice
      </p>

      <nav aria-label="Dashboard">
        <ul className="flex md:mt-10 md:block md:space-y-1">
          <li>
            <NavLink to="/dashboard" end className={navClassName}>
              {ProfileIcon}
              Profile
            </NavLink>
          </li>
          <li>
            <NavLink to="/dashboard/posts" className={navClassName}>
              {PostsIcon}
              Posts
            </NavLink>
          </li>
        </ul>
      </nav>

      <button
        type="button"
        onClick={handleLogOut}
        className="flex cursor-pointer items-center gap-2 text-sm font-semibold text-muted-foreground transition-colors duration-200 hover:text-foreground md:mt-auto"
      >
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
          <path d="M9 21H5a2 2 0 0 1-2-2V5a2 2 0 0 1 2-2h4" />
          <polyline points="16 17 21 12 16 7" />
          <line x1="21" x2="9" y1="12" y2="12" />
        </svg>
        Log out
      </button>
    </aside>
  )
}
