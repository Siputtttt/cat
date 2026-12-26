<script setup lang="ts">
import { computed } from 'vue'
import {
  Activity,
  BarChart3,
  BookOpen,
  CheckCircle2,
  Globe,
  KeyRound,
  ServerCrash,
  ShieldBan,
  Timer,
  TriangleAlert,
  UserCheck,
  Users,
} from '@lucide/vue'
import type { AdminOverview } from '../../../../lib/api'
import { formatNumber } from '../utils'

const props = defineProps<{
  overview: AdminOverview
}>()

const maxSeriesTotal = computed(() => {
  const series = props.overview.traffic_series ?? []
  let peak = 1
  for (const item of series) {
    if (item.total_requests > peak) peak = item.total_requests
  }
  return peak
})

const midSeriesTotal = computed(() => Math.round(maxSeriesTotal.value / 2))

function barHeightPct(count: number): string {
  if (count <= 0) return '0%'
  return `${Math.max(6, Math.round((count / maxSeriesTotal.value) * 100))}%`
}

function errorSegmentPct(total: number, errors: number, rateLimited: number): string {
  const nonSpamErrors = Math.max(0, errors - rateLimited)
  if (nonSpamErrors <= 0 || total <= 0) return '0%'
  return `${Math.min(100, Math.round((nonSpamErrors / total) * 100))}%`
}

function spamSegmentPct(total: number, rateLimited: number): string {
  if (rateLimited <= 0 || total <= 0) return '0%'
  return `${Math.min(100, Math.round((rateLimited / total) * 100))}%`
}

function shouldShowLabel(index: number, total: number): boolean {
  if (total <= 8) return true
  const step = Math.ceil(total / 8)
  return index === 0 || index === total - 1 || index % step === 0
}
</script>

<template>
  <div class="tab-stack">
    <!-- Platform Snapshot -->
    <div class="kpi-grid">
      <article class="kpi-card">
        <div class="kpi-top">
          <span class="kpi-label">Total Pengguna</span>
          <span class="kpi-icon"><Users :size="15" :stroke-width="2" aria-hidden="true" /></span>
        </div>
        <strong class="kpi-value tabular-nums">{{ formatNumber(overview.total_users) }}</strong>
        <span class="kpi-hint tabular-nums">
          {{ overview.superadmin_count }} superadmin · {{ overview.admin_count }} admin · {{ overview.regular_user_count }} user
        </span>
      </article>

      <article class="kpi-card">
        <div class="kpi-top">
          <span class="kpi-label">Bank Soal</span>
          <span class="kpi-icon"><BookOpen :size="15" :stroke-width="2" aria-hidden="true" /></span>
        </div>
        <strong class="kpi-value tabular-nums">{{ formatNumber(overview.total_questions) }}</strong>
        <span class="kpi-hint">TWK, TIU, dan TKP siap pakai</span>
      </article>

      <article class="kpi-card">
        <div class="kpi-top">
          <span class="kpi-label">Sesi Ujian Aktif</span>
          <span class="kpi-icon"><Timer :size="15" :stroke-width="2" aria-hidden="true" /></span>
        </div>
        <strong class="kpi-value tabular-nums">{{ formatNumber(overview.active_sessions) }}</strong>
        <span class="kpi-hint">Sedang dikerjakan saat ini</span>
      </article>

      <article class="kpi-card">
        <div class="kpi-top">
          <span class="kpi-label">Sesi Selesai</span>
          <span class="kpi-icon"><CheckCircle2 :size="15" :stroke-width="2" aria-hidden="true" /></span>
        </div>
        <strong class="kpi-value tabular-nums">{{ formatNumber(overview.finished_sessions) }}</strong>
        <span class="kpi-hint">Total riwayat tersimpan</span>
      </article>
    </div>

    <!-- Traffic & Security Summary (unified card with internal hairline dividers) -->
    <section class="panel-card metrics-panel" aria-label="Metrik trafik dan keamanan">
      <div class="panel-head">
        <div>
          <h3>Trafik &amp; Keamanan API</h3>
          <p class="panel-sub">Ringkasan permintaan, autentikasi, dan kesehatan respons server.</p>
        </div>
      </div>

      <div class="metrics-grid">
        <div class="metric-cell">
          <div class="kpi-top">
            <span class="kpi-label">Total Request</span>
            <Activity :size="15" :stroke-width="1.9" class="metric-icon" aria-hidden="true" />
          </div>
          <strong class="metric-value tabular-nums">{{ formatNumber(overview.traffic_summary.total_requests) }}</strong>
          <span class="kpi-hint tabular-nums">
            Rata-rata respons {{ formatNumber(overview.traffic_summary.avg_duration_ms) }} ms
          </span>
        </div>

        <div class="metric-cell">
          <div class="kpi-top">
            <span class="kpi-label">IP Unik</span>
            <Globe :size="15" :stroke-width="1.9" class="metric-icon" aria-hidden="true" />
          </div>
          <strong class="metric-value tabular-nums">{{ formatNumber(overview.traffic_summary.unique_ips) }}</strong>
          <span class="kpi-hint tabular-nums">
            {{ formatNumber(overview.traffic_summary.suspicious_ip_count) }} IP perlu perhatian
          </span>
        </div>

        <div class="metric-cell">
          <div class="kpi-top">
            <span class="kpi-label">User Aktif</span>
            <UserCheck :size="15" :stroke-width="1.9" class="metric-icon" aria-hidden="true" />
          </div>
          <strong class="metric-value tabular-nums">{{ formatNumber(overview.traffic_summary.active_users) }}</strong>
          <span class="kpi-hint">Pengguna login beraktivitas</span>
        </div>

        <div class="metric-cell">
          <div class="kpi-top">
            <span class="kpi-label">Spam / Dibatasi (429)</span>
            <ShieldBan :size="15" :stroke-width="1.9" class="metric-icon" :class="{ danger: overview.traffic_summary.rate_limited_requests > 0 }" aria-hidden="true" />
          </div>
          <strong class="metric-value tabular-nums" :class="{ 'txt-danger': overview.traffic_summary.rate_limited_requests > 0 }">
            {{ formatNumber(overview.traffic_summary.rate_limited_requests) }}
          </strong>
          <span class="kpi-hint">Request terkena rate limit</span>
        </div>

        <div class="metric-cell">
          <div class="kpi-top">
            <span class="kpi-label">Login Gagal (401)</span>
            <KeyRound :size="15" :stroke-width="1.9" class="metric-icon" :class="{ warn: overview.traffic_summary.failed_logins > 0 }" aria-hidden="true" />
          </div>
          <strong class="metric-value tabular-nums" :class="{ 'txt-warn': overview.traffic_summary.failed_logins > 0 }">
            {{ formatNumber(overview.traffic_summary.failed_logins) }}
          </strong>
          <span class="kpi-hint">Percobaan autentikasi gagal</span>
        </div>

        <div class="metric-cell">
          <div class="kpi-top">
            <span class="kpi-label">Akses Ditolak (403)</span>
            <TriangleAlert :size="15" :stroke-width="1.9" class="metric-icon" :class="{ warn: overview.traffic_summary.forbidden_probes > 0 }" aria-hidden="true" />
          </div>
          <strong class="metric-value tabular-nums" :class="{ 'txt-warn': overview.traffic_summary.forbidden_probes > 0 }">
            {{ formatNumber(overview.traffic_summary.forbidden_probes) }}
          </strong>
          <span class="kpi-hint">Percobaan akses tanpa izin</span>
        </div>

        <div class="metric-cell">
          <div class="kpi-top">
            <span class="kpi-label">Error 4xx</span>
            <TriangleAlert :size="15" :stroke-width="1.9" class="metric-icon" aria-hidden="true" />
          </div>
          <strong class="metric-value tabular-nums">{{ formatNumber(overview.traffic_summary.error_4xx) }}</strong>
          <span class="kpi-hint">Termasuk 401, 403, 404, 429</span>
        </div>

        <div class="metric-cell">
          <div class="kpi-top">
            <span class="kpi-label">Error Server (5xx)</span>
            <ServerCrash :size="15" :stroke-width="1.9" class="metric-icon" :class="{ danger: overview.traffic_summary.error_5xx > 0 }" aria-hidden="true" />
          </div>
          <strong class="metric-value tabular-nums" :class="{ 'txt-danger': overview.traffic_summary.error_5xx > 0 }">
            {{ formatNumber(overview.traffic_summary.error_5xx) }}
          </strong>
          <span class="kpi-hint">Kegagalan internal API</span>
        </div>
      </div>
    </section>

    <!-- Traffic Series Chart -->
    <section class="panel-card" aria-label="Grafik trafik request">
      <div class="panel-head">
        <div>
          <h3>Volume Trafik Request</h3>
          <p class="panel-sub">Perbandingan request normal, error, dan spam (429) dalam rentang terpilih.</p>
        </div>
        <div class="legend">
          <span class="legend-item"><i class="dot dot-normal"></i>Total</span>
          <span class="legend-item"><i class="dot dot-error"></i>Error</span>
          <span class="legend-item"><i class="dot dot-spam"></i>Spam 429</span>
        </div>
      </div>

      <div v-if="overview.traffic_series.length === 0 || overview.traffic_summary.total_requests === 0" class="empty-inline">
        <span class="empty-icon" aria-hidden="true">
          <BarChart3 :size="20" :stroke-width="1.8" />
        </span>
        <strong>Belum ada trafik tercatat</strong>
        <span>Trafik API pada rentang waktu ini akan muncul otomatis saat pengguna mengakses aplikasi.</span>
      </div>

      <div v-else class="chart-wrap">
        <div class="chart-grid-area">
          <div class="y-axis tabular-nums" aria-hidden="true">
            <span>{{ formatNumber(maxSeriesTotal) }}</span>
            <span>{{ formatNumber(midSeriesTotal) }}</span>
            <span>0</span>
          </div>

          <div class="chart-stage">
            <div class="guide-lines" aria-hidden="true">
              <span class="guide-line"></span>
              <span class="guide-line"></span>
              <span class="guide-line guide-base"></span>
            </div>

            <div class="chart-bars" role="img" aria-label="Grafik batang trafik request per periode">
              <div
                v-for="(point, idx) in overview.traffic_series"
                :key="point.bucket"
                class="bar-col"
                :title="`${point.label} WIB — Total: ${point.total_requests}, Error: ${point.error_requests}, Spam 429: ${point.rate_limited_requests}`"
              >
                <div class="bar-track">
                  <div class="bar-total" :style="{ height: barHeightPct(point.total_requests) }">
                    <div
                      v-if="point.error_requests - point.rate_limited_requests > 0"
                      class="bar-error"
                      :style="{ height: errorSegmentPct(point.total_requests, point.error_requests, point.rate_limited_requests) }"
                    ></div>
                    <div
                      v-if="point.rate_limited_requests > 0"
                      class="bar-spam"
                      :style="{ height: spamSegmentPct(point.total_requests, point.rate_limited_requests) }"
                    ></div>
                  </div>
                </div>
                <span class="bar-label tabular-nums">
                  {{ shouldShowLabel(idx, overview.traffic_series.length) ? point.label : '' }}
                </span>
              </div>
            </div>
          </div>
        </div>
      </div>
    </section>
  </div>
</template>

<style scoped>
.tab-stack {
  display: flex;
  flex-direction: column;
  gap: 16px;
}

.kpi-grid {
  display: grid;
  grid-template-columns: repeat(4, minmax(0, 1fr));
  gap: 14px;
}

.kpi-card {
  padding: 18px 20px;
  border-radius: var(--radius-md);
  border: 1px solid var(--border);
  background: var(--surface);
  display: flex;
  flex-direction: column;
  gap: 6px;
  transition: border-color 160ms ease;
}

.kpi-card:hover {
  border-color: var(--border-strong);
}

.kpi-top {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 8px;
}

.kpi-label {
  font-size: 0.78rem;
  font-weight: 500;
  color: var(--text-muted);
}

.kpi-icon {
  width: 30px;
  height: 30px;
  border-radius: 8px;
  background: var(--accent-soft);
  color: var(--accent);
  display: inline-flex;
  align-items: center;
  justify-content: center;
  flex-shrink: 0;
}

.kpi-value {
  font-family: var(--font-heading);
  font-size: 1.75rem;
  line-height: 1.15;
  font-weight: 700;
  letter-spacing: -0.03em;
  color: var(--text);
}

.kpi-hint {
  font-size: 0.75rem;
  color: var(--text-subtle);
}

.panel-card {
  padding: 20px;
  border-radius: var(--radius-md);
  border: 1px solid var(--border);
  background: var(--surface);
  display: flex;
  flex-direction: column;
  gap: 16px;
  min-width: 0;
}

.metrics-panel {
  padding: 0;
  gap: 0;
  overflow: hidden;
}

.metrics-panel .panel-head {
  padding: 18px 20px;
  border-bottom: 1px solid var(--border);
}

.metrics-grid {
  display: grid;
  grid-template-columns: repeat(4, minmax(0, 1fr));
}

.metric-cell {
  padding: 16px 20px;
  display: flex;
  flex-direction: column;
  gap: 5px;
  border-right: 1px solid var(--border);
  border-bottom: 1px solid var(--border);
  transition: background-color 150ms ease;
}

.metric-cell:hover {
  background: var(--surface-subtle);
}

.metric-cell:nth-child(4n) {
  border-right: none;
}

.metric-cell:nth-last-child(-n + 4) {
  border-bottom: none;
}

.metric-icon {
  color: var(--text-subtle);
  flex-shrink: 0;
}

.metric-icon.warn {
  color: var(--status-flagged);
}

.metric-icon.danger {
  color: var(--status-danger);
}

.metric-value {
  font-family: var(--font-heading);
  font-size: 1.45rem;
  line-height: 1.2;
  font-weight: 700;
  letter-spacing: -0.025em;
  color: var(--text);
}

.txt-danger {
  color: var(--status-danger);
}

.txt-warn {
  color: var(--status-flagged);
}

.panel-head {
  display: flex;
  align-items: flex-start;
  justify-content: space-between;
  gap: 12px;
  flex-wrap: wrap;
}

.panel-head h3 {
  margin: 0;
  font-size: 1rem;
  font-weight: 700;
  letter-spacing: -0.015em;
}

.panel-sub {
  margin: 3px 0 0;
  font-size: 0.8rem;
  color: var(--text-subtle);
}

.legend {
  display: flex;
  align-items: center;
  gap: 14px;
  font-size: 0.78rem;
  color: var(--text-muted);
}

.legend-item {
  display: inline-flex;
  align-items: center;
  gap: 6px;
}

.dot {
  width: 8px;
  height: 8px;
  border-radius: 2px;
  display: inline-block;
}

.dot-normal {
  background: var(--accent);
}

.dot-error {
  background: var(--status-flagged);
}

.dot-spam {
  background: var(--status-danger);
}

.empty-inline {
  padding: 36px 20px;
  border-radius: var(--radius-sm);
  background: var(--surface-subtle);
  border: 1px dashed var(--border);
  color: var(--text-muted);
  font-size: 0.84rem;
  display: flex;
  flex-direction: column;
  align-items: center;
  gap: 6px;
  text-align: center;
}

.empty-inline strong {
  color: var(--text);
  font-size: 0.88rem;
  font-weight: 600;
}

.empty-icon {
  width: 40px;
  height: 40px;
  border-radius: 50%;
  background: var(--surface-muted);
  color: var(--text-subtle);
  display: inline-flex;
  align-items: center;
  justify-content: center;
  margin-bottom: 2px;
}

.chart-wrap {
  width: 100%;
  overflow-x: auto;
  padding-top: 6px;
}

.chart-grid-area {
  display: flex;
  align-items: stretch;
  gap: 10px;
  min-width: 340px;
}

.y-axis {
  display: flex;
  flex-direction: column;
  justify-content: space-between;
  padding-bottom: 22px;
  min-width: 28px;
  text-align: right;
  font-size: 0.7rem;
  color: var(--text-subtle);
  line-height: 1;
}

.chart-stage {
  position: relative;
  flex: 1;
  min-width: 0;
}

.guide-lines {
  position: absolute;
  inset: 0 0 22px 0;
  display: flex;
  flex-direction: column;
  justify-content: space-between;
  pointer-events: none;
}

.guide-line {
  width: 100%;
  border-top: 1px dashed var(--border);
}

.guide-base {
  border-top-style: solid;
  border-top-color: var(--border-strong);
}

.chart-bars {
  position: relative;
  z-index: 1;
  display: grid;
  grid-auto-flow: column;
  grid-auto-columns: minmax(14px, 1fr);
  gap: 8px;
  align-items: end;
}

.bar-col {
  display: flex;
  flex-direction: column;
  align-items: center;
  gap: 8px;
}

.bar-track {
  width: 100%;
  height: 168px;
  border-radius: 5px 5px 0 0;
  display: flex;
  align-items: flex-end;
  justify-content: center;
  overflow: hidden;
}

.bar-total {
  width: min(100%, 34px);
  border-radius: 5px 5px 0 0;
  background: var(--accent);
  display: flex;
  flex-direction: column;
  justify-content: flex-end;
  overflow: hidden;
  transition: height 180ms ease, opacity 150ms ease, filter 150ms ease;
}

.bar-col:hover .bar-total {
  filter: brightness(1.08);
}

.bar-col:hover .bar-label {
  color: var(--text);
  font-weight: 600;
}

.bar-error {
  width: 100%;
  background: var(--status-flagged);
}

.bar-spam {
  width: 100%;
  background: var(--status-danger);
}

.bar-label {
  font-size: 0.7rem;
  color: var(--text-subtle);
  min-height: 14px;
  line-height: 14px;
  white-space: nowrap;
  transition: color 150ms ease;
}

@media (max-width: 1024px) {
  .kpi-grid,
  .metrics-grid {
    grid-template-columns: repeat(2, minmax(0, 1fr));
  }

  .metric-cell:nth-child(4n) {
    border-right: 1px solid var(--border);
  }

  .metric-cell:nth-child(2n) {
    border-right: none;
  }

  .metric-cell:nth-last-child(-n + 4) {
    border-bottom: 1px solid var(--border);
  }

  .metric-cell:nth-last-child(-n + 2) {
    border-bottom: none;
  }
}

@media (max-width: 520px) {
  .kpi-grid,
  .metrics-grid {
    grid-template-columns: 1fr;
  }

  .metric-cell,
  .metric-cell:nth-child(4n),
  .metric-cell:nth-child(2n) {
    border-right: none;
    border-bottom: 1px solid var(--border);
  }

  .metric-cell:last-child {
    border-bottom: none;
  }
}
</style>
