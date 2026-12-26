<script setup lang="ts">
import { onMounted, ref } from 'vue'
import { RouterLink, useRouter } from 'vue-router'
import { ArrowRight, Brain, HeartHandshake, Landmark, Play, Trophy } from '@lucide/vue'
import { api, ApiError, type SessionSummary } from '../../../lib/api'
import { currentUser } from '../../../lib/auth'
import { alertError } from '../../../lib/alert'

const router = useRouter()
const sessions = ref<SessionSummary[]>([])
const loading = ref(true)
const starting = ref(false)
const errorMsg = ref('')

const SUBTESTS = [
  { code: 'TWK' as const, label: 'Wawasan Kebangsaan', icon: Landmark },
  { code: 'TIU' as const, label: 'Intelegensia Umum', icon: Brain },
  { code: 'TKP' as const, label: 'Karakteristik Pribadi', icon: HeartHandshake },
]

async function fetchSessions() {
  loading.value = true
  errorMsg.value = ''
  try {
    const res = await api.listSessions()
    sessions.value = res.sessions
  } catch (err) {
    errorMsg.value = err instanceof ApiError ? err.message : 'Gagal memuat riwayat sesi.'
    alertError('Gagal Memuat Riwayat', errorMsg.value)
  } finally {
    loading.value = false
  }
}

async function startTryout() {
  starting.value = true
  errorMsg.value = ''
  try {
    const session = await api.createSession({ mode: 'tryout_skd' })
    router.push(`/exam/${session.id}`)
  } catch (err) {
    errorMsg.value = err instanceof ApiError ? err.message : 'Gagal memulai tryout.'
    alertError('Gagal Memulai Tryout', errorMsg.value)
  } finally {
    starting.value = false
  }
}

async function startPractice(category: 'TWK' | 'TIU' | 'TKP') {
  starting.value = true
  errorMsg.value = ''
  try {
    const session = await api.createSession({
      mode: 'practice',
      category,
      question_count: 10,
      duration_minutes: 15,
    })
    router.push(`/exam/${session.id}`)
  } catch (err) {
    errorMsg.value = err instanceof ApiError ? err.message : 'Gagal memulai latihan.'
    alertError('Gagal Memulai Latihan', errorMsg.value)
  } finally {
    starting.value = false
  }
}

function formatDate(iso: string): string {
  return new Date(iso).toLocaleDateString('id-ID', {
    timeZone: 'Asia/Jakarta',
    day: '2-digit',
    month: 'short',
    year: 'numeric',
    hour: '2-digit',
    minute: '2-digit',
  })
}

onMounted(fetchSessions)
</script>

<template>
  <section class="page">
    <div class="header">
      <div>
        <h2>Halo, {{ currentUser?.name }}</h2>
        <p>Pilih simulasi tryout SKD untuk masuk papan skor, atau latihan per subtes.</p>
      </div>
      <RouterLink to="/dashboard/leaderboard" class="btn-secondary">
        <Trophy :size="15" :stroke-width="2" aria-hidden="true" />
        <span>Lihat Adu Skor</span>
      </RouterLink>
    </div>

    <div v-if="errorMsg" class="alert" role="alert">{{ errorMsg }}</div>

    <div class="start-grid">
      <article class="card primary-card">
        <div class="card-top">
          <span class="tag">Rekomendasi · Masuk Papan Skor</span>
          <span class="meta-chip tabular-nums">SKD Lengkap</span>
        </div>
        <h3>Tryout SKD</h3>
        <p>
          Simulasi gabungan TWK, TIU, dan TKP dengan timer server serta penilaian passing grade
          otomatis. Skor terbaikmu tampil di halaman Adu Skor.
        </p>
        <div class="card-actions">
          <button type="button" class="btn-primary" :disabled="starting" @click="startTryout">
            <Play :size="15" :stroke-width="2.2" aria-hidden="true" />
            <span>{{ starting ? 'Menyiapkan...' : 'Mulai Tryout SKD' }}</span>
          </button>
        </div>
      </article>

      <article class="card">
        <div class="card-top">
          <span class="tag muted">Latihan Fokus</span>
          <span class="meta-chip tabular-nums">10 soal · 15 mnt</span>
        </div>
        <h3>Latihan per Subtes</h3>
        <p>Fokus memperkuat satu subtes dengan pembahasan lengkap setelah sesi selesai.</p>
        <div class="drill-list">
          <button
            v-for="sub in SUBTESTS"
            :key="sub.code"
            type="button"
            class="drill-tile"
            :disabled="starting"
            @click="startPractice(sub.code)"
          >
            <span class="drill-icon">
              <component :is="sub.icon" :size="16" :stroke-width="1.9" aria-hidden="true" />
            </span>
            <span class="drill-copy">
              <strong>{{ sub.code }}</strong>
              <span>{{ sub.label }}</span>
            </span>
            <ArrowRight :size="14" :stroke-width="2" class="drill-arrow" aria-hidden="true" />
          </button>
        </div>
      </article>
    </div>

    <section class="history">
      <div class="history-head">
        <h3>Riwayat Sesi</h3>
        <span v-if="!loading && sessions.length > 0" class="count-pill tabular-nums">
          {{ sessions.length }} sesi
        </span>
      </div>

      <div v-if="loading" class="empty">Memuat riwayat...</div>
      <div v-else-if="sessions.length === 0" class="empty">
        Belum ada sesi latihan. Klik <strong>Mulai Tryout SKD</strong> untuk percobaan pertamamu.
      </div>
      <div v-else class="table-wrap">
        <table>
          <thead>
            <tr>
              <th>Sesi</th>
              <th>Tanggal</th>
              <th class="num">TWK</th>
              <th class="num">TIU</th>
              <th class="num">TKP</th>
              <th class="num">Total</th>
              <th>Status</th>
              <th></th>
            </tr>
          </thead>
          <tbody>
            <tr v-for="s in sessions" :key="s.id">
              <td class="title-cell">{{ s.title }}</td>
              <td class="muted-cell tabular-nums">{{ formatDate(s.started_at) }}</td>
              <td class="num tabular-nums">{{ s.status === 'finished' ? s.twk_score : '—' }}</td>
              <td class="num tabular-nums">{{ s.status === 'finished' ? s.tiu_score : '—' }}</td>
              <td class="num tabular-nums">{{ s.status === 'finished' ? s.tkp_score : '—' }}</td>
              <td class="num tabular-nums strong">
                {{ s.status === 'finished' ? s.total_score : '—' }}
              </td>
              <td>
                <span v-if="s.status === 'active'" class="badge active">Berlangsung</span>
                <span v-else-if="s.mode === 'practice'" class="badge done">Selesai</span>
                <span v-else-if="s.passed" class="badge pass">Lulus PG</span>
                <span v-else class="badge fail">Belum PG</span>
              </td>
              <td class="action-cell">
                <RouterLink :to="s.status === 'active' ? `/exam/${s.id}` : `/review/${s.id}`">
                  {{ s.status === 'active' ? 'Lanjutkan' : 'Pembahasan' }}
                </RouterLink>
              </td>
            </tr>
          </tbody>
        </table>
      </div>
    </section>
  </section>
</template>

<style scoped>
.page {
  width: 100%;
  display: flex;
  flex-direction: column;
  gap: 20px;
}

.header {
  display: flex;
  flex-wrap: wrap;
  align-items: flex-end;
  justify-content: space-between;
  gap: 14px;
}

.header h2 {
  margin: 0;
  font-size: 1.4rem;
  font-weight: 800;
  letter-spacing: -0.025em;
}

.header p {
  margin: 4px 0 0;
  color: var(--text-muted);
  font-size: 0.88rem;
}

.alert {
  padding: 12px 14px;
  border-radius: var(--radius-md);
  border: 1px solid var(--status-danger);
  color: var(--status-danger);
  background: var(--surface);
  font-size: 0.84rem;
}

.start-grid {
  display: grid;
  grid-template-columns: minmax(0, 1.25fr) minmax(0, 1fr);
  gap: 16px;
}

.card {
  display: flex;
  flex-direction: column;
  gap: 10px;
  padding: 22px;
  background: var(--surface);
  border: 1px solid var(--border);
  border-radius: var(--radius-md);
}

.primary-card {
  border-color: color-mix(in srgb, var(--accent) 40%, var(--border));
}

.card-top {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 8px;
  flex-wrap: wrap;
}

.tag {
  font-size: 0.74rem;
  font-weight: 600;
  padding: 3px 10px;
  border-radius: var(--radius-pill);
  background: var(--accent-soft);
  color: var(--accent);
}

.tag.muted {
  background: var(--surface-muted);
  color: var(--text-muted);
}

.meta-chip {
  font-size: 0.74rem;
  font-weight: 500;
  color: var(--text-subtle);
}

.card h3 {
  margin: 4px 0 0;
  font-size: 1.15rem;
  font-weight: 700;
  letter-spacing: -0.02em;
}

.card p {
  margin: 0;
  font-size: 0.86rem;
  color: var(--text-muted);
  line-height: 1.55;
}

.card-actions {
  margin-top: auto;
  padding-top: 10px;
}

.btn-primary,
.btn-secondary {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  gap: 7px;
  min-height: 40px;
  padding: 0 16px;
  border-radius: 9px;
  font-weight: 600;
  font-size: 0.85rem;
  text-decoration: none;
  transition: background-color 150ms ease, border-color 150ms ease, color 150ms ease;
}

.btn-primary {
  border: 1px solid var(--accent);
  background: var(--accent);
  color: #ffffff;
}

[data-theme='dark'] .btn-primary {
  color: #0b1120;
}

.btn-primary:hover:not(:disabled) {
  background: var(--accent-hover);
  border-color: var(--accent-hover);
}

.btn-primary:disabled {
  opacity: 0.6;
  cursor: default;
}

.btn-secondary {
  border: 1px solid var(--border);
  background: var(--surface);
  color: var(--text);
}

.btn-secondary:hover {
  background: var(--surface-muted);
  border-color: var(--border-strong);
}

.drill-list {
  display: flex;
  flex-direction: column;
  gap: 8px;
  margin-top: auto;
  padding-top: 6px;
}

.drill-tile {
  display: flex;
  align-items: center;
  gap: 11px;
  width: 100%;
  padding: 10px 12px;
  border-radius: 9px;
  border: 1px solid var(--border);
  background: var(--surface);
  text-align: left;
  transition: background-color 150ms ease, border-color 150ms ease;
}

.drill-tile:hover:not(:disabled) {
  background: var(--surface-muted);
  border-color: var(--border-strong);
}

.drill-tile:disabled {
  opacity: 0.6;
  cursor: default;
}

.drill-icon {
  width: 32px;
  height: 32px;
  border-radius: 8px;
  background: var(--accent-soft);
  color: var(--accent);
  display: inline-flex;
  align-items: center;
  justify-content: center;
  flex-shrink: 0;
}

.drill-copy {
  display: flex;
  flex-direction: column;
  flex: 1;
  min-width: 0;
}

.drill-copy strong {
  font-size: 0.85rem;
  font-weight: 700;
  color: var(--text);
}

.drill-copy span {
  font-size: 0.75rem;
  color: var(--text-subtle);
}

.drill-arrow {
  color: var(--text-subtle);
  flex-shrink: 0;
  transition: transform 150ms ease, color 150ms ease;
}

.drill-tile:hover .drill-arrow {
  transform: translateX(2px);
  color: var(--text);
}

.history {
  display: flex;
  flex-direction: column;
  gap: 12px;
}

.history-head {
  display: flex;
  align-items: center;
  gap: 10px;
}

.history-head h3 {
  margin: 0;
  font-size: 1rem;
  font-weight: 700;
}

.count-pill {
  padding: 2px 9px;
  border-radius: var(--radius-pill);
  background: var(--surface-muted);
  color: var(--text-muted);
  font-size: 0.74rem;
  font-weight: 600;
}

.empty {
  padding: 28px 20px;
  background: var(--surface);
  border: 1px solid var(--border);
  border-radius: var(--radius-md);
  color: var(--text-muted);
  text-align: center;
  font-size: 0.86rem;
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
  font-size: 0.84rem;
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

tbody tr:hover {
  background: var(--surface-subtle);
}

th {
  font-size: 0.75rem;
  font-weight: 600;
  color: var(--text-subtle);
  background: var(--surface-subtle);
}

.num {
  text-align: right;
}

.strong {
  font-weight: 700;
}

.title-cell {
  font-weight: 600;
  color: var(--text);
}

.muted-cell {
  color: var(--text-subtle);
  font-size: 0.8rem;
}

.badge {
  display: inline-block;
  padding: 3px 9px;
  border-radius: var(--radius-pill);
  font-size: 0.72rem;
  font-weight: 600;
}

.badge.active {
  background: var(--accent-soft);
  color: var(--accent);
}

.badge.done {
  background: var(--surface-muted);
  color: var(--text-muted);
}

.badge.pass {
  background: color-mix(in srgb, var(--status-correct) 13%, transparent);
  color: var(--status-correct);
}

.badge.fail {
  background: color-mix(in srgb, var(--status-danger) 12%, transparent);
  color: var(--status-danger);
}

.action-cell a {
  color: var(--accent);
  font-weight: 600;
  text-decoration: none;
}

.action-cell a:hover {
  text-decoration: underline;
}

@media (max-width: 820px) {
  .start-grid {
    grid-template-columns: 1fr;
  }
}
</style>
