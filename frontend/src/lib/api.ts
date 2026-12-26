export interface HealthResponse {
  status: string
  service: string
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
  formation: string
  duration_minutes: number
  total_questions: number
  total_max_score: number
  subtests: SubtestConfig[]
}

const API_BASE = (import.meta.env.VITE_API_BASE_URL ?? '').replace(/\/$/, '')

async function fetchJSON<T>(path: string, timeoutMs = 5000): Promise<T> {
  const controller = new AbortController()
  const timer = window.setTimeout(() => controller.abort(), timeoutMs)

  try {
    const res = await fetch(`${API_BASE}${path}`, {
      signal: controller.signal,
      headers: { Accept: 'application/json' },
    })
    if (!res.ok) {
      throw new Error(`HTTP ${res.status}`)
    }
    return (await res.json()) as T
  } finally {
    window.clearTimeout(timer)
  }
}

export function getHealth(): Promise<HealthResponse> {
  return fetchJSON<HealthResponse>('/api/health')
}

export function getSKDConfig(): Promise<SKDConfig> {
  return fetchJSON<SKDConfig>('/api/skd-config')
}
