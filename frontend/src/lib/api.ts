export interface HealthResponse {
  status: string
  service: string
  database?: string
}

export type UserRole = 'superadmin' | 'user'

export interface User {
  id: string
  name: string
  email: string
  avatar_url?: string | null
  role_id: number
  role: UserRole
  onboarding_completed_at: string | null
  created_at: string
}

export interface AdminUser {
  id: string
  name: string
  email: string
  role_id: number
  role: UserRole
  total_sessions: number
  created_at: string
  last_active_at: string | null
}

export type QuestionCategory = 'TWK' | 'TIU' | 'TKP'
export type QuestionDifficulty = 'easy' | 'medium' | 'hard'
export type OptionKey = 'A' | 'B' | 'C' | 'D' | 'E'

export type QuestionStatus = 0 | 1 | 2
export const QUESTION_STATUS = {
  PENDING: 0 as QuestionStatus,
  ACTIVE: 1 as QuestionStatus,
  REVISION: 2 as QuestionStatus,
} as const

export interface AdminQuestionOption {
  key: OptionKey
  text: string
  score: number
}

export interface AdminQuestion {
  id: string
  user_id: string | null
  creator_name: string | null
  creator_role: UserRole | null
  category: QuestionCategory
  topic: string
  difficulty: QuestionDifficulty
  prompt: string
  image_url: string | null
  options: AdminQuestionOption[]
  explanation: string
  is_active: QuestionStatus
  review_note: string | null
  created_at: string
}

export interface QuestionCategoryQuota {
  category: QuestionCategory
  active: number
  pending: number
  revision: number
  inactive: number
  target: number
}

export interface QuestionCreatorOption {
  id: string
  name: string
  role: UserRole
}

export interface AdminQuestionsParams {
  category?: QuestionCategory | ''
  difficulty?: QuestionDifficulty | ''
  is_active?: '0' | '1' | '2' | ''
  user_id?: string
  search?: string
  limit?: number | 'all'
  offset?: number
}

export interface AdminQuestionsResponse {
  questions: AdminQuestion[]
  total: number
  limit: number
  offset: number
  summary: QuestionCategoryQuota[]
  creators?: QuestionCreatorOption[]
}

export interface AdminQuestionPayload {
  id?: string
  category: QuestionCategory
  topic: string
  difficulty: QuestionDifficulty
  prompt: string
  image_url: string | null
  options: AdminQuestionOption[]
  explanation: string
  is_active?: QuestionStatus
  review_note?: string | null
}

export interface QuestionPackage {
  id: string
  user_id: string | null
  creator_name: string | null
  creator_role: UserRole | null
  title: string
  description: string
  duration_minutes: number
  question_ids: string[]
  twk_count: number
  tiu_count: number
  tkp_count: number
  total_questions: number
  is_active: QuestionStatus
  is_active_tryout?: boolean
  review_note: string | null
  created_at: string
}

export interface QuestionPackagesParams {
  user_id?: string
  is_active?: '0' | '1' | '2' | ''
  search?: string
  limit?: number | 'all'
  offset?: number
}

export interface QuestionPackagesResponse {
  packages: QuestionPackage[]
  total: number
  limit: number
  offset: number
  default_duration: number
  availability: QuestionCategoryQuota[]
  creators?: QuestionCreatorOption[]
}

export interface PublicQuestionPackage {
  id: string
  title: string
  description: string
  duration_minutes: number
  twk_count: number
  tiu_count: number
  tkp_count: number
  total_questions: number
  creator_name: string
  is_active_tryout: boolean
  created_at: string
}

export interface PackagePoolQuestion {
  id: string
  category: QuestionCategory
  topic: string
  difficulty: QuestionDifficulty
  prompt: string
  creator_name: string | null
}

export interface PackagePoolResponse {
  questions: PackagePoolQuestion[]
  targets: QuestionCategoryQuota[]
  default_duration: number
}

export interface QuestionPackagePayload {
  title: string
  description: string
  duration_minutes: number
  question_ids: string[]
  is_active?: QuestionStatus
  review_note?: string | null
}

export type TrafficRange = '1h' | '24h' | '7d'

export interface TrafficSummary {
  total_requests: number
  unique_ips: number
  active_users: number
  rate_limited_requests: number
  error_4xx: number
  error_5xx: number
  failed_logins: number
  forbidden_probes: number
  avg_duration_ms: number
  suspicious_ip_count: number
}

export interface TrafficBucket {
  bucket: string
  label: string
  total_requests: number
  rate_limited_requests: number
  error_requests: number
}

export interface UserTrafficEntry {
  user_id: string
  user_name: string
  user_email: string
  user_role: UserRole
  request_count: number
  unique_ips: number
  error_count: number
  last_path: string
  last_seen_at: string
}

export interface IPTrafficEntry {
  ip_address: string
  request_count: number
  rate_limited_count: number
  failed_login_count: number
  forbidden_count: number
  error_count: number
  unique_users: number
  top_path: string
  last_seen_at: string
  risk_level: 'high' | 'medium' | 'low'
}

export interface TrafficAlertEntry {
  id: number
  ip_address: string
  user_id: string | null
  user_name: string | null
  method: string
  path: string
  status_code: number
  is_rate_limited: boolean
  duration_ms: number
  created_at: string
}

export interface AdminOverview {
  total_users: number
  superadmin_count: number
  regular_user_count: number
  total_questions: number
  active_sessions: number
  finished_sessions: number
  range: TrafficRange
  generated_at: string
  traffic_summary: TrafficSummary
  traffic_series: TrafficBucket[]
  top_users: UserTrafficEntry[]
  top_ips: IPTrafficEntry[]
  recent_alerts: TrafficAlertEntry[]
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
  active_package_id?: string | null
  active_package_title?: string | null
  updated_at?: string
}

export interface UpdateSKDConfigPayload {
  formation: string
  duration_minutes: number
  twk_count: number
  twk_pg: number
  tiu_count: number
  tiu_pg: number
  tkp_count: number
  tkp_pg: number
  active_package_id: string | null
}

export interface PassingGrades {
  twk: number
  tiu: number
  tkp: number
}

export interface SessionSummary {
  id: string
  package_id?: string | null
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

export interface LeaderboardPackageOption {
  id: string
  title: string
  participant_count: number
  is_active_tryout: boolean
}

export type SubtestCategory = 'TWK' | 'TIU' | 'TKP'

export interface LeaderboardResponse {
  mode: 'tryout_skd' | 'practice'
  package_id?: string | null
  category?: SubtestCategory | null
  entries: LeaderboardEntry[]
  my_best: LeaderboardEntry | null
  packages?: LeaderboardPackageOption[]
}

export interface ApiErrorDetail {
  code: string
  message: string
}

export interface ApiEnvelope<T> {
  success: boolean
  message: string
  data?: T
  error?: ApiErrorDetail
}

export class ApiError extends Error {
  status: number
  code: string
  constructor(status: number, message: string, code = 'API_ERROR') {
    super(message)
    this.status = status
    this.code = code
  }
}

const API_BASE = (import.meta.env.VITE_API_BASE_URL ?? '').replace(/\/$/, '')

export function resolveAssetUrl(url: string | null | undefined): string {
  if (!url) return ''
  if (url.startsWith('http://') || url.startsWith('https://')) return url
  if (url.startsWith('/') && API_BASE) return `${API_BASE}${url}`
  return url
}

async function request<T>(path: string, init: RequestInit = {}, timeoutMs = 8000): Promise<T> {
  const controller = new AbortController()
  const timer = window.setTimeout(() => controller.abort(), timeoutMs)
  try {
    const headers = new Headers(init.headers)
    headers.set('Accept', 'application/json')
    if (init.body && !(init.body instanceof FormData) && !headers.has('Content-Type')) {
      headers.set('Content-Type', 'application/json')
    }

    const res = await fetch(`${API_BASE}${path}`, {
      ...init,
      headers,
      credentials: 'include',
      signal: controller.signal,
    })

    const body = (await res.json().catch(() => ({}))) as Partial<ApiEnvelope<T>> & {
      error?: ApiErrorDetail | string
    }

    if (!res.ok || body.success === false) {
      if (
        res.status === 401 &&
        path !== '/api/auth/login' &&
        path !== '/api/auth/register' &&
        path !== '/api/auth/me' &&
        typeof window !== 'undefined'
      ) {
        window.dispatchEvent(new Event('tes-casn:unauthorized'))
      }
      const errObj = typeof body.error === 'object' && body.error !== null ? body.error : undefined
      const msg =
        errObj?.message ||
        (typeof body.error === 'string' ? body.error : '') ||
        (typeof body.message === 'string' ? body.message : '') ||
        `Terjadi kesalahan (HTTP ${res.status})`
      const code = errObj?.code || `HTTP_${res.status}`
      throw new ApiError(res.status, msg, code)
    }

    if ('data' in body && body.data !== undefined) {
      return body.data as T
    }
    return body as T
  } finally {
    window.clearTimeout(timer)
  }
}

export const api = {
  health: () => request<HealthResponse>('/api/health'),
  skdConfig: () => request<SKDConfig>('/api/skd-config'),

  me: () => request<{ user: User }>('/api/auth/me'),
  completeOnboarding: () =>
    request<{ onboarding_completed_at: string }>('/api/auth/onboarding/complete', { method: 'POST' }),
  register: (payload: { name: string; email: string; password: string }) =>
    request<{ user: User }>('/api/auth/register', { method: 'POST', body: JSON.stringify(payload) }),
  login: (payload: { email: string; password: string }) =>
    request<{ user: User }>('/api/auth/login', { method: 'POST', body: JSON.stringify(payload) }),
  logout: () => request<{ status: string }>('/api/auth/logout', { method: 'POST' }),

  listApprovedPackages: () => request<{ packages: PublicQuestionPackage[] }>('/api/packages'),

  createSession: (payload: {
    mode: 'tryout_skd' | 'practice'
    package_id?: string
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
  saveAnswersBatch: (
    sessionId: string,
    answers: Array<{ question_id: string; selected_key: string | null; is_flagged: boolean }>,
  ) =>
    request<{ status: string; count: number }>(
      `/api/sessions/${encodeURIComponent(sessionId)}/answers`,
      { method: 'PUT', body: JSON.stringify({ answers }) },
    ),
  submitSession: (id: string) =>
    request<SessionSummary>(`/api/sessions/${encodeURIComponent(id)}/submit`, { method: 'POST' }),

  leaderboard: (
    mode: 'tryout_skd' | 'practice' = 'tryout_skd',
    limit = 20,
    packageId?: string,
    category?: SubtestCategory,
  ) => {
    const qs = new URLSearchParams({ mode, limit: String(limit) })
    if (mode === 'tryout_skd' && packageId) {
      qs.set('package_id', packageId)
    }
    if (mode === 'practice' && category) {
      qs.set('category', category)
    }
    return request<LeaderboardResponse>(`/api/leaderboard?${qs.toString()}`)
  },

  adminOverview: (range: TrafficRange = '24h') =>
    request<AdminOverview>(`/api/admin/overview?range=${encodeURIComponent(range)}`),
  adminListUsers: () => request<{ users: AdminUser[] }>('/api/admin/users'),
  adminCreateUser: (payload: { name: string; email: string; role: UserRole; password: string }) =>
    request<{ user: AdminUser }>('/api/admin/users', { method: 'POST', body: JSON.stringify(payload) }),
  adminUpdateUser: (
    id: string,
    payload: { name: string; email: string; role: UserRole; password?: string },
  ) =>
    request<{ user: AdminUser }>(`/api/admin/users/${encodeURIComponent(id)}`, {
      method: 'PATCH',
      body: JSON.stringify(payload),
    }),
  adminDeleteUser: (id: string) =>
    request<{ id: string }>(`/api/admin/users/${encodeURIComponent(id)}`, { method: 'DELETE' }),
  adminGetSKDConfig: () => request<SKDConfig>('/api/admin/skd-config'),
  adminUpdateSKDConfig: (payload: UpdateSKDConfigPayload) =>
    request<SKDConfig>('/api/admin/skd-config', {
      method: 'PUT',
      body: JSON.stringify(payload),
    }),

  adminListQuestions: (params: AdminQuestionsParams = {}) => {
    const qs = new URLSearchParams()
    if (params.category) qs.set('category', params.category)
    if (params.difficulty) qs.set('difficulty', params.difficulty)
    if (params.is_active) qs.set('is_active', params.is_active)
    if (params.user_id) qs.set('user_id', params.user_id)
    if (params.search) qs.set('search', params.search)
    if (params.limit !== undefined) qs.set('limit', String(params.limit))
    if (typeof params.offset === 'number') qs.set('offset', String(params.offset))
    const query = qs.toString()
    return request<AdminQuestionsResponse>(`/api/admin/questions${query ? `?${query}` : ''}`)
  },
  adminCreateQuestion: (payload: AdminQuestionPayload) =>
    request<{ question: AdminQuestion }>('/api/admin/questions', {
      method: 'POST',
      body: JSON.stringify(payload),
    }),
  adminUpdateQuestion: (id: string, payload: Omit<AdminQuestionPayload, 'id'>) =>
    request<{ question: AdminQuestion }>(`/api/admin/questions/${encodeURIComponent(id)}`, {
      method: 'PUT',
      body: JSON.stringify(payload),
    }),
  adminSetQuestionStatus: (id: string, status: QuestionStatus, reviewNote?: string | null) =>
    request<{ question: AdminQuestion }>(`/api/admin/questions/${encodeURIComponent(id)}/status`, {
      method: 'PATCH',
      body: JSON.stringify({
        is_active: status,
        ...(reviewNote !== undefined ? { review_note: reviewNote } : {}),
      }),
    }),
  adminDeleteQuestion: (id: string) =>
    request<{ id: string }>(`/api/admin/questions/${encodeURIComponent(id)}`, { method: 'DELETE' }),
  adminUploadQuestionImage: (file: File) => {
    const fd = new FormData()
    fd.append('image', file)
    return request<{ image_url: string }>(
      '/api/admin/questions/upload-image',
      { method: 'POST', body: fd },
      20000,
    )
  },
  adminBulkSetQuestionsStatus: (ids: string[], status: QuestionStatus, reviewNote?: string | null) =>
    request<{ affected: number }>('/api/admin/questions/bulk-status', {
      method: 'POST',
      body: JSON.stringify({
        ids,
        is_active: status,
        ...(reviewNote !== undefined ? { review_note: reviewNote } : {}),
      }),
    }),
  adminBulkDeleteQuestions: (ids: string[]) =>
    request<{ affected: number }>('/api/admin/questions/bulk-delete', {
      method: 'POST',
      body: JSON.stringify({ ids }),
    }),

  adminListPackages: (params: QuestionPackagesParams = {}) => {
    const qs = new URLSearchParams()
    if (params.user_id) qs.set('user_id', params.user_id)
    if (params.is_active) qs.set('is_active', params.is_active)
    if (params.search) qs.set('search', params.search)
    if (params.limit !== undefined) qs.set('limit', String(params.limit))
    if (typeof params.offset === 'number') qs.set('offset', String(params.offset))
    const query = qs.toString()
    return request<QuestionPackagesResponse>(`/api/admin/packages${query ? `?${query}` : ''}`)
  },
  adminListPackagePool: () => request<PackagePoolResponse>('/api/admin/packages/pool'),
  adminCreatePackage: (payload: QuestionPackagePayload) =>
    request<{ package: QuestionPackage }>('/api/admin/packages', {
      method: 'POST',
      body: JSON.stringify(payload),
    }),
  adminUpdatePackage: (id: string, payload: QuestionPackagePayload) =>
    request<{ package: QuestionPackage }>(`/api/admin/packages/${encodeURIComponent(id)}`, {
      method: 'PUT',
      body: JSON.stringify(payload),
    }),
  adminSetPackageStatus: (id: string, status: QuestionStatus, reviewNote?: string | null) =>
    request<{ package: QuestionPackage }>(`/api/admin/packages/${encodeURIComponent(id)}/status`, {
      method: 'PATCH',
      body: JSON.stringify({
        is_active: status,
        ...(reviewNote !== undefined ? { review_note: reviewNote } : {}),
      }),
    }),
  adminBulkSetPackagesStatus: (ids: string[], status: QuestionStatus, reviewNote?: string | null) =>
    request<{ affected: number }>('/api/admin/packages/bulk-status', {
      method: 'POST',
      body: JSON.stringify({
        ids,
        is_active: status,
        ...(reviewNote !== undefined ? { review_note: reviewNote } : {}),
      }),
    }),
  adminBulkDeletePackages: (ids: string[]) =>
    request<{ affected: number }>('/api/admin/packages/bulk-delete', {
      method: 'POST',
      body: JSON.stringify({ ids }),
    }),
}
