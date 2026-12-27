<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import { RouterLink, useRouter } from 'vue-router'
import {
  ArrowRight,
  Award,
  Brain,
  CalendarDays,
  CheckCircle2,
  CircleHelp,
  ClipboardCheck,
  Clock,
  HeartHandshake,
  Landmark,
  Play,
  RefreshCw,
  Target,
  Trophy,
} from '@lucide/vue'
import {
  api,
  ApiError,
  type LeaderboardEntry,
  type SessionSummary,
  type SKDConfig,
} from '../../../lib/api'
import { currentUser } from '../../../lib/auth'
import { alertError } from '../../../lib/alert'
import { startFullTour } from '../../../lib/onboarding'

const router = useRouter()

const sessions = ref<SessionSummary[]>([])
const skdConfig = ref<SKDConfig | null>(null)
const myBestRank = ref<LeaderboardEntry | null>(null)
const loading = ref(true)
const starting = ref(false)
const errorMsg = ref('')

const FALLBACK_SUBTESTS = [
  { code: 'TWK' as const, name: 'Wawasan Kebangsaan', max_score: 150, passing_grade: 65, question_count: 30 },
  { code: 'TIU' as const, name: 'Intelegensia Umum', max_score: 175, passing_grade: 80, question_count: 35 },
  { code: 'TKP' as const, name: 'Karakteristik Pribadi', max_score: 225, passing_grade: 166, question_count: 45 },
]

const todayLabel = computed(() =>
  new Date().toLocaleDateString('id-ID', {
    timeZone: 'Asia/Jakarta',
    weekday: 'long',
    day: 'numeric',
    month: 'long',
    year: 'numeric',
  }),
)

const firstName = computed(() => {
  const full = currentUser.value?.name?.trim() || 'Pejuang'
  return full.split(/\s+/)[0] || full
})

const activeSession = computed<SessionSummary | null>(
  () => sessions.value.find((s) => s.status === 'active') ?? null,
)

const finishedTryouts = computed<SessionSummary[]>(() =>
  sessions.value.filter((s) => s.status === 'finished' && s.mode === 'tryout_skd'),
)

const bestTryout = computed<SessionSummary | null>(() => {
  if (finishedTryouts.value.length === 0) return null
  return [...finishedTryouts.value].sort((a, b) => {
    if (a.passed !== b.passed) return a.passed ? -1 : 1
    return b.total_score - a.total_score
  })[0] ?? null
})

const passedCount = computed(() => finishedTryouts.value.filter((s) => s.passed).length)

const recentSessions = computed<SessionSummary[]>(() => sessions.value.slice(0, 5))

const subtestRows = computed(() => {
  const configList = skdConfig.value?.subtests?.length ? skdConfig.value.subtests : FALLBACK_SUBTESTS
  const best = bestTryout.value

  return configList.map((st) => {
    const score =
      st.code === 'TWK'
        ? best?.twk_score ?? 0
        : st.code === 'TIU'
          ? best?.tiu_score ?? 0
          : best?.tkp_score ?? 0
    const maxScore = st.max_score > 0 ? st.max_score : 1
    const pct = Math.min(100, Math.round((score / maxScore) * 100))
    const pgPct = Math.min(100, Math.round((st.passing_grade / maxScore) * 100))
    const passed = best ? score >= st.passing_grade : false

    return {
      code: st.code,
      name: st.name,
      questionCount: st.question_count,
      passingGrade: st.passing_grade,
      maxScore,
      score,
      hasScore: Boolean(best),
      pct,
      pgPct,
      passed,
    }
  })
})

const SUBTEST_META = {
  TWK: { label: 'Wawasan Kebangsaan', icon: Landmark },
  TIU: { label: 'Intelegensia Umum', icon: Brain },
  TKP: { label: 'Karakteristik Pribadi', icon: HeartHandshake },
} as const

async function loadDashboard() {
  loading.value = true
  errorMsg.value = ''
  try {
    const [sessionsRes, configRes, lbRes] = await Promise.allSettled([
      api.listSessions(),
      api.skdConfig(),
      api.leaderboard('tryout_skd', 1),
    ])

    if (sessionsRes.status === 'fulfilled') {
      sessions.value = sessionsRes.value.sessions
    } else {
      throw sessionsRes.reason
    }

    if (configRes.status === 'fulfilled') {
      skdConfig.value = configRes.value
    }

    if (lbRes.status === 'fulfilled') {
      myBestRank.value = lbRes.value.my_best
    }
  } catch (err) {
    errorMsg.value = err instanceof ApiError ? err.message : 'Gagal memuat ringkasan dashboard.'
    alertError('Gagal Memuat Beranda', errorMsg.value)
  } finally {
    loading.value = false
  }
}

async function startTryout() {
  starting.value = true
  try {
    const session = await api.createSession({ mode: 'tryout_skd' })
    router.push(`/exam/${session.id}`)
  } catch (err) {
    const msg = err instanceof ApiError ? err.message : 'Gagal memulai tryout SKD.'
    alertError('Gagal Memulai Tryout', msg)
  } finally {
    starting.value = false
  }
}

async function startPractice(category: 'TWK' | 'TIU' | 'TKP') {
  starting.value = true
  try {
    const session = await api.createSession({
      mode: 'practice',
      category,
      question_count: 10,
      duration_minutes: 15,
    })
    router.push(`/exam/${session.id}`)
  } catch (err) {
    const msg = err instanceof ApiError ? err.message : `Gagal memulai latihan ${category}.`
    alertError('Gagal Memulai Latihan', msg)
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
  })
}

function formatTime(iso: string): string {
  return new Date(iso).toLocaleTimeString('id-ID', {
    timeZone: 'Asia/Jakarta',
    hour: '2-digit',
    minute: '2-digit',
  })
}

onMounted(loadDashboard)
</script>

<template>
  <section class="home-dash" aria-label="Beranda dashboard">
    <!-- Top Greeting Header -->
    <header class="dash-hero">
      <div class="hero-copy">
        <span class="date-label">
          <CalendarDays :size="14" :stroke-width="1.9" aria-hidden="true" />
          <span>{{ todayLabel }}</span>
        </span>
        <h2>Halo, {{ firstName }}</h2>
        <p>
          {{
            activeSession
              ? 'Ada sesi yang masih berjalan. Lanjutkan sebelum waktumu habis.'
              : 'Siap latihan hari ini? Pilih tryout SKD atau fokus per subtes.'
          }}
        </p>
      </div>

      <div class="hero-actions" data-tour="dash-hero-actions">
        <RouterLink to="/dashboard/latihan" class="btn-secondary">
          Semua Latihan
        </RouterLink>
        <RouterLink v-if="activeSession" :to="`/exam/${activeSession.id}`" class="btn-primary">
          <Play :size="15" :stroke-width="2.2" aria-hidden="true" />
          <span>Lanjutkan Sesi</span>
        </RouterLink>
        <button
          v-else
          type="button"
          class="btn-primary"
          :disabled="starting"
          @click="startTryout"
        >
          <Play :size="15" :stroke-width="2.2" aria-hidden="true" />
          <span>{{ starting ? 'Menyiapkan...' : 'Mulai Tryout SKD' }}</span>
        </button>
      </div>
    </header>

    <!-- Error State -->
    <div v-if="errorMsg" class="state-alert" role="alert">
      <span>{{ errorMsg }}</span>
      <button type="button" class="retry-btn" @click="loadDashboard">
        <RefreshCw :size="14" :stroke-width="2" aria-hidden="true" />
        <span>Coba Lagi</span>
      </button>
    </div>

    <!-- Loading Skeleton -->
    <template v-else-if="loading">
      <div class="kpi-grid" aria-busy="true" aria-label="Memuat statistik">
        <div v-for="i in 4" :key="i" class="kpi-card skeleton-card">
          <div class="skeleton-line short"></div>
          <div class="skeleton-line big"></div>
          <div class="skeleton-line med"></div>
        </div>
      </div>
      <div class="bento-grid">
        <div class="panel-card skeleton-panel"></div>
        <div class="panel-card skeleton-panel"></div>
      </div>
    </template>

    <!-- Main Dashboard Content -->
    <template v-else>
      <!-- Active Session Banner (flat, solid) -->
      <div v-if="activeSession" class="active-banner" role="status">
        <div class="active-info">
          <span class="active-dot" aria-hidden="true"></span>
          <div class="active-text">
            <strong>{{ activeSession.title }} sedang berlangsung</strong>
            <span class="tabular-nums">
              {{ activeSession.total_questions }} soal · {{ activeSession.duration_minutes }} menit · dimulai {{ formatTime(activeSession.started_at) }} WIB
            </span>
          </div>
        </div>
        <RouterLink :to="`/exam/${activeSession.id}`" class="active-cta">
          <span>Lanjutkan</span>
          <ArrowRight :size="15" :stroke-width="2.2" aria-hidden="true" />
        </RouterLink>
      </div>

      <!-- KPI Strip -->
      <div class="kpi-grid" data-tour="dash-kpis">
        <article class="kpi-card">
          <div class="kpi-head">
            <span class="kpi-label">Total Sesi</span>
            <span class="kpi-icon"><ClipboardCheck :size="16" :stroke-width="1.9" aria-hidden="true" /></span>
          </div>
          <strong class="kpi-value tabular-nums">{{ sessions.length }}</strong>
          <span class="kpi-meta tabular-nums">{{ finishedTryouts.length }} tryout SKD selesai</span>
        </article>

        <article class="kpi-card">
          <div class="kpi-head">
            <span class="kpi-label">Skor Terbaik SKD</span>
            <span class="kpi-icon accent"><Award :size="16" :stroke-width="1.9" aria-hidden="true" /></span>
          </div>
          <strong class="kpi-value tabular-nums">{{ bestTryout ? bestTryout.total_score : '—' }}</strong>
          <span class="kpi-meta tabular-nums">
            {{
              skdConfig
                ? `dari maks. ${skdConfig.total_max_score} poin`
                : 'dari maks. 550 poin'
            }}
          </span>
        </article>

        <article class="kpi-card">
          <div class="kpi-head">
            <span class="kpi-label">Lulus Passing Grade</span>
            <span class="kpi-icon ok"><CheckCircle2 :size="16" :stroke-width="1.9" aria-hidden="true" /></span>
          </div>
          <strong class="kpi-value tabular-nums">{{ passedCount }}</strong>
          <span class="kpi-meta">
            {{
              bestTryout?.passed
                ? 'Rekor terbaik lulus PG'
                : finishedTryouts.length > 0
                  ? 'Terus kejar batas PG'
                  : 'Belum ada hasil tryout'
            }}
          </span>
        </article>

        <article class="kpi-card">
          <div class="kpi-head">
            <span class="kpi-label">Peringkat Adu Skor</span>
            <span class="kpi-icon"><Trophy :size="16" :stroke-width="1.9" aria-hidden="true" /></span>
          </div>
          <strong class="kpi-value tabular-nums">{{ myBestRank ? `#${myBestRank.rank}` : '—' }}</strong>
          <span class="kpi-meta">
            <RouterLink to="/dashboard/leaderboard" class="inline-link">Lihat papan skor</RouterLink>
          </span>
        </article>
      </div>

      <!-- Bento Grid -->
      <div class="bento-grid">
        <!-- Left: Recent Activity -->
        <section class="panel-card" aria-label="Riwayat sesi terbaru">
          <div class="panel-head">
            <div>
              <h3>Aktivitas Terbaru</h3>
              <p>5 sesi terakhir yang kamu kerjakan.</p>
            </div>
            <RouterLink to="/dashboard/latihan" class="head-link">
              <span>Lihat semua</span>
              <ArrowRight :size="14" :stroke-width="2" aria-hidden="true" />
            </RouterLink>
          </div>

          <div v-if="recentSessions.length === 0" class="empty-block">
            <div class="empty-icon">
              <Clock :size="20" :stroke-width="1.8" aria-hidden="true" />
            </div>
            <strong>Belum ada riwayat sesi</strong>
            <p>Mulai tryout SKD pertamamu untuk memantau progres skor dan kelulusan passing grade.</p>
            <div class="empty-actions">
              <button type="button" class="btn-primary sm" :disabled="starting" @click="startTryout">
                Mulai Tryout Pertama
              </button>
              <button type="button" class="btn-secondary sm" @click="startFullTour('user')">
                <CircleHelp :size="14" :stroke-width="2" aria-hidden="true" />
                <span>Mulai Tur Panduan</span>
              </button>
            </div>
          </div>

          <div v-else class="session-list">
            <RouterLink
              v-for="s in recentSessions"
              :key="s.id"
              :to="s.status === 'active' ? `/exam/${s.id}` : `/review/${s.id}`"
              class="session-row"
            >
              <div class="session-main">
                <strong class="session-title">{{ s.title }}</strong>
                <span class="session-date tabular-nums">
                  {{ formatDate(s.started_at) }} · {{ formatTime(s.started_at) }} WIB
                </span>
              </div>

              <div class="session-stats">
                <span v-if="s.status === 'finished'" class="session-score tabular-nums">
                  {{ s.total_score }}
                </span>
                <span v-if="s.status === 'active'" class="status-pill is-active">Berjalan</span>
                <span v-else-if="s.mode === 'practice'" class="status-pill is-done">Selesai</span>
                <span v-else-if="s.passed" class="status-pill is-pass">Lulus PG</span>
                <span v-else class="status-pill is-fail">Belum PG</span>
                <ArrowRight :size="15" :stroke-width="1.9" class="row-arrow" aria-hidden="true" />
              </div>
            </RouterLink>
          </div>
        </section>

        <!-- Right: Passing Grade Progress + Quick Drill -->
        <div class="side-stack">
          <section class="panel-card" data-tour="dash-pg" aria-label="Target passing grade SKD">
            <div class="panel-head">
              <div>
                <h3>{{ bestTryout ? 'Skor Terbaik per Subtes' : 'Target Passing Grade SKD' }}</h3>
                <p>
                  {{
                    bestTryout
                      ? 'Perbandingan rekor terbaikmu terhadap ambang batas PG.'
                      : 'Ambang batas kelulusan formasi umum sebagai acuan latihan.'
                  }}
                </p>
              </div>
              <Target :size="17" :stroke-width="1.9" class="panel-icon" aria-hidden="true" />
            </div>

            <div class="pg-list">
              <div v-for="st in subtestRows" :key="st.code" class="pg-item">
                <div class="pg-top">
                  <div class="pg-name">
                    <span class="pg-code">{{ st.code }}</span>
                    <span class="pg-label">{{ st.name }}</span>
                  </div>
                  <div class="pg-numbers tabular-nums">
                    <strong v-if="st.hasScore" :class="{ 'txt-ok': st.passed, 'txt-warn': !st.passed }">
                      {{ st.score }}
                    </strong>
                    <span class="pg-muted">PG {{ st.passingGrade }} / {{ st.maxScore }}</span>
                  </div>
                </div>
                <div class="pg-track" role="img" :aria-label="`${st.code}: ${st.hasScore ? st.score : 0} dari ${st.maxScore}, passing grade ${st.passingGrade}`">
                  <div
                    class="pg-fill"
                    :class="{ 'is-pass': st.hasScore && st.passed, 'is-below': st.hasScore && !st.passed }"
                    :style="{ width: `${st.hasScore ? st.pct : 0}%` }"
                  ></div>
                  <span class="pg-marker" :style="{ left: `${st.pgPct}%` }" :title="`Passing Grade: ${st.passingGrade}`"></span>
                </div>
              </div>
            </div>
          </section>

          <section class="panel-card" data-tour="dash-quick" aria-label="Latihan cepat per subtes">
            <div class="panel-head compact">
              <div>
                <h3>Latihan Cepat</h3>
                <p>10 soal acak · 15 menit lengkap dengan pembahasan.</p>
              </div>
            </div>

            <div class="quick-list">
              <button
                v-for="cat in (['TWK', 'TIU', 'TKP'] as const)"
                :key="cat"
                type="button"
                class="quick-item"
                :disabled="starting"
                @click="startPractice(cat)"
              >
                <span class="quick-icon">
                  <component :is="SUBTEST_META[cat].icon" :size="16" :stroke-width="1.9" aria-hidden="true" />
                </span>
                <span class="quick-copy">
                  <strong>{{ cat }}</strong>
                  <span>{{ SUBTEST_META[cat].label }}</span>
                </span>
                <ArrowRight :size="15" :stroke-width="1.9" class="row-arrow" aria-hidden="true" />
              </button>
            </div>
          </section>
        </div>
      </div>
    </template>
  </section>
</template>

<style scoped>
.home-dash {
  display: flex;
  flex-direction: column;
  gap: 18px;
}

/* Header */
.dash-hero {
  display: flex;
  align-items: flex-end;
  justify-content: space-between;
  gap: 16px;
  flex-wrap: wrap;
}

.date-label {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  font-size: 0.78rem;
  font-weight: 500;
  color: var(--text-subtle);
  margin-bottom: 6px;
}

.hero-copy h2 {
  margin: 0;
  font-size: 1.55rem;
  font-weight: 800;
  letter-spacing: -0.025em;
  line-height: 1.2;
}

.hero-copy p {
  margin: 5px 0 0;
  font-size: 0.9rem;
  color: var(--text-muted);
}

.hero-actions {
  display: flex;
  align-items: center;
  gap: 10px;
  flex-wrap: wrap;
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
  font-size: 0.85rem;
  font-weight: 600;
  text-decoration: none;
  transition: background-color 150ms ease, border-color 150ms ease, color 150ms ease;
}

.btn-primary.sm,
.btn-secondary.sm {
  min-height: 36px;
  padding: 0 14px;
  font-size: 0.82rem;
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
  background: color-mix(in srgb, var(--surface) 86%, transparent);
  backdrop-filter: blur(8px);
  -webkit-backdrop-filter: blur(8px);
  color: var(--text);
}

.btn-secondary:hover {
  background: var(--surface-muted);
  border-color: var(--border-strong);
}

/* Error state */
.state-alert {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 12px;
  padding: 14px 16px;
  border-radius: var(--radius-md);
  border: 1px solid var(--status-danger);
  background: var(--surface);
  color: var(--status-danger);
  font-size: 0.86rem;
}

.retry-btn {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  min-height: 34px;
  padding: 0 12px;
  border-radius: var(--radius-sm);
  border: 1px solid currentColor;
  background: transparent;
  font-size: 0.8rem;
  font-weight: 600;
}

/* Active session flat banner */
.active-banner {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 14px;
  padding: 14px 18px;
  border-radius: var(--radius-md);
  border: 1px solid color-mix(in srgb, var(--accent) 40%, var(--border));
  background: color-mix(in srgb, var(--accent-soft) 88%, transparent);
  backdrop-filter: blur(8px);
  -webkit-backdrop-filter: blur(8px);
  flex-wrap: wrap;
}

.active-info {
  display: flex;
  align-items: center;
  gap: 12px;
  min-width: 0;
}

.active-dot {
  width: 9px;
  height: 9px;
  border-radius: 50%;
  background: var(--accent);
  flex-shrink: 0;
}

.active-text {
  display: flex;
  flex-direction: column;
  gap: 1px;
  min-width: 0;
}

.active-text strong {
  font-size: 0.88rem;
  color: var(--text);
}

.active-text span {
  font-size: 0.78rem;
  color: var(--text-muted);
}

.active-cta {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  min-height: 34px;
  padding: 0 12px;
  border-radius: var(--radius-sm);
  border: 1px solid var(--primary-border);
  background: var(--primary);
  color: var(--primary-contrast);
  font-size: 0.8rem;
  font-weight: 600;
  text-decoration: none;
  white-space: nowrap;
  transition: background-color 150ms ease;
}

.active-cta:hover {
  background: var(--primary-hover);
}

/* KPI Grid */
.kpi-grid {
  display: grid;
  grid-template-columns: repeat(4, minmax(0, 1fr));
  gap: 14px;
}

.kpi-card {
  display: flex;
  flex-direction: column;
  gap: 6px;
  padding: 18px 20px;
  border-radius: var(--radius-md);
  border: 1px solid var(--border);
  background: color-mix(in srgb, var(--surface) 90%, transparent);
  backdrop-filter: blur(10px);
  -webkit-backdrop-filter: blur(10px);
  box-shadow: var(--card-shadow);
  transition: border-color 160ms ease, transform 160ms ease;
}

.kpi-card:hover {
  border-color: var(--border-strong);
  transform: translateY(-1px);
}

.kpi-head {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 8px;
}

.kpi-label {
  font-size: 0.8rem;
  font-weight: 500;
  color: var(--text-muted);
}

.kpi-icon {
  width: 30px;
  height: 30px;
  border-radius: 8px;
  background: var(--surface-muted);
  color: var(--text-muted);
  display: inline-flex;
  align-items: center;
  justify-content: center;
  flex-shrink: 0;
}

.kpi-icon.accent {
  background: var(--accent-soft);
  color: var(--accent);
}

.kpi-icon.ok {
  background: color-mix(in srgb, var(--status-correct) 12%, transparent);
  color: var(--status-correct);
}

.kpi-value {
  font-family: var(--font-heading);
  font-size: 1.75rem;
  font-weight: 700;
  line-height: 1.15;
  letter-spacing: -0.03em;
  color: var(--text);
}

.kpi-meta {
  font-size: 0.76rem;
  color: var(--text-subtle);
}

.inline-link {
  color: var(--accent);
  font-weight: 600;
  text-decoration: none;
}

.inline-link:hover {
  text-decoration: underline;
}

/* Bento Grid */
.bento-grid {
  display: grid;
  grid-template-columns: minmax(0, 1.45fr) minmax(0, 1fr);
  gap: 16px;
  align-items: start;
}

.side-stack {
  display: flex;
  flex-direction: column;
  gap: 16px;
}

.panel-card {
  display: flex;
  flex-direction: column;
  gap: 16px;
  padding: 20px;
  border-radius: var(--radius-md);
  border: 1px solid var(--border);
  background: color-mix(in srgb, var(--surface) 90%, transparent);
  backdrop-filter: blur(10px);
  -webkit-backdrop-filter: blur(10px);
  box-shadow: var(--card-shadow);
  min-width: 0;
}

.panel-head {
  display: flex;
  align-items: flex-start;
  justify-content: space-between;
  gap: 12px;
}

.panel-head h3 {
  margin: 0;
  font-size: 1rem;
  font-weight: 700;
  letter-spacing: -0.015em;
}

.panel-head p {
  margin: 3px 0 0;
  font-size: 0.8rem;
  color: var(--text-subtle);
}

.panel-icon {
  color: var(--text-subtle);
  flex-shrink: 0;
  margin-top: 2px;
}

.head-link {
  display: inline-flex;
  align-items: center;
  gap: 5px;
  font-size: 0.8rem;
  font-weight: 600;
  color: var(--accent);
  text-decoration: none;
  white-space: nowrap;
  flex-shrink: 0;
}

.head-link:hover {
  text-decoration: underline;
}

/* Recent sessions list */
.session-list {
  display: flex;
  flex-direction: column;
}

.session-row {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 14px;
  padding: 13px 10px;
  margin: 0 -10px;
  border-radius: var(--radius-sm);
  border-bottom: 1px solid var(--border);
  text-decoration: none;
  color: inherit;
  transition: background-color 150ms ease;
}

.session-row:last-child {
  border-bottom: none;
}

.session-row:hover {
  background: var(--surface-muted);
}

.session-main {
  display: flex;
  flex-direction: column;
  gap: 2px;
  min-width: 0;
}

.session-title {
  font-size: 0.88rem;
  font-weight: 600;
  color: var(--text);
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
}

.session-date {
  font-size: 0.76rem;
  color: var(--text-subtle);
}

.session-stats {
  display: flex;
  align-items: center;
  gap: 10px;
  flex-shrink: 0;
}

.session-score {
  font-size: 0.92rem;
  font-weight: 700;
  color: var(--text);
}

.status-pill {
  display: inline-flex;
  align-items: center;
  padding: 3px 9px;
  border-radius: var(--radius-pill);
  font-size: 0.72rem;
  font-weight: 600;
  white-space: nowrap;
}

.status-pill.is-active {
  background: var(--accent-soft);
  color: var(--accent);
}

.status-pill.is-done {
  background: var(--surface-muted);
  color: var(--text-muted);
}

.status-pill.is-pass {
  background: color-mix(in srgb, var(--status-correct) 13%, transparent);
  color: var(--status-correct);
}

.status-pill.is-fail {
  background: color-mix(in srgb, var(--status-danger) 12%, transparent);
  color: var(--status-danger);
}

.row-arrow {
  color: var(--text-subtle);
  flex-shrink: 0;
  transition: transform 150ms ease, color 150ms ease;
}

.session-row:hover .row-arrow,
.quick-item:hover .row-arrow {
  transform: translateX(2px);
  color: var(--text);
}

/* Empty state */
.empty-block {
  display: flex;
  flex-direction: column;
  align-items: center;
  text-align: center;
  gap: 8px;
  padding: 32px 20px;
  border-radius: var(--radius-sm);
  background: var(--surface-subtle);
}

.empty-icon {
  width: 42px;
  height: 42px;
  border-radius: 50%;
  background: var(--surface-muted);
  color: var(--text-muted);
  display: inline-flex;
  align-items: center;
  justify-content: center;
  margin-bottom: 2px;
}

.empty-block strong {
  font-size: 0.92rem;
  color: var(--text);
}

.empty-block p {
  margin: 0 0 8px;
  max-width: 340px;
  font-size: 0.82rem;
  color: var(--text-muted);
  line-height: 1.5;
}

.empty-actions {
  display: flex;
  align-items: center;
  justify-content: center;
  gap: 8px;
  flex-wrap: wrap;
}

/* Passing grade bars (solid flat colors) */
.pg-list {
  display: flex;
  flex-direction: column;
  gap: 14px;
}

.pg-item {
  display: flex;
  flex-direction: column;
  gap: 7px;
}

.pg-top {
  display: flex;
  align-items: baseline;
  justify-content: space-between;
  gap: 8px;
}

.pg-name {
  display: flex;
  align-items: center;
  gap: 7px;
  min-width: 0;
}

.pg-code {
  font-size: 0.72rem;
  font-weight: 700;
  padding: 2px 7px;
  border-radius: 6px;
  background: var(--surface-muted);
  color: var(--text);
  flex-shrink: 0;
}

.pg-label {
  font-size: 0.8rem;
  color: var(--text-muted);
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
}

.pg-numbers {
  display: flex;
  align-items: baseline;
  gap: 6px;
  font-size: 0.78rem;
  flex-shrink: 0;
}

.pg-muted {
  color: var(--text-subtle);
}

.txt-ok {
  color: var(--status-correct);
  font-weight: 700;
}

.txt-warn {
  color: var(--status-flagged);
  font-weight: 700;
}

.pg-track {
  position: relative;
  width: 100%;
  height: 8px;
  border-radius: var(--radius-pill);
  background: var(--surface-muted);
  overflow: visible;
}

.pg-fill {
  height: 100%;
  border-radius: var(--radius-pill);
  background: var(--accent);
  transition: width 220ms ease;
}

.pg-fill.is-pass {
  background: var(--status-correct);
}

.pg-fill.is-below {
  background: var(--status-flagged);
}

.pg-marker {
  position: absolute;
  top: -3px;
  width: 2px;
  height: 14px;
  background: var(--text);
  border-radius: 1px;
  transform: translateX(-50%);
}

/* Quick Practice list */
.quick-list {
  display: flex;
  flex-direction: column;
  gap: 8px;
}

.quick-item {
  display: flex;
  align-items: center;
  gap: 12px;
  width: 100%;
  padding: 11px 12px;
  border-radius: 10px;
  border: 1px solid var(--border);
  background: var(--surface);
  text-align: left;
  transition: background-color 150ms ease, border-color 150ms ease;
}

.quick-item:hover:not(:disabled) {
  background: var(--surface-muted);
  border-color: var(--border-strong);
}

.quick-item:disabled {
  opacity: 0.6;
  cursor: default;
}

.quick-icon {
  width: 34px;
  height: 34px;
  border-radius: 8px;
  background: var(--accent-soft);
  color: var(--accent);
  display: inline-flex;
  align-items: center;
  justify-content: center;
  flex-shrink: 0;
}

.quick-copy {
  display: flex;
  flex-direction: column;
  flex: 1;
  min-width: 0;
}

.quick-copy strong {
  font-size: 0.86rem;
  font-weight: 700;
  color: var(--text);
}

.quick-copy span {
  font-size: 0.76rem;
  color: var(--text-subtle);
}

/* Skeleton loading (flat solid pulse) */
.skeleton-card,
.skeleton-panel {
  animation: flatPulse 1.4s ease-in-out infinite;
}

.skeleton-line {
  border-radius: 6px;
  background: var(--surface-muted);
}

.skeleton-line.short {
  width: 45%;
  height: 12px;
}

.skeleton-line.big {
  width: 38%;
  height: 28px;
  margin: 4px 0;
}

.skeleton-line.med {
  width: 68%;
  height: 11px;
}

.skeleton-panel {
  min-height: 240px;
}

@keyframes flatPulse {
  0%,
  100% {
    opacity: 1;
  }
  50% {
    opacity: 0.55;
  }
}

@media (max-width: 1080px) {
  .kpi-grid {
    grid-template-columns: repeat(2, minmax(0, 1fr));
  }

  .bento-grid {
    grid-template-columns: 1fr;
  }
}

@media (max-width: 560px) {
  .kpi-grid {
    grid-template-columns: 1fr;
  }

  .hero-copy h2 {
    font-size: 1.32rem;
  }

  .hero-actions {
    width: 100%;
  }

  .hero-actions > * {
    flex: 1;
  }
}
</style>
