import { computed, ref } from 'vue'
import { api, type User, type UserRole } from './api'

export type ViewMode = 'user' | 'admin'

const VIEW_MODE_KEY = 'tes-casn-view-mode'
const USER_CACHE_KEY = 'tes-casn-user-cache'
const AUTH_CACHE_TTL_MS = 5 * 60 * 1000 // 5 menit
const VALID_ROLES = new Set<UserRole>(['superadmin', 'user'])

interface CachedAuth {
  user: User
  cachedAt: number
}

function readCachedUser(): { user: User; fresh: boolean } | null {
  try {
    const raw = localStorage.getItem(USER_CACHE_KEY)
    if (!raw) return null
    const parsed = JSON.parse(raw) as Partial<CachedAuth>
    if (
      !parsed ||
      !parsed.user ||
      typeof parsed.user.id !== 'string' ||
      !parsed.user.role ||
      !VALID_ROLES.has(parsed.user.role) ||
      !('onboarding_completed_at' in parsed.user) ||
      typeof parsed.cachedAt !== 'number'
    ) {
      localStorage.removeItem(USER_CACHE_KEY)
      return null
    }
    const fresh = Date.now() - parsed.cachedAt < AUTH_CACHE_TTL_MS
    return { user: parsed.user, fresh }
  } catch {
    localStorage.removeItem(USER_CACHE_KEY)
    return null
  }
}

function writeCachedUser(user: User | null) {
  try {
    if (!user) {
      localStorage.removeItem(USER_CACHE_KEY)
      return
    }
    const payload: CachedAuth = { user, cachedAt: Date.now() }
    localStorage.setItem(USER_CACHE_KEY, JSON.stringify(payload))
  } catch {
    // Ignore storage quota or private-mode errors.
  }
}

const initialCache = readCachedUser()

export const currentUser = ref<User | null>(initialCache?.user ?? null)
export const authLoaded = ref(Boolean(initialCache?.fresh))
const storedViewMode = ref<ViewMode>(
  localStorage.getItem(VIEW_MODE_KEY) === 'admin' ? 'admin' : 'user',
)

export const isSuperAdmin = computed(() => currentUser.value?.role === 'superadmin')

/** Active UI mode for navigation. Regular users are always locked to 'user'. */
export const activeMode = computed<ViewMode>(() => (isSuperAdmin.value ? storedViewMode.value : 'user'))

let pendingLoad: Promise<void> | null = null

export async function loadCurrentUser(force = false): Promise<void> {
  if (!force) {
    if (authLoaded.value) return
    const cached = readCachedUser()
    if (cached?.fresh) {
      currentUser.value = cached.user
      authLoaded.value = true
      return
    }
  }
  if (pendingLoad && !force) return pendingLoad

  pendingLoad = (async () => {
    try {
      const res = await api.me()
      setCurrentUser(res.user)
    } catch {
      setCurrentUser(null)
    } finally {
      authLoaded.value = true
      pendingLoad = null
    }
  })()

  return pendingLoad
}

export function setCurrentUser(user: User | null) {
  currentUser.value = user
  authLoaded.value = true
  writeCachedUser(user)
  if (!user || user.role !== 'superadmin') {
    storedViewMode.value = 'user'
    localStorage.setItem(VIEW_MODE_KEY, 'user')
  }
}

export function setViewMode(mode: ViewMode) {
  if (!isSuperAdmin.value) {
    storedViewMode.value = 'user'
    localStorage.setItem(VIEW_MODE_KEY, 'user')
    return
  }
  storedViewMode.value = mode
  localStorage.setItem(VIEW_MODE_KEY, mode)
}

export function markOnboardingCompleted(completedAt: string) {
  if (!currentUser.value) return
  setCurrentUser({
    ...currentUser.value,
    onboarding_completed_at: completedAt,
  })
}

export async function signOut() {
  try {
    await api.logout()
  } finally {
    setCurrentUser(null)
  }
}

if (typeof window !== 'undefined') {
  window.addEventListener('tes-casn:unauthorized', () => {
    setCurrentUser(null)
  })
}
