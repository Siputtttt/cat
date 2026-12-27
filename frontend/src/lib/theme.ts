import { computed, ref } from 'vue'

export type ThemeMode = 'light' | 'dark'

const STORAGE_KEY = 'tes-casn-theme'
const theme = ref<ThemeMode>('dark')
let initialized = false
let transitionTimer: number | undefined

function applyToDom(next: ThemeMode, animate = false) {
  if (typeof document === 'undefined') return
  const root = document.documentElement

  if (animate) {
    root.classList.add('theme-transitioning')
    if (transitionTimer !== undefined) {
      window.clearTimeout(transitionTimer)
    }
    transitionTimer = window.setTimeout(() => {
      root.classList.remove('theme-transitioning')
      transitionTimer = undefined
    }, 280)
  }

  root.setAttribute('data-theme', next)
}

export function initTheme() {
  if (initialized || typeof window === 'undefined') return
  initialized = true

  let next: ThemeMode = 'dark'
  try {
    const saved = localStorage.getItem(STORAGE_KEY)
    if (saved === 'light' || saved === 'dark') {
      next = saved
    } else if (window.matchMedia?.('(prefers-color-scheme: light)').matches) {
      next = 'light'
    }
  } catch {
    // Ignore storage access errors in restricted browsing modes.
  }

  theme.value = next
  applyToDom(next, false)
}

export function setTheme(next: ThemeMode) {
  theme.value = next
  applyToDom(next, true)
  try {
    localStorage.setItem(STORAGE_KEY, next)
  } catch {
    // Ignore storage quota or private-mode errors.
  }
}

export function toggleTheme() {
  setTheme(theme.value === 'dark' ? 'light' : 'dark')
}

export function useTheme() {
  initTheme()
  const isDark = computed(() => theme.value === 'dark')
  return {
    theme,
    isDark,
    setTheme,
    toggleTheme,
  }
}
