import { clearTokens, getAccessToken, getRefreshToken, saveTokens } from './auth'

export type ApiResponse = {
  status: number
  errorCode: string | null
  data: Record<string, unknown> | null
}

export type ApiOptions = {
  method?: 'GET' | 'POST' | 'DELETE'
  body?: unknown
  auth?: boolean
}

async function request(path: string, options: ApiOptions): Promise<ApiResponse> {
  const headers: Record<string, string> = {}

  let body: string | undefined

  if (options.body !== undefined) {
    headers['Content-Type'] = 'application/json'
    body = JSON.stringify(options.body)
  }

  if (options.auth) {
    const token = getAccessToken()

    if (token !== null) {
      headers['Authorization'] = `Bearer ${token}`
    }
  }

  const response = await fetch(path, {
    method: options.method ?? 'GET',
    headers,
    body,
  })

  let data: Record<string, unknown> | null = null

  try {
    const parsed: unknown = await response.json()

    if (parsed !== null && typeof parsed === 'object') {
      data = parsed as Record<string, unknown>
    }
  } catch {
    // Empty or non-JSON body: leave data as null.
  }

  const errorCode = typeof data?.error === 'string' ? data.error : null

  return { status: response.status, errorCode, data }
}

// A single in-flight refresh is shared by concurrent 401s: the refresh
// token is single-use on the backend, so only one rotation may run at a
// time.
let refreshInFlight: Promise<boolean> | null = null

async function refreshTokens(): Promise<boolean> {
  const refreshToken = getRefreshToken()

  if (refreshToken === null) return false

  const response = await fetch('/api/v1/auth/refresh', {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify({ refresh_token: refreshToken }),
  })

  let data: Record<string, unknown> | null = null

  try {
    const parsed: unknown = await response.json()

    if (parsed !== null && typeof parsed === 'object') {
      data = parsed as Record<string, unknown>
    }
  } catch {
    // Empty or non-JSON body: leave data as null.
  }

  if (response.status === 200 && data !== null) {
    const accessToken = asString(data.token)
    const nextRefreshToken = asString(data.refresh_token)

    if (accessToken !== '' && nextRefreshToken !== '') {
      saveTokens(accessToken, nextRefreshToken)

      return true
    }
  }

  // The refresh token is dead: the session is over for real.
  clearTokens()

  return false
}

function refreshOnce(): Promise<boolean> {
  if (refreshInFlight === null) {
    refreshInFlight = refreshTokens().finally(() => {
      refreshInFlight = null
    })
  }

  return refreshInFlight
}

export async function callApi(path: string, options: ApiOptions = {}): Promise<ApiResponse> {
  const response = await request(path, options)

  // An expired access token is not the end of the session: rotate with
  // the refresh token once and retry. A second 401 comes back as-is and
  // the caller decides.
  if (
    response.status === 401 &&
    response.errorCode === 'token_expired' &&
    options.auth === true
  ) {
    const refreshed = await refreshOnce()

    if (refreshed) {
      return request(path, options)
    }
  }

  return response
}

export function asString(value: unknown): string {
  return typeof value === 'string' ? value : ''
}

// uploadAvatar posts a multipart avatar upload. The Content-Type header
// is deliberately left unset so the browser adds the multipart boundary.
export async function uploadAvatar(file: File): Promise<ApiResponse> {
  const headers: Record<string, string> = {}

  const token = getAccessToken()

  if (token !== null) {
    headers['Authorization'] = `Bearer ${token}`
  }

  const form = new FormData()

  form.append('avatar', file)

  const response = await fetch('/api/v1/users/me/avatar', {
    method: 'POST',
    headers,
    body: form,
  })

  let data: Record<string, unknown> | null = null

  try {
    const parsed: unknown = await response.json()

    if (parsed !== null && typeof parsed === 'object') {
      data = parsed as Record<string, unknown>
    }
  } catch {
    // Empty or non-JSON body: leave data as null.
  }

  const errorCode = typeof data?.error === 'string' ? data.error : null

  return { status: response.status, errorCode, data }
}

export function asNumber(value: unknown): number {
  return typeof value === 'number' && Number.isFinite(value) ? value : 0
}

export function asBoolean(value: unknown): boolean {
  return typeof value === 'boolean' ? value : false
}

export function asStringArray(value: unknown): string[] {
  return Array.isArray(value)
    ? value.filter((item): item is string => typeof item === 'string')
    : []
}

export type Post = {
  id: number
  user_id: number
  username: string
  content: string
  tags: string[]
  created_at: string
  like_count: number
  comment_count: number
}

// parsePosts extracts the "posts" array from a list response, skipping
// malformed entries instead of failing the whole list.
export function parsePosts(data: Record<string, unknown> | null): Post[] {
  const raw = data?.posts

  if (!Array.isArray(raw)) return []

  return raw.filter((item): item is Record<string, unknown> => item !== null && typeof item === 'object').map(
    (item) => ({
      id: asNumber(item.id),
      user_id: asNumber(item.user_id),
      username: asString(item.username),
      content: asString(item.content),
      tags: asStringArray(item.tags),
      created_at: asString(item.created_at),
      like_count: asNumber(item.like_count),
      comment_count: asNumber(item.comment_count),
    }),
  )
}

export type Comment = {
  id: number
  post_id: number
  user_id: number
  username: string
  // Null on a top-level comment. A reply whose parent was deleted keeps
  // a stale id until the next refetch, when the server's SET NULL
  // promotion turns it into a true root.
  parent_comment_id: number | null
  content: string
  created_at: string
}

// parseComments extracts the "comments" array from a list response,
// skipping malformed entries instead of failing the whole list. A
// missing or non-numeric parent_comment_id becomes null -- the exact
// shape a promoted reply has after its parent was deleted.
export function parseComments(data: Record<string, unknown> | null): Comment[] {
  const raw = data?.comments

  if (!Array.isArray(raw)) return []

  return raw
    .filter((item): item is Record<string, unknown> => item !== null && typeof item === 'object')
    .map((item) => ({
      id: asNumber(item.id),
      post_id: asNumber(item.post_id),
      user_id: asNumber(item.user_id),
      username: asString(item.username),
      parent_comment_id:
        typeof item.parent_comment_id === 'number' && Number.isFinite(item.parent_comment_id)
          ? item.parent_comment_id
          : null,
      content: asString(item.content),
      created_at: asString(item.created_at),
    }))
}
