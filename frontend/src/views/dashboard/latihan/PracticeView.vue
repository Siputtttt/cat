<script setup lang="ts">
import { computed, onMounted, ref, watch } from 'vue'
import { RouterLink, useRouter } from 'vue-router'
import { ArrowRight, Brain, HeartHandshake, Landmark, Play, Trophy, User } from '@lucide/vue'
import {
  api,
  ApiError,
  type PublicQuestionPackage,
  type SessionSummary,
  type SKDConfig,
} from '../../../lib/api'
import { currentUser } from '../../../lib/auth'
import { alertError } from '../../../lib/alert'
import { currentTourStep } from '../../../lib/onboarding'

const router = useRouter()
const activeTab = ref<'latihan' | 'riwayat'>('latihan')
const sessions = ref<SessionSummary[]>([])
const approvedPackages = ref<PublicQuestionPackage[]>([])
const skdConfig = ref<SKDConfig | null>(null)
const loading = ref(true)
const startingKey = ref<string | null>(null)
const starting = computed(() => startingKey.value !== null)
const errorMsg = ref('')

const SUBTESTS = [
  { code: 'TWK' as const, label: 'Wawasan Kebangsaan', icon: Landmark },
  { code: 'TIU' as const, label: 'Intelegensia Umum', icon: Brain },
  { code: 'TKP' as const, label: 'Karakteristik Pribadi', icon: HeartHandshake },
]

async function fetchPracticeData() {
  loading.value = true
  errorMsg.value = ''
  try {
    const [res, cfg, pkgs] = await Promise.all([
      api.listSessions(),
      api.skdConfig(),
      api.listApprovedPackages(),
    ])
    sessions.value = res.sessions
    skdConfig.value = cfg
    approvedPackages.value = pkgs.packages
  } catch (err) {
    errorMsg.value = err instanceof ApiError ? err.message : 'Gagal memuat data latihan.'
    alertError('Gagal Memuat Data', errorMsg.value)
  } finally {
    loading.value = false
  }
}

async function startTryout() {
  startingKey.value = 'tryout'
  errorMsg.value = ''
  try {
    const session = await api.createSession({ mode: 'tryout_skd' })
    router.push(`/exam/${session.id}`)
  } catch (err) {
    errorMsg.value = err instanceof ApiError ? err.message : 'Gagal memulai tryout.'
    alertError('Gagal Memulai Tryout', errorMsg.value)
  } finally {
    startingKey.value = null
  }
}

async function startPackage(pkg: PublicQuestionPackage) {
  startingKey.value = `pkg:${pkg.id}`
  errorMsg.value = ''
  try {
    const session = await api.createSession({ mode: 'tryout_skd', package_id: pkg.id })
    router.push(`/exam/${session.id}`)
  } catch (err) {
    errorMsg.value = err instanceof ApiError ? err.message : 'Gagal memulai paket bank soal.'
    alertError('Gagal Memulai Paket', errorMsg.value)
  } finally {
    startingKey.value = null
  }
}

async function startPractice(category: 'TWK' | 'TIU' | 'TKP') {
  startingKey.value = `practice:${category}`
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
    startingKey.value = null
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

watch(
  currentTourStep,
  (step) => {
    if (
      step &&
      (step.id === 'latihan-tryout' || step.id === 'latihan-subtests' || step.id === 'latihan-bank')
    ) {
      activeTab.value = 'latihan'
    }
  },
  { immediate: true },
)

onMounted(fetchPracticeData)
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

    <div class="tabs" data-tour="practice-tabs" role="tablist" aria-label="Menu latihan dan riwayat">
      <button
        type="button"
        role="tab"
        :aria-selected="activeTab === 'latihan'"
        :class="{ active: activeTab === 'latihan' }"
        @click="activeTab = 'latihan'"
      >
        Latihan & Tryout
      </button>
      <button
        type="button"
        role="tab"
        :aria-selected="activeTab === 'riwayat'"
        :class="{ active: activeTab === 'riwayat' }"
        @click="activeTab = 'riwayat'"
      >
        <span>Riwayat Sesi</span>
        <span v-if="!loading && sessions.length > 0" class="tab-count tabular-nums">
          {{ sessions.length }}
        </span>
      </button>
    </div>

    <div v-if="activeTab === 'latihan'" class="tab-panel" role="tabpanel">
      <div class="start-grid">
      <article class="card primary-card" data-tour="practice-tryout">
        <div class="card-top">
          <span class="tag">Rekomendasi · Masuk Papan Skor</span>
          <span class="meta-chip tabular-nums">SKD Lengkap</span>
        </div>
        <h3>Tryout SKD</h3>
        <p v-if="skdConfig?.active_package_title">
          Paket aktif saat ini: <strong>{{ skdConfig.active_package_title }}</strong>. Seluruh peserta
          mengerjakan set soal yang sama dan skornya terpisah rapi di halaman Adu Skor.
        </p>
        <p v-else>
          Simulasi gabungan TWK, TIU, dan TKP dengan timer server serta penilaian passing grade
          otomatis. Skor terbaikmu tampil di halaman Adu Skor.
        </p>
        <div class="card-actions">
          <button type="button" class="btn-primary" :disabled="starting" @click="startTryout">
            <Play :size="15" :stroke-width="2.2" aria-hidden="true" />
            <span>{{ startingKey === 'tryout' ? 'Menyiapkan...' : 'Mulai Tryout SKD' }}</span>
          </button>
        </div>
      </article>

      <article class="card" data-tour="practice-subtests">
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

    <section class="bank-section" data-tour="practice-bank">
      <div class="section-head">
        <div>
          <div class="section-title-row">
            <h3>Bank Soal Disetujui</h3>
            <span v-if="!loading && approvedPackages.length > 0" class="count-pill tabular-nums">
              {{ approvedPackages.length }} paket
            </span>
          </div>
          <p class="section-desc">
            Pilih paket bank soal yang sudah disetujui untuk latihan lebih banyak. Skor tiap paket
            terpisah di halaman Adu Skor.
          </p>
        </div>
      </div>

      <div v-if="loading" class="empty">Memuat daftar bank soal...</div>
      <div v-else-if="approvedPackages.length === 0" class="empty">
        Belum ada paket bank soal yang disetujui saat ini.
      </div>
      <div v-else class="pkg-grid">
        <article
          v-for="pkg in approvedPackages"
          :key="pkg.id"
          class="pkg-card"
          :class="{ 'is-active-to': pkg.is_active_tryout }"
        >
          <div class="card-top">
            <span class="tag" :class="{ muted: !pkg.is_active_tryout }">
              {{ pkg.is_active_tryout ? 'TO Aktif' : 'Bank Soal' }}
            </span>
            <span class="meta-chip tabular-nums">
              {{ pkg.total_questions }} soal · {{ pkg.duration_minutes }} mnt
            </span>
          </div>

          <h4 class="pkg-title">{{ pkg.title }}</h4>
          <p v-if="pkg.description" class="pkg-desc">{{ pkg.description }}</p>

          <p class="pkg-breakdown tabular-nums">
            TWK {{ pkg.twk_count }} · TIU {{ pkg.tiu_count }} · TKP {{ pkg.tkp_count }}
          </p>

          <div class="pkg-footer">
            <span class="pkg-creator" :title="`Dibuat oleh ${pkg.creator_name}`">
              <User :size="13" :stroke-width="2" aria-hidden="true" />
              <span class="pkg-creator-name">Oleh {{ pkg.creator_name }}</span>
            </span>
            <button
              type="button"
              class="btn-pkg"
              :disabled="starting"
              @click="startPackage(pkg)"
            >
              <Play :size="13" :stroke-width="2.2" aria-hidden="true" />
              <span>{{ startingKey === `pkg:${pkg.id}` ? 'Menyiapkan...' : 'Mulai' }}</span>
            </button>
          </div>
        </article>
      </div>
    </section>
    </div>

    <section v-else class="history" role="tabpanel">
      <div class="history-head">
        <h3>Riwayat Sesi</h3>
        <span v-if="!loading && sessions.length > 0" class="count-pill tabular-nums">
          {{ sessions.length }} sesi
        </span>
      </div>

      <div v-if="loading" class="empty">Memuat riwayat...</div>
      <div v-else-if="sessions.length === 0" class="empty">
        Belum ada sesi latihan. Buka tab
        <button type="button" class="inline-link" @click="activeTab = 'latihan'">
          Latihan & Tryout
        </button>
        untuk percobaan pertamamu.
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

.tabs {
  display: flex;
  flex-wrap: wrap;
  gap: 8px;
}

.tabs button {
  display: inline-flex;
  align-items: center;
  gap: 7px;
  min-height: 38px;
  padding: 0 14px;
  border-radius: var(--radius-pill);
  border: 1px solid var(--border);
  background: var(--surface);
  color: var(--text-muted);
  font-size: 0.84rem;
  font-weight: 600;
  transition: background-color 150ms ease, border-color 150ms ease, color 150ms ease;
}

.tabs button:hover {
  border-color: var(--border-strong);
  color: var(--text);
}

.tabs button:focus-visible {
  outline: 2px solid var(--accent);
  outline-offset: 2px;
}

.tabs button.active {
  border-color: var(--accent);
  background: var(--accent-soft);
  color: var(--accent);
}

.tab-count {
  padding: 1px 7px;
  border-radius: var(--radius-pill);
  background: var(--surface-muted);
  color: var(--text-muted);
  font-size: 0.72rem;
  font-weight: 600;
}

.tabs button.active .tab-count {
  background: color-mix(in srgb, var(--accent) 16%, transparent);
  color: var(--accent);
}

.tab-panel {
  display: flex;
  flex-direction: column;
  gap: 20px;
}

.inline-link {
  border: none;
  background: none;
  padding: 0;
  font: inherit;
  font-weight: 600;
  color: var(--accent);
  cursor: pointer;
}

.inline-link:hover {
  text-decoration: underline;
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
  background: color-mix(in srgb, var(--surface) 92%, transparent);
  backdrop-filter: blur(10px);
  -webkit-backdrop-filter: blur(10px);
  border: 1px solid var(--border);
  border-radius: var(--radius-md);
  box-shadow: var(--card-shadow);
  transition: border-color 160ms ease;
}

.card:hover {
  border-color: var(--border-strong);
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
  border: 1px solid var(--primary-border);
  background: var(--primary);
  color: var(--primary-contrast);
  box-shadow: 0 6px 18px -10px rgba(37, 99, 235, 0.65);
}

.btn-primary:hover:not(:disabled) {
  background: var(--primary-hover);
  border-color: var(--border-strong);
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

.bank-section {
  display: flex;
  flex-direction: column;
  gap: 12px;
}

.section-head {
  display: flex;
  flex-wrap: wrap;
  align-items: flex-end;
  justify-content: space-between;
  gap: 8px;
}

.section-title-row {
  display: flex;
  align-items: center;
  gap: 10px;
}

.section-title-row h3 {
  margin: 0;
  font-size: 1rem;
  font-weight: 700;
}

.section-desc {
  margin: 4px 0 0;
  color: var(--text-muted);
  font-size: 0.84rem;
}

.pkg-grid {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(290px, 1fr));
  gap: 14px;
}

.pkg-card {
  display: flex;
  flex-direction: column;
  gap: 8px;
  padding: 18px;
  background: var(--surface);
  border: 1px solid var(--border);
  border-radius: var(--radius-md);
  transition: border-color 150ms ease;
}

.pkg-card:hover {
  border-color: var(--border-strong);
}

.pkg-card.is-active-to {
  border-color: color-mix(in srgb, var(--accent) 36%, var(--border));
}

.pkg-title {
  margin: 2px 0 0;
  font-size: 0.96rem;
  font-weight: 700;
  letter-spacing: -0.015em;
  color: var(--text);
  line-height: 1.35;
}

.pkg-desc {
  margin: 0;
  font-size: 0.82rem;
  color: var(--text-muted);
  line-height: 1.5;
  display: -webkit-box;
  -webkit-line-clamp: 2;
  -webkit-box-orient: vertical;
  overflow: hidden;
}

.pkg-breakdown {
  margin: 2px 0 0;
  font-size: 0.78rem;
  color: var(--text-subtle);
}

.pkg-footer {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 10px;
  margin-top: auto;
  padding-top: 12px;
  border-top: 1px solid var(--border);
}

.pkg-creator {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  min-width: 0;
  color: var(--text-muted);
  font-size: 0.78rem;
}

.pkg-creator-name {
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.btn-pkg {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  gap: 6px;
  min-height: 36px;
  padding: 0 13px;
  border-radius: 8px;
  border: 1px solid var(--border-strong);
  background: var(--surface);
  color: var(--text);
  font-weight: 600;
  font-size: 0.8rem;
  white-space: nowrap;
  flex-shrink: 0;
  transition: background-color 150ms ease, border-color 150ms ease, color 150ms ease;
}

.btn-pkg:hover:not(:disabled) {
  border-color: var(--accent);
  background: var(--accent-soft);
  color: var(--accent);
}

.btn-pkg:disabled {
  opacity: 0.6;
  cursor: default;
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

@media (max-width: 640px) {
  .tabs button {
    min-height: 42px;
  }

  .pkg-grid {
    grid-template-columns: 1fr;
  }

  .btn-pkg {
    min-height: 44px;
    padding: 0 16px;
  }
}
</style>
