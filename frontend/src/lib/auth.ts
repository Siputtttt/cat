import { ref } from 'vue'
import { api, type User } from './api'

export const currentUser = ref<User | null>(null)
export const authLoaded = ref(false)

let pendingLoad: Promise<void> | null = null

export async function loadCurrentUser(force = false): Promise<void> {
  if (authLoaded.value && !force) return
  if (pendingLoad && !force) return pendingLoad

  pendingLoad = (async () => {
    try {
      const res = await api.me()
      currentUser.value = res.user
    } catch {
      currentUser.value = null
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
}

export async function signOut() {
  try {
    await api.logout()
  } finally {
    currentUser.value = null
  }
}
