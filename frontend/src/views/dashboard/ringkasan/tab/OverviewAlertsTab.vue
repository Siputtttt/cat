<script setup lang="ts">
import { computed, ref } from 'vue'
import { ShieldAlert, ShieldCheck } from '@lucide/vue'
import type { TrafficAlertEntry } from '../../../../lib/api'
import { alertBadgeClass, alertReason, formatNumber, formatTime } from '../utils'

type AlertFilter = 'all' | 'critical' | 'access'

const props = defineProps<{
  alerts: TrafficAlertEntry[]
}>()

const filter = ref<AlertFilter>('all')

function isCritical(alert: TrafficAlertEntry): boolean {
  return alert.is_rate_limited || alert.status_code === 429 || alert.status_code >= 500
}

function isAccess(alert: TrafficAlertEntry): boolean {
  return alert.status_code === 401 || alert.status_code === 403
}

const criticalCount = computed(() => props.alerts.filter(isCritical).length)
const accessCount = computed(() => props.alerts.filter(isAccess).length)

const filteredAlerts = computed(() => {
  if (filter.value === 'critical') return props.alerts.filter(isCritical)
  if (filter.value === 'access') return props.alerts.filter(isAccess)
  return props.alerts
})
</script>

<template>
  <section class="panel-card" aria-label="Peringatan trafik terbaru">
    <div class="panel-head">
      <div>
        <h3>Peringatan Keamanan Terbaru</h3>
        <p class="panel-sub">Daftar request 429, 403, 401, dan 5xx paling baru pada rentang waktu terpilih.</p>
      </div>

      <div v-if="alerts.length > 0" class="filter-group" role="group" aria-label="Filter peringatan">
        <button
          type="button"
          class="filter-btn"
          :class="{ active: filter === 'all' }"
          :aria-pressed="filter === 'all'"
          @click="filter = 'all'"
        >
          Semua
          <span class="filter-count tabular-nums">{{ alerts.length }}</span>
        </button>
        <button
          type="button"
          class="filter-btn"
          :class="{ active: filter === 'critical' }"
          :aria-pressed="filter === 'critical'"
          @click="filter = 'critical'"
        >
          Kritis
          <span class="filter-count tabular-nums" :class="{ danger: criticalCount > 0 }">
            {{ criticalCount }}
          </span>
        </button>
        <button
          type="button"
          class="filter-btn"
          :class="{ active: filter === 'access' }"
          :aria-pressed="filter === 'access'"
          @click="filter = 'access'"
        >
          Akses
          <span class="filter-count tabular-nums" :class="{ warn: accessCount > 0 }">
            {{ accessCount }}
          </span>
        </button>
      </div>
    </div>

    <div v-if="filteredAlerts.length === 0" class="empty-state">
      <span class="empty-icon" :class="{ ok: alerts.length === 0 }" aria-hidden="true">
        <ShieldCheck v-if="alerts.length === 0" :size="20" :stroke-width="1.9" />
        <ShieldAlert v-else :size="20" :stroke-width="1.9" />
      </span>
      <strong>
        {{ alerts.length === 0 ? 'Sistem aman tanpa peringatan' : 'Tidak ada peringatan pada filter ini' }}
      </strong>
      <span>
        {{
          alerts.length === 0
            ? 'Tidak ada kejadian 401, 403, 429, atau 5xx pada rentang waktu ini.'
            : 'Coba pilih kategori lain untuk melihat peringatan keamanan lainnya.'
        }}
      </span>
    </div>

    <div v-else class="table-wrap">
      <table>
        <thead>
          <tr>
            <th>Waktu</th>
            <th>Status</th>
            <th>Endpoint</th>
            <th>IP / User</th>
            <th class="num">Durasi</th>
          </tr>
        </thead>
        <tbody>
          <tr v-for="al in filteredAlerts" :key="al.id">
            <td class="tabular-nums muted nowrap">{{ formatTime(al.created_at) }}</td>
            <td>
              <span class="badge tabular-nums" :class="alertBadgeClass(al)">
                <i class="badge-dot" aria-hidden="true"></i>
                {{ al.status_code }} · {{ alertReason(al) }}
              </span>
            </td>
            <td class="mono path-cell" :title="`${al.method} ${al.path}`">
              <span class="method-pill">{{ al.method }}</span>
              <span>{{ al.path }}</span>
            </td>
            <td>
              <div class="user-cell">
                <span class="mono ip-inline tabular-nums">{{ al.ip_address }}</span>
                <span>{{ al.user_name || 'Anonim' }}</span>
              </div>
            </td>
            <td class="num tabular-nums muted">{{ formatNumber(al.duration_ms) }} ms</td>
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

.filter-btn.active .filter-count:not(.warn):not(.danger) {
  background: var(--accent-soft);
  color: var(--accent);
}

.filter-count.warn {
  background: color-mix(in srgb, var(--status-flagged) 16%, transparent);
  color: var(--status-flagged);
}

.filter-count.danger {
  background: color-mix(in srgb, var(--status-danger) 14%, transparent);
  color: var(--status-danger);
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
  max-width: 300px;
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
  color: var(--text-muted);
}

.method-pill {
  display: inline-flex;
  align-items: center;
  padding: 2px 6px;
  margin-right: 7px;
  border-radius: 5px;
  border: 1px solid var(--border);
  background: var(--surface-muted);
  color: var(--text);
  font-size: 0.68rem;
  font-weight: 700;
  letter-spacing: 0.02em;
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

.user-cell {
  display: flex;
  flex-direction: column;
  min-width: 0;
}

.user-cell span {
  font-size: 0.73rem;
  color: var(--text-subtle);
}

.ip-inline {
  color: var(--text) !important;
  font-weight: 600;
}
</style>
