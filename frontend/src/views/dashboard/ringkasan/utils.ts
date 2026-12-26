import type { IPTrafficEntry, TrafficAlertEntry } from '../../../lib/api'

const numberFmt = new Intl.NumberFormat('id-ID')
const timeFmt = new Intl.DateTimeFormat('id-ID', {
  timeZone: 'Asia/Jakarta',
  day: '2-digit',
  month: 'short',
  hour: '2-digit',
  minute: '2-digit',
})

export function formatNumber(val: number): string {
  return numberFmt.format(val)
}

export function formatTime(iso: string): string {
  const d = new Date(iso)
  if (Number.isNaN(d.getTime())) return '-'
  return timeFmt.format(d)
}

export function riskLabel(level: IPTrafficEntry['risk_level']): string {
  if (level === 'high') return 'Spam / Risiko Tinggi'
  if (level === 'medium') return 'Mencurigakan'
  return 'Normal'
}

export function roleLabel(role: string): string {
  if (role === 'superadmin') return 'Super Admin'
  if (role === 'admin') return 'Admin'
  return 'User'
}

export function alertBadgeClass(alert: TrafficAlertEntry): string {
  if (alert.is_rate_limited || alert.status_code === 429 || alert.status_code >= 500) {
    return 'risk-high'
  }
  if (alert.status_code === 401 || alert.status_code === 403) {
    return 'risk-medium'
  }
  return 'risk-low'
}

export function alertReason(alert: TrafficAlertEntry): string {
  if (alert.is_rate_limited || alert.status_code === 429) return 'Rate Limit'
  if (alert.status_code === 403) return 'Akses Ditolak'
  if (alert.status_code === 401 && alert.path === '/api/auth/login') return 'Login Gagal'
  if (alert.status_code === 401) return 'Tanpa Sesi'
  if (alert.status_code >= 500) return 'Error Server'
  return `HTTP ${alert.status_code}`
}
