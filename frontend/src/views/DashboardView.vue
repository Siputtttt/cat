<script setup lang="ts">
import { onMounted, ref } from 'vue'
import { RouterLink, useRouter } from 'vue-router'
import { api, ApiError, type SessionSummary } from '../lib/api'
import { currentUser } from '../lib/auth'

const router = useRouter()
const sessions = ref<SessionSummary[]>([])
const loading = ref(true)
const starting = ref(false)
const errorMsg = ref('')

async function fetchSessions() {
  loading.value = true
  errorMsg.value = ''
  try {
    const res = await api.listSessions()
    sessions.value = res.sessions
  } catch (err) {
    errorMsg.value = err instanceof ApiError ? err.message : 'Gagal memuat riwayat sesi.'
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
  } finally {
    starting.value = false
  }
}

function formatDate(iso: string): string {
  return new Date(iso).toLocaleDateString('id-ID', {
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
        <h1>Halo, {{ currentUser?.name }}</h1>
        <p>Pilih simulasi tryout SKD untuk masuk papan skor, atau latihan per subtes.</p>
      </div>
      <RouterLink to="/leaderboard" class="btn-secondary">Lihat Adu Skor</RouterLink>
    </div>

    <div v-if="errorMsg" class="alert" role="alert">{{ errorMsg }}</div>

    <div class="start-grid">
      <article class="card primary-card">
        <span class="tag">Rekomendasi • Masuk Papan Skor</span>
        <h2>Tryout SKD</h2>
        <p>
          Simulasi gabungan TWK, TIU, dan TKP dengan timer server serta penilaian passing grade
          otomatis. Skor terbaikmu tampil di halaman Adu Skor.
        </p>
        <button type="button" class="btn-primary" :disabled="starting" @click="startTryout">
          {{ starting ? 'Menyiapkan...' : 'Mulai Tryout SKD' }}
        </button>
      </article>

      <article class="card">
        <span class="tag muted">Latihan Fokus</span>
        <h2>Latihan per Subtes</h2>
        <p>10 soal acak berdurasi 15 menit lengkap dengan pembahasan setelah selesai.</p>
        <div class="drill-btns">
          <button
            v-for="cat in (['TWK', 'TIU', 'TKP'] as const)"
            :key="cat"
            type="button"
            class="btn-outline"
            :disabled="starting"
            @click="startPractice(cat)"
          >
            {{ cat }}
          </button>
        </div>
      </article>
    </div>

    <section class="history">
      <h2>Riwayat Sesi</h2>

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
              <td class="muted-cell">{{ formatDate(s.started_at) }}</td>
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
  padding: 36px 0 72px;
}

.header {
  display: flex;
  flex-wrap: wrap;
  align-items: flex-end;
  justify-content: space-between;
  gap: 16px;
  margin-bottom: 24px;
}

.header h1 {
  margin: 0;
  font-size: 1.5rem;
  font-weight: 700;
  letter-spacing: -0.02em;
}

.header p {
  margin: 4px 0 0;
  color: var(--text-muted);
  font-size: 0.95rem;
}

.alert {
  margin-bottom: 18px;
  padding: 10px 14px;
  border-radius: var(--radius-sm);
  border: 1px solid var(--status-danger);
  color: var(--status-danger);
  background: color-mix(in srgb, var(--status-danger) 8%, transparent);
  font-size: 0.875rem;
}

.start-grid {
  display: grid;
  grid-template-columns: 1.3fr 1fr;
  gap: 16px;
}

.card {
  display: flex;
  flex-direction: column;
  gap: 10px;
  padding: 24px;
  background: var(--surface);
  border: 1px solid var(--border);
  border-radius: var(--radius-md);
}

.primary-card {
  border-color: color-mix(in srgb, var(--accent) 40%, var(--border));
}

.tag {
  align-self: flex-start;
  font-size: 0.75rem;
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

.card h2 {
  margin: 4px 0 0;
  font-size: 1.2rem;
}

.card p {
  margin: 0;
  font-size: 0.9rem;
  color: var(--text-muted);
  line-height: 1.55;
}

.btn-primary,
.btn-secondary,
.btn-outline {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  min-height: 42px;
  padding: 0 16px;
  border-radius: var(--radius-sm);
  font-weight: 600;
  font-size: 0.9rem;
  text-decoration: none;
}

.btn-primary {
  margin-top: auto;
  align-self: flex-start;
  border: none;
  background: var(--accent);
  color: #ffffff;
}

[data-theme='dark'] .btn-primary {
  color: #0b1120;
}

.btn-secondary {
  border: 1px solid var(--border);
  background: var(--surface);
  color: var(--text);
}

.drill-btns {
  display: flex;
  gap: 10px;
  margin-top: auto;
}

.btn-outline {
  flex: 1;
  border: 1px solid var(--border);
  background: var(--bg);
  color: var(--text);
}

.btn-outline:hover {
  border-color: var(--accent);
  color: var(--accent);
}

.history {
  margin-top: 40px;
}

.history h2 {
  margin: 0 0 14px;
  font-size: 1.1rem;
  font-weight: 600;
}

.empty {
  padding: 28px;
  background: var(--surface);
  border: 1px solid var(--border);
  border-radius: var(--radius-md);
  color: var(--text-muted);
  text-align: center;
  font-size: 0.925rem;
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
  font-size: 0.875rem;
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

th {
  font-size: 0.78rem;
  font-weight: 600;
  color: var(--text-muted);
  background: var(--surface-muted);
}

.num {
  text-align: right;
}

.strong {
  font-weight: 700;
}

.title-cell {
  font-weight: 500;
}

.muted-cell {
  color: var(--text-muted);
  font-size: 0.82rem;
}

.badge {
  display: inline-block;
  padding: 2px 8px;
  border-radius: var(--radius-pill);
  font-size: 0.75rem;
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
  background: color-mix(in srgb, var(--status-correct) 14%, transparent);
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

@media (max-width: 760px) {
  .start-grid {
    grid-template-columns: 1fr;
  }
}
</style>
