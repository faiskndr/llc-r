const DEFAULT_API_BASE_URL = import.meta.env.DEV ? 'http://localhost:8080' : ''
const API_BASE_URL = (
  import.meta.env.VITE_API_BASE_URL ?? DEFAULT_API_BASE_URL
).replace(/\/+$/, '')

export class AuthApiError extends Error {
  constructor(message, { status = 0, isNetworkError = false } = {}) {
    super(message)
    this.name = 'AuthApiError'
    this.status = status
    this.isNetworkError = isNetworkError
  }
}

async function parseJsonSafely(response) {
  const text = await response.text()
  if (!text) return null
  try {
    return JSON.parse(text)
  } catch {
    return null
  }
}

async function request(path, { method = 'GET', body, token, signal } = {}) {
  const headers = {
    Accept: 'application/json',
  }

  if (body !== undefined) {
    headers['Content-Type'] = 'application/json'
  }

  if (token) {
    headers.Authorization = `Bearer ${token}`
  }

  let response
  try {
    response = await fetch(`${API_BASE_URL}${path}`, {
      method,
      headers,
      body: body !== undefined ? JSON.stringify(body) : undefined,
      signal,
    })
  } catch (error) {
    if (error?.name === 'AbortError') {
      throw error
    }
    const target = API_BASE_URL || window.location.origin
    throw new AuthApiError(
      'Tidak dapat terhubung ke server API. Pastikan backend berjalan di ' +
        target +
        '.',
      { isNetworkError: true }
    )
  }

  const payload = await parseJsonSafely(response)

  if (!response.ok) {
    const message =
      payload?.error ||
      payload?.message ||
      `Permintaan gagal dengan kode status ${response.status}.`
    throw new AuthApiError(message, { status: response.status })
  }

  return payload
}

export async function loginWithCredentials(
  { identifier, password, remember = false },
  { signal } = {}
) {
  const payload = await request('/api/auth/login', {
    method: 'POST',
    body: { identifier, password, remember },
    signal,
  })

  const data = payload?.data
  if (!data || !data.token || !data.user) {
    return null
  }

  return {
    token: data.token,
    tokenType: data.token_type || 'Bearer',
    expiresAt: data.expires_at || null,
    user: data.user,
  }
}

export async function fetchCurrentUser(token, { signal } = {}) {
  const payload = await request('/api/auth/me', {
    method: 'GET',
    token,
    signal,
  })

  const user = payload?.data
  if (!user || !user.id) {
    return null
  }

  return user
}

export async function logoutSession(token) {
  if (!token) return
  await request('/api/auth/logout', {
    method: 'POST',
    token,
  })
}
