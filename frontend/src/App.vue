<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import { RouterLink, RouterView, useRoute, useRouter } from 'vue-router'
import { currentUser, loadCurrentUser, signOut } from './lib/auth'

const route = useRoute()
const router = useRouter()
const theme = ref<'light' | 'dark'>('light')

const isFocusMode = computed(() => Boolean(route.meta.focusMode))

function applyTheme(next: 'light' | 'dark') {
  theme.value = next
  document.documentElement.setAttribute('data-theme', next)
  localStorage.setItem('tes-casn-theme', next)
}

function toggleTheme() {
  applyTheme(theme.value === 'light' ? 'dark' : 'light')
}

async function handleLogout() {
  await signOut()
  router.push('/')
}

onMounted(() => {
  loadCurrentUser()
  const saved = localStorage.getItem('tes-casn-theme')
  if (saved === 'light' || saved === 'dark') {
    applyTheme(saved)
    return
  }
  const prefersDark = window.matchMedia('(prefers-color-scheme: dark)').matches
  applyTheme(prefersDark ? 'dark' : 'light')
})
</script>

<template>
  <div class="shell">
    <header v-if="!isFocusMode" class="topbar">
      <div class="container topbar-inner">
        <RouterLink to="/" class="brand">tes-casn</RouterLink>

        <nav class="nav" aria-label="Navigasi utama">
          <RouterLink to="/leaderboard" class="nav-link">Adu Skor</RouterLink>
          <template v-if="currentUser">
            <RouterLink to="/dashboard" class="nav-link">Latihan</RouterLink>
            <button type="button" class="nav-btn" @click="handleLogout">Keluar</button>
          </template>
          <template v-else>
            <RouterLink to="/login" class="nav-link">Masuk</RouterLink>
            <RouterLink to="/register" class="nav-cta">Daftar Gratis</RouterLink>
          </template>
          <button
            type="button"
            class="theme-btn"
            :aria-label="theme === 'light' ? 'Aktifkan mode gelap' : 'Aktifkan mode terang'"
            @click="toggleTheme"
          >
            {{ theme === 'light' ? 'Gelap' : 'Terang' }}
          </button>
        </nav>
      </div>
    </header>

    <main :class="isFocusMode ? '' : 'container'">
      <RouterView />
    </main>
  </div>
</template>

<style scoped>
.shell {
  min-height: 100vh;
}

.topbar {
  border-bottom: 1px solid var(--border);
  background: var(--surface);
  position: sticky;
  top: 0;
  z-index: 20;
}

.topbar-inner {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 12px;
  min-height: 60px;
}

.brand {
  font-weight: 700;
  font-size: 1rem;
  letter-spacing: -0.02em;
  color: var(--text);
  text-decoration: none;
  white-space: nowrap;
}

.nav {
  display: flex;
  align-items: center;
  gap: 10px;
  flex-wrap: wrap;
}

.nav-link {
  padding: 6px 10px;
  font-size: 0.875rem;
  font-weight: 500;
  color: var(--text-muted);
  text-decoration: none;
  border-radius: var(--radius-sm);
  transition: color 150ms ease, background-color 150ms ease;
}

.nav-link:hover,
.nav-link.router-link-active {
  color: var(--text);
  background: var(--surface-muted);
}

.nav-cta {
  padding: 6px 12px;
  font-size: 0.85rem;
  font-weight: 600;
  color: #ffffff;
  background: var(--accent);
  border-radius: var(--radius-sm);
  text-decoration: none;
  transition: opacity 150ms ease;
}

[data-theme='dark'] .nav-cta {
  color: #0b1120;
}

.nav-cta:hover {
  opacity: 0.9;
}

.nav-btn,
.theme-btn {
  min-height: 34px;
  padding: 5px 10px;
  border-radius: var(--radius-sm);
  border: 1px solid var(--border);
  background: var(--surface);
  color: var(--text-muted);
  font-size: 0.825rem;
  font-weight: 500;
  transition: background-color 150ms ease, color 150ms ease;
}

.nav-btn:hover,
.theme-btn:hover {
  background: var(--surface-muted);
  color: var(--text);
}

@media (max-width: 560px) {
  .topbar-inner {
    padding-top: 8px;
    padding-bottom: 8px;
  }

  .nav {
    gap: 6px;
  }

  .nav-link,
  .nav-cta,
  .nav-btn,
  .theme-btn {
    font-size: 0.8rem;
    padding: 5px 8px;
  }
}
</style>
