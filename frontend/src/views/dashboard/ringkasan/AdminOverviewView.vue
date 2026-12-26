<script setup lang="ts">
import { computed, onMounted, ref, type Component } from 'vue'
import { BarChart3, Globe, RefreshCw, ShieldAlert, Users } from '@lucide/vue'
import { api, ApiError, type AdminOverview, type TrafficRange } from '../../../lib/api'
import { alertError, toastSuccess } from '../../../lib/alert'
import { formatTime } from './utils'
import OverviewTrafficTab from './tab/OverviewTrafficTab.vue'
import OverviewIpsTab from './tab/OverviewIpsTab.vue'
import OverviewUsersTab from './tab/OverviewUsersTab.vue'
import OverviewAlertsTab from './tab/OverviewAlertsTab.vue'

type OverviewTab = 'traffic' | 'ips' | 'users' | 'alerts'

interface TabItem {
  id: OverviewTab
  label: string
  ariaLabel: string
  icon: Component
  badge?: number
  badgeTone?: 'default' | 'warn' | 'danger'
}

const RANGE_OPTIONS: { value: TrafficRange; label: string }[] = [
  { value: '1h', label: '1 Jam' },
  { value: '24h', label: '24 Jam' },
  { value: '7d', label: '7 Hari' },
]

const selectedRange = ref<TrafficRange>('24h')
const activeTab = ref<OverviewTab>('traffic')
const overview = ref<AdminOverview | null>(null)
const loading = ref(true)
const refreshing = ref(false)
const errorMsg = ref('')
const tabRefs = ref<(HTMLButtonElement | null)[]>([])

const tabs = computed<TabItem[]>(() => {
  const data = overview.value
  return [
    {
      id: 'traffic',
      label: 'Ringkasan',
      ariaLabel: 'Ringkasan & Grafik',
      icon: BarChart3,
    },
    {
      id: 'ips',
      label: 'Trafik IP',
      ariaLabel: 'Trafik IP & Deteksi Spam',
      icon: Globe,
      badge: data?.top_ips.length ?? 0,
      badgeTone: (data?.traffic_summary.suspicious_ip_count ?? 0) > 0 ? 'warn' : 'default',
    },
    {
      id: 'users',
      label: 'User Teraktif',
      ariaLabel: 'Trafik User Teraktif',
      icon: Users,
      badge: data?.top_users.length ?? 0,
      badgeTone: 'default',
    },
    {
      id: 'alerts',
      label: 'Peringatan',
      ariaLabel: 'Peringatan Keamanan',
      icon: ShieldAlert,
      badge: data?.recent_alerts.length ?? 0,
      badgeTone: (data?.recent_alerts.length ?? 0) > 0 ? 'danger' : 'default',
    },
  ]
})

function setTabRef(el: unknown, index: number) {
  tabRefs.value[index] = el instanceof HTMLButtonElement ? el : null
}

function handleTabKeydown(event: KeyboardEvent, index: number) {
  const list = tabs.value
  if (list.length === 0) return

  let nextIndex = -1
  if (event.key === 'ArrowRight') {
    nextIndex = (index + 1) % list.length
  } else if (event.key === 'ArrowLeft') {
    nextIndex = (index - 1 + list.length) % list.length
  } else if (event.key === 'Home') {
    nextIndex = 0
  } else if (event.key === 'End') {
    nextIndex = list.length - 1
  } else {
    return
  }

  event.preventDefault()
  const nextTab = list[nextIndex]
  if (!nextTab) return
  activeTab.value = nextTab.id
  tabRefs.value[nextIndex]?.focus()
}

async function fetchOverview(isRefresh = false) {
  if (isRefresh) {
    refreshing.value = true
  } else {
    loading.value = true
  }
  errorMsg.value = ''
  try {
    overview.value = await api.adminOverview(selectedRange.value)
    if (isRefresh) {
      toastSuccess('Data diperbarui', 'Ringkasan trafik terbaru berhasil dimuat.')
    }
  } catch (err) {
    errorMsg.value = err instanceof ApiError ? err.message : 'Gagal memuat ringkasan trafik admin.'
    alertError('Gagal Memuat Ringkasan', errorMsg.value)
  } finally {
    loading.value = false
    refreshing.value = false
  }
}

function selectRange(next: TrafficRange) {
  if (selectedRange.value === next) return
  selectedRange.value = next
  fetchOverview(Boolean(overview.value))
}

const lastUpdatedLabel = computed(() => {
  if (!overview.value?.generated_at) return ''
  return formatTime(overview.value.generated_at)
})

onMounted(() => fetchOverview(false))
</script>

<template>
  <section class="admin-overview" aria-label="Ringkasan admin dan trafik">
    <div class="overview-header">
      <div class="header-copy">
        <h2>Ringkasan Trafik &amp; Keamanan</h2>
        <p>
          Pantau metrik platform, grafik trafik, IP mencurigakan, dan peringatan keamanan.
          <span v-if="lastUpdatedLabel" class="updated-at tabular-nums">
            Diperbarui {{ lastUpdatedLabel }} WIB
          </span>
        </p>
      </div>

      <div class="header-actions">
        <div class="range-group" role="group" aria-label="Rentang waktu trafik">
          <button
            v-for="opt in RANGE_OPTIONS"
            :key="opt.value"
            type="button"
            class="range-btn"
            :class="{ active: selectedRange === opt.value }"
            :aria-pressed="selectedRange === opt.value"
            @click="selectRange(opt.value)"
          >
            {{ opt.label }}
          </button>
        </div>

        <button
          type="button"
          class="refresh-btn"
          :disabled="loading || refreshing"
          @click="fetchOverview(true)"
        >
          <RefreshCw :size="15" :stroke-width="2" :class="{ 'icon-spin': refreshing }" aria-hidden="true" />
          <span>{{ refreshing ? 'Memuat...' : 'Muat Ulang' }}</span>
        </button>
      </div>
    </div>

    <div v-if="errorMsg" class="alert-box" role="alert">
      <span>{{ errorMsg }}</span>
      <button type="button" class="retry-btn" @click="fetchOverview(false)">Coba Lagi</button>
    </div>

    <div v-else-if="loading" class="skeleton-stack" aria-busy="true" aria-label="Memuat ringkasan trafik">
      <div class="skeleton-bar"></div>
      <div class="skeleton-kpis">
        <div v-for="n in 4" :key="n" class="skeleton-card"></div>
      </div>
      <div class="skeleton-panel"></div>
    </div>

    <template v-else-if="overview">
      <nav class="overview-tabs" role="tablist" aria-label="Bagian ringkasan admin">
        <button
          v-for="(tab, idx) in tabs"
          :id="`overview-tab-${tab.id}`"
          :key="tab.id"
          :ref="(el) => setTabRef(el, idx)"
          type="button"
          role="tab"
          :aria-selected="activeTab === tab.id"
          :aria-controls="`overview-panel-${tab.id}`"
          :aria-label="tab.ariaLabel"
          :tabindex="activeTab === tab.id ? 0 : -1"
          class="tab-btn"
          :class="{ active: activeTab === tab.id }"
          @click="activeTab = tab.id"
          @keydown="handleTabKeydown($event, idx)"
        >
          <span class="tab-icon" aria-hidden="true">
            <component :is="tab.icon" :size="14" :stroke-width="2" />
          </span>
          <span class="tab-label">{{ tab.label }}</span>
          <span
            v-if="tab.badge !== undefined"
            class="tab-badge tabular-nums"
            :class="{
              warn: tab.badgeTone === 'warn',
              danger: tab.badgeTone === 'danger',
            }"
          >
            {{ tab.badge }}
          </span>
        </button>
      </nav>

      <div
        :id="`overview-panel-${activeTab}`"
        class="tab-panel"
        role="tabpanel"
        :aria-labelledby="`overview-tab-${activeTab}`"
      >
        <OverviewTrafficTab v-if="activeTab === 'traffic'" :overview="overview" />
        <OverviewIpsTab
          v-else-if="activeTab === 'ips'"
          :ips="overview.top_ips"
          :suspicious-count="overview.traffic_summary.suspicious_ip_count"
        />
        <OverviewUsersTab v-else-if="activeTab === 'users'" :users="overview.top_users" />
        <OverviewAlertsTab v-else :alerts="overview.recent_alerts" />
      </div>
    </template>
  </section>
</template>

<style scoped>
.admin-overview {
  display: flex;
  flex-direction: column;
  gap: 20px;
}

.overview-header {
  display: flex;
  align-items: flex-end;
  justify-content: space-between;
  gap: 14px;
  flex-wrap: wrap;
}

.header-copy h2 {
  margin: 0;
  font-size: 1.4rem;
  font-weight: 800;
  letter-spacing: -0.025em;
  color: var(--text);
}

.header-copy p {
  margin: 5px 0 0;
  font-size: 0.87rem;
  color: var(--text-muted);
  display: flex;
  align-items: center;
  flex-wrap: wrap;
  gap: 8px;
}

.updated-at {
  display: inline-flex;
  align-items: center;
  padding: 2px 9px;
  border-radius: var(--radius-pill);
  background: var(--surface-muted);
  border: 1px solid var(--border);
  color: var(--text-subtle);
  font-size: 0.72rem;
  font-weight: 500;
}

.header-actions {
  display: flex;
  align-items: center;
  gap: 10px;
  flex-wrap: wrap;
}

.range-group {
  display: inline-flex;
  padding: 3px;
  gap: 2px;
  border-radius: 10px;
  border: 1px solid var(--border);
  background: var(--surface-muted);
}

.range-btn {
  min-height: 32px;
  padding: 0 12px;
  border: 1px solid transparent;
  border-radius: 7px;
  background: transparent;
  font-size: 0.78rem;
  font-weight: 600;
  color: var(--text-muted);
  transition: background-color 150ms ease, color 150ms ease, border-color 150ms ease, box-shadow 150ms ease;
}

.range-btn:hover {
  color: var(--text);
}

.range-btn.active {
  background: var(--surface);
  border-color: var(--border);
  color: var(--accent);
  box-shadow: 0 1px 2px rgba(28, 29, 26, 0.06);
}

[data-theme='dark'] .range-btn.active {
  box-shadow: 0 1px 3px rgba(0, 0, 0, 0.35);
}

.refresh-btn {
  display: inline-flex;
  align-items: center;
  gap: 7px;
  min-height: 40px;
  padding: 0 14px;
  border-radius: 10px;
  border: 1px solid var(--border);
  background: var(--surface);
  color: var(--text);
  font-size: 0.82rem;
  font-weight: 600;
  transition: background-color 150ms ease, border-color 150ms ease, color 150ms ease;
}

.refresh-btn:hover:not(:disabled) {
  background: var(--surface-subtle);
  border-color: var(--border-strong);
  color: var(--accent);
}

.refresh-btn:disabled {
  opacity: 0.6;
  cursor: default;
}

/* Compact minimalist segmented tabs */
.overview-tabs {
  display: inline-flex;
  align-items: center;
  gap: 2px;
  width: fit-content;
  max-width: 100%;
  padding: 3px;
  border-radius: 9px;
  border: 1px solid var(--border);
  background: var(--surface-muted);
  overflow-x: auto;
  scrollbar-width: none;
}

.overview-tabs::-webkit-scrollbar {
  display: none;
}

.tab-btn {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  min-height: 32px;
  padding: 0 11px;
  border: 1px solid transparent;
  border-radius: 6px;
  background: transparent;
  color: var(--text-muted);
  font-size: 0.8rem;
  font-weight: 500;
  white-space: nowrap;
  flex-shrink: 0;
  transition: background-color 150ms ease, border-color 150ms ease, color 150ms ease, box-shadow 150ms ease;
}

.tab-btn:hover:not(.active) {
  color: var(--text);
}

.tab-btn.active {
  background: var(--surface);
  border-color: var(--border);
  color: var(--text);
  font-weight: 600;
  box-shadow: 0 1px 2px rgba(28, 29, 26, 0.06);
}

[data-theme='dark'] .tab-btn.active {
  box-shadow: 0 1px 3px rgba(0, 0, 0, 0.35);
}

.tab-icon {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  color: var(--text-subtle);
  flex-shrink: 0;
  transition: color 150ms ease;
}

.tab-btn:hover:not(.active) .tab-icon {
  color: var(--text-muted);
}

.tab-btn.active .tab-icon {
  color: var(--accent);
}

.tab-badge {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  min-width: 18px;
  height: 17px;
  padding: 0 5px;
  border-radius: var(--radius-pill);
  background: color-mix(in srgb, var(--text) 7%, transparent);
  color: var(--text-muted);
  font-size: 0.66rem;
  font-weight: 600;
  line-height: 1;
  flex-shrink: 0;
  transition: background-color 150ms ease, color 150ms ease;
}

.tab-btn.active .tab-badge:not(.warn):not(.danger) {
  background: var(--accent-soft);
  color: var(--accent);
}

.tab-badge.warn {
  background: color-mix(in srgb, var(--status-flagged) 15%, transparent);
  color: var(--status-flagged);
}

.tab-badge.danger {
  background: color-mix(in srgb, var(--status-danger) 15%, transparent);
  color: var(--status-danger);
}

.tab-panel {
  animation: tabFadeIn 180ms ease;
}

@keyframes tabFadeIn {
  from {
    opacity: 0;
    transform: translateY(4px);
  }
  to {
    opacity: 1;
    transform: translateY(0);
  }
}

/* Calm loading skeleton */
.skeleton-stack {
  display: flex;
  flex-direction: column;
  gap: 16px;
}

.skeleton-bar,
.skeleton-card,
.skeleton-panel {
  border-radius: var(--radius-md);
  border: 1px solid var(--border);
  background: var(--surface-muted);
  animation: skeletonPulse 1.4s ease-in-out infinite;
}

.skeleton-bar {
  width: min(440px, 100%);
  height: 40px;
  border-radius: 9px;
}

.skeleton-kpis {
  display: grid;
  grid-template-columns: repeat(4, minmax(0, 1fr));
  gap: 14px;
}

.skeleton-card {
  height: 112px;
}

.skeleton-panel {
  height: 240px;
}

@keyframes skeletonPulse {
  0%, 100% {
    opacity: 1;
  }
  50% {
    opacity: 0.55;
  }
}

.alert-box {
  padding: 16px 18px;
  border-radius: var(--radius-md);
  border: 1px solid color-mix(in srgb, var(--status-danger) 40%, var(--border));
  background: color-mix(in srgb, var(--status-danger) 6%, var(--surface));
  font-size: 0.86rem;
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 12px;
  color: var(--status-danger);
}

.retry-btn {
  min-height: 36px;
  padding: 0 14px;
  border-radius: var(--radius-sm);
  border: 1px solid currentColor;
  background: transparent;
  font-size: 0.8rem;
  font-weight: 600;
  white-space: nowrap;
}

.retry-btn:hover {
  background: color-mix(in srgb, var(--status-danger) 10%, transparent);
}

@media (max-width: 1024px) {
  .skeleton-kpis {
    grid-template-columns: repeat(2, minmax(0, 1fr));
  }
}

@media (max-width: 520px) {
  .overview-header {
    align-items: stretch;
  }

  .header-actions {
    width: 100%;
    justify-content: space-between;
  }

  .skeleton-kpis {
    grid-template-columns: 1fr;
  }
}
</style>
