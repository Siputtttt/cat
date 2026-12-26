export interface HealthResponse {
  status: string
  service: string
  database?: string
}

export interface User {
  id: string
  name: string
  email: string
  created_at: string
}

export interface SubtestConfig {
  code: 'TWK' | 'TIU' | 'TKP'
  name: string
  question_count: number
  max_score: number
  passing_grade: number
  scoring_rule: string
}

export interface SKDConfig {
  code: string
  formation: string
  duration_minutes: number
  total_questions: number
  total_max_score: number
  subtests: SubtestConfig[]
}

export interface PassingGrades {
  twk: number
  tiu: number
  tkp: number
}

export interface SessionSummary {
  id: string
  mode: 'tryout_skd' | 'practice'
  category_filter: 'TWK' | 'TIU' | 'TKP' | null
  title: string
  status: 'active' | 'finished'
  total_questions: number
  duration_minutes: number
  started_at: string
  expires_at: string
  finished_at: string | null
  twk_score: number
  tiu_score: number
  tkp_score: number
  total_score: number
  passed: boolean
  passing_grades: PassingGrades
}

export interface QuestionOption {
  key: 'A' | 'B' | 'C' | 'D' | 'E'
  text: string
  score?: number
}

export interface SessionQuestion {
  position: number
  id: string
  category: 'TWK' | 'TIU' | 'TKP'
  topic: string
  prompt: string
  image_url: string | null
  options: QuestionOption[]
  selected_key: 'A' | 'B' | 'C' | 'D' | 'E' | null
  is_flagged: boolean
  correct_key?: 'A' | 'B' | 'C' | 'D' | 'E'
  earned_score?: number
  explanation?: string
}

export interface SessionDetail {
  session: SessionSummary
  server_now: string
  remaining_seconds: number
  questions: SessionQuestion[]
}

export interface LeaderboardEntry {
  rank: number
  user_id: string
  user_name: string
  twk_score: number
  tiu_score: number
  tkp_score: number
  total_score: number
  total_questions: number
  passed: boolean
  duration_seconds: number
  finished_at: string
  is_me: boolean
}

export interface LeaderboardResponse {
  mode: 'tryout_skd' | 'practice'
  entries: LeaderboardEntry[]
  my_best: LeaderboardEntry | null
}

export class ApiError extends Error {
  status: number
  constructor(status: number, message: string) {
    super(message)
    this.status = status
  }
}

const API_BASE = (import.meta.env.VITE_API_BASE_URL ?? '').replace(/\/$/, '')

async function request<T>(path: string, init: RequestInit = {}, timeoutMs = 8000): Promise<T> {
  const controller = new AbortController()
  const timer = window.setTimeout(() => controller.abort(), timeoutMs)
  try {
    const headers = new Headers(init.headers)
    headers.set('Accept', 'application/json')
    if (init.body && !headers.has('Content-Type')) {
      headers.set('Content-Type', 'application/json')
    }

    const res = await fetch(`${API_BASE}${path}`, {
      ...init,
      headers,
      credentials: 'include',
      signal: controller.signal,
    })

    const data = await res.json().catch(() => ({}))
    if (!res.ok) {
      const msg = typeof data?.error === 'string' ? data.error : `Terjadi kesalahan (HTTP ${res.status})`
      throw new ApiError(res.status, msg)
    }
    return data as T
  } finally {
    window.clearTimeout(timer)
  }
}

export const api = {
  health: () => request<HealthResponse>('/api/health'),
  skdConfig: () => request<SKDConfig>('/api/skd-config'),

  me: () => request<{ user: User }>('/api/auth/me'),
  register: (payload: { name: string; email: string; password: string }) =>
    request<{ user: User }>('/api/auth/register', { method: 'POST', body: JSON.stringify(payload) }),
  login: (payload: { email: string; password: string }) =>
    request<{ user: User }>('/api/auth/login', { method: 'POST', body: JSON.stringify(payload) }),
  logout: () => request<{ status: string }>('/api/auth/logout', { method: 'POST' }),

  createSession: (payload: {
    mode: 'tryout_skd' | 'practice'
    category?: 'TWK' | 'TIU' | 'TKP'
    question_count?: number
    duration_minutes?: number
  }) => request<SessionSummary>('/api/sessions', { method: 'POST', body: JSON.stringify(payload) }),
  listSessions: () => request<{ sessions: SessionSummary[] }>('/api/sessions'),
  getSession: (id: string) => request<SessionDetail>(`/api/sessions/${encodeURIComponent(id)}`),
  saveAnswer: (
    sessionId: string,
    questionId: string,
    payload: { selected_key: string | null; is_flagged: boolean },
  ) =>
    request<{ status: string }>(
      `/api/sessions/${encodeURIComponent(sessionId)}/answers/${encodeURIComponent(questionId)}`,
      { method: 'PUT', body: JSON.stringify(payload) },
    ),
  submitSession: (id: string) =>
    request<SessionSummary>(`/api/sessions/${encodeURIComponent(id)}/submit`, { method: 'POST' }),

  leaderboard: (mode: 'tryout_skd' | 'practice' = 'tryout_skd', limit = 20) =>
    request<LeaderboardResponse>(`/api/leaderboard?mode=${encodeURIComponent(mode)}&limit=${limit}`),
}
