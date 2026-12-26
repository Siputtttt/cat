<script setup lang="ts">
import { onMounted, ref } from 'vue'
import { RouterLink } from 'vue-router'
import { api, ApiError, type LeaderboardResponse } from '../lib/api'
import { currentUser } from '../lib/auth'

const mode = ref<'tryout_skd' | 'practice'>('tryout_skd')
const data = ref<LeaderboardResponse | null>(null)
const loading = ref(true)
const errorMsg = ref('')

async function fetchLeaderboard() {
  loading.value = true
  errorMsg.value = ''
  try {
    data.value = await api.leaderboard(mode.value, 25)
  } catch (err) {
    errorMsg.value = err instanceof ApiError ? err.message : 'Gagal memuat papan peringkat.'
  } finally {
    loading.value = false
  }
}

function switchMode(next: 'tryout_skd' | 'practice') {
  if (mode.value === next) return
  mode.value = next
  fetchLeaderboard()
}

function formatDuration(secs: number): string {
  const m = Math.floor(secs / 60)
  const s = secs % 60
  return `${m}m ${String(s).padStart(2, '0')}d`
}

onMounted(fetchLeaderboard)
</script>

<template>
  <section class="page">
    <div class="header">
      <div>
        <h1>Papan Peringkat (Adu Skor)</h1>
        <p>Menampilkan skor terbaik tiap peserta. Diurutkan dari kelulusan PG, total skor, lalu waktu tercepat.</p>
      </div>
      <RouterLink :to="currentUser ? '/dashboard' : '/register'" class="btn-primary">
        {{ currentUser ? 'Ikut Tryout Lagi' : 'Daftar & Ikut Bersaing' }}
      </RouterLink>
    </div>

    <div class="tabs">
      <button type="button" :class="{ active: mode === 'tryout_skd' }" @click="switchMode('tryout_skd')">
        Tryout SKD
      </button>
      <button type="button" :class="{ active: mode === 'practice' }" @click="switchMode('practice')">
        Latihan per Subtes
      </button>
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
        Belum ada hasil yang masuk peringkat untuk mode ini. Jadilah yang pertama!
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
  padding: 36px 0 72px;
}

.header {
  display: flex;
  flex-wrap: wrap;
  justify-content: space-between;
  align-items: flex-end;
  gap: 16px;
  margin-bottom: 20px;
}

h1 {
  margin: 0;
  font-size: 1.5rem;
  font-weight: 700;
  letter-spacing: -0.02em;
}

.header p {
  margin: 4px 0 0;
  color: var(--text-muted);
  font-size: 0.925rem;
  max-width: 560px;
}

.btn-primary {
  display: inline-flex;
  align-items: center;
  min-height: 42px;
  padding: 0 16px;
  border-radius: var(--radius-sm);
  background: var(--accent);
  color: #ffffff;
  font-size: 0.9rem;
  font-weight: 600;
  text-decoration: none;
}

[data-theme='dark'] .btn-primary {
  color: #0b1120;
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
