<script setup lang="ts">
import { computed, nextTick, onBeforeUnmount, ref, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import {
  ArrowLeft,
  ArrowRight,
  Check,
  CheckCircle2,
  Compass,
  Lightbulb,
  MapPin,
  ShieldCheck,
  X,
} from '@lucide/vue'
import { currentUser, isSuperAdmin, setViewMode } from '../lib/auth'
import { APP_NAME } from '../lib/brand'
import { toastSuccess } from '../lib/alert'
import {
  currentTourStep,
  dismissWelcomePrompt,
  jumpToTourModule,
  nextTourStep,
  prevTourStep,
  startFullTour,
  stopTour,
  tourActive,
  tourMode,
  tourScope,
  tourStepIndex,
  tourSteps,
  welcomePromptOpen,
} from '../lib/onboarding'
import {
  ADMIN_TOUR_MODULES,
  USER_TOUR_MODULES,
  type TourModuleId,
  type TourStep,
} from '../lib/tourSteps'

interface SpotlightRect {
  top: number
  left: number
  width: number
  height: number
}

const SPOTLIGHT_PAD = 8
const POPOVER_GAP = 14
const VIEWPORT_MARGIN = 16

const route = useRoute()
const router = useRouter()

const targetRect = ref<SpotlightRect | null>(null)
const popoverRef = ref<HTMLElement | null>(null)
const welcomeRef = ref<HTMLElement | null>(null)
const popoverStyle = ref<Record<string, string>>({})
const isMobile = ref(false)

let locateRunId = 0
let retryTimer: number | undefined
let settleTimer: number | undefined
let rafId = 0
let trackedEl: HTMLElement | null = null

const firstName = computed(() => {
  const full = currentUser.value?.name?.trim() || 'Pejuang'
  return full.split(/\s+/)[0] || full
})

const isFirstStep = computed(() => tourStepIndex.value <= 0)
const isLastStep = computed(() => tourStepIndex.value >= tourSteps.value.length - 1)
const progressPct = computed(() => {
  if (tourSteps.value.length === 0) return 0
  return Math.round(((tourStepIndex.value + 1) / tourSteps.value.length) * 100)
})

const modulePillList = computed(() => {
  if (tourScope.value !== 'full') return []
  return tourMode.value === 'admin' ? ADMIN_TOUR_MODULES : USER_TOUR_MODULES
})

const completedModuleIds = computed(() => {
  const curIdx = tourStepIndex.value
  const done = new Set<TourModuleId>()
  for (const mod of modulePillList.value) {
    let lastIdx = -1
    tourSteps.value.forEach((s, i) => {
      if (s.moduleId === mod.id) lastIdx = i
    })
    if (lastIdx >= 0 && lastIdx < curIdx) {
      done.add(mod.id)
    }
  }
  return done
})

function clearTimers() {
  if (retryTimer !== undefined) {
    window.clearTimeout(retryTimer)
    retryTimer = undefined
  }
  if (settleTimer !== undefined) {
    window.clearTimeout(settleTimer)
    settleTimer = undefined
  }
  if (rafId) {
    window.cancelAnimationFrame(rafId)
    rafId = 0
  }
}

function updateViewportMode() {
  if (typeof window === 'undefined') return
  isMobile.value = window.innerWidth <= 720
}

function computeRectForElement(el: HTMLElement): SpotlightRect | null {
  const raw = el.getBoundingClientRect()
  if (raw.width === 0 && raw.height === 0) return null

  const vw = window.innerWidth
  const vh = window.innerHeight

  const top = Math.max(SPOTLIGHT_PAD, raw.top - SPOTLIGHT_PAD)
  const left = Math.max(SPOTLIGHT_PAD, raw.left - SPOTLIGHT_PAD)
  const right = Math.min(vw - SPOTLIGHT_PAD, raw.right + SPOTLIGHT_PAD)
  const bottom = Math.min(vh - SPOTLIGHT_PAD, raw.bottom + SPOTLIGHT_PAD)

  const width = Math.max(32, right - left)
  const height = Math.max(32, bottom - top)
  return { top, left, width, height }
}

function positionPopover() {
  updateViewportMode()
  if (isMobile.value || !targetRect.value) {
    popoverStyle.value = {}
    return
  }

  const vw = window.innerWidth
  const vh = window.innerHeight
  const rect = targetRect.value
  const cardEl = popoverRef.value
  const cardW = cardEl ? cardEl.offsetWidth : Math.min(416, vw - VIEWPORT_MARGIN * 2)
  const cardH = cardEl ? cardEl.offsetHeight : 340

  const spaceBelow = vh - (rect.top + rect.height) - POPOVER_GAP - VIEWPORT_MARGIN
  const spaceAbove = rect.top - POPOVER_GAP - VIEWPORT_MARGIN
  const spaceRight = vw - (rect.left + rect.width) - POPOVER_GAP - VIEWPORT_MARGIN
  const spaceLeft = rect.left - POPOVER_GAP - VIEWPORT_MARGIN

  let top = VIEWPORT_MARGIN
  let left = VIEWPORT_MARGIN

  if (spaceBelow >= cardH) {
    top = rect.top + rect.height + POPOVER_GAP
    left = rect.left + rect.width / 2 - cardW / 2
  } else if (spaceAbove >= cardH) {
    top = rect.top - POPOVER_GAP - cardH
    left = rect.left + rect.width / 2 - cardW / 2
  } else if (spaceRight >= cardW) {
    left = rect.left + rect.width + POPOVER_GAP
    top = rect.top + rect.height / 2 - cardH / 2
  } else if (spaceLeft >= cardW) {
    left = rect.left - POPOVER_GAP - cardW
    top = rect.top + rect.height / 2 - cardH / 2
  } else {
    // Target fills most of viewport: anchor cleanly at bottom-right so it never clips.
    left = vw - cardW - VIEWPORT_MARGIN
    top = vh - cardH - VIEWPORT_MARGIN
  }

  left = Math.max(VIEWPORT_MARGIN, Math.min(vw - cardW - VIEWPORT_MARGIN, left))
  top = Math.max(VIEWPORT_MARGIN, Math.min(vh - cardH - VIEWPORT_MARGIN, top))

  popoverStyle.value = {
    top: `${Math.round(top)}px`,
    left: `${Math.round(left)}px`,
  }
}

function refreshTrackedPosition() {
  if (!tourActive.value) return
  if (trackedEl && document.body.contains(trackedEl)) {
    targetRect.value = computeRectForElement(trackedEl)
  } else {
    targetRect.value = null
  }
  nextTick(positionPopover)
}

function schedulePositionRefresh() {
  if (rafId) return
  rafId = window.requestAnimationFrame(() => {
    rafId = 0
    refreshTrackedPosition()
  })
}

async function activateStep(step: TourStep | null) {
  const runId = ++locateRunId
  clearTimers()
  trackedEl = null
  targetRect.value = null

  if (!step || !tourActive.value) return

  if (isSuperAdmin.value) {
    setViewMode(step.mode)
  }

  if (route.path !== step.route) {
    try {
      await router.push(step.route)
    } catch {
      // Ignore redundant navigation errors.
    }
    if (runId !== locateRunId || !tourActive.value) return
  }

  await nextTick()
  if (runId !== locateRunId || !tourActive.value) return

  if (!step.selector) {
    nextTick(positionPopover)
    return
  }

  const maxAttempts = 22
  let attempts = 0

  const tryLocate = () => {
    if (runId !== locateRunId || !tourActive.value) return
    const el = document.querySelector<HTMLElement>(step.selector!)
    if (el && (el.offsetWidth > 0 || el.offsetHeight > 0)) {
      trackedEl = el
      const raw = el.getBoundingClientRect()
      const outOfView = raw.top < 72 || raw.bottom > window.innerHeight - 80
      if (outOfView) {
        el.scrollIntoView({ behavior: 'smooth', block: 'center', inline: 'nearest' })
      }
      refreshTrackedPosition()
      settleTimer = window.setTimeout(() => {
        if (runId === locateRunId && tourActive.value) {
          refreshTrackedPosition()
        }
      }, 320)
      return
    }

    attempts += 1
    if (attempts < maxAttempts) {
      retryTimer = window.setTimeout(tryLocate, 90)
    } else {
      targetRect.value = null
      nextTick(positionPopover)
    }
  }

  tryLocate()
}

function handleNext() {
  const hasMore = nextTourStep()
  if (!hasMore) {
    toastSuccess(
      'Tur panduan selesai',
      'Buka panduan per modul kapan saja lewat tombol Panduan di pojok kanan atas.',
    )
  }
}

function handlePrev() {
  prevTourStep()
}

function handleStop() {
  stopTour(true)
}

function handleKeyDown(event: KeyboardEvent) {
  if (welcomePromptOpen.value) {
    if (event.key === 'Escape') {
      event.preventDefault()
      event.stopPropagation()
      dismissWelcomePrompt()
    }
    return
  }

  if (!tourActive.value) return
  if (event.key === 'Escape') {
    event.preventDefault()
    event.stopPropagation()
    handleStop()
    return
  }

  const target = event.target as HTMLElement | null
  const tag = target?.tagName?.toLowerCase() ?? ''
  if (tag === 'input' || tag === 'textarea' || tag === 'select') return

  if (event.key === 'ArrowRight') {
    event.preventDefault()
    handleNext()
  } else if (event.key === 'ArrowLeft' && !isFirstStep.value) {
    event.preventDefault()
    handlePrev()
  }
}

watch(
  [tourActive, currentTourStep],
  ([active, step]) => {
    if (active && step) {
      activateStep(step)
    } else {
      locateRunId += 1
      clearTimers()
      trackedEl = null
      targetRect.value = null
    }
  },
  { immediate: true },
)

watch(
  [welcomePromptOpen, tourActive],
  ([welcome, active]) => {
    if (typeof window === 'undefined') return
    if (welcome || active) {
      updateViewportMode()
      document.addEventListener('keydown', handleKeyDown, true)
      window.addEventListener('resize', schedulePositionRefresh, { passive: true })
      window.addEventListener('scroll', schedulePositionRefresh, true)
      if (welcome) {
        document.body.style.overflow = 'hidden'
        nextTick(() => welcomeRef.value?.focus())
      } else {
        document.body.style.overflow = ''
        nextTick(() => popoverRef.value?.focus())
      }
    } else {
      document.body.style.overflow = ''
      document.removeEventListener('keydown', handleKeyDown, true)
      window.removeEventListener('resize', schedulePositionRefresh)
      window.removeEventListener('scroll', schedulePositionRefresh, true)
    }
  },
  { immediate: true },
)

onBeforeUnmount(() => {
  clearTimers()
  if (typeof window !== 'undefined') {
    document.body.style.overflow = ''
    document.removeEventListener('keydown', handleKeyDown, true)
    window.removeEventListener('resize', schedulePositionRefresh)
    window.removeEventListener('scroll', schedulePositionRefresh, true)
  }
})
</script>

<template>
  <Teleport to="body">
    <!-- 1. Initial Welcome Choice Modal (First Login / Register Only) -->
    <transition name="tour-fade">
      <div
        v-if="welcomePromptOpen"
        class="welcome-overlay"
        role="presentation"
        @click.self="dismissWelcomePrompt"
      >
        <div
          ref="welcomeRef"
          class="welcome-card"
          role="dialog"
          aria-modal="true"
          aria-labelledby="welcome-tour-title"
          tabindex="-1"
        >
          <div class="welcome-top">
            <span class="welcome-badge">
              <Compass :size="14" :stroke-width="2" aria-hidden="true" />
              <span>Selamat Datang di {{ APP_NAME }}</span>
            </span>
            <button
              type="button"
              class="icon-close"
              aria-label="Tutup dialog"
              @click="dismissWelcomePrompt"
            >
              <X :size="16" :stroke-width="2" aria-hidden="true" />
            </button>
          </div>

          <h2 id="welcome-tour-title">Halo, {{ firstName }}! Mau ikuti tur panduan per modul?</h2>
          <p class="welcome-lead">
            Supaya tidak bingung saat pertama kali memakai aplikasi, kami bisa memandumu langsung
            di setiap halaman—menjelaskan arti setiap modul, cara mengerjakan tiap tes, hingga cara
            mengisi formulirnya.
          </p>

          <div class="welcome-modules" aria-label="Modul yang dipandu">
            <span v-for="mod in USER_TOUR_MODULES" :key="mod.id" class="mod-chip">
              <CheckCircle2 :size="13" :stroke-width="2.1" aria-hidden="true" />
              <span>{{ mod.name }}</span>
            </span>
          </div>

          <p class="welcome-note">
            Hanya sekitar 1–2 menit dan bisa dihentikan atau dibuka ulang per modul kapan saja lewat
            tombol <strong>Panduan</strong> di bilah atas.
          </p>

          <div class="welcome-actions">
            <button type="button" class="btn-secondary" @click="dismissWelcomePrompt">
              Nanti Saja, Langsung Masuk
            </button>
            <button type="button" class="btn-primary" @click="startFullTour('user')">
              <span>Mulai Tur Interaktif</span>
              <ArrowRight :size="15" :stroke-width="2.2" aria-hidden="true" />
            </button>
          </div>

          <button
            v-if="isSuperAdmin"
            type="button"
            class="admin-tour-link"
            @click="startFullTour('admin')"
          >
            <ShieldCheck :size="14" :stroke-width="2" aria-hidden="true" />
            <span>Atau mulai Tur Khusus Modul Admin</span>
          </button>
        </div>
      </div>
    </transition>

    <!-- 2. Live Per-Module Spotlight Tour Overlay -->
    <transition name="tour-fade">
      <div v-if="tourActive && currentTourStep" class="tour-layer" role="presentation">
        <!-- Click-shield preventing accidental clicks on underlying page during tour -->
        <div
          class="tour-click-shield"
          :class="{ 'dim-fallback': !targetRect }"
          aria-hidden="true"
        ></div>

        <!-- Crisp Spotlight Cutout Ring -->
        <div
          v-if="targetRect"
          class="spotlight-ring"
          :style="{
            top: `${targetRect.top}px`,
            left: `${targetRect.left}px`,
            width: `${targetRect.width}px`,
            height: `${targetRect.height}px`,
          }"
          aria-hidden="true"
        ></div>

        <!-- Floating Coachmark Card -->
        <section
          ref="popoverRef"
          class="tour-card"
          :class="{ 'is-centered': !isMobile && !targetRect }"
          :style="popoverStyle"
          role="dialog"
          aria-modal="true"
          aria-labelledby="tour-step-title"
          tabindex="-1"
        >
          <div class="tour-card-head">
            <div class="tour-head-top">
              <span class="tour-badge">
                <MapPin :size="12" :stroke-width="2.2" aria-hidden="true" />
                <span>{{ currentTourStep.badge }}</span>
              </span>

              <div class="tour-head-right">
                <span class="tour-count tabular-nums">
                  {{ tourStepIndex + 1 }} / {{ tourSteps.length }}
                </span>
                <button
                  type="button"
                  class="icon-close sm"
                  aria-label="Akhiri tur panduan"
                  @click="handleStop"
                >
                  <X :size="15" :stroke-width="2" aria-hidden="true" />
                </button>
              </div>
            </div>

            <!-- Module Jump Strip (Full Tour) -->
            <div
              v-if="modulePillList.length > 0"
              class="module-strip"
              role="navigation"
              aria-label="Loncat antar modul tur"
            >
              <button
                v-for="mod in modulePillList"
                :key="mod.id"
                type="button"
                class="mod-pill"
                :class="{
                  active: currentTourStep.moduleId === mod.id,
                  done: completedModuleIds.has(mod.id),
                }"
                @click="jumpToTourModule(mod.id)"
              >
                <Check
                  v-if="completedModuleIds.has(mod.id)"
                  :size="11"
                  :stroke-width="2.6"
                  aria-hidden="true"
                />
                <span>{{ mod.name }}</span>
              </button>
            </div>

            <div class="tour-progress" aria-hidden="true">
              <div class="tour-progress-fill" :style="{ width: `${progressPct}%` }"></div>
            </div>
          </div>

          <div class="tour-card-body">
            <h3 id="tour-step-title">{{ currentTourStep.title }}</h3>
            <p class="tour-desc">{{ currentTourStep.description }}</p>

            <div v-if="currentTourStep.howToFill?.length" class="howto-box">
              <span class="howto-label">Cara pakai &amp; cara mengisinya:</span>
              <ol class="howto-list">
                <li v-for="(line, idx) in currentTourStep.howToFill" :key="idx">
                  {{ line }}
                </li>
              </ol>
            </div>

            <div v-if="currentTourStep.tip" class="tip-box">
              <Lightbulb :size="14" :stroke-width="2" class="tip-icon" aria-hidden="true" />
              <span>{{ currentTourStep.tip }}</span>
            </div>
          </div>

          <footer class="tour-card-footer">
            <button type="button" class="btn-ghost" @click="handleStop">
              {{ tourScope === 'full' ? 'Lewati Tur' : 'Tutup' }}
            </button>

            <div class="tour-nav-btns">
              <button
                v-if="!isFirstStep"
                type="button"
                class="btn-secondary sm"
                @click="handlePrev"
              >
                <ArrowLeft :size="14" :stroke-width="2.1" aria-hidden="true" />
                <span>Sebelumnya</span>
              </button>
              <button type="button" class="btn-primary sm" @click="handleNext">
                <span>{{ isLastStep ? 'Selesai' : 'Lanjut' }}</span>
                <Check v-if="isLastStep" :size="14" :stroke-width="2.4" aria-hidden="true" />
                <ArrowRight v-else :size="14" :stroke-width="2.2" aria-hidden="true" />
              </button>
            </div>
          </footer>
        </section>
      </div>
    </transition>
  </Teleport>
</template>

<style scoped>
/* 1. Welcome Prompt */
.welcome-overlay {
  position: fixed;
  inset: 0;
  z-index: 130;
  display: flex;
  align-items: center;
  justify-content: center;
  padding: 20px;
  background: var(--overlay-bg);
  backdrop-filter: blur(6px);
  -webkit-backdrop-filter: blur(6px);
}

.welcome-card {
  width: 100%;
  max-width: 500px;
  padding: 24px;
  border-radius: var(--radius-lg);
  background: var(--surface-elevated);
  border: 1px solid var(--border-strong);
  box-shadow: var(--shadow-lg);
  display: flex;
  flex-direction: column;
  gap: 14px;
  outline: none;
}

.welcome-top {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 10px;
}

.welcome-badge {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  padding: 4px 10px;
  border-radius: var(--radius-pill);
  background: var(--accent-soft);
  border: 1px solid var(--accent-border);
  color: var(--accent-light);
  font-size: 0.72rem;
  font-weight: 700;
}

.welcome-card h2 {
  margin: 0;
  font-size: 1.24rem;
  font-weight: 800;
  line-height: 1.26;
  letter-spacing: -0.025em;
}

.welcome-lead {
  margin: 0;
  font-size: 0.86rem;
  color: var(--text-secondary);
  line-height: 1.58;
}

.welcome-modules {
  display: flex;
  flex-wrap: wrap;
  gap: 7px;
  padding: 12px;
  border-radius: var(--radius-md);
  background: var(--surface-subtle);
  border: 1px solid var(--border);
}

.mod-chip {
  display: inline-flex;
  align-items: center;
  gap: 5px;
  padding: 4px 9px;
  border-radius: var(--radius-pill);
  background: var(--surface);
  border: 1px solid var(--border);
  color: var(--text-secondary);
  font-size: 0.75rem;
  font-weight: 600;
}

.mod-chip svg {
  color: var(--accent-light);
}

.welcome-note {
  margin: 0;
  font-size: 0.78rem;
  color: var(--text-muted);
  line-height: 1.5;
}

.welcome-actions {
  display: grid;
  grid-template-columns: 1fr 1fr;
  gap: 10px;
  margin-top: 2px;
}

.admin-tour-link {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  gap: 6px;
  min-height: 34px;
  padding: 0 10px;
  border-radius: var(--radius-sm);
  border: 1px dashed var(--accent-border);
  background: transparent;
  color: var(--accent-light);
  font-size: 0.78rem;
  font-weight: 600;
  transition: background-color 150ms ease;
}

.admin-tour-link:hover {
  background: var(--accent-soft);
}

/* 2. Spotlight Tour Layer */
.tour-layer {
  position: fixed;
  inset: 0;
  z-index: 125;
  pointer-events: none;
}

.tour-click-shield {
  position: fixed;
  inset: 0;
  pointer-events: auto;
  background: transparent;
}

.tour-click-shield.dim-fallback {
  background: var(--overlay-bg);
  backdrop-filter: blur(2px);
}

.spotlight-ring {
  position: fixed;
  border-radius: 12px;
  border: 2px solid var(--accent-bright);
  box-shadow:
    0 0 0 4px color-mix(in srgb, var(--accent-bright) 24%, transparent),
    0 0 0 9999px rgba(6, 13, 27, 0.66);
  pointer-events: none;
  transition:
    top 220ms cubic-bezier(0.22, 1, 0.36, 1),
    left 220ms cubic-bezier(0.22, 1, 0.36, 1),
    width 220ms cubic-bezier(0.22, 1, 0.36, 1),
    height 220ms cubic-bezier(0.22, 1, 0.36, 1);
}

.tour-card {
  position: fixed;
  pointer-events: auto;
  width: min(420px, calc(100vw - 32px));
  max-height: calc(100dvh - 32px);
  display: flex;
  flex-direction: column;
  border-radius: var(--radius-lg);
  background: var(--surface-elevated);
  border: 1px solid var(--border-strong);
  box-shadow: var(--shadow-lg);
  overflow: hidden;
  outline: none;
  transition: top 200ms ease, left 200ms ease;
}

.tour-card.is-centered {
  top: 50%;
  left: 50%;
  transform: translate(-50%, -50%);
}

.tour-card-head {
  display: flex;
  flex-direction: column;
  gap: 9px;
  padding: 14px 16px 0;
  background: var(--surface);
  border-bottom: 1px solid var(--border);
  flex-shrink: 0;
}

.tour-head-top {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 8px;
}

.tour-badge {
  display: inline-flex;
  align-items: center;
  gap: 5px;
  padding: 3px 9px;
  border-radius: var(--radius-pill);
  background: var(--accent-soft);
  border: 1px solid var(--accent-border);
  color: var(--accent-light);
  font-size: 0.7rem;
  font-weight: 700;
}

.tour-head-right {
  display: inline-flex;
  align-items: center;
  gap: 8px;
}

.tour-count {
  font-size: 0.74rem;
  font-weight: 700;
  color: var(--text-subtle);
}

.module-strip {
  display: flex;
  align-items: center;
  gap: 5px;
  overflow-x: auto;
  padding-bottom: 2px;
  scrollbar-width: none;
}

.module-strip::-webkit-scrollbar {
  display: none;
}

.mod-pill {
  display: inline-flex;
  align-items: center;
  gap: 4px;
  min-height: 26px;
  padding: 0 8px;
  border-radius: var(--radius-pill);
  border: 1px solid var(--border);
  background: var(--surface-inset);
  color: var(--text-muted);
  font-size: 0.7rem;
  font-weight: 600;
  white-space: nowrap;
  flex-shrink: 0;
  transition: background-color 140ms ease, border-color 140ms ease, color 140ms ease;
}

.mod-pill:hover {
  border-color: var(--border-strong);
  color: var(--text);
}

.mod-pill.done {
  border-color: color-mix(in srgb, var(--status-correct) 38%, var(--border));
  background: color-mix(in srgb, var(--status-correct) 10%, transparent);
  color: var(--status-correct);
}

.mod-pill.active {
  border-color: var(--accent);
  background: var(--accent-soft);
  color: var(--accent-light);
}

.tour-progress {
  height: 3px;
  margin: 2px -16px 0;
  background: var(--border-subtle);
}

.tour-progress-fill {
  height: 100%;
  background: var(--primary);
  transition: width 200ms ease;
}

.tour-card-body {
  padding: 15px 16px;
  overflow-y: auto;
  display: flex;
  flex-direction: column;
  gap: 10px;
}

.tour-card-body h3 {
  margin: 0;
  font-size: 1rem;
  font-weight: 800;
  line-height: 1.28;
  letter-spacing: -0.02em;
}

.tour-desc {
  margin: 0;
  font-size: 0.82rem;
  color: var(--text-secondary);
  line-height: 1.55;
}

.howto-box {
  padding: 11px 12px;
  border-radius: var(--radius-sm);
  background: var(--surface-subtle);
  border: 1px solid var(--border);
  display: flex;
  flex-direction: column;
  gap: 6px;
}

.howto-label {
  font-size: 0.72rem;
  font-weight: 700;
  text-transform: uppercase;
  letter-spacing: 0.04em;
  color: var(--accent-light);
}

.howto-list {
  margin: 0;
  padding-left: 17px;
  display: flex;
  flex-direction: column;
  gap: 5px;
  font-size: 0.79rem;
  color: var(--text-secondary);
  line-height: 1.5;
}

.tip-box {
  display: flex;
  align-items: flex-start;
  gap: 8px;
  padding: 9px 11px;
  border-radius: var(--radius-sm);
  background: color-mix(in srgb, var(--status-flagged) 10%, transparent);
  border: 1px solid color-mix(in srgb, var(--status-flagged) 30%, var(--border));
  font-size: 0.76rem;
  color: var(--text-secondary);
  line-height: 1.48;
}

.tip-icon {
  color: var(--status-flagged);
  flex-shrink: 0;
  margin-top: 1px;
}

.tour-card-footer {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 8px;
  padding: 11px 16px;
  background: var(--surface);
  border-top: 1px solid var(--border);
  flex-shrink: 0;
}

.tour-nav-btns {
  display: flex;
  align-items: center;
  gap: 7px;
}

/* Shared Buttons */
.icon-close {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  width: 32px;
  height: 32px;
  border-radius: var(--radius-sm);
  border: 1px solid var(--border);
  background: var(--surface-inset);
  color: var(--text-muted);
  transition: background-color 140ms ease, color 140ms ease, border-color 140ms ease;
}

.icon-close.sm {
  width: 28px;
  height: 28px;
}

.icon-close:hover {
  background: var(--surface-hover);
  border-color: var(--border-strong);
  color: var(--text);
}

.btn-ghost,
.btn-secondary,
.btn-primary {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  gap: 6px;
  min-height: 40px;
  padding: 0 14px;
  border-radius: var(--radius-sm);
  font-size: 0.83rem;
  font-weight: 600;
  white-space: nowrap;
  transition: background-color 150ms ease, border-color 150ms ease, color 150ms ease;
}

.btn-secondary.sm,
.btn-primary.sm {
  min-height: 35px;
  padding: 0 12px;
  font-size: 0.8rem;
}

.btn-ghost {
  border: 1px solid transparent;
  background: transparent;
  color: var(--text-muted);
  padding: 0 8px;
  min-height: 35px;
  font-size: 0.8rem;
}

.btn-ghost:hover {
  background: var(--surface-hover);
  color: var(--text);
}

.btn-secondary {
  border: 1px solid var(--border);
  background: var(--surface-inset);
  color: var(--text);
}

.btn-secondary:hover {
  background: var(--surface-muted);
  border-color: var(--border-strong);
}

.btn-primary {
  border: 1px solid var(--primary-border);
  background: var(--primary);
  color: var(--primary-contrast);
}

.btn-primary:hover {
  background: var(--primary-hover);
}

/* Transitions */
.tour-fade-enter-active,
.tour-fade-leave-active {
  transition: opacity 180ms ease;
}

.tour-fade-enter-from,
.tour-fade-leave-to {
  opacity: 0;
}

/* Mobile bottom-sheet docking */
@media (max-width: 720px) {
  .welcome-overlay {
    padding: 14px;
    align-items: flex-end;
  }

  .welcome-card {
    padding: 20px 18px;
  }

  .welcome-actions {
    grid-template-columns: 1fr;
  }

  .welcome-actions .btn-primary {
    order: -1;
  }

  .tour-card,
  .tour-card.is-centered {
    top: auto !important;
    left: 10px !important;
    right: 10px !important;
    bottom: 10px !important;
    transform: none !important;
    width: auto;
    max-height: 60dvh;
    border-radius: 16px;
  }

  .btn-ghost,
  .btn-secondary.sm,
  .btn-primary.sm {
    min-height: 42px;
  }
}
</style>
