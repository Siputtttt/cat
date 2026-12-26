<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import { FilePenLine, GraduationCap, Pencil, RefreshCw, Search, ShieldCheck, Trash2, UserPlus, Users, X } from '@lucide/vue'
import { api, ApiError, type AdminUser, type UserRole } from '../../../lib/api'
import { currentUser } from '../../../lib/auth'
import { alertError, confirmAction, toastSuccess } from '../../../lib/alert'

const ROLE_OPTIONS: { value: UserRole; label: string }[] = [
  { value: 'superadmin', label: 'Super Admin' },
  { value: 'admin', label: 'Admin' },
  { value: 'user', label: 'User' },
]

const users = ref<AdminUser[]>([])
const loading = ref(true)
const refreshing = ref(false)
const errorMsg = ref('')
const searchQuery = ref('')
const roleFilter = ref<'all' | UserRole>('all')

// Form Modal State
const formModalOpen = ref(false)
const editingUserId = ref<string | null>(null)
const formName = ref('')
const formEmail = ref('')
const formRole = ref<UserRole>('user')
const formPassword = ref('')
const formError = ref('')
const saving = ref(false)

const dateFmt = new Intl.DateTimeFormat('id-ID', {
  timeZone: 'Asia/Jakarta',
  day: '2-digit',
  month: 'short',
  year: 'numeric',
})

const dateTimeFmt = new Intl.DateTimeFormat('id-ID', {
  timeZone: 'Asia/Jakarta',
  day: '2-digit',
  month: 'short',
  hour: '2-digit',
  minute: '2-digit',
})

async function fetchUsers(isRefresh = false) {
  if (isRefresh) {
    refreshing.value = true
  } else {
    loading.value = true
  }
  errorMsg.value = ''
  try {
    const res = await api.adminListUsers()
    users.value = res.users
    if (isRefresh) {
      toastSuccess('Data diperbarui', `${res.users.length} pengguna dimuat dari database.`)
    }
  } catch (err) {
    errorMsg.value = err instanceof ApiError ? err.message : 'Gagal memuat daftar pengguna.'
    alertError('Gagal Memuat Pengguna', errorMsg.value)
  } finally {
    loading.value = false
    refreshing.value = false
  }
}

const stats = computed(() => {
  const list = users.value
  return {
    total: list.length,
    superadmin: list.filter((u) => u.role === 'superadmin').length,
    admin: list.filter((u) => u.role === 'admin').length,
    user: list.filter((u) => u.role === 'user').length,
  }
})

const filteredUsers = computed(() => {
  const q = searchQuery.value.trim().toLowerCase()
  return users.value.filter((u) => {
    if (roleFilter.value !== 'all' && u.role !== roleFilter.value) return false
    if (!q) return true
    return u.name.toLowerCase().includes(q) || u.email.toLowerCase().includes(q)
  })
})

function isSelf(u: AdminUser): boolean {
  if (!currentUser.value) return false
  return u.id === currentUser.value.id
}

function initials(name: string): string {
  return name
    .trim()
    .split(/\s+/)
    .slice(0, 2)
    .map((p) => p[0]?.toUpperCase() ?? '')
    .join('') || 'U'
}

function roleLabel(role: UserRole): string {
  if (role === 'superadmin') return 'Super Admin'
  if (role === 'admin') return 'Admin'
  return 'User'
}

function formatDate(iso: string): string {
  const d = new Date(iso)
  if (Number.isNaN(d.getTime())) return '-'
  return dateFmt.format(d)
}

function formatLastActive(iso: string | null): string {
  if (!iso) return 'Belum tercatat'
  const d = new Date(iso)
  if (Number.isNaN(d.getTime())) return '-'
  return `${dateTimeFmt.format(d)} WIB`
}

function openCreateModal() {
  editingUserId.value = null
  formName.value = ''
  formEmail.value = ''
  formRole.value = 'user'
  formPassword.value = ''
  formError.value = ''
  formModalOpen.value = true
}

function openEditModal(u: AdminUser) {
  editingUserId.value = u.id
  formName.value = u.name
  formEmail.value = u.email
  formRole.value = u.role
  formPassword.value = ''
  formError.value = ''
  formModalOpen.value = true
}

function closeFormModal() {
  if (saving.value) return
  formModalOpen.value = false
  formPassword.value = ''
  formError.value = ''
}

async function submitForm() {
  const name = formName.value.trim()
  const email = formEmail.value.trim().toLowerCase()
  const isEdit = editingUserId.value !== null

  if (name.length < 2 || name.length > 100) {
    formError.value = 'Nama lengkap harus 2–100 karakter.'
    return
  }
  const emailPattern = /^[^\s@]+@[^\s@]+\.[^\s@]+$/
  if (!emailPattern.test(email)) {
    formError.value = 'Format email tidak valid.'
    return
  }
  if (!isEdit && formPassword.value.length < 8) {
    formError.value = 'Kata sandi awal minimal 8 karakter.'
    return
  }
  if (isEdit && formPassword.value.length > 0 && formPassword.value.length < 8) {
    formError.value = 'Kata sandi baru minimal 8 karakter.'
    return
  }

  saving.value = true
  formError.value = ''
  try {
    if (isEdit && editingUserId.value) {
      const payload: { name: string; email: string; role: UserRole; password?: string } = {
        name,
        email,
        role: formRole.value,
      }
      if (formPassword.value) payload.password = formPassword.value
      const res = await api.adminUpdateUser(editingUserId.value, payload)
      const idx = users.value.findIndex((u) => u.id === editingUserId.value)
      if (idx !== -1) users.value[idx] = res.user
      toastSuccess('Pengguna diperbarui', `"${res.user.name}" berhasil disimpan ke database.`)
    } else {
      const res = await api.adminCreateUser({
        name,
        email,
        role: formRole.value,
        password: formPassword.value,
      })
      users.value.unshift(res.user)
      toastSuccess('Pengguna ditambahkan', `"${res.user.name}" berhasil dibuat di database.`)
    }
    saving.value = false
    closeFormModal()
  } catch (err) {
    formError.value = err instanceof ApiError ? err.message : 'Gagal menyimpan data pengguna.'
    alertError(isEdit ? 'Gagal Memperbarui Pengguna' : 'Gagal Menambah Pengguna', formError.value)
  } finally {
    saving.value = false
  }
}

async function updateRole(u: AdminUser, nextRole: UserRole) {
  if (isSelf(u) || u.role === nextRole) return
  const prevRole = u.role
  try {
    const res = await api.adminUpdateUser(u.id, {
      name: u.name,
      email: u.email,
      role: nextRole,
    })
    const idx = users.value.findIndex((item) => item.id === u.id)
    if (idx !== -1) users.value[idx] = res.user
    toastSuccess('Role diperbarui', `"${u.name}" sekarang berperan sebagai ${roleLabel(nextRole)}.`)
  } catch (err) {
    u.role = prevRole
    const msg = err instanceof ApiError ? err.message : 'Gagal mengubah role pengguna.'
    alertError('Gagal Mengubah Role', msg)
  }
}

async function requestDelete(u: AdminUser) {
  if (isSelf(u)) return
  const ok = await confirmAction({
    title: 'Hapus Pengguna Permanen?',
    text: `Akun "${u.name}" (${u.email}) beserta riwayat sesi ujiannya akan dihapus dari database.`,
    confirmText: 'Ya, Hapus',
    cancelText: 'Batal',
    icon: 'warning',
    dangerous: true,
  })
  if (!ok) return
  try {
    await api.adminDeleteUser(u.id)
    users.value = users.value.filter((item) => item.id !== u.id)
    toastSuccess('Pengguna dihapus', `"${u.name}" telah dihapus dari database.`)
  } catch (err) {
    const msg = err instanceof ApiError ? err.message : 'Gagal menghapus pengguna.'
    alertError('Gagal Menghapus Pengguna', msg)
  }
}

onMounted(() => fetchUsers(false))
</script>

<template>
  <section class="users-page" aria-label="Kelola pengguna">
    <div class="page-header">
      <div class="header-copy">
        <h2>Kelola Pengguna</h2>
        <p>Daftar langsung dari database MySQL untuk mengatur akun superadmin, admin, dan user peserta.</p>
      </div>

      <div class="header-actions">
        <button
          type="button"
          class="secondary-btn with-icon"
          :disabled="loading || refreshing"
          @click="fetchUsers(true)"
        >
          <RefreshCw :size="15" :stroke-width="2" :class="{ 'icon-spin': refreshing }" aria-hidden="true" />
          <span>{{ refreshing ? 'Memuat...' : 'Muat Ulang' }}</span>
        </button>
        <button type="button" class="primary-btn with-icon" @click="openCreateModal">
          <UserPlus :size="15" :stroke-width="2" aria-hidden="true" />
          <span>Tambah Pengguna</span>
        </button>
      </div>
    </div>

    <div v-if="errorMsg" class="alert-box" role="alert">
      <span>{{ errorMsg }}</span>
      <button type="button" class="retry-btn" @click="fetchUsers(false)">Coba Lagi</button>
    </div>

    <div v-else-if="loading" class="state-box">
      Memuat daftar pengguna dari database...
    </div>

    <template v-else>
      <div class="kpi-grid">
        <article class="kpi-card">
          <div class="kpi-top">
            <span class="kpi-label">Total Pengguna</span>
            <span class="kpi-icon"><Users :size="15" :stroke-width="2" aria-hidden="true" /></span>
          </div>
          <strong class="kpi-value tabular-nums">{{ stats.total }}</strong>
          <span class="kpi-hint">Akun terdaftar di database</span>
        </article>
        <article class="kpi-card">
          <div class="kpi-top">
            <span class="kpi-label">Super Admin</span>
            <span class="kpi-icon"><ShieldCheck :size="15" :stroke-width="2" aria-hidden="true" /></span>
          </div>
          <strong class="kpi-value tabular-nums">{{ stats.superadmin }}</strong>
          <span class="kpi-hint">Akses monitoring penuh</span>
        </article>
        <article class="kpi-card">
          <div class="kpi-top">
            <span class="kpi-label">Admin Soal</span>
            <span class="kpi-icon"><FilePenLine :size="15" :stroke-width="2" aria-hidden="true" /></span>
          </div>
          <strong class="kpi-value tabular-nums">{{ stats.admin }}</strong>
          <span class="kpi-hint">Pengelola soal &amp; bank soal</span>
        </article>
        <article class="kpi-card">
          <div class="kpi-top">
            <span class="kpi-label">User Peserta</span>
            <span class="kpi-icon"><GraduationCap :size="15" :stroke-width="2" aria-hidden="true" /></span>
          </div>
          <strong class="kpi-value tabular-nums">{{ stats.user }}</strong>
          <span class="kpi-hint">Peserta latihan &amp; tryout SKD</span>
        </article>
      </div>

      <section class="panel-card">
        <div class="toolbar">
          <div class="role-pills" role="group" aria-label="Filter role pengguna">
            <button
              type="button"
              class="pill-btn"
              :class="{ active: roleFilter === 'all' }"
              @click="roleFilter = 'all'"
            >
              Semua
            </button>
            <button
              v-for="opt in ROLE_OPTIONS"
              :key="opt.value"
              type="button"
              class="pill-btn"
              :class="{ active: roleFilter === opt.value }"
              @click="roleFilter = opt.value"
            >
              {{ opt.label }}
            </button>
          </div>

          <div class="controls">
            <div class="search-wrap">
              <Search :size="15" :stroke-width="2" class="search-icon" aria-hidden="true" />
              <input
                v-model="searchQuery"
                type="search"
                class="search-input"
                placeholder="Cari nama atau email..."
                aria-label="Cari pengguna"
              />
            </div>
          </div>
        </div>

        <div v-if="filteredUsers.length === 0" class="empty-inline">
          {{
            users.length === 0
              ? 'Belum ada pengguna terdaftar di database.'
              : 'Tidak ada pengguna yang cocok dengan pencarian atau filter.'
          }}
        </div>

        <div v-else class="table-wrap">
          <table>
            <thead>
              <tr>
                <th>Pengguna</th>
                <th>Role</th>
                <th class="num">Total Sesi</th>
                <th>Bergabung</th>
                <th>Aktivitas Terakhir</th>
                <th class="actions-col">Aksi</th>
              </tr>
            </thead>
            <tbody>
              <tr v-for="u in filteredUsers" :key="u.id">
                <td>
                  <div class="user-cell">
                    <span class="avatar" aria-hidden="true">{{ initials(u.name) }}</span>
                    <div class="user-text">
                      <strong>
                        {{ u.name }}
                        <span v-if="isSelf(u)" class="self-tag">Anda</span>
                      </strong>
                      <span>{{ u.email }}</span>
                    </div>
                  </div>
                </td>
                <td>
                  <select
                    v-if="!isSelf(u)"
                    :value="u.role"
                    class="role-select"
                    :aria-label="`Ubah role untuk ${u.name}`"
                    @change="updateRole(u, ($event.target as HTMLSelectElement).value as UserRole)"
                  >
                    <option v-for="opt in ROLE_OPTIONS" :key="opt.value" :value="opt.value">
                      {{ opt.label }}
                    </option>
                  </select>
                  <span v-else class="badge tone-accent">{{ roleLabel(u.role) }}</span>
                </td>
                <td class="num tabular-nums muted">{{ u.total_sessions }}</td>
                <td class="tabular-nums muted nowrap">{{ formatDate(u.created_at) }}</td>
                <td class="tabular-nums muted nowrap">{{ formatLastActive(u.last_active_at) }}</td>
                <td class="actions-col">
                  <div class="row-actions">
                    <button type="button" class="action-btn with-icon" @click="openEditModal(u)">
                      <Pencil :size="13" :stroke-width="2" aria-hidden="true" />
                      <span>Ubah</span>
                    </button>
                    <button
                      type="button"
                      class="action-btn danger with-icon"
                      :disabled="isSelf(u)"
                      :title="isSelf(u) ? 'Tidak dapat menghapus akun sendiri' : ''"
                      @click="requestDelete(u)"
                    >
                      <Trash2 :size="13" :stroke-width="2" aria-hidden="true" />
                      <span>Hapus</span>
                    </button>
                  </div>
                </td>
              </tr>
            </tbody>
          </table>
        </div>
      </section>
    </template>

    <!-- Create / Edit Modal -->
    <div v-if="formModalOpen" class="modal-backdrop" @click.self="closeFormModal">
      <div class="modal-card" role="dialog" aria-modal="true" :aria-label="editingUserId ? 'Ubah pengguna' : 'Tambah pengguna'">
        <div class="modal-head">
          <h3>{{ editingUserId ? 'Ubah Pengguna' : 'Tambah Pengguna Baru' }}</h3>
          <button type="button" class="icon-close" aria-label="Tutup dialog" :disabled="saving" @click="closeFormModal">
            <X :size="18" :stroke-width="2" aria-hidden="true" />
          </button>
        </div>

        <form class="modal-form" @submit.prevent="submitForm">
          <label class="field">
            <span>Nama Lengkap</span>
            <input v-model="formName" type="text" required maxlength="100" placeholder="Contoh: Aulia Rahman" />
          </label>

          <label class="field">
            <span>Email</span>
            <input v-model="formEmail" type="email" required maxlength="191" placeholder="aulia@email.com" />
          </label>

          <label class="field">
            <span>Role</span>
            <select v-model="formRole" :disabled="editingUserId === currentUser?.id">
              <option v-for="opt in ROLE_OPTIONS" :key="opt.value" :value="opt.value">
                {{ opt.label }}
              </option>
            </select>
          </label>

          <label class="field">
            <span>{{ editingUserId ? 'Kata Sandi Baru (Opsional)' : 'Kata Sandi Awal' }}</span>
            <input
              v-model="formPassword"
              type="password"
              :required="!editingUserId"
              minlength="8"
              autocomplete="new-password"
              :placeholder="editingUserId ? 'Kosongkan jika tidak diubah' : 'Minimal 8 karakter'"
            />
          </label>

          <p v-if="formError" class="form-error" role="alert">{{ formError }}</p>

          <div class="modal-actions">
            <button type="button" class="secondary-btn" :disabled="saving" @click="closeFormModal">Batal</button>
            <button type="submit" class="primary-btn" :disabled="saving">
              {{ saving ? 'Menyimpan...' : editingUserId ? 'Simpan Perubahan' : 'Tambah Pengguna' }}
            </button>
          </div>
        </form>
      </div>
    </div>
  </section>
</template>

<style scoped>
.users-page {
  display: flex;
  flex-direction: column;
  gap: 16px;
}

.page-header {
  display: flex;
  align-items: flex-start;
  justify-content: space-between;
  gap: 12px;
  flex-wrap: wrap;
}

.header-copy h2 {
  margin: 0;
  font-size: 1.15rem;
  font-weight: 700;
  letter-spacing: -0.02em;
}

.header-copy p {
  margin: 4px 0 0;
  font-size: 0.84rem;
  color: var(--text-muted);
}

.header-actions {
  display: flex;
  align-items: center;
  gap: 8px;
  flex-wrap: wrap;
}

.alert-box,
.state-box {
  padding: 14px 16px;
  border-radius: var(--radius-sm);
  border: 1px solid var(--border);
  background: var(--surface);
  font-size: 0.86rem;
  color: var(--text-muted);
}

.alert-box {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 12px;
  border-color: var(--status-danger);
  color: var(--status-danger);
}

.retry-btn {
  min-height: 32px;
  padding: 0 12px;
  border-radius: var(--radius-sm);
  border: 1px solid currentColor;
  background: transparent;
  font-size: 0.8rem;
  font-weight: 600;
}

.primary-btn,
.secondary-btn {
  min-height: 38px;
  padding: 0 14px;
  border-radius: var(--radius-sm);
  font-size: 0.82rem;
  font-weight: 600;
  transition: background-color 150ms ease, opacity 150ms ease;
}

.primary-btn {
  border: 1px solid var(--accent);
  background: var(--accent);
  color: #ffffff;
}

[data-theme='dark'] .primary-btn {
  color: #0b1120;
}

.primary-btn:hover:not(:disabled) {
  opacity: 0.92;
}

.primary-btn:disabled,
.secondary-btn:disabled {
  opacity: 0.6;
  cursor: default;
}

.secondary-btn {
  border: 1px solid var(--border);
  background: var(--surface);
  color: var(--text);
}

.secondary-btn:hover:not(:disabled) {
  background: var(--surface-muted);
}

.kpi-grid {
  display: grid;
  grid-template-columns: repeat(4, minmax(0, 1fr));
  gap: 10px;
}

.kpi-card {
  padding: 14px 16px;
  border-radius: var(--radius-sm);
  border: 1px solid var(--border);
  background: var(--surface);
  display: flex;
  flex-direction: column;
  gap: 4px;
}

.with-icon {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  gap: 6px;
}

.kpi-top {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 8px;
}

.kpi-icon {
  width: 28px;
  height: 28px;
  border-radius: var(--radius-sm);
  background: var(--accent-soft);
  color: var(--accent);
  display: inline-flex;
  align-items: center;
  justify-content: center;
}

.search-wrap {
  position: relative;
  width: min(260px, 100%);
}

.search-icon {
  position: absolute;
  left: 11px;
  top: 50%;
  transform: translateY(-50%);
  color: var(--text-muted);
  pointer-events: none;
}

.search-wrap .search-input {
  width: 100%;
  padding-left: 34px;
}

.kpi-label {
  font-size: 0.76rem;
  font-weight: 600;
  color: var(--text-muted);
}

.kpi-value {
  font-size: 1.45rem;
  line-height: 1.2;
  font-weight: 700;
  letter-spacing: -0.02em;
}

.kpi-hint {
  font-size: 0.74rem;
  color: var(--text-muted);
}

.panel-card {
  padding: 16px;
  border-radius: var(--radius-sm);
  border: 1px solid var(--border);
  background: var(--surface);
  display: flex;
  flex-direction: column;
  gap: 14px;
  min-width: 0;
}

.toolbar {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 12px;
  flex-wrap: wrap;
}

.role-pills {
  display: inline-flex;
  gap: 2px;
  padding: 3px;
  border-radius: var(--radius-sm);
  border: 1px solid var(--border);
  background: var(--bg);
  flex-wrap: wrap;
}

.pill-btn {
  min-height: 32px;
  padding: 0 11px;
  border: none;
  border-radius: 6px;
  background: transparent;
  color: var(--text-muted);
  font-size: 0.78rem;
  font-weight: 600;
  transition: background-color 150ms ease, color 150ms ease;
}

.pill-btn.active {
  background: var(--surface);
  color: var(--accent);
}

.controls {
  display: flex;
  align-items: center;
  gap: 8px;
  flex: 1;
  justify-content: flex-end;
}

.search-input,
.role-select {
  min-height: 36px;
  padding: 0 11px;
  border-radius: var(--radius-sm);
  border: 1px solid var(--border);
  background: var(--bg);
  color: var(--text);
  font: inherit;
  font-size: 0.8rem;
}

.role-select {
  min-height: 30px;
  padding: 0 8px;
  font-size: 0.76rem;
}

.search-input {
  width: min(260px, 100%);
}

.empty-inline {
  padding: 28px 16px;
  border-radius: var(--radius-sm);
  background: var(--bg);
  color: var(--text-muted);
  font-size: 0.84rem;
  text-align: center;
}

.table-wrap {
  width: 100%;
  overflow-x: auto;
  border: 1px solid var(--border);
  border-radius: var(--radius-sm);
}

table {
  width: 100%;
  border-collapse: collapse;
  font-size: 0.8rem;
}

th,
td {
  padding: 10px 12px;
  text-align: left;
  border-bottom: 1px solid var(--border);
  vertical-align: middle;
}

th {
  font-size: 0.72rem;
  font-weight: 600;
  color: var(--text-muted);
  background: var(--bg);
  white-space: nowrap;
}

tbody tr:last-child td {
  border-bottom: none;
}

tbody tr:hover {
  background: var(--surface-muted);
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

.user-cell {
  display: flex;
  align-items: center;
  gap: 10px;
  min-width: 0;
}

.avatar {
  flex-shrink: 0;
  width: 32px;
  height: 32px;
  border-radius: 50%;
  background: var(--accent-soft);
  color: var(--accent);
  font-size: 0.74rem;
  font-weight: 700;
  display: inline-flex;
  align-items: center;
  justify-content: center;
}

.user-text {
  display: flex;
  flex-direction: column;
  min-width: 0;
}

.user-text strong {
  font-size: 0.82rem;
  line-height: 1.3;
  display: inline-flex;
  align-items: center;
  gap: 6px;
}

.user-text span {
  font-size: 0.74rem;
  color: var(--text-muted);
}

.self-tag {
  padding: 1px 6px;
  border-radius: var(--radius-pill);
  background: var(--surface-muted);
  color: var(--text-muted);
  font-size: 0.66rem;
  font-weight: 700;
}

.badge {
  display: inline-flex;
  align-items: center;
  padding: 2px 8px;
  border-radius: var(--radius-pill);
  font-size: 0.7rem;
  font-weight: 700;
  white-space: nowrap;
}

.tone-accent {
  background: var(--accent-soft);
  color: var(--accent);
}

.actions-col {
  text-align: right;
  white-space: nowrap;
}

.row-actions {
  display: inline-flex;
  align-items: center;
  gap: 6px;
}

.action-btn {
  min-height: 28px;
  padding: 0 9px;
  border-radius: 6px;
  border: 1px solid var(--border);
  background: var(--surface);
  color: var(--text-muted);
  font-size: 0.74rem;
  font-weight: 600;
  transition: background-color 150ms ease, color 150ms ease;
}

.action-btn:hover:not(:disabled) {
  background: var(--surface-muted);
  color: var(--text);
}

.action-btn.danger:hover:not(:disabled) {
  color: var(--status-danger);
  border-color: color-mix(in srgb, var(--status-danger) 45%, var(--border));
}

.action-btn:disabled {
  opacity: 0.45;
  cursor: not-allowed;
}

/* Modal */
.modal-backdrop {
  position: fixed;
  inset: 0;
  z-index: 60;
  background: rgba(15, 23, 42, 0.5);
  display: flex;
  align-items: center;
  justify-content: center;
  padding: 16px;
}

.modal-card {
  width: 100%;
  max-width: 460px;
  background: var(--surface);
  border: 1px solid var(--border);
  border-radius: var(--radius-md);
  padding: 18px;
  box-shadow: 0 18px 40px rgba(15, 23, 42, 0.16);
}

.modal-head {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 12px;
  margin-bottom: 14px;
}

.modal-head h3 {
  margin: 0;
  font-size: 1rem;
  font-weight: 700;
}

.icon-close {
  border: none;
  background: transparent;
  padding: 4px;
  border-radius: 6px;
  color: var(--text-muted);
  display: inline-flex;
}

.icon-close:hover:not(:disabled) {
  background: var(--surface-muted);
  color: var(--text);
}

.modal-form {
  display: flex;
  flex-direction: column;
  gap: 12px;
}

.field {
  display: flex;
  flex-direction: column;
  gap: 5px;
  font-size: 0.78rem;
  font-weight: 600;
  color: var(--text-muted);
}

.field input,
.field select {
  min-height: 38px;
  padding: 0 11px;
  border-radius: var(--radius-sm);
  border: 1px solid var(--border);
  background: var(--bg);
  color: var(--text);
  font: inherit;
  font-size: 0.84rem;
  font-weight: 400;
}

.field input:focus-visible,
.field select:focus-visible {
  outline: 2px solid var(--accent);
  outline-offset: 1px;
}

.form-error {
  margin: 0;
  color: var(--status-danger);
  font-size: 0.8rem;
  font-weight: 500;
}

.modal-actions {
  display: flex;
  justify-content: flex-end;
  gap: 8px;
  margin-top: 6px;
}

@media (max-width: 960px) {
  .kpi-grid {
    grid-template-columns: repeat(2, minmax(0, 1fr));
  }
}

@media (max-width: 640px) {
  .controls {
    width: 100%;
    justify-content: stretch;
  }

  .search-input {
    width: 100%;
  }
}

@media (max-width: 520px) {
  .kpi-grid {
    grid-template-columns: 1fr;
  }
}
</style>
