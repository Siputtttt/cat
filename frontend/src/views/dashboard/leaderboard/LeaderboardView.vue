<script setup lang="ts">
import { computed, nextTick, onMounted, ref } from 'vue'
import { RouterLink, useRoute } from 'vue-router'
import { BookOpen, Brain, HeartHandshake, Landmark, Layers, Trophy } from '@lucide/vue'
import {
  api,
  ApiError,
  type LeaderboardEntry,
  type LeaderboardPackageOption,
  type LeaderboardResponse,
  type SubtestCategory,
} from '../../../lib/api'
import { currentUser } from '../../../lib/auth'
import { alertError } from '../../../lib/alert'

type LeaderboardTab = 'tryout' | 'practice' | 'bank'

const SUBTESTS: Array<{ code: SubtestCategory; label: string; icon: typeof Landmark }> = [
  { code: 'TWK', label: 'Tes Wawasan Kebangsaan', icon: Landmark },
  { code: 'TIU', label: 'Tes Intelegensia Umum', icon: Brain },
  { code: 'TKP', label: 'Tes Karakteristik Pribadi', icon: HeartHandshake },
]

const TABS: Array<{ id: LeaderboardTab; label: string; icon: typeof Trophy }> = [
  { id: 'tryout', label: 'Tryout SKD', icon: Trophy },
  { id: 'practice', label: 'Latihan per Subtes', icon: Layers },
  { id: 'bank', label: 'Bank Soal', icon: BookOpen },
]

const LEADERBOARD_LIMIT = 25

const route = useRoute()
const isDashboardContext = computed(() => route.path.startsWith('/dashboard'))

const activeTab = ref<LeaderboardTab>('tryout')
const selectedTryoutFilter = ref('')
const selectedCategory = ref<SubtestCategory>('TWK')
const selectedBankPackageId = ref('')
const packageOptions = ref<LeaderboardPackageOption[]>([])
const initializedTryoutFilter = ref(false)
const data = ref<LeaderboardResponse | null>(null)
const loading = ref(true)
const errorMsg = ref('')
const tabRefs = ref<Array<HTMLButtonElement | null>>([])
let requestSeq = 0

const activeTryoutPackage = computed(
  () => packageOptions.value.find((pkg) => pkg.is_active_tryout) ?? null,
)

const activeSubtestMeta = computed(
  () => SUBTESTS.find((s) => s.code === selectedCategory.value) ?? SUBTESTS[0]!,
)

const selectedBankPackage = computed(
  () => packageOptions.value.find((pkg) => pkg.id === selectedBankPackageId.value) ?? null,
)

const tryoutFilterLabel = computed(() => {
  if (selectedTryoutFilter.value === 'random') return 'Tryout Acak (Tanpa Paket)'
  if (activeTryoutPackage.value && selectedTryoutFilter.value === activeTryoutPackage.value.id) {
    return activeTryoutPackage.value.title
  }
  const found = packageOptions.value.find((p) => p.id === selectedTryoutFilter.value)
  return found ? found.title : 'Semua Tryout SKD'
})

const currentScopeSubtitle = computed(() => {
  if (activeTab.value === 'tryout') {
    if (selectedTryoutFilter.value === 'random') {
      return 'Peringkat sesi Tryout SKD acak tanpa paket.'
    }
    if (activeTryoutPackage.value && selectedTryoutFilter.value === activeTryoutPackage.value.id) {
      return `Peringkat paket TO aktif: ${activeTryoutPackage.value.title}.`
    }
    return 'Peringkat gabungan seluruh sesi Tryout SKD.'
  }
  if (activeTab.value === 'practice') {
    return `${activeSubtestMeta.value.label} — hanya menampilkan sesi latihan ${selectedCategory.value}.`
  }
  if (selectedBankPackage.value) {
    return `Peringkat khusus paket bank soal: ${selectedBankPackage.value.title}.`
  }
  return 'Peringkat terpisah untuk setiap paket bank soal.'
})

const emptyMessage = computed(() => {
  if (activeTab.value === 'practice') {
    return `Belum ada peserta yang menyelesaikan latihan ${selectedCategory.value}. Jadilah yang pertama!`
  }
  if (activeTab.value === 'bank') {
    if (packageOptions.value.length === 0) {
      return 'Belum ada paket bank soal yang tersedia untuk diperingkatkan.'
    }
    return `Belum ada peserta yang menyelesaikan ${selectedBankPackage.value?.title ?? 'paket ini'}. Jadilah yang pertama!`
  }
  if (selectedTryoutFilter.value) {
    return `Belum ada peserta yang menyelesaikan ${tryoutFilterLabel.value}. Jadilah yang pertama!`
  }
  return 'Belum ada hasil yang masuk peringkat untuk Tryout SKD. Jadilah yang pertama!'
})

function setTabRef(el: unknown, index: number) {
  tabRefs.value[index] = el instanceof HTMLButtonElement ? el : null
}

function focusTab(index: number) {
  const target = TABS[index]
  if (!target) return
  switchTab(target.id)
  nextTick(() => tabRefs.value[index]?.focus())
}

function handleTabKeydown(event: KeyboardEvent, index: number) {
  if (event.key === 'ArrowRight') {
    event.preventDefault()
    focusTab((index + 1) % TABS.length)
  } else if (event.key === 'ArrowLeft') {
    event.preventDefault()
    focusTab((index - 1 + TABS.length) % TABS.length)
  } else if (event.key === 'Home') {
    event.preventDefault()
    focusTab(0)
  } else if (event.key === 'End') {
    event.preventDefault()
    focusTab(TABS.length - 1)
  }
}

function ensureBankSelection() {
  if (packageOptions.value.length === 0) {
    selectedBankPackageId.value = ''
    return
  }
  const stillExists = packageOptions.value.some((pkg) => pkg.id === selectedBankPackageId.value)
  if (!stillExists) {
    selectedBankPackageId.value = packageOptions.value[0]!.id
  }
}

async function fetchLeaderboard() {
  const seq = ++requestSeq
  loading.value = true
  errorMsg.value = ''

  try {
    if (activeTab.value === 'practice') {
      const res = await api.leaderboard('practice', LEADERBOARD_LIMIT, undefined, selectedCategory.value)
      if (seq !== requestSeq) return
      data.value = res
      return
    }

    if (activeTab.value === 'bank') {
      if (packageOptions.value.length === 0) {
        const meta = await api.leaderboard('tryout_skd', 1)
        if (seq !== requestSeq) return
        packageOptions.value = meta.packages ?? []
      }
      ensureBankSelection()
      if (!selectedBankPackageId.value) {
        data.value = {
          mode: 'tryout_skd',
          package_id: null,
          entries: [],
          my_best: null,
          packages: [],
        }
        return
      }
      const res = await api.leaderboard('tryout_skd', LEADERBOARD_LIMIT, selectedBankPackageId.value)
      if (seq !== requestSeq) return
      packageOptions.value = res.packages ?? packageOptions.value
      ensureBankSelection()
      data.value = res
      return
    }

    // Tryout SKD tab: on first load, scope automatically to the active TO package or Tryout Acak.
    const res = await api.leaderboard(
      'tryout_skd',
      LEADERBOARD_LIMIT,
      selectedTryoutFilter.value || undefined,
    )
    if (seq !== requestSeq) return

    packageOptions.value = res.packages ?? []
    ensureBankSelection()

    if (!initializedTryoutFilter.value) {
      initializedTryoutFilter.value = true
      const activePkg = packageOptions.value.find((p) => p.is_active_tryout)
      if (activePkg && !selectedTryoutFilter.value) {
        selectedTryoutFilter.value = activePkg.id
        const scoped = await api.leaderboard('tryout_skd', LEADERBOARD_LIMIT, activePkg.id)
        if (seq !== requestSeq) return
        data.value = scoped
        return
      }
    }

    data.value = res
  } catch (err) {
    if (seq !== requestSeq) return
    errorMsg.value = err instanceof ApiError ? err.message : 'Gagal memuat papan peringkat.'
    alertError('Gagal Memuat Adu Skor', errorMsg.value)
  } finally {
    if (seq === requestSeq) {
      loading.value = false
    }
  }
}

function switchTab(next: LeaderboardTab) {
  if (activeTab.value === next) return
  activeTab.value = next
  fetchLeaderboard()
}

function onTryoutFilterChange(next: string) {
  selectedTryoutFilter.value = next
  fetchLeaderboard()
}

function selectSubtest(category: SubtestCategory) {
  if (selectedCategory.value === category) return
  selectedCategory.value = category
  fetchLeaderboard()
}

function onBankPackageChange(next: string) {
  selectedBankPackageId.value = next
  fetchLeaderboard()
}

function getSubtestScore(entry: LeaderboardEntry): number {
  if (selectedCategory.value === 'TWK') return entry.twk_score
  if (selectedCategory.value === 'TIU') return entry.tiu_score
  return entry.tkp_score
}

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

    <div class="tabs" data-tour="lb-tabs" role="tablist" aria-label="Kategori papan peringkat">
      <button
        v-for="(tab, idx) in TABS"
        :id="`lb-tab-${tab.id}`"
        :key="tab.id"
        :ref="(el) => setTabRef(el, idx)"
        type="button"
        role="tab"
        :aria-selected="activeTab === tab.id"
        :aria-controls="`lb-panel-${tab.id}`"
        :tabindex="activeTab === tab.id ? 0 : -1"
        :class="{ active: activeTab === tab.id }"
        @click="switchTab(tab.id)"
        @keydown="handleTabKeydown($event, idx)"
      >
        <component :is="tab.icon" :size="14" :stroke-width="2" aria-hidden="true" />
        <span>{{ tab.label }}</span>
        <span v-if="tab.id === 'bank' && packageOptions.length > 0" class="tab-count tabular-nums">
          {{ packageOptions.length }}
        </span>
      </button>
    </div>

    <div
      :id="`lb-panel-${activeTab}`"
      class="tab-panel"
      data-tour="lb-panel"
      role="tabpanel"
      :aria-labelledby="`lb-tab-${activeTab}`"
    >
      <div class="panel-toolbar">
        <p class="scope-note">{{ currentScopeSubtitle }}</p>

        <label v-if="activeTab === 'tryout'" class="filter-select">
          <span class="sr-only">Filter tryout SKD</span>
          <select
            :value="selectedTryoutFilter"
            aria-label="Filter tryout SKD"
            @change="onTryoutFilterChange(($event.target as HTMLSelectElement).value)"
          >
            <option v-if="activeTryoutPackage" :value="activeTryoutPackage.id">
              {{ activeTryoutPackage.title }} (TO Aktif) — {{ activeTryoutPackage.participant_count }} peserta
            </option>
            <option value="random">Tryout Acak (Tanpa Paket)</option>
            <option value="">Semua Tryout SKD</option>
          </select>
        </label>

        <div
          v-else-if="activeTab === 'practice'"
          class="subtest-filter"
          role="group"
          aria-label="Filter subtes latihan"
        >
          <button
            v-for="sub in SUBTESTS"
            :key="sub.code"
            type="button"
            class="subtest-btn"
            :class="{ active: selectedCategory === sub.code }"
            :aria-pressed="selectedCategory === sub.code"
            @click="selectSubtest(sub.code)"
          >
            <component :is="sub.icon" :size="14" :stroke-width="2" aria-hidden="true" />
            <span>{{ sub.code }}</span>
          </button>
        </div>

        <label v-else-if="activeTab === 'bank' && packageOptions.length > 0" class="filter-select">
          <span class="sr-only">Pilih paket bank soal</span>
          <select
            :value="selectedBankPackageId"
            aria-label="Pilih paket bank soal"
            @change="onBankPackageChange(($event.target as HTMLSelectElement).value)"
          >
            <option v-for="pkg in packageOptions" :key="pkg.id" :value="pkg.id">
              {{ pkg.title }}{{ pkg.is_active_tryout ? ' (TO Aktif)' : '' }} — {{ pkg.participant_count }} peserta
            </option>
          </select>
        </label>
      </div>

      <div v-if="errorMsg" class="alert" role="alert">{{ errorMsg }}</div>
      <div v-else-if="loading" class="empty">Memuat peringkat...</div>

      <template v-else-if="data">
        <div v-if="data.my_best" class="my-best tabular-nums">
          <span v-if="activeTab === 'practice'">Subtes: <strong>{{ selectedCategory }}</strong></span>
          <span>Peringkat kamu saat ini: <strong>#{{ data.my_best.rank }}</strong></span>
          <span>
            Skor terbaik:
            <strong>{{ activeTab === 'practice' ? getSubtestScore(data.my_best) : data.my_best.total_score }}</strong>
          </span>
          <span>Waktu: <strong>{{ formatDuration(data.my_best.duration_seconds) }}</strong></span>
        </div>

        <div v-if="data.entries.length === 0" class="empty">
          {{ emptyMessage }}
        </div>

        <div v-else class="table-wrap">
          <table>
            <thead>
              <tr v-if="activeTab === 'practice'">
                <th>#</th>
                <th>Peserta</th>
                <th class="num">Skor {{ selectedCategory }}</th>
                <th class="num">Soal</th>
                <th class="num">Durasi</th>
              </tr>
              <tr v-else>
                <th>#</th>
                <th>Peserta</th>
                <th class="num">TWK</th>
                <th class="num">TIU</th>
                <th class="num">TKP</th>
                <th class="num">Total</th>
                <th class="num">Durasi</th>
                <th>Status</th>
              </tr>
            </thead>
            <tbody>
              <tr v-for="entry in data.entries" :key="entry.user_id" :class="{ me: entry.is_me }">
                <td class="rank tabular-nums">{{ entry.rank }}</td>
                <td class="name">
                  {{ entry.user_name }}
                  <span v-if="entry.is_me" class="me-tag">Kamu</span>
                </td>

                <template v-if="activeTab === 'practice'">
                  <td class="num tabular-nums total">{{ getSubtestScore(entry) }}</td>
                  <td class="num tabular-nums muted">{{ entry.total_questions }}</td>
                  <td class="num tabular-nums muted">{{ formatDuration(entry.duration_seconds) }}</td>
                </template>

                <template v-else>
                  <td class="num tabular-nums">{{ entry.twk_score }}</td>
                  <td class="num tabular-nums">{{ entry.tiu_score }}</td>
                  <td class="num tabular-nums">{{ entry.tkp_score }}</td>
                  <td class="num tabular-nums total">{{ entry.total_score }}</td>
                  <td class="num tabular-nums muted">{{ formatDuration(entry.duration_seconds) }}</td>
                  <td>
                    <span class="badge" :class="entry.passed ? 'pass' : 'fail'">
                      {{ entry.passed ? 'Lulus PG' : 'Belum PG' }}
                    </span>
                  </td>
                </template>
              </tr>
            </tbody>
          </table>
        </div>
      </template>
    </div>
  </section>
</template>

<style scoped>
.page {
  padding: 28px 0 72px;
  display: flex;
  flex-direction: column;
  gap: 18px;
}

.page.in-dashboard {
  width: 100%;
  padding: 0 0 20px;
  gap: 14px;
}

.back-link {
  display: inline-flex;
  align-items: center;
  align-self: flex-start;
  gap: 6px;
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
  border-color: var(--border-strong);
  background: var(--surface-muted);
}

.page.in-dashboard .back-link {
  padding: 5px 10px 5px 7px;
  font-size: 0.78rem;
}

.header {
  display: flex;
  flex-wrap: wrap;
  justify-content: space-between;
  align-items: flex-end;
  gap: 16px;
}

.page.in-dashboard .header {
  gap: 12px;
}

.title {
  margin: 0;
  font-size: 1.6rem;
  font-weight: 800;
  letter-spacing: -0.025em;
}

.page.in-dashboard .title {
  font-size: 1.25rem;
}

.header p {
  margin: 6px 0 0;
  color: var(--text-muted);
  font-size: 0.925rem;
  max-width: 580px;
}

.page.in-dashboard .header p {
  margin-top: 3px;
  font-size: 0.85rem;
  max-width: none;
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
  white-space: nowrap;
  transition: opacity 150ms ease, transform 150ms ease;
}

.btn-primary:hover {
  opacity: 0.9;
  transform: translateY(-1px);
}

.page.in-dashboard .btn-primary {
  min-height: 36px;
  padding: 0 14px;
  font-size: 0.825rem;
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
  min-height: 40px;
  padding: 0 14px;
  border-radius: var(--radius-pill);
  border: 1px solid var(--border);
  background: var(--surface);
  color: var(--text-muted);
  font-size: 0.85rem;
  font-weight: 600;
  white-space: nowrap;
  transition: background-color 150ms ease, border-color 150ms ease, color 150ms ease;
}

.page.in-dashboard .tabs button {
  min-height: 36px;
  padding: 0 13px;
  font-size: 0.82rem;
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
  gap: 14px;
}

.panel-toolbar {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 12px;
  flex-wrap: wrap;
}

.scope-note {
  margin: 0;
  color: var(--text-muted);
  font-size: 0.84rem;
}

.filter-select select {
  min-height: 38px;
  max-width: 100%;
  padding: 0 12px;
  border-radius: var(--radius-sm);
  border: 1px solid var(--border-strong);
  background: var(--surface);
  color: var(--text);
  font-family: inherit;
  font-size: 0.83rem;
  font-weight: 500;
  cursor: pointer;
}

.filter-select select:focus-visible {
  outline: 2px solid var(--accent);
  outline-offset: 1px;
  border-color: var(--accent);
}

.subtest-filter {
  display: inline-flex;
  align-items: center;
  gap: 4px;
  padding: 3px;
  border-radius: var(--radius-pill);
  border: 1px solid var(--border);
  background: var(--surface-muted);
}

.subtest-btn {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  min-height: 32px;
  padding: 0 12px;
  border: none;
  border-radius: var(--radius-pill);
  background: transparent;
  color: var(--text-muted);
  font-size: 0.8rem;
  font-weight: 600;
  transition: background-color 150ms ease, color 150ms ease, box-shadow 150ms ease;
}

.subtest-btn:hover {
  color: var(--text);
}

.subtest-btn:focus-visible {
  outline: 2px solid var(--accent);
  outline-offset: 1px;
}

.subtest-btn.active {
  background: var(--surface);
  color: var(--accent);
  box-shadow: 0 1px 2px rgba(15, 23, 42, 0.08);
}

.sr-only {
  position: absolute;
  width: 1px;
  height: 1px;
  overflow: hidden;
  clip: rect(0, 0, 0, 0);
  white-space: nowrap;
}

.my-best {
  display: flex;
  flex-wrap: wrap;
  gap: 18px;
  padding: 12px 16px;
  border-radius: var(--radius-md);
  border: 1px solid color-mix(in srgb, var(--accent) 40%, var(--border));
  background: var(--accent-soft);
  font-size: 0.88rem;
}

.page.in-dashboard .my-best {
  gap: 14px;
  padding: 10px 14px;
  border-radius: var(--radius-sm);
  font-size: 0.825rem;
}

.table-wrap {
  overflow-x: auto;
  background: var(--surface);
  border: 1px solid var(--border);
  border-radius: var(--radius-md);
}

.page.in-dashboard .table-wrap {
  border-radius: var(--radius-sm);
}

table {
  width: 100%;
  border-collapse: collapse;
  font-size: 0.9rem;
}

.page.in-dashboard table {
  font-size: 0.825rem;
}

th,
td {
  padding: 12px 14px;
  border-bottom: 1px solid var(--border);
  text-align: left;
  white-space: nowrap;
}

.page.in-dashboard th,
.page.in-dashboard td {
  padding: 9px 12px;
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
  font-weight: 700;
  padding: 2px 7px;
  border-radius: var(--radius-pill);
  background: var(--primary);
  color: var(--primary-contrast);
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
  padding: 36px 20px;
  background: var(--surface);
  border: 1px solid var(--border);
  border-radius: var(--radius-md);
  text-align: center;
  color: var(--text-muted);
  font-size: 0.9rem;
}

.page.in-dashboard .empty {
  padding: 24px 18px;
  border-radius: var(--radius-sm);
  font-size: 0.85rem;
}

.alert {
  padding: 12px 14px;
  border-radius: var(--radius-sm);
  border: 1px solid var(--status-danger);
  color: var(--status-danger);
  background: var(--surface);
  font-size: 0.85rem;
}

@media (max-width: 640px) {
  .filter-select {
    width: 100%;
  }

  .filter-select select {
    width: 100%;
  }

  .subtest-filter {
    width: 100%;
  }

  .subtest-btn {
    flex: 1;
    justify-content: center;
    min-height: 38px;
  }
}

@media (prefers-reduced-motion: reduce) {
  .back-link,
  .btn-primary,
  .tabs button,
  .subtest-btn {
    transition: none;
  }
}
</style>
