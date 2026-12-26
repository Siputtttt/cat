<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import { Activity, AlertTriangle, Globe, RefreshCw, Search, ShieldAlert, Timer, UserCheck, Users } from '@lucide/vue'
import {
  api,
  ApiError,
  type AdminOverview,
  type IPTrafficEntry,
  type TrafficAlertEntry,
  type TrafficRange,
  type UserRole,
  type UserTrafficEntry,
} from '../../../lib/api'
import { alertError, toastSuccess } from '../../../lib/alert'

type SortKey = 'requests' | 'recent' | 'errors'
type ActivityTab = 'users' | 'alerts' | 'ips'

const RANGE_OPTIONS: { value: TrafficRange; label: string }[] = [
  { value: '1h', label: '1 Jam' },
  { value: '24h', label: '24 Jam' },
  { value: '7d', label: '7 Hari' },
]

const ROLE_FILTERS: { value: 'all' | UserRole; label: string }[] = [
  { value: 'all', label: 'Semua Role' },
  { value: 'user', label: 'User' },
  { value: 'admin', label: 'Admin' },
  { value: 'superadmin', label: 'Super Admin' },
]

const selectedRange = ref<TrafficRange>('24h')
const activeTab = ref<ActivityTab>('users')
const searchQuery = ref('')
const roleFilter = ref<'all' | UserRole>('all')
const sortBy = ref<SortKey>('requests')

const overview = ref<AdminOverview | null>(null)
const loading = ref(true)
const refreshing = ref(false)
const errorMsg = ref('')

const numberFmt = new Intl.NumberFormat('id-ID')
const timeFmt = new Intl.DateTimeFormat('id-ID', {
  timeZone: 'Asia/Jakarta',
  day: '2-digit',
  month: 'short',
  hour: '2-digit',
  minute: '2-digit',
})

async function fetchActivity(isRefresh = false) {
  if (isRefresh) {
    refreshing.value = true
  } else {
    loading.value = true
  }
  errorMsg.value = ''
  try {
    overview.value = await api.adminOverview(selectedRange.value)
    if (isRefresh) {
      toastSuccess('Data diperbarui', 'Aktivitas pengguna terbaru berhasil dimuat.')
    }
  } catch (err) {
    errorMsg.value = err instanceof ApiError ? err.message : 'Gagal memuat aktivitas pengguna.'
    alertError('Gagal Memuat Aktivitas', errorMsg.value)
  } finally {
    loading.value = false
    refreshing.value = false
  }
}

function selectRange(next: TrafficRange) {
  if (selectedRange.value === next) return
  selectedRange.value = next
  fetchActivity(Boolean(overview.value))
}

const filteredUsers = computed<UserTrafficEntry[]>(() => {
  const list = overview.value?.top_users ?? []
  const q = searchQuery.value.trim().toLowerCase()

  const matched = list.filter((u) => {
    if (roleFilter.value !== 'all' && u.user_role !== roleFilter.value) {
      return false
    }
    if (!q) return true
    return (
      u.user_name.toLowerCase().includes(q) ||
      u.user_email.toLowerCase().includes(q) ||
      u.last_path.toLowerCase().includes(q)
    )
  })

  return [...matched].sort((a, b) => {
    if (sortBy.value === 'recent') {
      return new Date(b.last_seen_at).getTime() - new Date(a.last_seen_at).getTime()
    }
    if (sortBy.value === 'errors') {
      return b.error_count - a.error_count || b.request_count - a.request_count
    }
    return b.request_count - a.request_count
  })
})

const filteredAlerts = computed<TrafficAlertEntry[]>(() => {
  const list = overview.value?.recent_alerts ?? []
  const q = searchQuery.value.trim().toLowerCase()
  if (!q) return list
  return list.filter(
    (al) =>
      al.ip_address.toLowerCase().includes(q) ||
      (al.user_name ?? '').toLowerCase().includes(q) ||
      al.path.toLowerCase().includes(q),
  )
})

const filteredIPs = computed<IPTrafficEntry[]>(() => {
  const list = overview.value?.top_ips ?? []
  const q = searchQuery.value.trim().toLowerCase()
  if (!q) return list
  return list.filter(
    (ip) => ip.ip_address.toLowerCase().includes(q) || ip.top_path.toLowerCase().includes(q),
  )
})

const lastUpdatedLabel = computed(() => {
  if (!overview.value?.generated_at) return ''
  return formatTime(overview.value.generated_at)
})

function formatNumber(val: number): string {
  return numberFmt.format(val)
}

function formatTime(iso: string): string {
  const d = new Date(iso)
  if (Number.isNaN(d.getTime())) return '-'
  return timeFmt.format(d)
}

function formatRelative(iso: string): string {
  const d = new Date(iso)
  if (Number.isNaN(d.getTime())) return '-'
  const diffSec = Math.max(0, Math.floor((Date.now() - d.getTime()) / 1000))
  if (diffSec < 60) return `${diffSec} dtk lalu`
  const diffMin = Math.floor(diffSec / 60)
  if (diffMin < 60) return `${diffMin} mnt lalu`
  const diffHour = Math.floor(diffMin / 60)
  if (diffHour < 24) return `${diffHour} jam lalu`
  return `${Math.floor(diffHour / 24)} hr lalu`
}

function initials(name: string): string {
  return name
    .trim()
    .split(/\s+/)
    .slice(0, 2)
    .map((p) => p[0]?.toUpperCase() ?? '')
    .join('') || 'U'
}

function roleLabel(role: UserRole): string {
  if (role === 'superadmin') return 'Super Admin'
  if (role === 'admin') return 'Admin'
  return 'User'
}

function alertReason(alert: TrafficAlertEntry): string {
  if (alert.is_rate_limited || alert.status_code === 429) return 'Rate Limit'
  if (alert.status_code === 403) return 'Akses Ditolak'
  if (alert.status_code === 401 && alert.path === '/api/auth/login') return 'Login Gagal'
  if (alert.status_code === 401) return 'Tanpa Sesi'
  if (alert.status_code >= 500) return 'Error Server'
  return `HTTP ${alert.status_code}`
}

function alertBadgeClass(alert: TrafficAlertEntry): string {
  if (alert.is_rate_limited || alert.status_code === 429 || alert.status_code >= 500) return 'tone-danger'
  if (alert.status_code === 401 || alert.status_code === 403) return 'tone-warn'
  return 'tone-neutral'
}

function riskLabel(level: IPTrafficEntry['risk_level']): string {
  if (level === 'high') return 'Risiko Tinggi'
  if (level === 'medium') return 'Mencurigakan'
  return 'Normal'
}

function riskBadgeClass(level: IPTrafficEntry['risk_level']): string {
  if (level === 'high') return 'tone-danger'
  if (level === 'medium') return 'tone-warn'
  return 'tone-neutral'
}

onMounted(() => fetchActivity(false))
</script>

<template>
  <section class="activity-page" aria-label="Aktivitas pengguna">
    <div class="page-header">
      <div class="header-copy">
        <h2>Aktivitas Pengguna</h2>
        <p>
          Pantau siapa saja yang sedang aktif, sesi ujian berjalan, riwayat endpoint terakhir, dan kejadian anomali.
          <span v-if="lastUpdatedLabel" class="updated-at tabular-nums">
            Diperbarui {{ lastUpdatedLabel }} WIB
          </span>
        </p>
      </div>

      <div class="header-actions">
        <div class="range-group" role="group" aria-label="Rentang waktu aktivitas">
          <button
            v-for="opt in RANGE_OPTIONS"
            :key="opt.value"
            type="button"
            class="range-btn"
            :class="{ active: selectedRange === opt.value }"
            @click="selectRange(opt.value)"
          >
            {{ opt.label }}
          </button>
        </div>

        <button
          type="button"
          class="secondary-btn with-icon"
          :disabled="loading || refreshing"
          @click="fetchActivity(true)"
        >
          <RefreshCw :size="15" :stroke-width="2" :class="{ 'icon-spin': refreshing }" aria-hidden="true" />
          <span>{{ refreshing ? 'Memuat...' : 'Muat Ulang' }}</span>
        </button>
      </div>
    </div>

    <div v-if="errorMsg" class="alert-box" role="alert">
      <span>{{ errorMsg }}</span>
      <button type="button" class="retry-btn" @click="fetchActivity(false)">Coba Lagi</button>
    </div>

    <div v-else-if="loading" class="state-box">
      Memuat data aktivitas pengguna...
    </div>

    <template v-else-if="overview">
      <div class="kpi-grid">
        <article class="kpi-card">
          <div class="kpi-top">
            <span class="kpi-label">User Aktif</span>
            <span class="kpi-icon"><Users :size="15" :stroke-width="2" aria-hidden="true" /></span>
          </div>
          <strong class="kpi-value tabular-nums">{{ formatNumber(overview.traffic_summary.active_users) }}</strong>
          <span class="kpi-hint tabular-nums">dari {{ formatNumber(overview.total_users) }} akun terdaftar</span>
        </article>

        <article class="kpi-card">
          <div class="kpi-top">
            <span class="kpi-label">Sesi Ujian Aktif</span>
            <span class="kpi-icon"><Timer :size="15" :stroke-width="2" aria-hidden="true" /></span>
          </div>
          <strong class="kpi-value tabular-nums">{{ formatNumber(overview.active_sessions) }}</strong>
          <span class="kpi-hint tabular-nums">{{ formatNumber(overview.finished_sessions) }} sesi telah selesai</span>
        </article>

        <article class="kpi-card">
          <div class="kpi-top">
            <span class="kpi-label">Total Aktivitas API</span>
            <span class="kpi-icon"><Activity :size="15" :stroke-width="2" aria-hidden="true" /></span>
          </div>
          <strong class="kpi-value tabular-nums">{{ formatNumber(overview.traffic_summary.total_requests) }}</strong>
          <span class="kpi-hint tabular-nums">
            {{ formatNumber(overview.traffic_summary.unique_ips) }} IP unik · rata-rata {{ formatNumber(overview.traffic_summary.avg_duration_ms) }} ms
          </span>
        </article>

        <article class="kpi-card" :class="{ 'kpi-warn': overview.recent_alerts.length > 0 }">
          <div class="kpi-top">
            <span class="kpi-label">Kejadian Perlu Perhatian</span>
            <span class="kpi-icon warn"><ShieldAlert :size="15" :stroke-width="2" aria-hidden="true" /></span>
          </div>
          <strong class="kpi-value tabular-nums">{{ formatNumber(overview.recent_alerts.length) }}</strong>
          <span class="kpi-hint tabular-nums">
            {{ overview.traffic_summary.failed_logins }} login gagal · {{ overview.traffic_summary.rate_limited_requests }} rate limit
          </span>
        </article>
      </div>

      <section class="panel-card">
        <div class="toolbar">
          <div class="tabs" role="tablist" aria-label="Kategori log aktivitas">
            <button
              type="button"
              role="tab"
              :aria-selected="activeTab === 'users'"
              class="tab-btn"
              :class="{ active: activeTab === 'users' }"
              @click="activeTab = 'users'"
            >
              <UserCheck :size="14" :stroke-width="2" aria-hidden="true" />
              <span>Pengguna Aktif</span>
              <span class="tab-count tabular-nums">{{ overview.top_users.length }}</span>
            </button>
            <button
              type="button"
              role="tab"
              :aria-selected="activeTab === 'alerts'"
              class="tab-btn"
              :class="{ active: activeTab === 'alerts' }"
              @click="activeTab = 'alerts'"
            >
              <AlertTriangle :size="14" :stroke-width="2" aria-hidden="true" />
              <span>Log Peringatan</span>
              <span class="tab-count tabular-nums">{{ overview.recent_alerts.length }}</span>
            </button>
            <button
              type="button"
              role="tab"
              :aria-selected="activeTab === 'ips'"
              class="tab-btn"
              :class="{ active: activeTab === 'ips' }"
              @click="activeTab = 'ips'"
            >
              <Globe :size="14" :stroke-width="2" aria-hidden="true" />
              <span>Aktivitas IP</span>
              <span class="tab-count tabular-nums">{{ overview.top_ips.length }}</span>
            </button>
          </div>

          <div class="controls">
            <div class="search-wrap">
              <Search :size="15" :stroke-width="2" class="search-icon" aria-hidden="true" />
              <input
                v-model="searchQuery"
                type="search"
                class="search-input"
                placeholder="Cari nama, email, IP, atau path..."
                aria-label="Cari aktivitas"
              />
            </div>

            <select
              v-if="activeTab === 'users'"
              v-model="roleFilter"
              class="select-input"
              aria-label="Filter role pengguna"
            >
              <option v-for="opt in ROLE_FILTERS" :key="opt.value" :value="opt.value">
                {{ opt.label }}
              </option>
            </select>

            <select
              v-if="activeTab === 'users'"
              v-model="sortBy"
              class="select-input"
              aria-label="Urutkan aktivitas pengguna"
            >
              <option value="requests">Request Terbanyak</option>
              <option value="recent">Terbaru Aktif</option>
              <option value="errors">Error Terbanyak</option>
            </select>
          </div>
        </div>

        <!-- Tab: Pengguna Aktif -->
        <template v-if="activeTab === 'users'">
          <div v-if="filteredUsers.length === 0" class="empty-inline">
            {{
              overview.top_users.length === 0
                ? 'Belum ada aktivitas pengguna terautentikasi pada rentang waktu ini.'
                : 'Tidak ada pengguna yang cocok dengan pencarian atau filter.'
            }}
          </div>
          <div v-else class="table-wrap">
            <table>
              <thead>
                <tr>
                  <th>Pengguna</th>
                  <th>Role</th>
                  <th class="num">Request</th>
                  <th class="num">IP Unik</th>
                  <th class="num">Error</th>
                  <th>Endpoint Terakhir</th>
                  <th>Terakhir Aktif</th>
                </tr>
              </thead>
              <tbody>
                <tr v-for="u in filteredUsers" :key="u.user_id">
                  <td>
                    <div class="user-cell">
                      <span class="avatar" aria-hidden="true">{{ initials(u.user_name) }}</span>
                      <div class="user-text">
                        <strong>{{ u.user_name }}</strong>
                        <span>{{ u.user_email }}</span>
                      </div>
                    </div>
                  </td>
                  <td>
                    <span class="badge" :class="u.user_role === 'user' ? 'tone-neutral' : 'tone-accent'">
                      {{ roleLabel(u.user_role) }}
                    </span>
                  </td>
                  <td class="num tabular-nums strong">{{ formatNumber(u.request_count) }}</td>
                  <td class="num tabular-nums muted">{{ formatNumber(u.unique_ips) }}</td>
                  <td class="num tabular-nums" :class="{ 'txt-warn': u.error_count > 0 }">
                    {{ formatNumber(u.error_count) }}
                  </td>
                  <td class="mono path-cell" :title="u.last_path">{{ u.last_path }}</td>
                  <td class="nowrap">
                    <div class="time-cell tabular-nums">
                      <strong>{{ formatRelative(u.last_seen_at) }}</strong>
                      <span>{{ formatTime(u.last_seen_at) }}</span>
                    </div>
                  </td>
                </tr>
              </tbody>
            </table>
          </div>
        </template>

        <!-- Tab: Log Peringatan -->
        <template v-else-if="activeTab === 'alerts'">
          <div v-if="filteredAlerts.length === 0" class="empty-inline">
            {{
              overview.recent_alerts.length === 0
                ? 'Aman — tidak ada log 401, 403, 429, atau 5xx pada rentang waktu ini.'
                : 'Tidak ada log peringatan yang cocok dengan pencarian.'
            }}
          </div>
          <div v-else class="table-wrap">
            <table>
              <thead>
                <tr>
                  <th>Waktu</th>
                  <th>Status</th>
                  <th>Endpoint</th>
                  <th>Pengguna / IP</th>
                  <th class="num">Durasi</th>
                </tr>
              </thead>
              <tbody>
                <tr v-for="al in filteredAlerts" :key="al.id">
                  <td class="nowrap">
                    <div class="time-cell tabular-nums">
                      <strong>{{ formatRelative(al.created_at) }}</strong>
                      <span>{{ formatTime(al.created_at) }}</span>
                    </div>
                  </td>
                  <td>
                    <span class="badge tabular-nums" :class="alertBadgeClass(al)">
                      {{ al.status_code }} · {{ alertReason(al) }}
                    </span>
                  </td>
                  <td class="mono path-cell" :title="`${al.method} ${al.path}`">
                    <span class="method">{{ al.method }}</span> {{ al.path }}
                  </td>
                  <td>
                    <div class="user-text">
                      <strong>{{ al.user_name || 'Anonim' }}</strong>
                      <span class="mono tabular-nums">{{ al.ip_address }}</span>
                    </div>
                  </td>
                  <td class="num tabular-nums muted">{{ formatNumber(al.duration_ms) }} ms</td>
                </tr>
              </tbody>
            </table>
          </div>
        </template>

        <!-- Tab: Aktivitas IP -->
        <template v-else>
          <div v-if="filteredIPs.length === 0" class="empty-inline">
            {{
              overview.top_ips.length === 0
                ? 'Belum ada aktivitas IP tercatat pada rentang waktu ini.'
                : 'Tidak ada alamat IP yang cocok dengan pencarian.'
            }}
          </div>
          <div v-else class="table-wrap">
            <table>
              <thead>
                <tr>
                  <th>Alamat IP</th>
                  <th>Status</th>
                  <th class="num">Request</th>
                  <th class="num">429</th>
                  <th class="num">401 Login</th>
                  <th class="num">403</th>
                  <th class="num">User</th>
                  <th>Path Terbanyak</th>
                  <th>Terakhir Aktif</th>
                </tr>
              </thead>
              <tbody>
                <tr v-for="row in filteredIPs" :key="row.ip_address">
                  <td class="mono tabular-nums strong">{{ row.ip_address }}</td>
                  <td>
                    <span class="badge" :class="riskBadgeClass(row.risk_level)">
                      {{ riskLabel(row.risk_level) }}
                    </span>
                  </td>
                  <td class="num tabular-nums strong">{{ formatNumber(row.request_count) }}</td>
                  <td class="num tabular-nums" :class="{ 'txt-danger': row.rate_limited_count > 0 }">
                    {{ formatNumber(row.rate_limited_count) }}
                  </td>
                  <td class="num tabular-nums" :class="{ 'txt-warn': row.failed_login_count > 0 }">
                    {{ formatNumber(row.failed_login_count) }}
                  </td>
                  <td class="num tabular-nums" :class="{ 'txt-warn': row.forbidden_count > 0 }">
                    {{ formatNumber(row.forbidden_count) }}
                  </td>
                  <td class="num tabular-nums muted">{{ formatNumber(row.unique_users) }}</td>
                  <td class="mono path-cell" :title="row.top_path">{{ row.top_path }}</td>
                  <td class="tabular-nums muted nowrap">{{ formatTime(row.last_seen_at) }}</td>
                </tr>
              </tbody>
            </table>
          </div>
        </template>
      </section>
    </template>
  </section>
</template>

<style scoped>
.activity-page {
  display: flex;
  flex-direction: column;
  gap: 16px;
}

.page-header {
  display: flex;
  align-items: flex-start;
  justify-content: space-between;
  gap: 12px;
  flex-wrap: wrap;
}

.header-copy h2 {
  margin: 0;
  font-size: 1.15rem;
  font-weight: 700;
  letter-spacing: -0.02em;
}

.header-copy p {
  margin: 4px 0 0;
  font-size: 0.84rem;
  color: var(--text-muted);
}

.updated-at {
  margin-left: 6px;
  font-size: 0.78rem;
}

.header-actions {
  display: flex;
  align-items: center;
  gap: 8px;
  flex-wrap: wrap;
}

.range-group {
  display: inline-flex;
  padding: 3px;
  gap: 2px;
  border-radius: var(--radius-sm);
  border: 1px solid var(--border);
  background: var(--surface);
}

.range-btn {
  min-height: 30px;
  padding: 0 10px;
  border: none;
  border-radius: 6px;
  background: transparent;
  font-size: 0.78rem;
  font-weight: 600;
  color: var(--text-muted);
  transition: background-color 150ms ease, color 150ms ease;
}

.range-btn:hover {
  color: var(--text);
}

.range-btn.active {
  background: var(--accent-soft);
  color: var(--accent);
}

.secondary-btn {
  min-height: 36px;
  padding: 0 12px;
  border-radius: var(--radius-sm);
  border: 1px solid var(--border);
  background: var(--surface);
  color: var(--text);
  font-size: 0.8rem;
  font-weight: 600;
  transition: background-color 150ms ease;
}

.secondary-btn:hover:not(:disabled) {
  background: var(--surface-muted);
}

.secondary-btn:disabled {
  opacity: 0.6;
  cursor: default;
}

.alert-box,
.state-box {
  padding: 14px 16px;
  border-radius: var(--radius-sm);
  border: 1px solid var(--border);
  background: var(--surface);
  font-size: 0.86rem;
  color: var(--text-muted);
}

.alert-box {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 12px;
  border-color: var(--status-danger);
  color: var(--status-danger);
}

.retry-btn {
  min-height: 32px;
  padding: 0 12px;
  border-radius: var(--radius-sm);
  border: 1px solid currentColor;
  background: transparent;
  font-size: 0.8rem;
  font-weight: 600;
}

.kpi-grid {
  display: grid;
  grid-template-columns: repeat(4, minmax(0, 1fr));
  gap: 10px;
}

.kpi-card {
  padding: 14px 16px;
  border-radius: var(--radius-sm);
  border: 1px solid var(--border);
  background: var(--surface);
  display: flex;
  flex-direction: column;
  gap: 4px;
}

.kpi-card.kpi-warn {
  border-color: color-mix(in srgb, var(--status-flagged) 45%, var(--border));
}

.kpi-label {
  font-size: 0.76rem;
  font-weight: 600;
  color: var(--text-muted);
}

.kpi-value {
  font-size: 1.45rem;
  line-height: 1.2;
  font-weight: 700;
  letter-spacing: -0.02em;
}

.kpi-warn .kpi-value {
  color: var(--status-flagged);
}

.kpi-hint {
  font-size: 0.74rem;
  color: var(--text-muted);
}

.panel-card {
  padding: 16px;
  border-radius: var(--radius-sm);
  border: 1px solid var(--border);
  background: var(--surface);
  display: flex;
  flex-direction: column;
  gap: 14px;
  min-width: 0;
}

.toolbar {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 12px;
  flex-wrap: wrap;
}

.tabs {
  display: inline-flex;
  align-items: center;
  gap: 8px;
  max-width: 100%;
  overflow-x: auto;
  scrollbar-width: none;
  padding: 2px 0;
}

.tabs::-webkit-scrollbar {
  display: none;
}

.tab-btn {
  display: inline-flex;
  align-items: center;
  gap: 7px;
  min-height: 36px;
  padding: 0 14px;
  border: 1px solid var(--border);
  border-radius: var(--radius-pill);
  background: var(--surface);
  color: var(--text-muted);
  font-size: 0.8rem;
  font-weight: 500;
  white-space: nowrap;
  transition: background-color 160ms ease, border-color 160ms ease, color 160ms ease, box-shadow 160ms ease;
}

.tab-btn:hover {
  color: var(--text);
  background: var(--surface-muted);
  border-color: color-mix(in srgb, var(--text-muted) 30%, var(--border));
}

.tab-btn.active {
  background: var(--accent);
  border-color: var(--accent);
  color: #ffffff;
  font-weight: 600;
  box-shadow: 0 2px 8px color-mix(in srgb, var(--accent) 28%, transparent);
}

[data-theme='dark'] .tab-btn.active {
  color: #0b1120;
}

.tab-count {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  min-width: 20px;
  height: 20px;
  padding: 0 6px;
  border-radius: var(--radius-pill);
  font-size: 0.7rem;
  font-weight: 600;
  line-height: 1;
  background: var(--surface-muted);
  color: var(--text-muted);
}

.tab-btn.active .tab-count {
  background: rgba(255, 255, 255, 0.24);
  color: #ffffff;
}

[data-theme='dark'] .tab-btn.active .tab-count {
  background: rgba(11, 17, 32, 0.18);
  color: #0b1120;
}

.controls {
  display: flex;
  align-items: center;
  gap: 8px;
  flex-wrap: wrap;
  flex: 1;
  justify-content: flex-end;
}

.search-input,
.select-input {
  min-height: 36px;
  padding: 0 11px;
  border-radius: var(--radius-sm);
  border: 1px solid var(--border);
  background: var(--bg);
  color: var(--text);
  font: inherit;
  font-size: 0.8rem;
}

.search-input {
  width: min(260px, 100%);
}

.search-input:focus-visible,
.select-input:focus-visible {
  outline: 2px solid var(--accent);
  outline-offset: 1px;
}

.empty-inline {
  padding: 28px 16px;
  border-radius: var(--radius-sm);
  background: var(--bg);
  color: var(--text-muted);
  font-size: 0.84rem;
  text-align: center;
}

.table-wrap {
  width: 100%;
  overflow-x: auto;
  border: 1px solid var(--border);
  border-radius: var(--radius-sm);
}

table {
  width: 100%;
  border-collapse: collapse;
  font-size: 0.8rem;
}

th,
td {
  padding: 10px 12px;
  text-align: left;
  border-bottom: 1px solid var(--border);
  vertical-align: middle;
}

th {
  font-size: 0.72rem;
  font-weight: 600;
  color: var(--text-muted);
  background: var(--bg);
  white-space: nowrap;
}

tbody tr:last-child td {
  border-bottom: none;
}

tbody tr:hover {
  background: var(--surface-muted);
}

.num {
  text-align: right;
  white-space: nowrap;
}

.strong {
  font-weight: 700;
}

.muted {
  color: var(--text-muted);
}

.nowrap {
  white-space: nowrap;
}

.with-icon {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  gap: 6px;
}

.kpi-top {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 8px;
}

.kpi-icon {
  width: 28px;
  height: 28px;
  border-radius: var(--radius-sm);
  background: var(--accent-soft);
  color: var(--accent);
  display: inline-flex;
  align-items: center;
  justify-content: center;
}

.kpi-icon.warn {
  background: color-mix(in srgb, var(--status-flagged) 14%, transparent);
  color: var(--status-flagged);
}

.search-wrap {
  position: relative;
  width: min(260px, 100%);
}

.search-icon {
  position: absolute;
  left: 11px;
  top: 50%;
  transform: translateY(-50%);
  color: var(--text-muted);
  pointer-events: none;
}

.search-wrap .search-input {
  width: 100%;
  padding-left: 34px;
}

.mono {
  font-family: var(--font-mono);
  font-size: 0.75rem;
}

.path-cell {
  max-width: 220px;
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
}

.method {
  font-weight: 700;
  color: var(--text-muted);
}

.txt-danger {
  color: var(--status-danger);
  font-weight: 700;
}

.txt-warn {
  color: var(--status-flagged);
  font-weight: 700;
}

.user-cell {
  display: flex;
  align-items: center;
  gap: 10px;
  min-width: 0;
}

.avatar {
  flex-shrink: 0;
  width: 30px;
  height: 30px;
  border-radius: 50%;
  background: var(--accent-soft);
  color: var(--accent);
  font-size: 0.72rem;
  font-weight: 700;
  display: inline-flex;
  align-items: center;
  justify-content: center;
}

.user-text,
.time-cell {
  display: flex;
  flex-direction: column;
  min-width: 0;
}

.user-text strong,
.time-cell strong {
  font-size: 0.8rem;
  line-height: 1.3;
}

.user-text span,
.time-cell span {
  font-size: 0.72rem;
  color: var(--text-muted);
}

.badge {
  display: inline-flex;
  align-items: center;
  padding: 2px 8px;
  border-radius: var(--radius-pill);
  font-size: 0.7rem;
  font-weight: 700;
  white-space: nowrap;
}

.tone-accent {
  background: var(--accent-soft);
  color: var(--accent);
}

.tone-neutral {
  background: var(--surface-muted);
  color: var(--text-muted);
}

.tone-warn {
  background: color-mix(in srgb, var(--status-flagged) 16%, transparent);
  color: var(--status-flagged);
}

.tone-danger {
  background: color-mix(in srgb, var(--status-danger) 14%, transparent);
  color: var(--status-danger);
}

@media (max-width: 960px) {
  .kpi-grid {
    grid-template-columns: repeat(2, minmax(0, 1fr));
  }
}

@media (max-width: 640px) {
  .controls {
    width: 100%;
    justify-content: stretch;
  }

  .search-input,
  .select-input {
    width: 100%;
  }
}

@media (max-width: 520px) {
  .kpi-grid {
    grid-template-columns: 1fr;
  }
}
</style>
