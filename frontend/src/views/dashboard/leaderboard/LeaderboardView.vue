<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import { RouterLink, useRoute } from 'vue-router'
import { api, ApiError, type LeaderboardPackageOption, type LeaderboardResponse } from '../../../lib/api'
import { currentUser } from '../../../lib/auth'
import { alertError } from '../../../lib/alert'

const route = useRoute()
const isDashboardContext = computed(() => route.path.startsWith('/dashboard'))

const mode = ref<'tryout_skd' | 'practice'>('tryout_skd')
const selectedPackageId = ref('')
const packageOptions = ref<LeaderboardPackageOption[]>([])
const initializedFilter = ref(false)
const data = ref<LeaderboardResponse | null>(null)
const loading = ref(true)
const errorMsg = ref('')

async function fetchLeaderboard(packageFilter?: string) {
  loading.value = true
  errorMsg.value = ''
  try {
    const pkgParam = mode.value === 'tryout_skd' ? (packageFilter ?? selectedPackageId.value) : undefined
    const res = await api.leaderboard(mode.value, 25, pkgParam || undefined)

    if (mode.value === 'tryout_skd') {
      packageOptions.value = res.packages ?? []
      // On first load, automatically scope to the active TO package so sessions don't mix.
      if (!initializedFilter.value) {
        initializedFilter.value = true
        const activePkg = packageOptions.value.find((p) => p.is_active_tryout)
        if (activePkg && !selectedPackageId.value) {
          selectedPackageId.value = activePkg.id
          data.value = await api.leaderboard('tryout_skd', 25, activePkg.id)
          return
        }
      }
    }
    data.value = res
  } catch (err) {
    errorMsg.value = err instanceof ApiError ? err.message : 'Gagal memuat papan peringkat.'
    alertError('Gagal Memuat Adu Skor', errorMsg.value)
  } finally {
    loading.value = false
  }
}

function switchMode(next: 'tryout_skd' | 'practice') {
  if (mode.value === next) return
  mode.value = next
  fetchLeaderboard()
}

function onPackageFilterChange(next: string) {
  selectedPackageId.value = next
  fetchLeaderboard(next)
}

const activeFilterLabel = computed(() => {
  if (mode.value !== 'tryout_skd') return ''
  if (selectedPackageId.value === 'random') return 'Tryout Acak (Tanpa Paket)'
  const found = packageOptions.value.find((p) => p.id === selectedPackageId.value)
  return found ? found.title : 'Semua Tryout SKD'
})

function formatDuration(secs: number): string {
  const m = Math.floor(secs / 60)
  const s = secs % 60
  return `${m}m ${String(s).padStart(2, '0')}d`
}

onMounted(fetchLeaderboard)
</script>

<template>
  <section class="page" :class="{ 'in-dashboard': isDashboardContext }">
    <RouterLink
      :to="isDashboardContext ? '/dashboard/latihan' : '/'"
      class="back-link"
    >
      <svg width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true">
        <path d="M19 12H5M11 18l-6-6 6-6" />
      </svg>
      {{ isDashboardContext ? 'Kembali ke Latihan' : 'Kembali ke Beranda' }}
    </RouterLink>

    <div class="header">
      <div>
        <component :is="isDashboardContext ? 'h2' : 'h1'" class="title">
          Papan Peringkat (Adu Skor)
        </component>
        <p>Menampilkan skor terbaik tiap peserta. Diurutkan dari kelulusan PG, total skor, lalu waktu tercepat.</p>
      </div>
      <RouterLink :to="currentUser ? '/dashboard/latihan' : '/register'" class="btn-primary">
        {{ currentUser ? 'Ikut Tryout Lagi' : 'Daftar & Ikut Bersaing' }}
      </RouterLink>
    </div>

    <div class="filters-row">
      <div class="tabs">
        <button type="button" :class="{ active: mode === 'tryout_skd' }" @click="switchMode('tryout_skd')">
          Tryout SKD
        </button>
        <button type="button" :class="{ active: mode === 'practice' }" @click="switchMode('practice')">
          Latihan per Subtes
        </button>
      </div>

      <label v-if="mode === 'tryout_skd' && packageOptions.length > 0" class="pkg-filter">
        <span class="sr-only">Filter paket tryout</span>
        <select
          :value="selectedPackageId"
          aria-label="Filter paket tryout"
          @change="onPackageFilterChange(($event.target as HTMLSelectElement).value)"
        >
          <option value="">Semua Tryout SKD</option>
          <option v-for="pkg in packageOptions" :key="pkg.id" :value="pkg.id">
            {{ pkg.title }}{{ pkg.is_active_tryout ? ' (Aktif)' : '' }} — {{ pkg.participant_count }} peserta
          </option>
          <option value="random">Tryout Acak (Tanpa Paket)</option>
        </select>
      </label>
    </div>

    <div v-if="errorMsg" class="alert" role="alert">{{ errorMsg }}</div>
    <div v-else-if="loading" class="empty">Memuat peringkat...</div>

    <template v-else-if="data">
      <div v-if="data.my_best" class="my-best tabular-nums">
        <span>Peringkat kamu saat ini: <strong>#{{ data.my_best.rank }}</strong></span>
        <span>Skor terbaik: <strong>{{ data.my_best.total_score }}</strong></span>
        <span>Waktu: <strong>{{ formatDuration(data.my_best.duration_seconds) }}</strong></span>
      </div>

      <div v-if="data.entries.length === 0" class="empty">
        <template v-if="mode === 'tryout_skd' && selectedPackageId">
          Belum ada peserta yang menyelesaikan <strong>{{ activeFilterLabel }}</strong>. Jadilah yang pertama!
        </template>
        <template v-else>
          Belum ada hasil yang masuk peringkat untuk mode ini. Jadilah yang pertama!
        </template>
      </div>

      <div v-else class="table-wrap">
        <table>
          <thead>
            <tr>
              <th>#</th>
              <th>Peserta</th>
              <th class="num">TWK</th>
              <th class="num">TIU</th>
              <th class="num">TKP</th>
              <th class="num">Total</th>
              <th class="num">Durasi</th>
              <th v-if="mode === 'tryout_skd'">Status</th>
            </tr>
          </thead>
          <tbody>
            <tr v-for="entry in data.entries" :key="entry.user_id" :class="{ me: entry.is_me }">
              <td class="rank tabular-nums">{{ entry.rank }}</td>
              <td class="name">
                {{ entry.user_name }}
                <span v-if="entry.is_me" class="me-tag">Kamu</span>
              </td>
              <td class="num tabular-nums">{{ entry.twk_score }}</td>
              <td class="num tabular-nums">{{ entry.tiu_score }}</td>
              <td class="num tabular-nums">{{ entry.tkp_score }}</td>
              <td class="num tabular-nums total">{{ entry.total_score }}</td>
              <td class="num tabular-nums muted">{{ formatDuration(entry.duration_seconds) }}</td>
              <td v-if="mode === 'tryout_skd'">
                <span class="badge" :class="entry.passed ? 'pass' : 'fail'">
                  {{ entry.passed ? 'Lulus PG' : 'Belum PG' }}
                </span>
              </td>
            </tr>
          </tbody>
        </table>
      </div>
    </template>
  </section>
</template>

<style scoped>
.page {
  padding: 28px 0 72px;
}

.page.in-dashboard {
  width: 100%;
  padding: 0 0 20px;
}

.page.in-dashboard .back-link {
  margin-bottom: 12px;
  padding: 5px 10px 5px 7px;
  font-size: 0.78rem;
}

.page.in-dashboard .header {
  gap: 12px;
  margin-bottom: 14px;
}

.back-link {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  margin-bottom: 18px;
  padding: 6px 12px 6px 8px;
  border-radius: var(--radius-pill);
  border: 1px solid var(--border);
  background: var(--surface);
  color: var(--text-muted);
  font-size: 0.84rem;
  font-weight: 500;
  text-decoration: none;
  transition: color 150ms ease, border-color 150ms ease, background-color 150ms ease;
}

.back-link:hover {
  color: var(--text);
  border-color: color-mix(in srgb, var(--text) 25%, var(--border));
  background: var(--surface-muted);
}

.header {
  display: flex;
  flex-wrap: wrap;
  justify-content: space-between;
  align-items: flex-end;
  gap: 16px;
  margin-bottom: 22px;
}

.title {
  margin: 0;
  font-size: 1.6rem;
  font-weight: 800;
  letter-spacing: -0.025em;
}

.page.in-dashboard .title {
  font-size: 1.15rem;
}

.page.in-dashboard .header p {
  margin-top: 3px;
  font-size: 0.84rem;
  max-width: none;
}

.page.in-dashboard .btn-primary {
  min-height: 36px;
  padding: 0 14px;
  font-size: 0.825rem;
}

.page.in-dashboard .filters-row {
  margin-bottom: 12px;
}

.page.in-dashboard .tabs {
  gap: 6px;
  margin-bottom: 0;
}

.filters-row {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 12px;
  flex-wrap: wrap;
  margin-bottom: 16px;
}

.filters-row .tabs {
  margin-bottom: 0;
}

.pkg-filter select {
  min-height: 36px;
  padding: 0 12px;
  border-radius: var(--radius-sm);
  border: 1px solid var(--border-strong);
  background: var(--surface);
  color: var(--text);
  font-family: inherit;
  font-size: 0.82rem;
  font-weight: 500;
  cursor: pointer;
}

.pkg-filter select:focus-visible {
  outline: 2px solid var(--accent);
  outline-offset: 1px;
  border-color: var(--accent);
}

.sr-only {
  position: absolute;
  width: 1px;
  height: 1px;
  overflow: hidden;
  clip: rect(0, 0, 0, 0);
  white-space: nowrap;
}

.page.in-dashboard .tabs button {
  min-height: 32px;
  padding: 0 12px;
  font-size: 0.8rem;
}

.page.in-dashboard .my-best {
  gap: 14px;
  padding: 10px 14px;
  margin-bottom: 12px;
  border-radius: var(--radius-sm);
  font-size: 0.825rem;
}

.page.in-dashboard .table-wrap {
  border-radius: var(--radius-sm);
}

.page.in-dashboard table {
  font-size: 0.825rem;
}

.page.in-dashboard th,
.page.in-dashboard td {
  padding: 9px 12px;
}

.page.in-dashboard .empty {
  padding: 20px;
  border-radius: var(--radius-sm);
  font-size: 0.85rem;
}

.header p {
  margin: 6px 0 0;
  color: var(--text-muted);
  font-size: 0.925rem;
  max-width: 560px;
}

.btn-primary {
  display: inline-flex;
  align-items: center;
  min-height: 42px;
  padding: 0 18px;
  border-radius: var(--radius-pill);
  background: var(--text);
  color: var(--surface);
  font-size: 0.88rem;
  font-weight: 600;
  text-decoration: none;
  transition: opacity 150ms ease, transform 150ms ease;
}

.btn-primary:hover {
  opacity: 0.9;
  transform: translateY(-1px);
}

.tabs {
  display: flex;
  gap: 8px;
  margin-bottom: 18px;
}

.tabs button {
  min-height: 38px;
  padding: 0 14px;
  border-radius: var(--radius-pill);
  border: 1px solid var(--border);
  background: var(--surface);
  color: var(--text-muted);
  font-size: 0.85rem;
  font-weight: 600;
}

.tabs button.active {
  border-color: var(--accent);
  background: var(--accent-soft);
  color: var(--accent);
}

.my-best {
  display: flex;
  flex-wrap: wrap;
  gap: 20px;
  padding: 14px 18px;
  margin-bottom: 16px;
  border-radius: var(--radius-md);
  border: 1px solid color-mix(in srgb, var(--accent) 40%, var(--border));
  background: var(--accent-soft);
  font-size: 0.9rem;
}

.table-wrap {
  overflow-x: auto;
  background: var(--surface);
  border: 1px solid var(--border);
  border-radius: var(--radius-md);
}

table {
  width: 100%;
  border-collapse: collapse;
  font-size: 0.9rem;
}

th,
td {
  padding: 12px 14px;
  border-bottom: 1px solid var(--border);
  text-align: left;
  white-space: nowrap;
}

tbody tr:last-child td {
  border-bottom: none;
}

tr.me {
  background: color-mix(in srgb, var(--accent) 8%, transparent);
}

th {
  font-size: 0.78rem;
  font-weight: 600;
  color: var(--text-muted);
  background: var(--surface-muted);
}

.num {
  text-align: right;
}

.rank {
  font-weight: 700;
  color: var(--text-muted);
}

.name {
  font-weight: 600;
}

.me-tag {
  margin-left: 6px;
  font-size: 0.72rem;
  padding: 2px 6px;
  border-radius: var(--radius-pill);
  background: var(--accent);
  color: #ffffff;
}

[data-theme='dark'] .me-tag {
  color: #0b1120;
}

.total {
  font-weight: 700;
  color: var(--accent);
}

.muted {
  color: var(--text-muted);
  font-size: 0.85rem;
}

.badge {
  display: inline-block;
  padding: 2px 8px;
  border-radius: var(--radius-pill);
  font-size: 0.75rem;
  font-weight: 600;
}

.badge.pass {
  background: color-mix(in srgb, var(--status-correct) 14%, transparent);
  color: var(--status-correct);
}

.badge.fail {
  background: color-mix(in srgb, var(--status-danger) 12%, transparent);
  color: var(--status-danger);
}

.empty {
  padding: 36px;
  background: var(--surface);
  border: 1px solid var(--border);
  border-radius: var(--radius-md);
  text-align: center;
  color: var(--text-muted);
}

.alert {
  padding: 12px 14px;
  border-radius: var(--radius-sm);
  border: 1px solid var(--status-danger);
  color: var(--status-danger);
}
</style>
