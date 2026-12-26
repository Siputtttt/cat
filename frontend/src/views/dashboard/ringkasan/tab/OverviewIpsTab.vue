<script setup lang="ts">
import { computed, ref } from 'vue'
import { Globe, ShieldCheck } from '@lucide/vue'
import type { IPTrafficEntry } from '../../../../lib/api'
import { formatNumber, formatTime, riskLabel } from '../utils'

const props = defineProps<{
  ips: IPTrafficEntry[]
  suspiciousCount: number
}>()

const ipFilter = ref<'all' | 'suspicious'>('all')

const filteredIPs = computed<IPTrafficEntry[]>(() => {
  if (ipFilter.value === 'suspicious') {
    return props.ips.filter((item) => item.risk_level !== 'low')
  }
  return props.ips
})
</script>

<template>
  <section class="panel-card" aria-label="Trafik IP dan deteksi spam">
    <div class="panel-head">
      <div>
        <h3>Trafik IP &amp; Deteksi Spam</h3>
        <p class="panel-sub">
          Diurutkan berdasarkan indikasi spam (429), akses ditolak (403), login gagal (401), dan volume request.
        </p>
      </div>
      <div class="filter-group" role="group" aria-label="Filter daftar IP">
        <button
          type="button"
          class="filter-btn"
          :class="{ active: ipFilter === 'all' }"
          :aria-pressed="ipFilter === 'all'"
          @click="ipFilter = 'all'"
        >
          Semua
          <span class="filter-count tabular-nums">{{ ips.length }}</span>
        </button>
        <button
          type="button"
          class="filter-btn"
          :class="{ active: ipFilter === 'suspicious' }"
          :aria-pressed="ipFilter === 'suspicious'"
          @click="ipFilter = 'suspicious'"
        >
          Mencurigakan
          <span class="filter-count tabular-nums" :class="{ warn: suspiciousCount > 0 }">
            {{ suspiciousCount }}
          </span>
        </button>
      </div>
    </div>

    <div v-if="filteredIPs.length === 0" class="empty-state">
      <span class="empty-icon" :class="{ ok: ipFilter === 'suspicious' }" aria-hidden="true">
        <ShieldCheck v-if="ipFilter === 'suspicious'" :size="20" :stroke-width="1.9" />
        <Globe v-else :size="20" :stroke-width="1.9" />
      </span>
      <strong>
        {{ ipFilter === 'suspicious' ? 'Tidak ada IP mencurigakan' : 'Belum ada data trafik IP' }}
      </strong>
      <span>
        {{
          ipFilter === 'suspicious'
            ? 'Semua alamat IP pada rentang waktu ini berada dalam batas aktivitas normal.'
            : 'Daftar IP akan muncul otomatis setelah ada permintaan masuk ke API.'
        }}
      </span>
    </div>

    <div v-else class="table-wrap">
      <table>
        <thead>
          <tr>
            <th>Alamat IP</th>
            <th>Status</th>
            <th class="num">Total Req</th>
            <th class="num">429</th>
            <th class="num">401 Login</th>
            <th class="num">403</th>
            <th class="num">Error</th>
            <th class="num">User</th>
            <th>Path Terbanyak</th>
            <th>Terakhir Aktif</th>
          </tr>
        </thead>
        <tbody>
          <tr v-for="row in filteredIPs" :key="row.ip_address">
            <td class="mono tabular-nums strong">{{ row.ip_address }}</td>
            <td>
              <span class="badge" :class="`risk-${row.risk_level}`">
                <i class="badge-dot" aria-hidden="true"></i>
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
            <td class="num tabular-nums muted">{{ formatNumber(row.error_count) }}</td>
            <td class="num tabular-nums muted">{{ formatNumber(row.unique_users) }}</td>
            <td class="mono path-cell" :title="row.top_path">{{ row.top_path }}</td>
            <td class="tabular-nums muted nowrap">{{ formatTime(row.last_seen_at) }}</td>
          </tr>
        </tbody>
      </table>
    </div>
  </section>
</template>

<style scoped>
.panel-card {
  border-radius: var(--radius-md);
  border: 1px solid var(--border);
  background: var(--surface);
  overflow: hidden;
  min-width: 0;
}

.panel-head {
  padding: 18px 20px;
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

.filter-group {
  display: inline-flex;
  padding: 3px;
  gap: 2px;
  border-radius: 9px;
  border: 1px solid var(--border);
  background: var(--surface-muted);
}

.filter-btn {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  min-height: 32px;
  padding: 0 11px;
  border: 1px solid transparent;
  border-radius: 6px;
  background: transparent;
  font-size: 0.78rem;
  font-weight: 600;
  color: var(--text-muted);
  transition: background-color 150ms ease, color 150ms ease, border-color 150ms ease, box-shadow 150ms ease;
}

.filter-btn:hover:not(.active) {
  color: var(--text);
}

.filter-btn.active {
  background: var(--surface);
  border-color: var(--border);
  color: var(--text);
  box-shadow: 0 1px 2px rgba(28, 29, 26, 0.06);
}

[data-theme='dark'] .filter-btn.active {
  box-shadow: 0 1px 3px rgba(0, 0, 0, 0.35);
}

.filter-count {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  min-width: 18px;
  height: 18px;
  padding: 0 5px;
  border-radius: var(--radius-pill);
  background: color-mix(in srgb, var(--text) 7%, transparent);
  color: var(--text-muted);
  font-size: 0.68rem;
  font-weight: 600;
}

.filter-btn.active .filter-count:not(.warn) {
  background: var(--accent-soft);
  color: var(--accent);
}

.filter-count.warn {
  background: color-mix(in srgb, var(--status-flagged) 16%, transparent);
  color: var(--status-flagged);
}

.empty-state {
  padding: 40px 20px;
  border-top: 1px solid var(--border);
  background: var(--surface-subtle);
  display: flex;
  flex-direction: column;
  align-items: center;
  gap: 6px;
  text-align: center;
}

.empty-state strong {
  font-size: 0.9rem;
  font-weight: 600;
  color: var(--text);
}

.empty-state span:last-child {
  font-size: 0.82rem;
  color: var(--text-muted);
  max-width: 400px;
}

.empty-icon {
  width: 42px;
  height: 42px;
  border-radius: 50%;
  background: var(--surface-muted);
  color: var(--text-subtle);
  display: inline-flex;
  align-items: center;
  justify-content: center;
  margin-bottom: 2px;
}

.empty-icon.ok {
  background: color-mix(in srgb, var(--status-correct) 12%, transparent);
  color: var(--status-correct);
}

.table-wrap {
  width: 100%;
  overflow-x: auto;
  border-top: 1px solid var(--border);
}

table {
  width: 100%;
  border-collapse: collapse;
  font-size: 0.82rem;
}

th,
td {
  padding: 11px 16px;
  text-align: left;
  border-bottom: 1px solid var(--border);
  vertical-align: middle;
}

th {
  font-size: 0.72rem;
  font-weight: 600;
  color: var(--text-subtle);
  background: var(--surface-subtle);
  letter-spacing: 0.01em;
  white-space: nowrap;
}

tbody tr {
  transition: background-color 140ms ease;
}

tbody tr:last-child td {
  border-bottom: none;
}

tbody tr:hover {
  background: var(--surface-subtle);
}

.num {
  text-align: right;
  white-space: nowrap;
}

.strong {
  font-weight: 600;
  color: var(--text);
}

.muted {
  color: var(--text-muted);
}

.nowrap {
  white-space: nowrap;
}

.mono {
  font-family: var(--font-mono);
  font-size: 0.75rem;
}

.path-cell {
  max-width: 240px;
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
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

.badge {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  padding: 3px 9px;
  border-radius: var(--radius-pill);
  font-size: 0.71rem;
  font-weight: 600;
  white-space: nowrap;
}

.badge-dot {
  width: 6px;
  height: 6px;
  border-radius: 50%;
  background: currentColor;
  flex-shrink: 0;
}

.risk-high {
  background: color-mix(in srgb, var(--status-danger) 13%, transparent);
  color: var(--status-danger);
}

.risk-medium {
  background: color-mix(in srgb, var(--status-flagged) 15%, transparent);
  color: var(--status-flagged);
}

.risk-low {
  background: var(--surface-muted);
  color: var(--text-muted);
}
</style>
