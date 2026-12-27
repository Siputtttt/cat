<script setup lang="ts">
import { computed, onBeforeUnmount, onMounted, ref, watch, type Component } from 'vue'
import { RouterLink, useRoute, useRouter } from 'vue-router'
import {
  Activity,
  BookOpen,
  ChevronDown,
  CircleHelp,
  ClipboardCheck,
  Compass,
  ExternalLink,
  FilePlus2,
  Home,
  LayoutDashboard,
  LogOut,
  Menu,
  PanelLeftClose,
  PanelLeftOpen,
  Play,
  ShieldCheck,
  SlidersHorizontal,
  Trophy,
  Users,
  X,
} from '@lucide/vue'
import { activeMode, currentUser, isSuperAdmin, setViewMode, signOut, type ViewMode } from '../lib/auth'
import { confirmAction, toastInfo } from '../lib/alert'
import { APP_NAME } from '../lib/brand'
import {
  maybeOpenWelcomePrompt,
  resetOnboardingUI,
  startFullTour,
  startModuleTour,
  welcomePromptOpen,
} from '../lib/onboarding'
import {
  ADMIN_TOUR_MODULES,
  resolveModuleByPath,
  USER_TOUR_MODULES,
  type TourModuleId,
} from '../lib/tourSteps'
import BrandMark from './BrandMark.vue'
import ThemeToggle from './ThemeToggle.vue'
import AmbientSmokeBg from './AmbientSmokeBg.vue'
import GuidedTourOverlay from './GuidedTourOverlay.vue'

const route = useRoute()
const router = useRouter()

const SIDEBAR_COLLAPSED_KEY = 'tes-casn-sidebar-collapsed'
const sidebarOpen = ref(false)
const sidebarCollapsed = ref(false)
const profileOpen = ref(false)
const profileMenuRef = ref<HTMLElement | null>(null)
const guideMenuOpen = ref(false)
const guideMenuRef = ref<HTMLElement | null>(null)
let onboardingTimer: number | undefined

const currentTourModule = computed(() => resolveModuleByPath(route.path))
const guideMenuModules = computed(() =>
  isAdminView.value ? ADMIN_TOUR_MODULES : USER_TOUR_MODULES,
)

function closeAllMenus() {
  profileOpen.value = false
  guideMenuOpen.value = false
  sidebarOpen.value = false
}

function handleStartCurrentModuleTour() {
  const mod = currentTourModule.value
  closeAllMenus()
  if (mod) {
    startModuleTour(mod.id)
    return
  }
  startFullTour(isAdminView.value ? 'admin' : 'user')
}

function handleStartFullTour(mode: ViewMode = isAdminView.value ? 'admin' : 'user') {
  closeAllMenus()
  startFullTour(mode)
}

function handleStartSpecificModule(moduleId: TourModuleId) {
  closeAllMenus()
  startModuleTour(moduleId)
}

function clearOnboardingTimer() {
  if (onboardingTimer !== undefined) {
    window.clearTimeout(onboardingTimer)
    onboardingTimer = undefined
  }
}

function readSidebarPref(): boolean {
  try {
    return localStorage.getItem(SIDEBAR_COLLAPSED_KEY) === '1'
  } catch {
    return false
  }
}

function toggleDesktopSidebar() {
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
  {
    label: 'Kontribusi',
    items: [
      { to: '/dashboard/soal', label: 'Soal', icon: FilePlus2 },
      { to: '/dashboard/bank-soal', label: 'Bank Soal', icon: BookOpen },
    ],
  },
]

const ADMIN_NAV_GROUPS: NavGroup[] = [
  {
    label: 'Monitoring',
    items: [
      { to: '/admin', label: 'Ringkasan', icon: LayoutDashboard },
      { to: '/admin/monitoring', label: 'Aktivitas Pengguna', icon: Activity },
      { to: '/admin/users', label: 'Kelola Pengguna', icon: Users },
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
      { to: '/admin/settings', label: 'Pengaturan SKD', icon: SlidersHorizontal },
    ],
  },
]

const navGroups = computed<NavGroup[]>(() => {
  if (!isSuperAdmin.value || activeMode.value !== 'admin') {
    return USER_NAV_GROUPS
  }
  return ADMIN_NAV_GROUPS
})

const isAdminView = computed(() => isSuperAdmin.value && activeMode.value === 'admin')

const pageTitle = computed(() => {
  const title = route.meta.pageTitle
  if (typeof title === 'string' && title.length > 0) return title
  return isAdminView.value ? 'Ringkasan Admin' : 'Beranda'
})

const topbarSub = computed(() =>
  isAdminView.value
    ? `${APP_NAME} Admin Console · Manajemen CAT SKD`
    : `${APP_NAME} Workspace · Simulasi & Latihan CPNS`,
)

const userInitials = computed(() => {
  const name = currentUser.value?.name?.trim() || 'U'
  const parts = name.split(/\s+/).slice(0, 2)
  return parts.map((p) => p[0]?.toUpperCase() ?? '').join('')
})

const avatarBroken = ref(false)
const avatarUrl = computed(() => {
  const raw = currentUser.value?.avatar_url?.trim() || ''
  return raw.startsWith('https://') ? raw : ''
})
const showAvatar = computed(() => Boolean(avatarUrl.value) && !avatarBroken.value)

watch(avatarUrl, () => {
  avatarBroken.value = false
})

const roleLabel = computed(() =>
  currentUser.value?.role === 'superadmin' ? 'Super Admin' : 'Peserta',
)

function isActiveLink(target: string): boolean {
  if (target === '/dashboard' || target === '/admin') {
    return route.path === target
  }
  return route.path.startsWith(target)
}

function handleSwitchMode(next: ViewMode) {
  if (!isSuperAdmin.value) return
  const target = next === 'admin' ? '/admin' : '/dashboard'
  if (
    activeMode.value === next &&
    (next === 'admin' ? route.path.startsWith('/admin') : route.path.startsWith('/dashboard'))
  ) {
    return
  }
  setViewMode(next)
  sidebarOpen.value = false
  profileOpen.value = false
  router.push(target)
}

async function handleLogout() {
  profileOpen.value = false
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

function onDocumentClick(event: MouseEvent) {
  const target = event.target as Node | null
  if (profileOpen.value && profileMenuRef.value && target && !profileMenuRef.value.contains(target)) {
    profileOpen.value = false
  }
  if (guideMenuOpen.value && guideMenuRef.value && target && !guideMenuRef.value.contains(target)) {
    guideMenuOpen.value = false
  }
}

function onKeyDown(event: KeyboardEvent) {
  if (event.key === 'Escape') {
    profileOpen.value = false
    guideMenuOpen.value = false
    sidebarOpen.value = false
  }
  const isMod = event.metaKey || event.ctrlKey
  const target = event.target as HTMLElement | null
  const tag = target?.tagName?.toLowerCase() ?? ''
  const isTyping = tag === 'input' || tag === 'textarea' || tag === 'select' || Boolean(target?.isContentEditable)
  if (isMod && event.key.toLowerCase() === 'b' && !isTyping && window.innerWidth > 960) {
    event.preventDefault()
    toggleDesktopSidebar()
  }
}

function onWindowResize() {
  if (window.innerWidth > 960 && sidebarOpen.value) {
    sidebarOpen.value = false
  }
}

watch(
  () => route.fullPath,
  () => {
    sidebarOpen.value = false
    profileOpen.value = false
    guideMenuOpen.value = false
  },
)

watch(sidebarOpen, (open) => {
  if (typeof document === 'undefined') return
  document.body.style.overflow = open || welcomePromptOpen.value ? 'hidden' : ''
})

watch(
  [() => currentUser.value?.id, () => currentUser.value?.onboarding_completed_at, () => route.name],
  ([userId, completedAt, routeName]) => {
    clearOnboardingTimer()
    if (!userId) {
      resetOnboardingUI()
      return
    }
    if (completedAt || routeName === 'review') return
    onboardingTimer = window.setTimeout(() => {
      maybeOpenWelcomePrompt(currentUser.value)
    }, 240)
  },
  { immediate: true },
)

onMounted(() => {
  sidebarCollapsed.value = readSidebarPref()
  document.addEventListener('click', onDocumentClick)
  document.addEventListener('keydown', onKeyDown)
  window.addEventListener('resize', onWindowResize, { passive: true })
})

onBeforeUnmount(() => {
  clearOnboardingTimer()
  document.body.style.overflow = ''
  document.removeEventListener('click', onDocumentClick)
  document.removeEventListener('keydown', onKeyDown)
  window.removeEventListener('resize', onWindowResize)
})
</script>

<template>
  <div class="dash-shell" :class="{ 'sidebar-collapsed': sidebarCollapsed }">
    <AmbientSmokeBg variant="dashboard" />

    <transition name="fade">
      <div
        v-if="sidebarOpen"
        class="sidebar-backdrop"
        aria-hidden="true"
        @click="sidebarOpen = false"
      ></div>
    </transition>

    <aside class="sidebar" :class="{ open: sidebarOpen }" aria-label="Menu dashboard">
      <div class="sidebar-top">
        <RouterLink to="/" class="sidebar-brand" @click="sidebarOpen = false">
          <BrandMark :size="26" />
          <div class="brand-meta">
            <strong>{{ APP_NAME }}</strong>
            <span>{{ isAdminView ? 'Admin Console' : 'Ruang Latihan' }}</span>
          </div>
        </RouterLink>
        <button
          type="button"
          class="close-drawer"
          aria-label="Tutup menu"
          @click="sidebarOpen = false"
        >
          <X :size="17" :stroke-width="2" aria-hidden="true" />
        </button>
      </div>

      <nav class="sidebar-nav">
        <div
          v-for="(group, idx) in navGroups"
          :key="group.label"
          class="nav-group"
          :class="{ spaced: idx > 0 }"
        >
          <span class="nav-group-label">{{ group.label }}</span>
          <RouterLink
            v-for="item in group.items"
            :key="item.to"
            :to="item.to"
            class="nav-item"
            :class="{ active: isActiveLink(item.to) }"
            @click="sidebarOpen = false"
          >
            <component :is="item.icon" :size="16" :stroke-width="1.9" class="nav-icon" aria-hidden="true" />
            <span class="nav-text">{{ item.label }}</span>
          </RouterLink>
        </div>
      </nav>

      <div class="sidebar-footer">
        <div v-if="isSuperAdmin" class="sidebar-switcher">
          <span class="nav-group-label">Mode Tampilan</span>
          <div class="view-switcher sidebar-view-switcher" role="group" aria-label="Beralih mode user atau superadmin">
            <button
              type="button"
              class="switch-btn"
              :class="{ active: activeMode === 'user' }"
              @click="handleSwitchMode('user')"
            >
              <ClipboardCheck :size="13" aria-hidden="true" />
              <span>User</span>
            </button>
            <button
              type="button"
              class="switch-btn"
              :class="{ active: activeMode === 'admin' }"
              @click="handleSwitchMode('admin')"
            >
              <ShieldCheck :size="13" aria-hidden="true" />
              <span>Admin</span>
            </button>
          </div>
        </div>

        <RouterLink to="/" class="nav-item sidebar-landing-link" @click="sidebarOpen = false">
          <ExternalLink :size="15" :stroke-width="1.9" aria-hidden="true" />
          <span>Halaman Utama</span>
        </RouterLink>
      </div>
    </aside>

    <div class="dash-main">
      <header class="dash-topbar">
        <div class="topbar-left">
          <button
            type="button"
            class="sidebar-toggle-btn"
            :aria-label="sidebarCollapsed ? 'Buka sidebar' : 'Tutup sidebar'"
            :aria-expanded="!sidebarCollapsed"
            :title="sidebarCollapsed ? 'Buka sidebar (Ctrl+B)' : 'Tutup sidebar (Ctrl+B)'"
            @click="toggleDesktopSidebar"
          >
            <PanelLeftOpen v-if="sidebarCollapsed" :size="16" :stroke-width="1.9" aria-hidden="true" />
            <PanelLeftClose v-else :size="16" :stroke-width="1.9" aria-hidden="true" />
          </button>

          <button
            type="button"
            class="mobile-menu-btn"
            aria-label="Buka menu"
            @click="sidebarOpen = true"
          >
            <Menu :size="18" :stroke-width="2" aria-hidden="true" />
          </button>

          <div class="topbar-heading">
            <h1 class="page-heading">{{ pageTitle }}</h1>
            <p class="topbar-sub">{{ topbarSub }}</p>
          </div>
        </div>

        <div class="topbar-right">
          <div ref="guideMenuRef" class="guide-menu">
            <button
              type="button"
              class="guide-trigger-btn"
              :aria-expanded="guideMenuOpen"
              aria-haspopup="menu"
              aria-label="Menu tur panduan per modul"
              title="Tur panduan & cara pakai per modul"
              @click.stop="guideMenuOpen = !guideMenuOpen; profileOpen = false"
            >
              <CircleHelp :size="15" :stroke-width="2" aria-hidden="true" />
              <span>Panduan</span>
              <ChevronDown
                :size="13"
                :stroke-width="2"
                class="guide-chevron"
                :class="{ open: guideMenuOpen }"
                aria-hidden="true"
              />
            </button>

            <transition name="pop-drop">
              <div v-if="guideMenuOpen" class="guide-dropdown" role="menu">
                <div class="guide-drop-head">
                  <strong>Tur Panduan Interaktif</strong>
                  <span>Pilih modul untuk melihat cara pakai &amp; cara mengisinya.</span>
                </div>

                <div class="guide-primary-actions">
                  <button
                    v-if="currentTourModule"
                    type="button"
                    class="guide-action-item featured"
                    role="menuitem"
                    @click="handleStartCurrentModuleTour"
                  >
                    <Play :size="14" :stroke-width="2.2" aria-hidden="true" />
                    <span class="guide-action-copy">
                      <strong>Tur Halaman Ini</strong>
                      <small>{{ currentTourModule.name }}</small>
                    </span>
                  </button>

                  <button
                    type="button"
                    class="guide-action-item"
                    role="menuitem"
                    @click="handleStartFullTour(isAdminView ? 'admin' : 'user')"
                  >
                    <Compass :size="14" :stroke-width="2" aria-hidden="true" />
                    <span class="guide-action-copy">
                      <strong>
                        {{ isAdminView ? 'Tur Semua Modul Admin' : 'Tur Semua Modul Peserta' }}
                      </strong>
                      <small>Panduan langkah demi langkah semua halaman</small>
                    </span>
                  </button>
                </div>

                <div class="dropdown-divider"></div>

                <span class="guide-list-label">Tutorial per Modul</span>
                <div class="guide-mod-list">
                  <button
                    v-for="mod in guideMenuModules"
                    :key="mod.id"
                    type="button"
                    class="guide-mod-item"
                    :class="{ current: currentTourModule?.id === mod.id }"
                    role="menuitem"
                    @click="handleStartSpecificModule(mod.id)"
                  >
                    <span class="guide-mod-copy">
                      <strong>{{ mod.name }}</strong>
                      <small>{{ mod.shortDesc }}</small>
                    </span>
                    <span v-if="currentTourModule?.id === mod.id" class="guide-now-dot" aria-hidden="true"></span>
                  </button>
                </div>

                <template v-if="isSuperAdmin">
                  <div class="dropdown-divider"></div>
                  <button
                    type="button"
                    class="guide-switch-mode"
                    role="menuitem"
                    @click="handleStartFullTour(isAdminView ? 'user' : 'admin')"
                  >
                    <ShieldCheck :size="14" :stroke-width="2" aria-hidden="true" />
                    <span>
                      {{ isAdminView ? 'Mulai Tur Modul Peserta' : 'Mulai Tur Modul Admin' }}
                    </span>
                  </button>
                </template>
              </div>
            </transition>
          </div>

          <ThemeToggle compact />

          <div
            v-if="isSuperAdmin"
            class="view-switcher topbar-switcher"
            role="group"
            aria-label="Beralih mode user atau superadmin"
          >
            <button
              type="button"
              class="switch-btn"
              :class="{ active: activeMode === 'user' }"
              @click="handleSwitchMode('user')"
            >
              <ClipboardCheck :size="13" aria-hidden="true" />
              <span>User</span>
            </button>
            <button
              type="button"
              class="switch-btn"
              :class="{ active: activeMode === 'admin' }"
              @click="handleSwitchMode('admin')"
            >
              <ShieldCheck :size="13" aria-hidden="true" />
              <span>Admin</span>
            </button>
          </div>

          <div ref="profileMenuRef" class="profile-menu">
            <button
              type="button"
              class="profile-trigger"
              :aria-expanded="profileOpen"
              aria-haspopup="menu"
              aria-label="Menu profil"
              @click.stop="profileOpen = !profileOpen"
            >
              <div class="avatar top-avatar" :aria-hidden="!showAvatar">
                <img
                  v-if="showAvatar"
                  :src="avatarUrl"
                  :alt="currentUser?.name || 'Foto profil'"
                  class="avatar-img"
                  referrerpolicy="no-referrer"
                  @error="avatarBroken = true"
                />
                <template v-else>{{ userInitials }}</template>
              </div>
              <div class="profile-trigger-meta">
                <strong>{{ currentUser?.name || 'Pengguna' }}</strong>
                <span>{{ roleLabel }}</span>
              </div>
              <ChevronDown
                :size="15"
                :stroke-width="2"
                class="profile-chevron"
                :class="{ open: profileOpen }"
                aria-hidden="true"
              />
            </button>

            <transition name="pop-drop">
              <div v-if="profileOpen" class="profile-dropdown" role="menu">
                <div class="dropdown-header">
                  <div class="avatar lg-avatar" :aria-hidden="!showAvatar">
                    <img
                      v-if="showAvatar"
                      :src="avatarUrl"
                      :alt="currentUser?.name || 'Foto profil'"
                      class="avatar-img"
                      referrerpolicy="no-referrer"
                      @error="avatarBroken = true"
                    />
                    <template v-else>{{ userInitials }}</template>
                  </div>
                  <div class="dropdown-user">
                    <strong>{{ currentUser?.name || 'Pengguna' }}</strong>
                    <span>{{ currentUser?.email || '' }}</span>
                    <span class="role-pill">{{ roleLabel }}</span>
                  </div>
                </div>

                <div class="dropdown-divider"></div>

                <button
                  type="button"
                  class="dropdown-item"
                  role="menuitem"
                  @click="handleStartFullTour(isAdminView ? 'admin' : 'user')"
                >
                  <CircleHelp :size="15" :stroke-width="1.9" aria-hidden="true" />
                  <span>Mulai Tur Panduan</span>
                </button>

                <button
                  type="button"
                  class="dropdown-logout"
                  role="menuitem"
                  @click="handleLogout"
                >
                  <LogOut :size="15" :stroke-width="1.9" aria-hidden="true" />
                  <span>Keluar</span>
                </button>
              </div>
            </transition>
          </div>
        </div>
      </header>

      <main class="dash-content">
        <div class="dash-content-inner">
          <slot />
        </div>
      </main>
    </div>

    <GuidedTourOverlay />
  </div>
</template>

<style scoped>
.dash-shell {
  min-height: 100vh;
  min-height: 100dvh;
  display: flex;
  background: var(--bg);
}

/* Sidebar */
.sidebar {
  width: 236px;
  flex-shrink: 0;
  background: var(--sidebar-bg);
  border-right: 1px solid var(--border);
  display: flex;
  flex-direction: column;
  padding: 15px 11px;
  position: sticky;
  top: 0;
  height: 100vh;
  height: 100dvh;
  overflow-y: auto;
  z-index: 50;
  transition:
    margin-left 0.22s cubic-bezier(0.22, 1, 0.36, 1),
    opacity 0.18s ease,
    border-color 0.2s ease;
}

.dash-shell.sidebar-collapsed .sidebar {
  margin-left: -236px;
  opacity: 0;
  pointer-events: none;
  border-right-color: transparent;
}

.sidebar-top {
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding: 2px 6px 14px;
  border-bottom: 1px solid var(--border-subtle);
  margin-bottom: 10px;
}

.sidebar-brand {
  display: flex;
  align-items: center;
  gap: 10px;
  text-decoration: none;
  white-space: nowrap;
}

.brand-meta {
  display: flex;
  flex-direction: column;
}

.brand-meta strong {
  font-family: var(--font-heading);
  font-size: 0.98rem;
  font-weight: 800;
  line-height: 1.15;
  letter-spacing: -0.025em;
  color: var(--text);
}

.brand-meta span {
  font-size: 0.68rem;
  font-weight: 600;
  color: var(--accent-light);
  margin-top: 1px;
}

.close-drawer {
  display: none;
  border: none;
  background: transparent;
  padding: 6px;
  border-radius: var(--radius-sm);
  color: var(--text-muted);
}

.close-drawer:hover {
  background: var(--surface-hover);
  color: var(--text);
}

.sidebar-nav {
  flex: 1;
  display: flex;
  flex-direction: column;
  gap: 4px;
}

.nav-group {
  display: flex;
  flex-direction: column;
  gap: 3px;
}

.nav-group.spaced {
  margin-top: 12px;
  padding-top: 11px;
  border-top: 1px solid var(--border-subtle);
}

.nav-group-label {
  font-size: 0.66rem;
  font-weight: 700;
  text-transform: uppercase;
  letter-spacing: 0.08em;
  color: var(--text-subtle);
  padding: 5px 10px 4px;
  white-space: nowrap;
}

.nav-item {
  display: flex;
  align-items: center;
  gap: 9px;
  min-height: 36px;
  padding: 0 11px;
  border-radius: 8px;
  border: 1px solid transparent;
  color: var(--text-muted);
  text-decoration: none;
  font-size: 0.84rem;
  font-weight: 600;
  white-space: nowrap;
  transition: background-color 150ms ease, color 150ms ease, border-color 150ms ease;
}

.nav-icon {
  flex-shrink: 0;
}

.nav-text {
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
}

.nav-item:hover {
  background: var(--surface-hover);
  color: var(--text);
}

.nav-item.active {
  background: var(--accent-soft);
  border-color: var(--accent-border);
  color: var(--accent-light);
  box-shadow: inset 2.5px 0 0 var(--accent-bright);
}

.sidebar-footer {
  margin-top: auto;
  padding-top: 12px;
  border-top: 1px solid var(--border-subtle);
  display: flex;
  flex-direction: column;
  gap: 8px;
}

.sidebar-switcher {
  display: none;
  padding-bottom: 8px;
  border-bottom: 1px solid var(--border-subtle);
}

.sidebar-view-switcher {
  width: 100%;
  display: grid;
  grid-template-columns: 1fr 1fr;
}

.sidebar-view-switcher .switch-btn {
  justify-content: center;
}

.sidebar-landing-link {
  font-size: 0.8rem;
  color: var(--text-subtle);
  min-height: 34px;
}

.sidebar-landing-link:hover {
  color: var(--text);
}

/* Main Area */
.dash-main {
  flex: 1;
  min-width: 0;
  display: flex;
  flex-direction: column;
  min-height: 100vh;
  min-height: 100dvh;
}

.dash-topbar {
  position: sticky;
  top: 0;
  z-index: 40;
  min-height: 58px;
  padding: 8px 22px;
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 12px;
  background: var(--topbar-bg);
  backdrop-filter: blur(14px);
  -webkit-backdrop-filter: blur(14px);
  border-bottom: 1px solid var(--border);
}

.topbar-left {
  display: flex;
  align-items: center;
  gap: 11px;
  min-width: 0;
  flex: 1;
}

.topbar-heading {
  min-width: 0;
}

.page-heading {
  margin: 0;
  font-size: 0.98rem;
  font-weight: 800;
  line-height: 1.2;
  letter-spacing: -0.02em;
  color: var(--text);
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
}

.topbar-sub {
  margin: 1px 0 0;
  font-size: 0.72rem;
  font-weight: 500;
  color: var(--text-muted);
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
}

.sidebar-toggle-btn {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  width: 32px;
  height: 32px;
  border-radius: 8px;
  border: 1px solid var(--border);
  background: var(--surface-inset);
  color: var(--text-muted);
  flex-shrink: 0;
  transition: background-color 150ms ease, color 150ms ease, border-color 150ms ease;
}

.sidebar-toggle-btn:hover {
  color: var(--accent-light);
  border-color: var(--border-strong);
  background: var(--surface-hover);
}

.mobile-menu-btn {
  display: none;
  align-items: center;
  justify-content: center;
  width: 36px;
  height: 36px;
  border-radius: 8px;
  border: 1px solid var(--border);
  background: var(--surface-inset);
  color: var(--text);
  flex-shrink: 0;
}

.topbar-right {
  display: flex;
  align-items: center;
  gap: 10px;
  flex-shrink: 0;
}

.guide-menu {
  position: relative;
}

.guide-trigger-btn {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  gap: 6px;
  min-height: 34px;
  padding: 0 11px;
  border-radius: 9px;
  border: 1px solid var(--border);
  background: var(--surface-inset);
  color: var(--text-secondary);
  font-size: 0.78rem;
  font-weight: 600;
  white-space: nowrap;
  transition: background-color 150ms ease, border-color 150ms ease, color 150ms ease;
}

.guide-trigger-btn:hover,
.guide-trigger-btn[aria-expanded='true'] {
  background: var(--surface-hover);
  border-color: var(--border-strong);
  color: var(--accent-light);
}

.guide-chevron {
  color: var(--text-muted);
  transition: transform 160ms ease, color 160ms ease;
}

.guide-chevron.open {
  transform: rotate(180deg);
  color: var(--accent-light);
}

.guide-dropdown {
  position: absolute;
  top: calc(100% + 8px);
  right: 0;
  width: 310px;
  max-width: calc(100vw - 24px);
  padding: 12px;
  border-radius: var(--radius-md);
  background: var(--surface-elevated);
  border: 1px solid var(--border-strong);
  box-shadow: var(--shadow-lg);
  z-index: 65;
}

.guide-drop-head {
  display: flex;
  flex-direction: column;
  gap: 2px;
  padding: 2px 4px 10px;
}

.guide-drop-head strong {
  font-size: 0.84rem;
  font-weight: 800;
  color: var(--text);
}

.guide-drop-head span {
  font-size: 0.73rem;
  color: var(--text-muted);
  line-height: 1.4;
}

.guide-primary-actions {
  display: flex;
  flex-direction: column;
  gap: 6px;
}

.guide-action-item {
  display: flex;
  align-items: center;
  gap: 9px;
  width: 100%;
  padding: 8px 10px;
  border-radius: 9px;
  border: 1px solid var(--border);
  background: var(--surface-inset);
  color: var(--text);
  text-align: left;
  transition: background-color 140ms ease, border-color 140ms ease;
}

.guide-action-item:hover {
  background: var(--surface-hover);
  border-color: var(--border-strong);
}

.guide-action-item.featured {
  border-color: var(--accent-border);
  background: var(--accent-soft);
  color: var(--accent-light);
}

.guide-action-item.featured:hover {
  background: color-mix(in srgb, var(--accent) 20%, transparent);
}

.guide-action-copy {
  display: flex;
  flex-direction: column;
  min-width: 0;
}

.guide-action-copy strong {
  font-size: 0.8rem;
  font-weight: 700;
  line-height: 1.2;
}

.guide-action-copy small {
  font-size: 0.71rem;
  color: var(--text-muted);
  margin-top: 2px;
}

.guide-list-label {
  display: block;
  font-size: 0.67rem;
  font-weight: 700;
  text-transform: uppercase;
  letter-spacing: 0.07em;
  color: var(--text-subtle);
  padding: 0 6px 6px;
}

.guide-mod-list {
  display: flex;
  flex-direction: column;
  gap: 2px;
  max-height: 230px;
  overflow-y: auto;
}

.guide-mod-item {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 8px;
  width: 100%;
  padding: 7px 8px;
  border-radius: 8px;
  border: 1px solid transparent;
  background: transparent;
  text-align: left;
  transition: background-color 140ms ease, border-color 140ms ease;
}

.guide-mod-item:hover {
  background: var(--surface-hover);
}

.guide-mod-item.current {
  background: var(--surface-inset);
  border-color: var(--border);
}

.guide-mod-copy {
  display: flex;
  flex-direction: column;
  min-width: 0;
}

.guide-mod-copy strong {
  font-size: 0.79rem;
  font-weight: 700;
  color: var(--text);
  line-height: 1.2;
}

.guide-mod-copy small {
  font-size: 0.71rem;
  color: var(--text-muted);
  margin-top: 1px;
  line-height: 1.35;
}

.guide-now-dot {
  width: 7px;
  height: 7px;
  border-radius: 50%;
  background: var(--accent-bright);
  flex-shrink: 0;
}

.guide-switch-mode {
  display: flex;
  align-items: center;
  gap: 7px;
  width: 100%;
  min-height: 34px;
  padding: 0 9px;
  border-radius: 8px;
  border: 1px dashed var(--accent-border);
  background: transparent;
  color: var(--accent-light);
  font-size: 0.76rem;
  font-weight: 600;
  transition: background-color 140ms ease;
}

.guide-switch-mode:hover {
  background: var(--accent-soft);
}

/* Mode switcher (Admin / User) */
.view-switcher {
  display: inline-flex;
  align-items: center;
  gap: 2px;
  padding: 3px;
  border-radius: 9px;
  background: var(--surface-inset);
  border: 1px solid var(--accent-border);
}

.switch-btn {
  display: inline-flex;
  align-items: center;
  gap: 5px;
  min-height: 27px;
  padding: 0 10px;
  border: none;
  border-radius: 6px;
  background: transparent;
  font-size: 0.76rem;
  font-weight: 700;
  color: var(--text-muted);
  transition: background-color 150ms ease, color 150ms ease;
}

.switch-btn:hover {
  color: var(--text);
}

.switch-btn.active {
  background: var(--primary);
  color: var(--primary-contrast);
}

/* Profile Menu */
.profile-menu {
  position: relative;
}

.profile-trigger {
  display: inline-flex;
  align-items: center;
  gap: 8px;
  padding: 3px 9px 3px 4px;
  border-radius: 9px;
  background: var(--surface-inset);
  border: 1px solid var(--border);
  color: var(--text);
  transition: border-color 150ms ease, background-color 150ms ease;
}

.profile-trigger:hover,
.profile-trigger[aria-expanded='true'] {
  border-color: var(--border-strong);
  background: var(--surface-hover);
}

.avatar {
  flex-shrink: 0;
  border-radius: 7px;
  overflow: hidden;
  background: var(--accent-soft);
  color: var(--accent-light);
  border: 1px solid var(--accent-border);
  font-family: var(--font-heading);
  font-weight: 800;
  display: inline-flex;
  align-items: center;
  justify-content: center;
}

.avatar-img {
  width: 100%;
  height: 100%;
  object-fit: cover;
  display: block;
}

.top-avatar {
  width: 28px;
  height: 28px;
  font-size: 0.7rem;
}

.lg-avatar {
  width: 36px;
  height: 36px;
  border-radius: 9px;
  font-size: 0.8rem;
}

.profile-trigger-meta {
  display: flex;
  flex-direction: column;
  text-align: left;
  line-height: 1.18;
}

.profile-trigger-meta strong {
  font-size: 0.76rem;
  font-weight: 700;
  color: var(--text);
  max-width: 118px;
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
}

.profile-trigger-meta span {
  font-size: 0.68rem;
  font-weight: 600;
  color: var(--accent-light);
}

.profile-chevron {
  color: var(--text-muted);
  transition: transform 180ms ease, color 180ms ease;
}

.profile-chevron.open {
  transform: rotate(180deg);
  color: var(--accent-light);
}

.profile-dropdown {
  position: absolute;
  top: calc(100% + 8px);
  right: 0;
  width: 236px;
  max-width: calc(100vw - 24px);
  padding: 12px;
  border-radius: var(--radius-md);
  background: var(--surface-elevated);
  border: 1px solid var(--border-strong);
  box-shadow: var(--shadow-lg);
  z-index: 60;
}

.dropdown-header {
  display: flex;
  align-items: flex-start;
  gap: 10px;
}

.dropdown-user {
  min-width: 0;
  flex: 1;
  display: flex;
  flex-direction: column;
  gap: 2px;
}

.dropdown-user strong {
  font-size: 0.82rem;
  font-weight: 700;
  color: var(--text);
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
}

.dropdown-user span {
  font-size: 0.72rem;
  color: var(--text-muted);
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
}

.role-pill {
  display: inline-flex;
  align-items: center;
  width: fit-content;
  margin-top: 4px;
  padding: 2px 8px;
  border-radius: var(--radius-pill);
  font-size: 0.68rem !important;
  font-weight: 700;
  background: var(--accent-soft);
  color: var(--accent-light) !important;
  border: 1px solid var(--accent-border);
}

.dropdown-divider {
  height: 1px;
  background: var(--border);
  margin: 10px 0;
}

.dropdown-item {
  display: flex;
  align-items: center;
  gap: 8px;
  width: 100%;
  min-height: 36px;
  padding: 0 10px;
  margin-bottom: 2px;
  border-radius: 8px;
  border: 1px solid transparent;
  background: transparent;
  color: var(--text-secondary);
  font-size: 0.82rem;
  font-weight: 600;
  transition: background-color 150ms ease, color 150ms ease;
}

.dropdown-item:hover {
  background: var(--surface-hover);
  color: var(--accent-light);
}

.dropdown-logout {
  display: flex;
  align-items: center;
  gap: 8px;
  width: 100%;
  min-height: 36px;
  padding: 0 10px;
  border-radius: 8px;
  border: 1px solid transparent;
  background: transparent;
  color: var(--text-muted);
  font-size: 0.82rem;
  font-weight: 600;
  transition: background-color 150ms ease, color 150ms ease;
}

.dropdown-logout:hover {
  background: color-mix(in srgb, var(--status-danger) 12%, transparent);
  color: var(--status-danger);
}

/* Transitions */
.pop-drop-enter-active,
.pop-drop-leave-active {
  transition: opacity 150ms ease, transform 150ms ease;
}

.pop-drop-enter-from,
.pop-drop-leave-to {
  opacity: 0;
  transform: translateY(-6px) scale(0.98);
}

.fade-enter-active,
.fade-leave-active {
  transition: opacity 180ms ease;
}

.fade-enter-from,
.fade-leave-to {
  opacity: 0;
}

/* Content canvas above ambient background (no z-index so fixed modals escape above sidebar/topbar) */
.dash-content {
  position: relative;
  flex: 1;
  padding: 24px 26px 32px;
  width: 100%;
}

.dash-content-inner {
  width: 100%;
  max-width: 1320px;
  margin: 0 auto;
}

.sidebar-backdrop {
  display: none;
}

@media (max-width: 960px) {
  .dash-shell.sidebar-collapsed .sidebar {
    margin-left: 0;
    opacity: 1;
    pointer-events: auto;
  }

  .sidebar {
    position: fixed;
    left: 0;
    top: 0;
    width: 268px;
    transform: translateX(-100%);
    transition: transform 220ms cubic-bezier(0.22, 1, 0.36, 1);
  }

  .sidebar.open {
    transform: translateX(0);
  }

  .sidebar-backdrop {
    display: block;
    position: fixed;
    inset: 0;
    background: var(--overlay-bg);
    backdrop-filter: blur(4px);
    z-index: 45;
  }

  .close-drawer {
    display: inline-flex;
  }

  .sidebar-toggle-btn {
    display: none;
  }

  .mobile-menu-btn {
    display: inline-flex;
  }

  .dash-topbar {
    min-height: 54px;
    padding: 8px 16px;
  }

  .dash-content {
    padding: 18px 16px 28px;
  }
}

@media (max-width: 680px) {
  .topbar-sub {
    display: none;
  }

  .topbar-switcher {
    display: none;
  }

  .sidebar-switcher {
    display: block;
  }

  .profile-trigger-meta {
    display: none;
  }

  .profile-trigger {
    padding: 3px 6px 3px 3px;
    gap: 4px;
  }

  .guide-trigger-btn {
    padding: 0 9px;
  }

  .guide-trigger-btn span,
  .guide-chevron {
    display: none;
  }
}
</style>
