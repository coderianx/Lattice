import { useCallback, useEffect, useState } from 'react'
import { Navigate, useNavigate, useParams } from 'react-router-dom'
import Avatar from '../components/Avatar'
import DashboardShell from '../components/DashboardShell'
import ProfilePosts from '../components/ProfilePosts'
import ProfileTabs, { type ProfileTab, type ProfileTabId } from '../components/ProfileTabs'
import { asString, callApi } from '../lib/api'
import { clearTokens } from '../lib/auth'
import { formatJoinedLabel } from '../lib/format'

type Profile = {
  name: string
  username: string
  avatarUrl: string
  createdAt: string | null
}

const emptyProfile: Profile = { name: '', username: '', avatarUrl: '', createdAt: null }

// The public profile mirrors the signed-in profile's sections; extend
// ProfileTabId and append entries as sections grow.
const userTabs: ProfileTab[] = [{ id: 'posts', label: 'Posts' }]

const ArrowLeftIcon = (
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
    <path d="M19 12H5" />
    <path d="m12 19-7-7 7-7" />
  </svg>
)

// UserProfile is the public profile page at /@username: the named
// user's identity, "Joined" line and section tabs -- the same layout
// language as the signed-in profile, without the edit affordances.
// The backend endpoints are auth-protected, so the page lives inside
// the same session gate as the dashboard.
export default function UserProfile() {
  // React Router v7 only compiles params that directly follow a slash,
  // so the route is /:handle and this page owns the "@" convention. A
  // handle without the "@" is not a profile address; it gets the same
  // login redirect the catch-all gives unknown paths.
  const { handle } = useParams<{ handle: string }>()

  if (handle === undefined || !handle.startsWith('@')) {
    return <Navigate to="/login" replace />
  }

  return (
    <DashboardShell>
      <UserProfileView username={handle.slice(1)} />
    </DashboardShell>
  )
}

function UserProfileView({ username }: { username: string }) {
  const navigate = useNavigate()

  const [profile, setProfile] = useState<Profile>(emptyProfile)
  const [state, setState] = useState<'loading' | 'ready' | 'missing' | 'error' | 'gone'>('loading')
  const [activeTab, setActiveTab] = useState<ProfileTabId>('posts')

  // Stable so ProfilePosts' fetch effect and the like buttons can
  // depend on it without re-running.
  const handleGone = useCallback(() => setState('gone'), [])

  useEffect(() => {
    setProfile(emptyProfile)
    setState('loading')

    void (async () => {
      const response = await callApi(`/api/v1/users/${encodeURIComponent(username)}`, {
        auth: true,
      })

      if (response.status === 200 && response.data !== null) {
        const data = response.data

        setProfile({
          name: asString(data.name),
          username: asString(data.username),
          avatarUrl: asString(data.avatar_url),
          createdAt: typeof data.created_at === 'string' ? data.created_at : null,
        })
        setState('ready')

        return
      }

      // 400/404: the name cannot be valid or the account is unknown;
      // that is a content state, not a session problem.
      if (response.status === 400 || response.status === 404) {
        setState('missing')

        return
      }

      // 401: the token expired or the account is gone; either way the
      // session is over.
      if (response.status === 401) {
        clearTokens()
        setState('gone')

        return
      }

      setState('error')
    })()
  }, [username])

  if (state === 'gone') {
    return <Navigate to="/login" replace />
  }

  const displayName =
    profile.name !== ''
      ? profile.name
      : profile.username !== ''
        ? profile.username
        : username
  const joined = formatJoinedLabel(profile.createdAt)

  return (
    <div className="max-w-lg">
      <div className="flex items-center gap-2">
        <button
          type="button"
          onClick={() => navigate(-1)}
          aria-label="Back"
          className="flex h-8 w-8 cursor-pointer items-center justify-center rounded-md text-muted-foreground outline-none transition-colors duration-150 hover:bg-muted hover:text-foreground focus-visible:ring-2 focus-visible:ring-ring focus-visible:ring-offset-2 focus-visible:ring-offset-background"
        >
          {ArrowLeftIcon}
        </button>
        <h1 className="truncate text-lg font-semibold">{displayName}</h1>
      </div>

      {state === 'loading' ? (
        <p className="mt-6 text-sm text-muted-foreground">Loading profile…</p>
      ) : null}

      {state === 'missing' ? (
        <div className="mt-6 rounded-xl border border-border bg-surface px-6 py-12 text-center">
          <p className="text-base font-semibold">User not found</p>
          <p className="mt-1 text-sm text-muted-foreground">The account may have been deleted.</p>
        </div>
      ) : null}

      {state === 'error' ? (
        <div className="mt-6 rounded-xl border border-border bg-surface px-6 py-12 text-center">
          <p className="text-base font-semibold text-destructive">Could not load this profile</p>
          <p className="mt-1 text-sm text-muted-foreground">Please try again in a moment.</p>
        </div>
      ) : null}

      {state === 'ready' ? (
        <>
          <div className="mt-6 flex items-center gap-6">
            <Avatar
              name={profile.name}
              username={profile.username}
              src={profile.avatarUrl}
              size="xl"
            />

            <div>
              <h2 className="text-3xl font-extrabold tracking-tight md:text-4xl">
                {profile.name}
              </h2>
              <p className="mt-1 text-base text-muted-foreground">@{profile.username}</p>
            </div>
          </div>

          {joined !== null ? (
            <p className="mt-10 border-t border-border pt-6 text-sm text-muted-foreground">
              Joined {joined}
            </p>
          ) : null}

          <ProfileTabs tabs={userTabs} activeTab={activeTab} onSelect={setActiveTab} />

          {activeTab === 'posts' ? (
            <div
              role="tabpanel"
              id="profile-panel-posts"
              aria-labelledby="profile-tab-posts"
              className="mt-6"
            >
              <ProfilePosts
                username={profile.username}
                authorName={profile.name}
                authorAvatarUrl={profile.avatarUrl}
                onGone={handleGone}
              />
            </div>
          ) : null}
        </>
      ) : null}
    </div>
  )
}
