import { useCallback, useEffect, useRef, useState, type ChangeEvent } from 'react'
import { Navigate } from 'react-router-dom'
import ProfilePosts from './ProfilePosts'
import ProfileTabs, { type ProfileTab, type ProfileTabId } from './ProfileTabs'
import { asString, callApi, uploadAvatar } from '../lib/api'
import { clearTokens } from '../lib/auth'
import { formatJoinedLabel } from '../lib/format'
import { messageFor } from '../lib/messages'

const maxUploadBytes = 5 * 1024 * 1024

// The profile's section tabs. This array is the single place to grow
// the profile: extend ProfileTabId, append an entry, and add the
// matching panel below the tab bar.
const profileTabs: ProfileTab[] = [{ id: 'posts', label: 'Posts' }]

type Me = {
  id: number
  name: string
  username: string
  avatarUrl: string
  createdAt: string | null
}

type View = { kind: 'loading' } | { kind: 'ready'; me: Me } | { kind: 'gone' } | { kind: 'error' }

function initialsOf(name: string): string {
  return (
    name
      .split(/\s+/)
      .filter((word) => word.length > 0)
      .map((word) => word[0])
      .slice(0, 2)
      .join('')
      .toUpperCase() || '?'
  )
}

const CameraIcon = (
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
    <path d="M14.5 4h-5L7 7H4a2 2 0 0 0-2 2v9a2 2 0 0 0 2 2h16a2 2 0 0 0 2-2V9a2 2 0 0 0-2-2h-3l-2.5-3z" />
    <circle cx="12" cy="13" r="3" />
  </svg>
)

export default function ProfileView() {
  const [view, setView] = useState<View>({ kind: 'loading' })
  const [uploading, setUploading] = useState(false)
  const [uploadError, setUploadError] = useState<string | null>(null)
  const fileInputRef = useRef<HTMLInputElement>(null)

  const [activeTab, setActiveTab] = useState<ProfileTabId>('posts')

  // Stable so ProfilePosts' fetch effect and the like buttons can
  // depend on it without re-running.
  const handleGone = useCallback(() => setView({ kind: 'gone' }), [])

  async function loadProfile() {
    const response = await callApi('/api/v1/users/me', { auth: true })

    if (response.status === 200 && response.data !== null) {
      const data = response.data

      setView({
        kind: 'ready',
        me: {
          id: typeof data.id === 'number' ? data.id : 0,
          name: asString(data.name),
          username: asString(data.username),
          avatarUrl: asString(data.avatar_url),
          createdAt: typeof data.created_at === 'string' ? data.created_at : null,
        },
      })

      return
    }

    // 401: the token expired or the account is gone; either way the
    // session is over.
    if (response.status === 401 || response.status === 404) {
      clearTokens()
      setView({ kind: 'gone' })

      return
    }

    setView({ kind: 'error' })
  }

  useEffect(() => {
    // Fetch-on-mount: the setStates happen after the await, so this is the
    // intended external-system sync pattern. react/set-state-in-effect is
    // off in .oxlintrc.json for data-fetching effects.
    void loadProfile()
  }, [])

  async function handleFileChange(event: ChangeEvent<HTMLInputElement>) {
    const file = event.target.files?.[0]

    // Reset so selecting the same file again still fires onChange.
    event.target.value = ''

    if (file === undefined) return

    if (file.size > maxUploadBytes) {
      setUploadError('Photos can be up to 5 MB.')

      return
    }

    setUploading(true)
    setUploadError(null)

    const response = await uploadAvatar(file)

    setUploading(false)

    if (response.status === 200) {
      await loadProfile()

      return
    }

    // 401: the token expired or the account is gone; either way the
    // session is over.
    if (response.status === 401 || response.status === 404) {
      clearTokens()
      setView({ kind: 'gone' })

      return
    }

    switch (response.errorCode) {
      case 'file_too_large':
        setUploadError('Photos can be up to 5 MB.')

        break
      case 'unsupported_media_type':
        setUploadError('Use a PNG, JPEG or WebP image.')

        break
      case 'invalid_file':
        setUploadError('That file could not be read as an image.')

        break
      default:
        setUploadError(messageFor(response.errorCode))
    }
  }

  if (view.kind === 'gone') {
    return <Navigate to="/login" replace />
  }

  if (view.kind === 'loading') {
    return <p className="text-base opacity-70">Loading…</p>
  }

  if (view.kind === 'error') {
    return (
      <p className="text-base text-destructive">Could not load your profile. Please try again.</p>
    )
  }

  const { me } = view
  const joined = formatJoinedLabel(me.createdAt)

  return (
    <div className="max-w-lg">
      <div className="flex items-center gap-6">
        <div className="relative h-20 w-20 shrink-0">
          {me.avatarUrl !== '' ? (
            <img src={me.avatarUrl} alt="" className="h-20 w-20 rounded-full object-cover" />
          ) : (
            <span className="flex h-20 w-20 items-center justify-center rounded-full bg-primary text-2xl font-bold text-on-primary">
              {initialsOf(me.name)}
            </span>
          )}

          <button
            type="button"
            onClick={() => fileInputRef.current?.click()}
            disabled={uploading}
            aria-label="Change profile photo"
            className="absolute inset-0 flex cursor-pointer items-center justify-center overflow-hidden rounded-full bg-black/60 opacity-0 transition-opacity duration-200 hover:opacity-100 focus-visible:opacity-100 disabled:cursor-default"
          >
            {uploading ? (
              <span className="text-xs font-semibold text-white">Uploading…</span>
            ) : (
              <span className="flex flex-col items-center gap-1 text-white">
                {CameraIcon}
                <span className="text-xs font-semibold">
                  {me.avatarUrl !== '' ? 'Change' : 'Add photo'}
                </span>
              </span>
            )}
          </button>
        </div>

        <div>
          <h1 className="text-3xl font-extrabold tracking-tight md:text-4xl">{me.name}</h1>
          <p className="mt-1 text-base text-muted-foreground">@{me.username}</p>
        </div>

        <input
          ref={fileInputRef}
          type="file"
          accept="image/png,image/jpeg,image/webp"
          className="hidden"
          onChange={handleFileChange}
        />
      </div>

      {uploadError !== null ? (
        <p role="alert" className="mt-4 text-sm text-destructive">
          {uploadError}
        </p>
      ) : null}

      {joined !== null ? (
        <p className="mt-10 border-t border-border pt-6 text-sm text-muted-foreground">Joined {joined}</p>
      ) : null}

      <ProfileTabs tabs={profileTabs} activeTab={activeTab} onSelect={setActiveTab} />

      {activeTab === 'posts' ? (
        <div
          role="tabpanel"
          id="profile-panel-posts"
          aria-labelledby="profile-tab-posts"
          className="mt-6"
        >
          <ProfilePosts
            username={null}
            authorName={me.name}
            authorAvatarUrl={me.avatarUrl}
            onGone={handleGone}
          />
        </div>
      ) : null}
    </div>
  )
}
