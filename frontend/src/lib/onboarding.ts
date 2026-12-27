import { computed, ref } from 'vue'
import { api, type User } from './api'
import { currentUser, markOnboardingCompleted } from './auth'
import {
  getStepsForMode,
  getStepsForModule,
  type TourMode,
  type TourModuleId,
  type TourStep,
} from './tourSteps'

const LOCAL_DONE_PREFIX = 'tes-casn-onboarding-done:'

/** Initial welcome dialog shown once on first login/register asking whether to start the tour. */
export const welcomePromptOpen = ref(false)

/** Interactive per-module spotlight tour state. */
export const tourActive = ref(false)
export const tourScope = ref<'full' | 'module'>('full')
export const tourMode = ref<TourMode>('user')
export const tourSteps = ref<TourStep[]>([])
export const tourStepIndex = ref(0)

export const currentTourStep = computed<TourStep | null>(
  () => tourSteps.value[tourStepIndex.value] ?? null,
)

function localStorageKey(userId: string): string {
  return `${LOCAL_DONE_PREFIX}${userId}`
}

function isLocallyCompleted(userId: string): boolean {
  try {
    return localStorage.getItem(localStorageKey(userId)) === '1'
  } catch {
    return false
  }
}

function writeLocallyCompleted(userId: string) {
  try {
    localStorage.setItem(localStorageKey(userId), '1')
  } catch {
    // Ignore storage quota or private-mode errors.
  }
}

export function needsFirstTimeOnboarding(user: User | null): boolean {
  if (!user) return false
  if (user.onboarding_completed_at) return false
  return !isLocallyCompleted(user.id)
}

export function maybeOpenWelcomePrompt(user: User | null): boolean {
  if (!needsFirstTimeOnboarding(user)) return false
  if (welcomePromptOpen.value || tourActive.value) return true
  welcomePromptOpen.value = true
  return true
}

export function completeOnboardingNow() {
  const user = currentUser.value
  welcomePromptOpen.value = false
  if (!user || user.onboarding_completed_at) return

  writeLocallyCompleted(user.id)
  markOnboardingCompleted(new Date().toISOString())

  api
    .completeOnboarding()
    .then((res) => {
      if (res?.onboarding_completed_at) {
        markOnboardingCompleted(res.onboarding_completed_at)
      }
    })
    .catch(() => {
      // Local fallback already recorded; backend can sync on a future session if needed.
    })
}

export function dismissWelcomePrompt() {
  completeOnboardingNow()
}

export function startFullTour(mode: TourMode = 'user') {
  const steps = getStepsForMode(mode)
  if (steps.length === 0) return
  welcomePromptOpen.value = false
  tourScope.value = 'full'
  tourMode.value = mode
  tourSteps.value = steps
  tourStepIndex.value = 0
  tourActive.value = true
}

export function startModuleTour(moduleId: TourModuleId) {
  const steps = getStepsForModule(moduleId)
  if (steps.length === 0) return
  welcomePromptOpen.value = false
  tourScope.value = 'module'
  tourMode.value = steps[0]!.mode
  tourSteps.value = steps
  tourStepIndex.value = 0
  tourActive.value = true
}

export function nextTourStep(): boolean {
  if (tourStepIndex.value < tourSteps.value.length - 1) {
    tourStepIndex.value += 1
    return true
  }
  stopTour(true)
  return false
}

export function prevTourStep() {
  if (tourStepIndex.value > 0) {
    tourStepIndex.value -= 1
  }
}

export function jumpToTourModule(moduleId: TourModuleId) {
  const idx = tourSteps.value.findIndex((s) => s.moduleId === moduleId)
  if (idx >= 0) {
    tourStepIndex.value = idx
  }
}

export function stopTour(markComplete = true) {
  tourActive.value = false
  if (markComplete) {
    completeOnboardingNow()
  }
}

export function resetOnboardingUI() {
  welcomePromptOpen.value = false
  tourActive.value = false
  tourSteps.value = []
  tourStepIndex.value = 0
}
