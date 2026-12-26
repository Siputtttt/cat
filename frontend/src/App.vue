<script setup lang="ts">
import { computed, nextTick, onBeforeUnmount, onMounted, ref, watch } from 'vue'
import { RouterLink, RouterView, useRoute, useRouter } from 'vue-router'
import { currentUser, loadCurrentUser, signOut } from './lib/auth'
import { confirmAction, toastInfo } from './lib/alert'
import DashboardLayout from './components/DashboardLayout.vue'

const route = useRoute()
const router = useRouter()
const theme = ref<'light' | 'dark'>('light')
const scrolled = ref(false)
const activeSection = ref<string>('')

const LANDING_SECTIONS = [
  { id: 'struktur', label: 'Struktur' },
  { id: 'simulasi-pg', label: 'Simulasi PG' },
  { id: 'alur', label: 'Alur' },
] as const

const layout = computed(() => {
  const metaLayout = route.meta.layout
  if (metaLayout === 'focus' || metaLayout === 'auth' || metaLayout === 'dashboard' || metaLayout === 'public') {
    return metaLayout
  }
  return 'public'
})

const isLanding = computed(() => route.name === 'home')

function applyTheme(next: 'light' | 'dark') {
  theme.value = next
  document.documentElement.setAttribute('data-theme', next)
  localStorage.setItem('tes-casn-theme', next)
}

function toggleTheme() {
  applyTheme(theme.value === 'light' ? 'dark' : 'light')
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
  await signOut()
  toastInfo('Berhasil keluar', 'Sampai jumpa di sesi latihan berikutnya.')
  router.push('/')
}

let scrollRaf = 0

function updateScrollSpy() {
  scrollRaf = 0
  const y = window.scrollY || 0
  scrolled.value = y > 16

  if (!isLanding.value) {
    activeSection.value = ''
    return
  }

  // Probe line sits roughly a third down the viewport so switching feels natural.
  const probeY = y + window.innerHeight * 0.34
  let current = ''

  for (const sec of LANDING_SECTIONS) {
    const el = document.getElementById(sec.id)
    if (!el) continue
    const top = el.offsetTop
    if (probeY >= top) {
      current = sec.id
    }
  }

  // Keep last section active when scrolled to the very bottom.
  const nearBottom = y + window.innerHeight >= document.documentElement.scrollHeight - 80
  if (nearBottom && current) {
    const lastEl = document.getElementById('alur')
    if (lastEl && probeY >= lastEl.offsetTop - 160) {
      current = 'alur'
    }
  }

  activeSection.value = current
}

function onScroll() {
  if (!scrollRaf) {
    scrollRaf = window.requestAnimationFrame(updateScrollSpy)
  }
}

async function scrollToSection(id: string) {
  if (!isLanding.value) {
    await router.push('/')
    await nextTick()
    window.setTimeout(() => {
      const el = document.getElementById(id)
      if (el) {
        activeSection.value = id
        el.scrollIntoView({ behavior: 'smooth', block: 'start' })
      }
    }, 60)
    return
  }
  const el = document.getElementById(id)
  if (!el) return
  activeSection.value = id
  el.scrollIntoView({ behavior: 'smooth', block: 'start' })
}

watch(
  () => route.name,
  async () => {
    await nextTick()
    updateScrollSpy()
  },
)

onMounted(() => {
  loadCurrentUser()
  const saved = localStorage.getItem('tes-casn-theme')
  if (saved === 'light' || saved === 'dark') {
    applyTheme(saved)
  } else {
    const prefersDark = window.matchMedia('(prefers-color-scheme: dark)').matches
    applyTheme(prefersDark ? 'dark' : 'light')
  }
  updateScrollSpy()
  window.addEventListener('scroll', onScroll, { passive: true })
  window.addEventListener('resize', onScroll, { passive: true })
})

onBeforeUnmount(() => {
  window.removeEventListener('scroll', onScroll)
  window.removeEventListener('resize', onScroll)
  if (scrollRaf) window.cancelAnimationFrame(scrollRaf)
})
</script>

<template>
  <RouterView v-if="layout === 'focus' || layout === 'auth'" />

  <DashboardLayout v-else-if="layout === 'dashboard'" :theme="theme" @toggle-theme="toggleTheme">
    <RouterView />
  </DashboardLayout>

  <div v-else class="shell">
    <div class="topbar-wrap">
      <header class="topbar" :class="{ scrolled }">
        <div class="topbar-inner">
          <RouterLink to="/" class="brand">
            <span class="brand-mark" aria-hidden="true">pg</span>
            <span class="brand-text">PejuangGratis</span>
          </RouterLink>

          <nav class="nav-group" aria-label="Navigasi utama">
            <RouterLink
              v-if="!isLanding"
              to="/"
              class="nav-link"
              :class="{ 'is-active': false }"
            >
              Beranda
            </RouterLink>
            <a
              v-for="sec in LANDING_SECTIONS"
              :key="sec.id"
              :href="`/#${sec.id}`"
              class="nav-link hide-mobile"
              :class="{ 'is-active': isLanding && activeSection === sec.id }"
              :aria-current="isLanding && activeSection === sec.id ? 'true' : undefined"
              @click.prevent="scrollToSection(sec.id)"
            >
              <span v-if="isLanding && activeSection === sec.id" class="active-dot" aria-hidden="true"></span>
              {{ sec.label }}
            </a>
            <RouterLink
              to="/leaderboard"
              class="nav-link"
              :class="{ 'is-active': route.name === 'leaderboard' }"
              :aria-current="route.name === 'leaderboard' ? 'page' : undefined"
            >
              <span v-if="route.name === 'leaderboard'" class="active-dot" aria-hidden="true"></span>
              Adu Skor
            </RouterLink>
          </nav>

          <div class="topbar-actions">
            <template v-if="currentUser">
              <RouterLink to="/dashboard" class="nav-cta">
                Dashboard
                <svg width="14" height="14" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2.4" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true">
                  <path d="M5 12h14M13 6l6 6-6 6" />
                </svg>
              </RouterLink>
              <button type="button" class="nav-btn hide-mobile" @click="handleLogout">Keluar</button>
            </template>
            <template v-else>
              <RouterLink to="/login" class="action-login">Masuk</RouterLink>
              <RouterLink to="/register" class="nav-cta">
                Daftar Gratis
                <svg width="14" height="14" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2.4" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true">
                  <path d="M5 12h14M13 6l6 6-6 6" />
                </svg>
              </RouterLink>
            </template>

            <span class="divider hide-mobile" aria-hidden="true"></span>

            <button
              type="button"
              class="theme-btn"
              :aria-label="theme === 'light' ? 'Aktifkan mode gelap' : 'Aktifkan mode terang'"
              :title="theme === 'light' ? 'Mode gelap' : 'Mode terang'"
              @click="toggleTheme"
            >
              <svg v-if="theme === 'light'" width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true">
                <path d="M21 12.79A9 9 0 1111.21 3 7 7 0 0021 12.79z" />
              </svg>
              <svg v-else width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true">
                <circle cx="12" cy="12" r="5" />
                <path d="M12 1v2M12 21v2M4.22 4.22l1.42 1.42M18.36 18.36l1.42 1.42M1 12h2M21 12h2M4.22 19.78l1.42-1.42M18.36 5.64l1.42-1.42" />
              </svg>
            </button>
          </div>
        </div>
      </header>
    </div>

    <main :class="isLanding ? '' : 'container'">
      <RouterView />
    </main>
  </div>
</template>

<style scoped>
.shell {
  min-height: 100vh;
}

.topbar-wrap {
  position: sticky;
  top: 0;
  z-index: 30;
  display: flex;
  justify-content: center;
  padding: 16px 20px 0;
  pointer-events: none;
}

.topbar {
  pointer-events: auto;
  width: fit-content;
  max-width: min(100%, 960px);
  border: 1px solid color-mix(in srgb, var(--text) 10%, var(--border));
  border-radius: var(--radius-pill);
  background: color-mix(in srgb, var(--surface) 82%, transparent);
  backdrop-filter: blur(18px) saturate(140%);
  -webkit-backdrop-filter: blur(18px) saturate(140%);
  box-shadow:
    0 12px 32px -18px rgba(15, 23, 42, 0.2),
    inset 0 1px 0 rgba(255, 255, 255, 0.45);
  transition: border-color 200ms ease, background-color 200ms ease, box-shadow 200ms ease;
}

[data-theme='dark'] .topbar {
  background: color-mix(in srgb, var(--surface) 80%, transparent);
  box-shadow:
    0 14px 36px -18px rgba(0, 0, 0, 0.7),
    inset 0 1px 0 rgba(255, 255, 255, 0.06);
}

.topbar.scrolled {
  border-color: color-mix(in srgb, var(--text) 18%, var(--border));
  background: color-mix(in srgb, var(--surface) 93%, transparent);
  box-shadow:
    0 16px 40px -18px rgba(15, 23, 42, 0.28),
    inset 0 1px 0 rgba(255, 255, 255, 0.5);
}

[data-theme='dark'] .topbar.scrolled {
  box-shadow:
    0 18px 42px -16px rgba(0, 0, 0, 0.8),
    inset 0 1px 0 rgba(255, 255, 255, 0.08);
}

.topbar-inner {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 18px;
  min-height: 58px;
  padding: 6px 8px 6px 14px;
}

.brand {
  display: inline-flex;
  align-items: center;
  gap: 9px;
  font-weight: 800;
  font-size: 0.96rem;
  letter-spacing: -0.025em;
  color: var(--text);
  text-decoration: none;
  white-space: nowrap;
  padding-right: 4px;
}

.brand-mark {
  width: 30px;
  height: 30px;
  border-radius: 50%;
  background: var(--text);
  color: var(--surface);
  font-size: 0.74rem;
  font-weight: 800;
  display: inline-flex;
  align-items: center;
  justify-content: center;
  text-transform: uppercase;
  letter-spacing: -0.03em;
}

/* Inner pill tray for section links */
.nav-group {
  display: flex;
  align-items: center;
  gap: 2px;
  padding: 4px;
  border-radius: var(--radius-pill);
  background: color-mix(in srgb, var(--surface-muted) 80%, transparent);
  border: 1px solid color-mix(in srgb, var(--border) 80%, transparent);
}

.nav-link {
  position: relative;
  display: inline-flex;
  align-items: center;
  gap: 6px;
  padding: 7px 14px;
  font-size: 0.84rem;
  font-weight: 500;
  color: var(--text-muted);
  text-decoration: none;
  border-radius: var(--radius-pill);
  transition: color 180ms ease, background-color 180ms ease, box-shadow 180ms ease;
  white-space: nowrap;
}

.nav-link:hover {
  color: var(--text);
}

.nav-link.is-active {
  color: var(--text);
  font-weight: 600;
  background: var(--surface);
  box-shadow: 0 2px 8px -3px rgba(15, 23, 42, 0.16);
}

[data-theme='dark'] .nav-link.is-active {
  box-shadow: 0 2px 10px -2px rgba(0, 0, 0, 0.5);
}

.active-dot {
  width: 6px;
  height: 6px;
  border-radius: 50%;
  background: var(--accent);
  flex-shrink: 0;
  animation: dotPop 220ms cubic-bezier(0.22, 1, 0.36, 1) both;
}

@keyframes dotPop {
  from {
    transform: scale(0);
    opacity: 0;
  }
  to {
    transform: scale(1);
    opacity: 1;
  }
}

/* Right cluster */
.topbar-actions {
  display: flex;
  align-items: center;
  gap: 8px;
}

.action-login {
  padding: 7px 12px;
  font-size: 0.85rem;
  font-weight: 600;
  color: var(--text-muted);
  text-decoration: none;
  border-radius: var(--radius-pill);
  transition: color 150ms ease, background-color 150ms ease;
  white-space: nowrap;
}

.action-login:hover {
  color: var(--text);
  background: var(--surface-muted);
}

.nav-cta {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  min-height: 38px;
  padding: 0 16px;
  font-size: 0.84rem;
  font-weight: 600;
  color: var(--surface);
  background: var(--text);
  border-radius: var(--radius-pill);
  text-decoration: none;
  transition: opacity 150ms ease, transform 150ms ease;
  white-space: nowrap;
}

.nav-cta:hover {
  opacity: 0.9;
  transform: translateY(-1px);
}

.nav-btn {
  min-height: 36px;
  padding: 0 12px;
  border-radius: var(--radius-pill);
  border: 1px solid var(--border);
  background: transparent;
  color: var(--text-muted);
  font-size: 0.82rem;
  font-weight: 500;
  transition: background-color 150ms ease, color 150ms ease;
  white-space: nowrap;
}

.nav-btn:hover {
  background: var(--surface-muted);
  color: var(--text);
}

.divider {
  width: 1px;
  height: 22px;
  background: var(--border);
  margin: 0 2px;
}

.theme-btn {
  width: 36px;
  height: 36px;
  display: inline-flex;
  align-items: center;
  justify-content: center;
  border-radius: 50%;
  border: 1px solid var(--border);
  background: var(--surface);
  color: var(--text-muted);
  transition: background-color 150ms ease, color 150ms ease, border-color 150ms ease;
  flex-shrink: 0;
}

.theme-btn:hover {
  background: var(--surface-muted);
  color: var(--text);
  border-color: color-mix(in srgb, var(--text) 20%, var(--border));
}

@media (max-width: 820px) {
  .hide-mobile {
    display: none;
  }

  .topbar-wrap {
    padding: 12px 12px 0;
  }

  .topbar {
    width: 100%;
  }

  .topbar-inner {
    min-height: 52px;
    gap: 8px;
    padding: 6px 6px 6px 10px;
  }

  .brand-text {
    display: none;
  }

  .nav-group {
    padding: 3px;
    background: transparent;
    border-color: transparent;
  }

  .nav-link,
  .action-login {
    font-size: 0.8rem;
    padding: 6px 10px;
  }

  .nav-cta {
    min-height: 34px;
    padding: 0 12px;
    font-size: 0.8rem;
  }

  .nav-cta svg {
    display: none;
  }

  .theme-btn {
    width: 34px;
    height: 34px;
  }
}
</style>
