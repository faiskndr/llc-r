const DEFAULT_API_BASE_URL = import.meta.env.DEV ? 'http://localhost:8080' : ''
const API_BASE_URL = (
  import.meta.env.VITE_API_BASE_URL ?? DEFAULT_API_BASE_URL
).replace(/\/+$/, '')

export class DashboardApiError extends Error {
  constructor(message, { status = 0, isNetworkError = false } = {}) {
    super(message)
    this.name = 'DashboardApiError'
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

async function request(path, { method = 'GET', token, signal } = {}) {
  const headers = {
    Accept: 'application/json',
  }

  if (token) {
    headers.Authorization = `Bearer ${token}`
  }

  let response
  try {
    response = await fetch(`${API_BASE_URL}${path}`, {
      method,
      headers,
      signal,
    })
  } catch (error) {
    if (error?.name === 'AbortError') {
      throw error
    }
    const target = API_BASE_URL || window.location.origin
    throw new DashboardApiError(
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
    throw new DashboardApiError(message, { status: response.status })
  }

  return payload
}

export async function fetchDashboardSummary(token, { signal } = {}) {
  const payload = await request('/api/dashboard/summary', {
    method: 'GET',
    token,
    signal,
  })

  const data = payload?.data
  if (!data) {
    return null
  }

  return {
    userClassCount: Number(data.user_class_count ?? 0),
    currentSessionCount: Number(data.current_session_count ?? 0),
    averageProgress: Number(data.average_progress ?? 0),
    learningStreak: Number(data.learning_streak ?? 0),
  }
}

export async function fetchMyClasses(
  token,
  { page = 1, limit = 2, signal } = {}
) {
  const params = new URLSearchParams({
    page: String(page),
    limit: String(limit),
  })

  const payload = await request(`/api/dashboard/my-class?${params.toString()}`, {
    method: 'GET',
    token,
    signal,
  })

  const rawItems = Array.isArray(payload?.data) ? payload.data : []
  const meta = payload?.pagination ?? {}

  return {
    items: rawItems.map((item) => ({
      classId: item.class_id,
      classCode: item.class_code || '',
      status: item.status || '',
      meetingStatus: item.meeting_status || '',
      title: item.title || '',
      instructor: item.instructor || '',
      materialsCount: Number(item.materials_count ?? 0),
      completedMaterials: Number(item.completed_materials_count ?? 0),
      quizzesCount: Number(item.quizzes_count ?? 0),
      sessionBadge: item.session_badge || '',
    })),
    pagination: {
      page: Number(meta.page ?? page),
      limit: Number(meta.limit ?? limit),
      total: Number(meta.total ?? rawItems.length),
      totalPages: Number(meta.total_pages ?? (rawItems.length > 0 ? 1 : 0)),
      hasPrev: Boolean(meta.has_prev),
      hasNext: Boolean(meta.has_next),
    },
  }
}

export async function fetchUpcomingClasses(
  token,
  { page = 1, limit = 2, signal } = {}
) {
  const params = new URLSearchParams({
    page: String(page),
    limit: String(limit),
  })

  const payload = await request(
    `/api/dashboard/upcoming-class?${params.toString()}`,
    {
      method: 'GET',
      token,
      signal,
    }
  )

  const rawItems = Array.isArray(payload?.data) ? payload.data : []
  const meta = payload?.pagination ?? {}

  return {
    items: rawItems.map((item) => ({
      id: item.id,
      courseId: item.course_id,
      isStartToday: Boolean(item.is_start_today),
      category: item.category || '',
      title: item.title || '',
      instructorName: item.instructor_name || '',
      instructorRole: item.instructor_role || '',
      instructorInitials: item.instructor_initials || '',
      liveBadge: item.live_badge || '',
      meetingInfo: item.meeting_info || '',
      dateLabel: item.date_label || '',
      timeLabel: item.time_label || '',
      detailHref: item.detail_href || '#',
      joinHref: item.join_href || '#',
      status: item.status || '',
      scheduleLabel: item.schedule_label || '',
    })),
    pagination: {
      page: Number(meta.page ?? page),
      limit: Number(meta.limit ?? limit),
      total: Number(meta.total ?? rawItems.length),
      totalPages: Number(meta.total_pages ?? (rawItems.length > 0 ? 1 : 0)),
      hasPrev: Boolean(meta.has_prev),
      hasNext: Boolean(meta.has_next),
    },
  }
}
