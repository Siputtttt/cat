<script setup lang="ts">
import { Users } from '@lucide/vue'
import type { UserTrafficEntry } from '../../../../lib/api'
import { formatNumber, formatTime, roleLabel } from '../utils'

defineProps<{
  users: UserTrafficEntry[]
}>()

function initialsOf(name: string): string {
  const parts = name.trim().split(/\s+/).slice(0, 2)
  return parts.map((p) => p[0]?.toUpperCase() ?? '').join('') || 'U'
}

function roleClass(role: string): string {
  if (role === 'superadmin') return 'role-superadmin'
  if (role === 'admin') return 'role-admin'
  return 'role-user'
}
</script>

<template>
  <section class="panel-card" aria-label="Trafik user aktif">
    <div class="panel-head">
      <div>
        <h3>Trafik User Teraktif</h3>
        <p class="panel-sub">Pengguna terautentikasi dengan jumlah request terbanyak pada rentang waktu terpilih.</p>
      </div>
      <span v-if="users.length > 0" class="summary-pill tabular-nums">
        {{ users.length }} pengguna tercatat
      </span>
    </div>

    <div v-if="users.length === 0" class="empty-state">
      <span class="empty-icon" aria-hidden="true">
        <Users :size="20" :stroke-width="1.9" />
      </span>
      <strong>Belum ada aktivitas pengguna</strong>
      <span>Pengguna yang login dan mengakses API pada rentang waktu ini akan muncul di sini.</span>
    </div>

    <div v-else class="table-wrap">
      <table>
        <thead>
          <tr>
            <th>Pengguna</th>
            <th>Role</th>
            <th class="num">Req</th>
            <th class="num">IP Unik</th>
            <th class="num">Error</th>
            <th>Endpoint Terakhir</th>
            <th>Terakhir Aktif</th>
          </tr>
        </thead>
        <tbody>
          <tr v-for="u in users" :key="u.user_id">
            <td>
              <div class="user-row">
                <span class="avatar" aria-hidden="true">{{ initialsOf(u.user_name) }}</span>
                <div class="user-cell">
                  <strong>{{ u.user_name }}</strong>
                  <span>{{ u.user_email }}</span>
                </div>
              </div>
            </td>
            <td>
              <span class="role-badge" :class="roleClass(u.user_role)">
                {{ roleLabel(u.user_role) }}
              </span>
            </td>
            <td class="num tabular-nums strong">{{ formatNumber(u.request_count) }}</td>
            <td class="num tabular-nums muted">{{ formatNumber(u.unique_ips) }}</td>
            <td class="num tabular-nums" :class="u.error_count > 0 ? 'txt-warn' : 'muted'">
              {{ formatNumber(u.error_count) }}
            </td>
            <td class="mono path-cell" :title="u.last_path">{{ u.last_path }}</td>
            <td class="tabular-nums muted nowrap">{{ formatTime(u.last_seen_at) }}</td>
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

.summary-pill {
  display: inline-flex;
  align-items: center;
  min-height: 28px;
  padding: 0 10px;
  border-radius: var(--radius-pill);
  border: 1px solid var(--border);
  background: var(--surface-subtle);
  color: var(--text-muted);
  font-size: 0.74rem;
  font-weight: 600;
  white-space: nowrap;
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

.txt-warn {
  color: var(--status-flagged);
  font-weight: 700;
}

.role-badge {
  display: inline-flex;
  align-items: center;
  padding: 3px 9px;
  border-radius: var(--radius-pill);
  font-size: 0.71rem;
  font-weight: 600;
  white-space: nowrap;
}

.role-superadmin {
  background: var(--accent-soft);
  color: var(--accent);
}

.role-admin {
  background: color-mix(in srgb, var(--status-flagged) 14%, transparent);
  color: var(--status-flagged);
}

.role-user {
  background: var(--surface-muted);
  color: var(--text-muted);
}

.user-row {
  display: flex;
  align-items: center;
  gap: 10px;
  min-width: 0;
}

.avatar {
  width: 30px;
  height: 30px;
  border-radius: 50%;
  background: var(--surface-muted);
  border: 1px solid var(--border);
  color: var(--text-muted);
  font-size: 0.7rem;
  font-weight: 700;
  display: inline-flex;
  align-items: center;
  justify-content: center;
  flex-shrink: 0;
}

.user-cell {
  display: flex;
  flex-direction: column;
  min-width: 0;
}

.user-cell strong {
  font-size: 0.82rem;
  font-weight: 600;
  color: var(--text);
  line-height: 1.3;
}

.user-cell span {
  font-size: 0.73rem;
  color: var(--text-subtle);
}
</style>
