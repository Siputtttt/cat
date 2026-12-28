<script setup lang="ts">
import { computed, nextTick, onBeforeUnmount, onMounted, ref, watch } from 'vue'
import { RouterLink, RouterView, useRoute, useRouter } from 'vue-router'
import { ArrowRight, LayoutDashboard, Menu, X } from '@lucide/vue'
import { currentUser, loadCurrentUser, signOut } from './lib/auth'
import { confirmAction, toastInfo } from './lib/alert'
import { APP_NAME } from './lib/brand'
import BrandMark from './components/BrandMark.vue'
import DashboardLayout from './components/DashboardLayout.vue'
import ThemeToggle from './components/ThemeToggle.vue'

const route = useRoute()
const router = useRouter()
const scrolled = ref(false)
const scrollProgress = ref(0)
const activeSection = ref<string>('')
const mobileMenuOpen = ref(false)

const LANDING_SECTIONS = [
  { id: 'format', label: 'Format' },
  { id: 'kontribusi', label: 'Kontribusi' },
] as const

const layout = computed(() => {
  const metaLayout = route.meta.layout
  if (metaLayout === 'focus' || metaLayout === 'auth' || metaLayout === 'dashboard' || metaLayout === 'public') {
    return metaLayout
  }
  return 'public'
})

const isLanding = computed(() => route.name === 'home')

async function handleLogout() {
  const ok = await confirmAction({
    title: 'Keluar dari akun?',
    text: 'Sesi login Anda saat ini akan diakhiri.',
    confirmText: 'Ya, Keluar',
    cancelText: 'Batal',
    icon: 'question',
  })
  if (!ok) return
  mobileMenuOpen.value = false
  await signOut()
  toastInfo('Berhasil keluar', 'Sampai jumpa di sesi latihan berikutnya.')
  router.push('/')
}

let scrollRaf = 0

function updateScrollSpy() {
  scrollRaf = 0
  const y = window.scrollY || 0
  scrolled.value = y > 16

  const doc = document.documentElement
  const scrollable = Math.max(1, doc.scrollHeight - window.innerHeight)
  scrollProgress.value = Math.min(1, Math.max(0, y / scrollable))

  if (!isLanding.value) {
    activeSection.value = ''
    return
  }

  const probeY = y + window.innerHeight * 0.34
  let current = ''

  for (const sec of LANDING_SECTIONS) {
    const el = document.getElementById(sec.id)
    if (!el) continue
    if (probeY >= el.offsetTop) {
      current = sec.id
    }
  }

  const nearBottom = y + window.innerHeight >= doc.scrollHeight - 80
  if (nearBottom && current) {
    const lastId = LANDING_SECTIONS[LANDING_SECTIONS.length - 1].id
    const lastEl = document.getElementById(lastId)
    if (lastEl && probeY >= lastEl.offsetTop - 160) {
      current = lastId
    }
  }

  activeSection.value = current
}

function onScroll() {
  if (!scrollRaf) {
    scrollRaf = window.requestAnimationFrame(updateScrollSpy)
  }
}

function onKeyDown(event: KeyboardEvent) {
  if (event.key === 'Escape' && mobileMenuOpen.value) {
    mobileMenuOpen.value = false
  }
}

function onResize() {
  if (window.innerWidth > 820 && mobileMenuOpen.value) {
    mobileMenuOpen.value = false
  }
  onScroll()
}

async function scrollToSection(id: string) {
  mobileMenuOpen.value = false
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
  () => route.fullPath,
  async () => {
    mobileMenuOpen.value = false
    await nextTick()
    updateScrollSpy()
  },
)

onMounted(() => {
  loadCurrentUser()
  updateScrollSpy()
  window.addEventListener('scroll', onScroll, { passive: true })
  window.addEventListener('resize', onResize, { passive: true })
  document.addEventListener('keydown', onKeyDown)
})

onBeforeUnmount(() => {
  window.removeEventListener('scroll', onScroll)
  window.removeEventListener('resize', onResize)
  document.removeEventListener('keydown', onKeyDown)
  if (scrollRaf) window.cancelAnimationFrame(scrollRaf)
})
</script>

<template>
  <RouterView v-if="layout === 'focus' || layout === 'auth'" />

  <DashboardLayout v-else-if="layout === 'dashboard'">
    <RouterView />
  </DashboardLayout>

  <div v-else class="shell">
    <header class="navbar" :class="{ scrolled }">
      <div
        class="scroll-progress"
        :style="{ transform: `scaleX(${scrollProgress})` }"
        aria-hidden="true"
      ></div>

      <div class="container nav-inner">
        <RouterLink to="/" class="brand" @click="mobileMenuOpen = false">
          <BrandMark :size="27" />
          <span class="brand-text">{{ APP_NAME }}</span>
          <span class="brand-chip hide-sm">CAT SKD</span>
        </RouterLink>

        <nav class="nav-links" aria-label="Navigasi utama">
          <RouterLink v-if="!isLanding" to="/" class="nav-link">
            Beranda
          </RouterLink>
          <a
            v-for="sec in LANDING_SECTIONS"
            :key="sec.id"
            :href="`/#${sec.id}`"
            class="nav-link"
            :class="{ 'is-active': isLanding && activeSection === sec.id }"
            :aria-current="isLanding && activeSection === sec.id ? 'true' : undefined"
            @click.prevent="scrollToSection(sec.id)"
          >
            {{ sec.label }}
          </a>
          <RouterLink
            to="/leaderboard"
            class="nav-link"
            :class="{ 'is-active': route.name === 'leaderboard' }"
            :aria-current="route.name === 'leaderboard' ? 'page' : undefined"
          >
            Adu Skor
          </RouterLink>
          <RouterLink
            to="/privacy"
            class="nav-link"
            :class="{ 'is-active': route.name === 'privacy' }"
            :aria-current="route.name === 'privacy' ? 'page' : undefined"
          >
            Privasi
          </RouterLink>
        </nav>

        <div class="nav-actions">
          <ThemeToggle compact />

          <template v-if="currentUser">
            <RouterLink to="/dashboard" class="nav-cta">
              <LayoutDashboard :size="14" :stroke-width="2" aria-hidden="true" />
              <span>Dashboard</span>
            </RouterLink>
            <button type="button" class="nav-ghost hide-mobile" @click="handleLogout">
              Keluar
            </button>
          </template>
          <template v-else>
            <RouterLink to="/login" class="nav-ghost hide-xs">Masuk</RouterLink>
            <RouterLink to="/register" class="nav-cta">
              <span class="cta-full">Daftar Gratis</span>
              <span class="cta-short">Daftar</span>
              <ArrowRight :size="14" :stroke-width="2.2" class="cta-arrow" aria-hidden="true" />
            </RouterLink>
          </template>

          <button
            type="button"
            class="mobile-toggle"
            :aria-label="mobileMenuOpen ? 'Tutup menu' : 'Buka menu'"
            :aria-expanded="mobileMenuOpen"
            @click="mobileMenuOpen = !mobileMenuOpen"
          >
            <X v-if="mobileMenuOpen" :size="19" aria-hidden="true" />
            <Menu v-else :size="19" aria-hidden="true" />
          </button>
        </div>
      </div>

      <transition name="menu-drop">
        <div v-if="mobileMenuOpen" class="mobile-menu">
          <RouterLink v-if="!isLanding" to="/" @click="mobileMenuOpen = false">Beranda</RouterLink>
          <a
            v-for="sec in LANDING_SECTIONS"
            :key="sec.id"
            :href="`/#${sec.id}`"
            @click.prevent="scrollToSection(sec.id)"
          >
            {{ sec.label }}
          </a>
          <RouterLink to="/leaderboard" @click="mobileMenuOpen = false">Adu Skor</RouterLink>
          <RouterLink to="/privacy" @click="mobileMenuOpen = false">Privasi</RouterLink>

          <div class="mobile-menu-cta">
            <template v-if="currentUser">
              <RouterLink to="/dashboard" class="nav-cta full" @click="mobileMenuOpen = false">
                Buka Dashboard
                <ArrowRight :size="14" aria-hidden="true" />
              </RouterLink>
              <button type="button" class="nav-ghost full" @click="handleLogout">Keluar</button>
            </template>
            <template v-else>
              <RouterLink to="/login" class="nav-ghost full" @click="mobileMenuOpen = false">
                Masuk
              </RouterLink>
              <RouterLink to="/register" class="nav-cta full" @click="mobileMenuOpen = false">
                Daftar Gratis
                <ArrowRight :size="14" aria-hidden="true" />
              </RouterLink>
            </template>
          </div>
        </div>
      </transition>
    </header>

    <main :class="isLanding ? 'public-main' : 'public-main container'">
      <RouterView />
    </main>
  </div>
</template>

<style scoped>
.shell {
  min-height: 100vh;
  min-height: 100dvh;
  background: var(--bg);
}

.navbar {
  position: sticky;
  top: 0;
  z-index: 50;
  background: var(--topbar-bg);
  backdrop-filter: blur(16px);
  -webkit-backdrop-filter: blur(16px);
  border-bottom: 1px solid var(--border-subtle);
  transition: background-color 220ms ease, border-color 220ms ease;
}

.navbar.scrolled {
  background: color-mix(in srgb, var(--surface) 92%, transparent);
  border-bottom-color: var(--accent-border);
}

.scroll-progress {
  position: absolute;
  top: 0;
  left: 0;
  right: 0;
  height: 2px;
  transform-origin: left center;
  background: var(--accent-bright);
}

.nav-inner {
  height: 56px;
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 16px;
}

.brand {
  display: inline-flex;
  align-items: center;
  gap: 8px;
  text-decoration: none;
  white-space: nowrap;
}

.brand-text {
  font-family: var(--font-heading);
  font-weight: 800;
  font-size: 1rem;
  letter-spacing: -0.025em;
  color: var(--text);
}

.brand-chip {
  font-size: 0.65rem;
  font-weight: 700;
  text-transform: uppercase;
  letter-spacing: 0.08em;
  color: var(--accent-light);
  padding: 2px 8px;
  border-radius: var(--radius-pill);
  background: var(--accent-soft);
  border: 1px solid var(--accent-border);
}

.nav-links {
  display: flex;
  align-items: center;
  gap: 22px;
}

.nav-link {
  position: relative;
  padding: 4px 0;
  font-size: 0.84rem;
  font-weight: 600;
  color: var(--text-muted);
  text-decoration: none;
  white-space: nowrap;
  transition: color 160ms ease;
}

.nav-link::after {
  content: '';
  position: absolute;
  left: 0;
  right: 0;
  bottom: -2px;
  height: 1.5px;
  background: linear-gradient(90deg, var(--primary), var(--accent-bright));
  transform: scaleX(0);
  transform-origin: center;
  transition: transform 200ms ease;
}

.nav-link:hover,
.nav-link.is-active {
  color: var(--text);
}

.nav-link:hover::after,
.nav-link.is-active::after {
  transform: scaleX(1);
}

.nav-actions {
  display: flex;
  align-items: center;
  gap: 8px;
  flex-shrink: 0;
}

.nav-ghost {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  min-height: 34px;
  padding: 0 11px;
  border-radius: 8px;
  border: 1px solid transparent;
  background: transparent;
  font-size: 0.82rem;
  font-weight: 600;
  color: var(--text-muted);
  text-decoration: none;
  white-space: nowrap;
  transition: background-color 150ms ease, color 150ms ease;
}

.nav-ghost:hover {
  background: var(--surface-hover);
  color: var(--text);
}

.nav-cta {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  gap: 6px;
  min-height: 34px;
  padding: 0 13px;
  border-radius: 8px;
  border: 1px solid var(--primary-border);
  background: var(--primary);
  color: var(--primary-contrast);
  font-size: 0.82rem;
  font-weight: 600;
  text-decoration: none;
  white-space: nowrap;
  box-shadow: 0 6px 18px -10px rgba(37, 99, 235, 0.65);
  transition: background-color 150ms ease, border-color 150ms ease, transform 150ms ease;
}

.nav-cta:hover {
  background: var(--primary-hover);
  transform: translateY(-1px);
}

.nav-cta.full,
.nav-ghost.full {
  width: 100%;
  min-height: 40px;
}

.cta-short {
  display: none;
}

.mobile-toggle {
  display: none;
  align-items: center;
  justify-content: center;
  width: 36px;
  height: 36px;
  border-radius: 8px;
  border: 1px solid var(--accent-border);
  background: var(--surface);
  color: var(--text);
}

.mobile-menu {
  display: flex;
  flex-direction: column;
  gap: 2px;
  padding: 10px 20px 18px;
  background: var(--surface-elevated);
  border-bottom: 1px solid var(--accent-border);
  box-shadow: var(--shadow-md);
}

.mobile-menu > a {
  padding: 11px 4px;
  color: var(--text-secondary);
  font-size: 0.9rem;
  font-weight: 600;
  text-decoration: none;
  border-bottom: 1px solid var(--border-subtle);
}

.mobile-menu-cta {
  display: flex;
  flex-direction: column;
  gap: 8px;
  padding-top: 12px;
}

.menu-drop-enter-active,
.menu-drop-leave-active {
  transition: opacity 180ms ease, transform 180ms ease;
}

.menu-drop-enter-from,
.menu-drop-leave-to {
  opacity: 0;
  transform: translateY(-8px);
}

.public-main {
  position: relative;
  z-index: 1;
}

@media (max-width: 820px) {
  .nav-links,
  .hide-mobile {
    display: none;
  }

  .mobile-toggle {
    display: inline-flex;
  }
}

@media (max-width: 640px) {
  .nav-inner {
    height: 52px;
    gap: 8px;
  }

  .hide-sm,
  .hide-xs {
    display: none;
  }
}

@media (max-width: 420px) {
  .cta-full,
  .cta-arrow {
    display: none;
  }

  .cta-short {
    display: inline;
  }
}
</style>
