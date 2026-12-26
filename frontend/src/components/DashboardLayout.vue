<script setup lang="ts">
import { computed, ref, watch, type Component } from 'vue'
import { RouterLink, useRoute, useRouter } from 'vue-router'
import {
  Activity,
  BookOpen,
  ClipboardCheck,
  FilePlus2,
  Home,
  LayoutDashboard,
  LogOut,
  Menu,
  Moon,
  PanelLeftClose,
  PanelLeftOpen,
  SlidersHorizontal,
  Sun,
  Trophy,
  Users,
  X,
} from '@lucide/vue'
import { activeMode, currentUser, isAdmin, isSuperAdmin, setViewMode, signOut, type ViewMode } from '../lib/auth'
import { confirmAction, toastInfo } from '../lib/alert'

const props = defineProps<{
  theme: 'light' | 'dark'
}>()

const emit = defineEmits<{
  (e: 'toggle-theme'): void
}>()

const route = useRoute()
const router = useRouter()
const sidebarOpen = ref(false)
const SIDEBAR_COLLAPSED_KEY = 'tes-casn-sidebar-collapsed'
const sidebarCollapsed = ref(localStorage.getItem(SIDEBAR_COLLAPSED_KEY) === '1')

function toggleSidebar() {
  if (typeof window !== 'undefined' && window.innerWidth <= 960) {
    sidebarOpen.value = !sidebarOpen.value
    return
  }
  sidebarCollapsed.value = !sidebarCollapsed.value
  try {
    localStorage.setItem(SIDEBAR_COLLAPSED_KEY, sidebarCollapsed.value ? '1' : '0')
  } catch {
    // Ignore storage quota or private-mode errors.
  }
}

interface NavItem {
  to: string
  label: string
  icon: Component
  superAdminOnly?: boolean
}

interface NavGroup {
  label: string
  items: NavItem[]
}

const USER_NAV_GROUPS: NavGroup[] = [
  {
    label: 'Menu Utama',
    items: [
      { to: '/dashboard', label: 'Beranda', icon: Home },
      { to: '/dashboard/latihan', label: 'Tryout & Latihan', icon: ClipboardCheck },
      { to: '/dashboard/leaderboard', label: 'Adu Skor', icon: Trophy },
    ],
  },
]

const ADMIN_NAV_GROUPS: NavGroup[] = [
  {
    label: 'Monitoring',
    items: [
      { to: '/admin', label: 'Ringkasan', icon: LayoutDashboard, superAdminOnly: true },
      { to: '/admin/monitoring', label: 'Aktivitas Pengguna', icon: Activity, superAdminOnly: true },
      { to: '/admin/users', label: 'Kelola Pengguna', icon: Users, superAdminOnly: true },
    ],
  },
  {
    label: 'Manajemen',
    items: [
      { to: '/admin/soal', label: 'Soal', icon: FilePlus2 },
      { to: '/admin/questions', label: 'Bank Soal', icon: BookOpen },
    ],
  },
  {
    label: 'Konfigurasi',
    items: [
      { to: '/admin/settings', label: 'Pengaturan SKD', icon: SlidersHorizontal, superAdminOnly: true },
    ],
  },
]

const navGroups = computed<NavGroup[]>(() => {
  if (!isAdmin.value || activeMode.value !== 'admin') {
    return USER_NAV_GROUPS
  }
  return ADMIN_NAV_GROUPS
    .map((group) => ({
      ...group,
      items: group.items.filter((item) => !item.superAdminOnly || isSuperAdmin.value),
    }))
    .filter((group) => group.items.length > 0)
})

const isAdminView = computed(() => isAdmin.value && activeMode.value === 'admin')

const pageTitle = computed(() => {
  const title = route.meta.pageTitle
  if (typeof title === 'string' && title.length > 0) return title
  return isAdminView.value ? 'Ringkasan Admin' : 'Beranda'
})

const userInitials = computed(() => {
  const name = currentUser.value?.name?.trim() || 'U'
  const parts = name.split(/\s+/).slice(0, 2)
  return parts.map((p) => p[0]?.toUpperCase() ?? '').join('')
})

const roleLabel = computed(() => {
  if (currentUser.value?.role === 'superadmin') return 'Super Admin'
  if (currentUser.value?.role === 'admin') return 'Admin'
  return 'User'
})

function isActiveLink(target: string): boolean {
  if (target === '/dashboard' || target === '/admin') {
    return route.path === target
  }
  return route.path.startsWith(target)
}

function handleSwitchMode(next: ViewMode) {
  if (!isAdmin.value) return
  const target = next === 'admin'
    ? (isSuperAdmin.value ? '/admin' : '/admin/questions')
    : '/dashboard'
  if (activeMode.value === next && (next === 'admin' ? route.path.startsWith('/admin') : route.path.startsWith('/dashboard'))) {
    return
  }
  setViewMode(next)
  sidebarOpen.value = false
  router.push(target)
}

async function handleLogout() {
  const ok = await confirmAction({
    title: 'Keluar dari akun?',
    text: 'Sesi login Anda saat ini akan diakhiri.',
    confirmText: 'Ya, Keluar',
    cancelText: 'Batal',
    icon: 'question',
  })
  if (!ok) return
  sidebarOpen.value = false
  await signOut()
  toastInfo('Berhasil keluar', 'Sampai jumpa di sesi latihan berikutnya.')
  router.push('/')
}

watch(
  () => route.fullPath,
  () => {
    sidebarOpen.value = false
  },
)
</script>

<template>
  <div class="dash-shell" :class="{ collapsed: sidebarCollapsed }">
    <div
      v-if="sidebarOpen"
      class="sidebar-backdrop"
      aria-hidden="true"
      @click="sidebarOpen = false"
    ></div>

    <aside
      class="sidebar"
      :class="{ open: sidebarOpen, collapsed: sidebarCollapsed }"
      aria-label="Menu dashboard"
    >
      <div class="sidebar-top">
        <RouterLink to="/" class="brand" :title="sidebarCollapsed ? 'PejuangGratis' : undefined">
          <span class="brand-mark" aria-hidden="true">pg</span>
          <span class="sidebar-label">PejuangGratis</span>
        </RouterLink>
        <button
          type="button"
          class="close-drawer"
          aria-label="Tutup menu"
          @click="sidebarOpen = false"
        >
          <X :size="20" :stroke-width="2" aria-hidden="true" />
        </button>
      </div>

      <nav class="sidebar-nav">
        <div v-if="isAdminView" class="panel-indicator sidebar-label">
          <span class="panel-dot" aria-hidden="true"></span>
          <span>{{ isSuperAdmin ? 'Panel Super Admin' : 'Panel Admin' }}</span>
        </div>

        <div
          v-for="(group, idx) in navGroups"
          :key="group.label"
          class="nav-group"
          :class="{ 'with-divider': idx > 0 }"
        >
          <span class="nav-section-label sidebar-label">{{ group.label }}</span>
          <RouterLink
            v-for="item in group.items"
            :key="item.to"
            :to="item.to"
            class="nav-item"
            :class="{ active: isActiveLink(item.to) }"
            :title="sidebarCollapsed ? item.label : undefined"
            :aria-label="item.label"
          >
            <component :is="item.icon" :size="18" :stroke-width="1.85" class="nav-icon" aria-hidden="true" />
            <span class="sidebar-label nav-text">{{ item.label }}</span>
          </RouterLink>
        </div>
      </nav>

      <div class="sidebar-footer">
        <div class="user-card" :title="sidebarCollapsed ? `${currentUser?.name} (${roleLabel})` : undefined">
          <div class="avatar" aria-hidden="true">{{ userInitials }}</div>
          <div class="user-meta sidebar-label">
            <strong class="user-name">{{ currentUser?.name }}</strong>
            <span class="user-email">{{ roleLabel }} · {{ currentUser?.email }}</span>
          </div>
        </div>

        <button
          type="button"
          class="logout-btn"
          :title="sidebarCollapsed ? 'Keluar' : undefined"
          aria-label="Keluar"
          @click="handleLogout"
        >
          <LogOut :size="16" :stroke-width="1.85" aria-hidden="true" />
          <span class="sidebar-label">Keluar</span>
        </button>
      </div>
    </aside>

    <div class="dash-main">
      <header class="dash-topbar">
        <div class="topbar-left">
          <button
            type="button"
            class="sidebar-toggle"
            :aria-label="sidebarCollapsed ? 'Buka sidebar' : 'Tutup sidebar'"
            :aria-expanded="!sidebarCollapsed"
            @click="toggleSidebar"
          >
            <Menu :size="18" :stroke-width="2" class="toggle-icon-mobile" aria-hidden="true" />
            <PanelLeftOpen v-if="sidebarCollapsed" :size="17" :stroke-width="1.85" class="toggle-icon-desktop" aria-hidden="true" />
            <PanelLeftClose v-else :size="17" :stroke-width="1.85" class="toggle-icon-desktop" aria-hidden="true" />
          </button>

          <div class="title-wrap">
            <span class="crumb">{{ isAdminView ? 'Admin' : 'Dashboard' }}</span>
            <span class="crumb-sep" aria-hidden="true">/</span>
            <h1 class="page-heading">{{ pageTitle }}</h1>
          </div>
        </div>

        <div class="topbar-right">
          <div v-if="isAdmin" class="topbar-mode-switch" role="group" aria-label="Beralih mode user atau admin">
            <button
              type="button"
              class="topbar-mode-btn"
              :class="{ active: activeMode === 'user' }"
              @click="handleSwitchMode('user')"
            >
              User
            </button>
            <button
              type="button"
              class="topbar-mode-btn"
              :class="{ active: activeMode === 'admin' }"
              @click="handleSwitchMode('admin')"
            >
              Admin
            </button>
          </div>

          <button
            type="button"
            class="theme-btn"
            :aria-label="props.theme === 'light' ? 'Aktifkan mode gelap' : 'Aktifkan mode terang'"
            :title="props.theme === 'light' ? 'Mode gelap' : 'Mode terang'"
            @click="emit('toggle-theme')"
          >
            <Moon v-if="props.theme === 'light'" :size="15" :stroke-width="1.9" aria-hidden="true" />
            <Sun v-else :size="15" :stroke-width="1.9" aria-hidden="true" />
            <span class="theme-label">{{ props.theme === 'light' ? 'Gelap' : 'Terang' }}</span>
          </button>
        </div>
      </header>

      <main class="dash-content">
        <div class="dash-content-inner">
          <slot />
        </div>
      </main>
    </div>
  </div>
</template>

<style scoped>
.dash-shell {
  min-height: 100vh;
  display: grid;
  grid-template-columns: 256px minmax(0, 1fr);
  background: var(--bg);
  transition: grid-template-columns 200ms cubic-bezier(0.22, 1, 0.36, 1);
}

.dash-shell.collapsed {
  grid-template-columns: 72px minmax(0, 1fr);
}

.nav-icon {
  flex-shrink: 0;
}

.sidebar.collapsed {
  padding: 18px 12px;
}

.sidebar.collapsed .sidebar-label {
  display: none;
}

.sidebar.collapsed .sidebar-top {
  justify-content: center;
  padding: 2px 0 20px;
}

.sidebar.collapsed .nav-item {
  justify-content: center;
  padding: 0;
}

.sidebar.collapsed .nav-item.active::before {
  left: -6px;
}

.sidebar.collapsed .nav-group.with-divider {
  padding-top: 12px;
}

.sidebar.collapsed .user-card {
  justify-content: center;
  padding: 4px 0;
}

.sidebar.collapsed .logout-btn {
  justify-content: center;
  padding: 0;
}

.sidebar-toggle {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  width: 34px;
  height: 34px;
  border-radius: var(--radius-sm);
  border: 1px solid transparent;
  background: transparent;
  color: var(--text-muted);
  transition: background-color 150ms ease, color 150ms ease, border-color 150ms ease;
}

.sidebar-toggle:hover {
  background: var(--surface-muted);
  color: var(--text);
}

.toggle-icon-mobile {
  display: none;
}

.toggle-icon-desktop {
  display: block;
}

.sidebar-backdrop {
  display: none;
}

.sidebar {
  position: sticky;
  top: 0;
  height: 100vh;
  display: flex;
  flex-direction: column;
  padding: 18px 14px;
  background: var(--surface);
  border-right: 1px solid var(--border);
  overflow-y: auto;
  z-index: 30;
}

.sidebar-top {
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding: 2px 8px 20px;
}

.brand {
  display: inline-flex;
  align-items: center;
  gap: 10px;
  font-family: var(--font-heading);
  font-weight: 800;
  font-size: 0.98rem;
  letter-spacing: -0.025em;
  color: var(--text);
  text-decoration: none;
}

.brand-mark {
  width: 30px;
  height: 30px;
  border-radius: 9px;
  background: var(--text);
  color: var(--surface);
  font-size: 0.72rem;
  font-weight: 800;
  display: inline-flex;
  align-items: center;
  justify-content: center;
  text-transform: uppercase;
  letter-spacing: -0.02em;
  flex-shrink: 0;
}

.close-drawer {
  display: none;
  border: none;
  background: transparent;
  padding: 6px;
  border-radius: var(--radius-sm);
  color: var(--text-muted);
}

.sidebar-nav {
  display: flex;
  flex-direction: column;
  gap: 16px;
  flex: 1;
}

.panel-indicator {
  display: inline-flex;
  align-items: center;
  gap: 7px;
  margin: 0 4px;
  padding: 6px 10px;
  border-radius: var(--radius-sm);
  background: var(--surface-muted);
  color: var(--text);
  font-size: 0.73rem;
  font-weight: 600;
  letter-spacing: 0.01em;
}

.panel-dot {
  width: 6px;
  height: 6px;
  border-radius: 50%;
  background: var(--accent);
  flex-shrink: 0;
}

.nav-group {
  display: flex;
  flex-direction: column;
  gap: 3px;
}

.nav-group.with-divider {
  padding-top: 14px;
  border-top: 1px solid var(--border);
}

.nav-section-label {
  padding: 0 10px 6px;
  font-size: 0.68rem;
  font-weight: 600;
  text-transform: uppercase;
  letter-spacing: 0.07em;
  color: var(--text-subtle);
}

.nav-item {
  position: relative;
  display: flex;
  align-items: center;
  gap: 10px;
  min-height: 40px;
  padding: 0 12px;
  border-radius: 9px;
  color: var(--text-muted);
  text-decoration: none;
  font-size: 0.86rem;
  font-weight: 500;
  transition: background-color 150ms ease, color 150ms ease;
}

.nav-text {
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
}

.nav-item:hover {
  background: var(--surface-muted);
  color: var(--text);
}

.nav-item.active {
  background: var(--accent-soft);
  color: var(--accent);
  font-weight: 600;
}

.nav-item.active::before {
  content: '';
  position: absolute;
  left: -14px;
  top: 50%;
  transform: translateY(-50%);
  width: 3px;
  height: 20px;
  border-radius: 0 3px 3px 0;
  background: var(--accent);
}

.sidebar-footer {
  margin-top: 16px;
  padding-top: 14px;
  border-top: 1px solid var(--border);
  display: flex;
  flex-direction: column;
  gap: 8px;
}

.user-card {
  display: flex;
  align-items: center;
  gap: 10px;
  padding: 6px 8px;
  border-radius: var(--radius-sm);
}

.avatar {
  flex-shrink: 0;
  width: 34px;
  height: 34px;
  border-radius: 50%;
  background: var(--surface-muted);
  border: 1px solid var(--border);
  color: var(--text);
  font-size: 0.74rem;
  font-weight: 700;
  display: inline-flex;
  align-items: center;
  justify-content: center;
}

.user-meta {
  min-width: 0;
  flex: 1;
  display: flex;
  flex-direction: column;
}

.user-name {
  font-size: 0.84rem;
  font-weight: 600;
  line-height: 1.3;
  color: var(--text);
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
}

.user-email {
  font-size: 0.72rem;
  color: var(--text-subtle);
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
}

.logout-btn {
  display: flex;
  align-items: center;
  justify-content: flex-start;
  gap: 10px;
  min-height: 38px;
  width: 100%;
  padding: 0 12px;
  border-radius: 9px;
  border: 1px solid transparent;
  background: transparent;
  color: var(--text-muted);
  font-size: 0.84rem;
  font-weight: 500;
  transition: background-color 150ms ease, color 150ms ease;
}

.logout-btn:hover {
  background: color-mix(in srgb, var(--status-danger) 10%, transparent);
  color: var(--status-danger);
}

/* Main panel */
.dash-main {
  display: flex;
  flex-direction: column;
  min-width: 0;
  min-height: 100vh;
}

.dash-topbar {
  position: sticky;
  top: 0;
  z-index: 20;
  min-height: 60px;
  padding: 0 28px;
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 14px;
  background: var(--surface);
  border-bottom: 1px solid var(--border);
}

.topbar-left {
  display: flex;
  align-items: center;
  gap: 10px;
  min-width: 0;
}

.title-wrap {
  display: flex;
  align-items: center;
  gap: 8px;
  min-width: 0;
}

.crumb {
  font-size: 0.84rem;
  font-weight: 500;
  color: var(--text-subtle);
  white-space: nowrap;
}

.crumb-sep {
  font-size: 0.84rem;
  color: var(--border-strong);
  user-select: none;
}

.page-heading {
  margin: 0;
  font-size: 0.94rem;
  font-weight: 700;
  letter-spacing: -0.015em;
  color: var(--text);
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
}

.topbar-right {
  display: flex;
  align-items: center;
  gap: 10px;
  flex-shrink: 0;
}

.topbar-mode-switch {
  display: inline-flex;
  gap: 2px;
  padding: 3px;
  border-radius: 9px;
  border: 1px solid var(--border);
  background: var(--surface-muted);
}

.topbar-mode-btn {
  min-height: 28px;
  padding: 0 12px;
  border: 1px solid transparent;
  border-radius: 6px;
  background: transparent;
  font-size: 0.78rem;
  font-weight: 600;
  color: var(--text-muted);
  transition: background-color 150ms ease, color 150ms ease, border-color 150ms ease;
}

.topbar-mode-btn:hover {
  color: var(--text);
}

.topbar-mode-btn.active {
  background: var(--surface);
  color: var(--text);
  border: 1px solid var(--border);
}

.theme-btn {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  min-height: 34px;
  padding: 0 11px;
  border-radius: 9px;
  border: 1px solid var(--border);
  background: var(--surface);
  color: var(--text-muted);
  font-size: 0.8rem;
  font-weight: 500;
  transition: background-color 150ms ease, color 150ms ease, border-color 150ms ease;
}

.theme-btn:hover {
  background: var(--surface-muted);
  color: var(--text);
  border-color: var(--border-strong);
}

.dash-content {
  flex: 1;
  padding: 28px;
  width: 100%;
}

.dash-content-inner {
  width: 100%;
  max-width: 1320px;
  margin: 0 auto;
}

@media (max-width: 960px) {
  .dash-shell,
  .dash-shell.collapsed {
    grid-template-columns: 1fr;
  }

  .sidebar {
    position: fixed;
    left: 0;
    top: 0;
    width: 272px;
    padding: 18px 14px;
    transform: translateX(-100%);
    transition: transform 220ms cubic-bezier(0.22, 1, 0.36, 1);
  }

  .sidebar.collapsed .sidebar-label {
    display: revert;
  }

  .sidebar.collapsed .sidebar-top {
    justify-content: space-between;
    padding: 2px 8px 20px;
  }

  .sidebar.collapsed .nav-item {
    justify-content: flex-start;
    padding: 0 12px;
  }

  .sidebar.collapsed .nav-item.active::before {
    left: -14px;
  }

  .sidebar.collapsed .user-card {
    justify-content: flex-start;
    padding: 6px 8px;
  }

  .sidebar.collapsed .logout-btn {
    justify-content: flex-start;
    padding: 0 12px;
  }

  .sidebar.open {
    transform: translateX(0);
  }

  .sidebar-backdrop {
    display: block;
    position: fixed;
    inset: 0;
    background: rgba(15, 23, 42, 0.45);
    z-index: 25;
  }

  .close-drawer {
    display: inline-flex;
  }

  .toggle-icon-mobile {
    display: block;
  }

  .toggle-icon-desktop {
    display: none;
  }

  .sidebar-toggle {
    width: 38px;
    height: 38px;
    border-color: var(--border);
    background: var(--surface);
  }

  .dash-topbar {
    min-height: 56px;
    padding: 0 16px;
  }

  .dash-content {
    padding: 16px;
  }
}

@media (max-width: 520px) {
  .crumb,
  .crumb-sep {
    display: none;
  }

  .theme-label {
    display: none;
  }

  .theme-btn {
    width: 36px;
    height: 36px;
    padding: 0;
    justify-content: center;
  }

  .topbar-mode-btn {
    padding: 0 9px;
    font-size: 0.75rem;
  }
}
</style>
