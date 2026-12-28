<script setup lang="ts">
import { computed, onBeforeUnmount, onMounted, ref } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { CircleHelp, X } from '@lucide/vue'
import { api, ApiError, resolveAssetUrl, type SessionDetail, type SessionQuestion } from '../../lib/api'
import { alertError, alertInfo, confirmAction, toastSuccess, toastWarning } from '../../lib/alert'
import {
  clearPendingAnswers,
  readPendingAnswers,
  removeSyncedPending,
  writePendingAnswers,
  type PendingAnswerMap,
} from '../../lib/examSync'

const SYNC_DEBOUNCE_MS = 2500
const SYNC_MAX_WAIT_MS = 10000
const SYNC_RETRY_MS = 10000

const route = useRoute()
const router = useRouter()
const sessionId = String(route.params.id)

const detail = ref<SessionDetail | null>(null)
const loading = ref(true)
const errorMsg = ref('')
const currentIndex = ref(0)
const remainingSeconds = ref(0)
const saveStatus = ref<'idle' | 'pending' | 'saving' | 'saved' | 'offline' | 'error'>('idle')
const submitting = ref(false)
const confirmingSubmit = ref(false)
const showNavDrawer = ref(false)
const showExamHelp = ref(false)

let timerId: number | undefined
let debounceTimerId: number | undefined
let maxWaitTimerId: number | undefined
let retryTimerId: number | undefined
let deadlineMs = 0
let pendingAnswers: PendingAnswerMap = {}
let lastUpdatedAt = 0
let inFlightFlush: Promise<boolean> | null = null
let flushRequestedAgain = false
let sessionClosed = false

const currentQuestion = computed<SessionQuestion | null>(() => {
  if (!detail.value) return null
  return detail.value.questions[currentIndex.value] ?? null
})

const answeredCount = computed(() => {
  if (!detail.value) return 0
  return detail.value.questions.filter((q) => q.selected_key !== null).length
})

const flaggedCount = computed(() => {
  if (!detail.value) return 0
  return detail.value.questions.filter((q) => q.is_flagged).length
})

const formattedTime = computed(() => {
  const total = Math.max(0, remainingSeconds.value)
  const hrs = Math.floor(total / 3600)
  const mins = Math.floor((total % 3600) / 60)
  const secs = total % 60
  const pad = (n: number) => String(n).padStart(2, '0')
  return hrs > 0 ? `${pad(hrs)}:${pad(mins)}:${pad(secs)}` : `${pad(mins)}:${pad(secs)}`
})

const isLowTime = computed(() => remainingSeconds.value > 0 && remainingSeconds.value <= 300)

async function loadSession() {
  loading.value = true
  errorMsg.value = ''
  try {
    const res = await api.getSession(sessionId)
    if (res.session.status === 'finished') {
      sessionClosed = true
      clearPendingAnswers(sessionId)
      router.replace(`/review/${sessionId}`)
      return
    }
    pendingAnswers = readPendingAnswers(sessionId)
    let hasOverlay = false
    for (const q of res.questions) {
      const pending = pendingAnswers[q.id]
      if (pending) {
        q.selected_key = pending.selected_key
        q.is_flagged = pending.is_flagged
        lastUpdatedAt = Math.max(lastUpdatedAt, pending.updated_at)
        hasOverlay = true
      }
    }
    // Drop stale local entries that are not part of this session.
    const validIds = new Set(res.questions.map((q) => q.id))
    let pruned = false
    for (const qid of Object.keys(pendingAnswers)) {
      if (!validIds.has(qid)) {
        delete pendingAnswers[qid]
        pruned = true
      }
    }
    if (pruned) {
      writePendingAnswers(sessionId, pendingAnswers)
    }

    detail.value = res
    remainingSeconds.value = res.remaining_seconds
    deadlineMs = Date.now() + res.remaining_seconds * 1000
    startTimer()
    if (hasOverlay && Object.keys(pendingAnswers).length > 0) {
      saveStatus.value = navigator.onLine ? 'pending' : 'offline'
      void flushPending()
    }
  } catch (err) {
    errorMsg.value = err instanceof ApiError ? err.message : 'Gagal memuat sesi ujian.'
    alertError('Gagal Memuat Ujian', errorMsg.value)
  } finally {
    loading.value = false
  }
}

function startTimer() {
  stopTimer()
  timerId = window.setInterval(() => {
    const secs = Math.max(0, Math.ceil((deadlineMs - Date.now()) / 1000))
    remainingSeconds.value = secs
    if (secs <= 0) {
      stopTimer()
      alertInfo('Waktu Ujian Habis', 'Jawabanmu sedang dikumpulkan secara otomatis.')
      submitExam(true)
    }
  }, 1000)
}

function stopTimer() {
  if (timerId !== undefined) {
    window.clearInterval(timerId)
    timerId = undefined
  }
}

function clearSyncTimers() {
  if (debounceTimerId !== undefined) {
    window.clearTimeout(debounceTimerId)
    debounceTimerId = undefined
  }
  if (maxWaitTimerId !== undefined) {
    window.clearTimeout(maxWaitTimerId)
    maxWaitTimerId = undefined
  }
  if (retryTimerId !== undefined) {
    window.clearTimeout(retryTimerId)
    retryTimerId = undefined
  }
}

function scheduleRetry() {
  if (sessionClosed || retryTimerId !== undefined) return
  retryTimerId = window.setTimeout(() => {
    retryTimerId = undefined
    if (Object.keys(pendingAnswers).length > 0) {
      void flushPending()
    }
  }, SYNC_RETRY_MS)
}

function scheduleFlush() {
  if (sessionClosed) return
  if (debounceTimerId !== undefined) {
    window.clearTimeout(debounceTimerId)
  }
  debounceTimerId = window.setTimeout(() => {
    debounceTimerId = undefined
    void flushPending()
  }, SYNC_DEBOUNCE_MS)

  if (maxWaitTimerId === undefined) {
    maxWaitTimerId = window.setTimeout(() => {
      maxWaitTimerId = undefined
      void flushPending()
    }, SYNC_MAX_WAIT_MS)
  }
}

function queueLocalAnswer(q: SessionQuestion) {
  if (sessionClosed) return
  lastUpdatedAt = Math.max(Date.now(), lastUpdatedAt + 1)
  pendingAnswers = {
    ...pendingAnswers,
    [q.id]: {
      selected_key: q.selected_key,
      is_flagged: q.is_flagged,
      updated_at: lastUpdatedAt,
    },
  }
  writePendingAnswers(sessionId, pendingAnswers)
  saveStatus.value = navigator.onLine ? 'pending' : 'offline'
  scheduleFlush()
}

async function flushPending(): Promise<boolean> {
  if (sessionClosed) return true
  if (inFlightFlush) {
    flushRequestedAgain = true
    return inFlightFlush
  }
  if (Object.keys(pendingAnswers).length === 0) {
    clearSyncTimers()
    return true
  }

  if (debounceTimerId !== undefined) {
    window.clearTimeout(debounceTimerId)
    debounceTimerId = undefined
  }
  if (maxWaitTimerId !== undefined) {
    window.clearTimeout(maxWaitTimerId)
    maxWaitTimerId = undefined
  }

  const run = async (): Promise<boolean> => {
    while (!sessionClosed && Object.keys(pendingAnswers).length > 0) {
      flushRequestedAgain = false
      const snapshot: PendingAnswerMap = { ...pendingAnswers }
      const batch = Object.entries(snapshot).map(([question_id, entry]) => ({
        question_id,
        selected_key: entry.selected_key,
        is_flagged: entry.is_flagged,
      }))

      saveStatus.value = 'saving'
      try {
        await api.saveAnswersBatch(sessionId, batch)
        pendingAnswers = removeSyncedPending(pendingAnswers, snapshot)
        writePendingAnswers(sessionId, pendingAnswers)
      } catch (err) {
        if (err instanceof ApiError && err.status === 409) {
          sessionClosed = true
          pendingAnswers = {}
          clearPendingAnswers(sessionId)
          clearSyncTimers()
          stopTimer()
          toastWarning('Sesi ujian sudah berakhir', 'Mengarahkan ke halaman pembahasan.')
          router.replace(`/review/${sessionId}`)
          return false
        }
        saveStatus.value = !navigator.onLine ? 'offline' : 'error'
        scheduleRetry()
        return false
      }

      if (!flushRequestedAgain && Object.keys(pendingAnswers).length === 0) {
        saveStatus.value = 'saved'
        return true
      }
    }
    if (Object.keys(pendingAnswers).length === 0) {
      saveStatus.value = 'saved'
    }
    return true
  }

  inFlightFlush = run().finally(() => {
    inFlightFlush = null
  })
  return inFlightFlush
}

function selectOption(key: 'A' | 'B' | 'C' | 'D' | 'E') {
  const q = currentQuestion.value
  if (!q) return
  q.selected_key = key
  queueLocalAnswer(q)
}

function toggleFlag() {
  const q = currentQuestion.value
  if (!q) return
  q.is_flagged = !q.is_flagged
  queueLocalAnswer(q)
}

function goTo(index: number) {
  if (!detail.value) return
  if (index < 0 || index >= detail.value.questions.length) return
  currentIndex.value = index
  showNavDrawer.value = false
}

async function requestSubmitExam() {
  if (!detail.value || submitting.value || confirmingSubmit.value) return
  confirmingSubmit.value = true
  try {
    const flaggedText = flaggedCount.value > 0 ? ` (${flaggedCount.value} ditandai ragu-ragu)` : ''
    const ok = await confirmAction({
      title: 'Selesaikan ujian sekarang?',
      text: `Kamu sudah menjawab ${answeredCount.value} dari ${detail.value.questions.length} soal${flaggedText}. Setelah dikumpulkan, jawaban tidak dapat diubah lagi.`,
      confirmText: 'Ya, Kumpulkan',
      cancelText: 'Kembali ke Soal',
      icon: flaggedCount.value > 0 ? 'warning' : 'question',
    })
    if (ok) {
      await submitExam(false)
    }
  } finally {
    confirmingSubmit.value = false
  }
}

async function submitExam(isAuto = false) {
  if (submitting.value || sessionClosed) return
  submitting.value = true
  stopTimer()
  try {
    const synced = await flushPending()
    if (sessionClosed) return
    if (!synced && !isAuto) {
      alertError(
        'Belum Tersinkron ke Server',
        'Ada jawaban yang masih tersimpan lokal. Periksa koneksi internetmu lalu coba kumpulkan lagi.',
      )
      startTimer()
      return
    }

    await api.submitSession(sessionId)
    sessionClosed = true
    pendingAnswers = {}
    clearPendingAnswers(sessionId)
    clearSyncTimers()
    if (!isAuto) {
      toastSuccess('Ujian selesai!', 'Skor dan pembahasan sudah siap dilihat.')
    }
    router.replace(`/review/${sessionId}`)
  } catch (err) {
    if (!isAuto) {
      errorMsg.value = err instanceof ApiError ? err.message : 'Gagal menyelesaikan ujian.'
      alertError('Gagal Mengumpulkan Ujian', errorMsg.value)
      startTimer()
    } else {
      sessionClosed = true
      clearPendingAnswers(sessionId)
      clearSyncTimers()
      router.replace(`/review/${sessionId}`)
    }
  } finally {
    submitting.value = false
  }
}

function handleKeydown(ev: KeyboardEvent) {
  if (showExamHelp.value) {
    if (ev.key === 'Escape') {
      ev.preventDefault()
      showExamHelp.value = false
    }
    return
  }
  if (confirmingSubmit.value || !currentQuestion.value) return
  const tag = (ev.target as HTMLElement | null)?.tagName
  if (tag === 'INPUT' || tag === 'TEXTAREA' || tag === 'SELECT') return

  const key = ev.key.toUpperCase()
  if (['A', 'B', 'C', 'D', 'E'].includes(key)) {
    ev.preventDefault()
    selectOption(key as 'A' | 'B' | 'C' | 'D' | 'E')
  } else if (ev.key === 'ArrowRight') {
    ev.preventDefault()
    goTo(currentIndex.value + 1)
  } else if (ev.key === 'ArrowLeft') {
    ev.preventDefault()
    goTo(currentIndex.value - 1)
  } else if (key === 'F') {
    ev.preventDefault()
    toggleFlag()
  }
}

function handleOnline() {
  if (Object.keys(pendingAnswers).length > 0) {
    void flushPending()
  }
}

function handleOffline() {
  if (Object.keys(pendingAnswers).length > 0) {
    saveStatus.value = 'offline'
  }
}

function handleVisibilityChange() {
  if (document.visibilityState === 'hidden' && Object.keys(pendingAnswers).length > 0) {
    void flushPending()
  }
}

function handlePageHide() {
  if (Object.keys(pendingAnswers).length > 0) {
    void flushPending()
  }
}

function handleBeforeUnload(ev: BeforeUnloadEvent) {
  if (!sessionClosed && !submitting.value && Object.keys(pendingAnswers).length > 0) {
    ev.preventDefault()
    ev.returnValue = ''
  }
}

onMounted(() => {
  loadSession()
  window.addEventListener('keydown', handleKeydown)
  window.addEventListener('online', handleOnline)
  window.addEventListener('offline', handleOffline)
  window.addEventListener('pagehide', handlePageHide)
  window.addEventListener('beforeunload', handleBeforeUnload)
  document.addEventListener('visibilitychange', handleVisibilityChange)
})

onBeforeUnmount(() => {
  stopTimer()
  clearSyncTimers()
  if (!sessionClosed && Object.keys(pendingAnswers).length > 0) {
    void flushPending()
  }
  window.removeEventListener('keydown', handleKeydown)
  window.removeEventListener('online', handleOnline)
  window.removeEventListener('offline', handleOffline)
  window.removeEventListener('pagehide', handlePageHide)
  window.removeEventListener('beforeunload', handleBeforeUnload)
  document.removeEventListener('visibilitychange', handleVisibilityChange)
})
</script>

<template>
  <div class="exam-shell">
    <header class="exam-bar">
      <div class="exam-bar-inner">
        <div class="bar-left">
          <span class="exam-title">{{ detail?.session.title ?? 'Memuat ujian...' }}</span>
          <span class="save-label" :class="saveStatus">
            <template v-if="saveStatus === 'pending'">Tersimpan lokal</template>
            <template v-else-if="saveStatus === 'saving'">Menyinkronkan...</template>
            <template v-else-if="saveStatus === 'saved'">Tersimpan</template>
            <template v-else-if="saveStatus === 'offline'">Offline · tersimpan lokal</template>
            <template v-else-if="saveStatus === 'error'">Tertunda · mencoba ulang</template>
          </span>
        </div>

        <div class="bar-right">
          <span class="timer tabular-nums" :class="{ low: isLowTime }" aria-live="polite">
            {{ formattedTime }}
          </span>
          <button
            type="button"
            class="help-toggle"
            aria-label="Cara mengerjakan tes CAT"
            title="Cara mengerjakan tes"
            @click="showExamHelp = true"
          >
            <CircleHelp :size="15" :stroke-width="2" aria-hidden="true" />
            <span>Panduan</span>
          </button>
          <button
            type="button"
            class="drawer-toggle"
            @click="showNavDrawer = !showNavDrawer"
          >
            Nomor ({{ answeredCount }}/{{ detail?.questions.length ?? 0 }})
          </button>
          <button
            type="button"
            class="finish-btn"
            :disabled="!detail || submitting"
            @click="requestSubmitExam"
          >
            Selesai
          </button>
        </div>
      </div>
    </header>

    <div v-if="loading" class="center-state">Menyiapkan soal ujian...</div>
    <div v-else-if="errorMsg && !detail" class="center-state error">{{ errorMsg }}</div>

    <div v-else-if="detail && currentQuestion" class="exam-layout">
      <main class="question-pane">
        <div v-if="errorMsg" class="inline-error" role="alert">{{ errorMsg }}</div>

        <div class="q-meta">
          <span class="q-num tabular-nums">
            Soal {{ currentQuestion.position }} / {{ detail.questions.length }}
          </span>
          <span class="q-cat">{{ currentQuestion.category }} · {{ currentQuestion.topic }}</span>
        </div>

        <article class="q-card">
          <p class="q-prompt">{{ currentQuestion.prompt }}</p>
          <img
            v-if="currentQuestion.image_url"
            :src="resolveAssetUrl(currentQuestion.image_url)"
            alt="Ilustrasi soal"
            class="q-image"
          />

          <div class="options" role="radiogroup" aria-label="Pilihan jawaban">
            <button
              v-for="opt in currentQuestion.options"
              :key="opt.key"
              type="button"
              role="radio"
              :aria-checked="currentQuestion.selected_key === opt.key"
              class="option"
              :class="{ selected: currentQuestion.selected_key === opt.key }"
              @click="selectOption(opt.key)"
            >
              <span class="opt-key">{{ opt.key }}</span>
              <span class="opt-text">{{ opt.text }}</span>
            </button>
          </div>
        </article>

        <div class="q-controls">
          <button
            type="button"
            class="ctrl-btn"
            :disabled="currentIndex === 0"
            @click="goTo(currentIndex - 1)"
          >
            ← Sebelumnya
          </button>

          <button
            type="button"
            class="ctrl-btn flag-btn"
            :class="{ active: currentQuestion.is_flagged }"
            @click="toggleFlag"
          >
            {{ currentQuestion.is_flagged ? 'Ditandai Ragu' : 'Ragu-ragu' }}
          </button>

          <button
            v-if="currentIndex < detail.questions.length - 1"
            type="button"
            class="ctrl-btn next-btn"
            @click="goTo(currentIndex + 1)"
          >
            Berikutnya →
          </button>
          <button
            v-else
            type="button"
            class="ctrl-btn next-btn"
            @click="requestSubmitExam"
          >
            Kumpulkan
          </button>
        </div>

        <p class="shortcut-hint">
          Pintasan keyboard: <strong>A–E</strong> pilih jawaban · <strong>← / →</strong> pindah
          soal · <strong>F</strong> ragu-ragu
        </p>
      </main>

      <aside class="nav-pane" :class="{ open: showNavDrawer }" aria-label="Daftar nomor soal">
        <div class="nav-head">
          <h2>Navigasi Soal</h2>
          <button type="button" class="close-drawer" @click="showNavDrawer = false">Tutup</button>
        </div>

        <div class="nav-stats tabular-nums">
          <span>Dijawab: <strong>{{ answeredCount }}</strong></span>
          <span>Ragu: <strong>{{ flaggedCount }}</strong></span>
        </div>

        <div class="nav-grid">
          <button
            v-for="(q, idx) in detail.questions"
            :key="q.id"
            type="button"
            class="num-btn tabular-nums"
            :class="{
              current: idx === currentIndex,
              answered: q.selected_key !== null,
              flagged: q.is_flagged,
            }"
            @click="goTo(idx)"
          >
            {{ q.position }}
          </button>
        </div>

        <div class="legend">
          <span><i class="swatch answered"></i> Dijawab</span>
          <span><i class="swatch flagged"></i> Ragu</span>
          <span><i class="swatch"></i> Kosong</span>
        </div>
      </aside>
    </div>

    <!-- Optional Calm In-Exam Quick Guide -->
    <div
      v-if="showExamHelp"
      class="modal-backdrop"
      role="presentation"
      @click.self="showExamHelp = false"
    >
      <div class="modal help-modal" role="dialog" aria-modal="true" aria-labelledby="exam-help-title">
        <div class="help-head">
          <h2 id="exam-help-title">Cara Mengerjakan Tes CAT</h2>
          <button
            type="button"
            class="help-close"
            aria-label="Tutup panduan tes"
            @click="showExamHelp = false"
          >
            <X :size="16" :stroke-width="2" aria-hidden="true" />
          </button>
        </div>

        <ol class="help-steps">
          <li>
            <strong>Pilih jawaban:</strong> Klik salah satu opsi <strong>A–E</strong> (atau tekan
            tombol huruf <code>A–E</code> di keyboard). Jawaban langsung tersimpan otomatis ke
            server.
          </li>
          <li>
            <strong>Tandai Ragu-ragu:</strong> Klik tombol <strong>Ragu-ragu</strong> (atau tekan
            <code>F</code>) jika ingin meninjau ulang soal sebelum dikumpulkan.
          </li>
          <li>
            <strong>Berpindah nomor:</strong> Gunakan tombol <strong>Sebelumnya / Berikutnya</strong>,
            panah <code>←</code> / <code>→</code>, atau klik angka pada panel <strong>Navigasi Soal</strong>
            (Biru = dijawab, Kuning = ragu, Netral = kosong).
          </li>
          <li>
            <strong>Aturan nilai:</strong> TWK &amp; TIU benar <strong>+5</strong>, salah/kosong
            <strong>0</strong>. TKP setiap opsi bernilai <strong>1–5</strong>, kosong
            <strong>0</strong> — usahakan seluruh soal TKP terjawab.
          </li>
          <li>
            <strong>Mengumpulkan tes:</strong> Klik <strong>Selesai</strong> di kanan atas (atau
            <strong>Kumpulkan</strong> di nomor terakhir). Jika waktu server habis, tes otomatis
            dikumpulkan dan halaman <strong>Pembahasan</strong> langsung terbuka.
          </li>
        </ol>

        <div class="modal-actions">
          <button type="button" class="ctrl-btn next-btn" @click="showExamHelp = false">
            Lanjutkan Mengerjakan
          </button>
        </div>
      </div>
    </div>
  </div>
</template>

<style scoped>
.exam-shell {
  min-height: 100vh;
  background: var(--bg);
}

.exam-bar {
  position: sticky;
  top: 0;
  z-index: 30;
  background: var(--surface);
  border-bottom: 1px solid var(--border);
}

.exam-bar-inner {
  max-width: 1180px;
  margin: 0 auto;
  padding: 10px 20px;
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 12px;
}

.bar-left {
  display: flex;
  align-items: center;
  gap: 12px;
  min-width: 0;
}

.exam-title {
  font-weight: 600;
  font-size: 0.95rem;
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
}

.save-label {
  font-size: 0.78rem;
  color: var(--text-muted);
}

.save-label.saved {
  color: var(--status-answered);
}

.save-label.offline,
.save-label.error {
  color: var(--status-danger);
}

.bar-right {
  display: flex;
  align-items: center;
  gap: 10px;
}

.timer {
  font-size: 1rem;
  font-weight: 700;
  padding: 6px 12px;
  border-radius: var(--radius-sm);
  border: 1px solid var(--border);
  background: var(--bg);
}

.timer.low {
  color: var(--status-danger);
  border-color: var(--status-danger);
}

.drawer-toggle {
  display: none;
  min-height: 36px;
  padding: 0 10px;
  border-radius: var(--radius-sm);
  border: 1px solid var(--border);
  background: var(--surface);
  font-size: 0.825rem;
  font-weight: 500;
}

.finish-btn {
  min-height: 38px;
  padding: 0 14px;
  border: none;
  border-radius: var(--radius-sm);
  background: var(--status-danger);
  color: #ffffff;
  font-size: 0.875rem;
  font-weight: 600;
}

.center-state {
  padding: 80px 20px;
  text-align: center;
  color: var(--text-muted);
}

.center-state.error {
  color: var(--status-danger);
}

.exam-layout {
  max-width: 1180px;
  margin: 0 auto;
  padding: 28px 20px 64px;
  display: grid;
  grid-template-columns: minmax(0, 1fr) 280px;
  gap: 24px;
  align-items: start;
}

.question-pane {
  max-width: 768px;
  width: 100%;
}

.inline-error {
  margin-bottom: 12px;
  padding: 10px 12px;
  border-radius: var(--radius-sm);
  border: 1px solid var(--status-danger);
  color: var(--status-danger);
  font-size: 0.875rem;
}

.q-meta {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 8px;
  margin-bottom: 12px;
}

.q-num {
  font-weight: 700;
  font-size: 0.9rem;
}

.q-cat {
  font-size: 0.8rem;
  font-weight: 600;
  padding: 3px 10px;
  border-radius: var(--radius-pill);
  background: var(--surface-muted);
  color: var(--text-muted);
}

.q-card {
  padding: 24px;
  background: var(--surface);
  border: 1px solid var(--border);
  border-radius: var(--radius-md);
}

.q-prompt {
  margin: 0 0 20px;
  font-size: 1.05rem;
  line-height: 1.65;
  white-space: pre-wrap;
}

.q-image {
  max-width: 100%;
  border-radius: var(--radius-sm);
  margin-bottom: 20px;
}

.options {
  display: flex;
  flex-direction: column;
  gap: 10px;
}

.option {
  display: flex;
  align-items: flex-start;
  gap: 12px;
  width: 100%;
  min-height: 48px;
  padding: 12px 14px;
  text-align: left;
  border-radius: var(--radius-sm);
  border: 1px solid var(--border);
  background: var(--surface);
  transition: background-color 150ms ease, border-color 150ms ease;
}

.option:hover {
  background: var(--surface-muted);
}

.option.selected {
  border-color: var(--accent);
  background: var(--accent-soft);
}

.opt-key {
  flex-shrink: 0;
  width: 28px;
  height: 28px;
  border-radius: 50%;
  border: 1px solid var(--border);
  display: inline-flex;
  align-items: center;
  justify-content: center;
  font-size: 0.825rem;
  font-weight: 700;
}

.option.selected .opt-key {
  border-color: var(--primary);
  background: var(--primary);
  color: var(--primary-contrast);
}

.opt-text {
  line-height: 1.5;
  font-size: 0.95rem;
  padding-top: 2px;
}

.q-controls {
  display: flex;
  flex-wrap: wrap;
  justify-content: space-between;
  gap: 10px;
  margin-top: 18px;
}

.ctrl-btn {
  min-height: 42px;
  padding: 0 16px;
  border-radius: var(--radius-sm);
  border: 1px solid var(--border);
  background: var(--surface);
  font-size: 0.9rem;
  font-weight: 600;
}

.ctrl-btn:disabled {
  opacity: 0.45;
  cursor: not-allowed;
}

.flag-btn.active {
  border-color: var(--status-flagged);
  color: var(--status-flagged);
  background: color-mix(in srgb, var(--status-flagged) 10%, transparent);
}

.next-btn {
  border-color: var(--primary-border);
  background: var(--primary);
  color: var(--primary-contrast);
}

.next-btn:hover:not(:disabled) {
  background: var(--primary-hover);
}

.shortcut-hint {
  margin: 14px 0 0;
  font-size: 0.8rem;
  color: var(--text-muted);
}

.nav-pane {
  position: sticky;
  top: 76px;
  padding: 18px;
  background: var(--surface);
  border: 1px solid var(--border);
  border-radius: var(--radius-md);
}

.nav-head {
  display: flex;
  align-items: center;
  justify-content: space-between;
  margin-bottom: 10px;
}

.nav-head h2 {
  margin: 0;
  font-size: 0.95rem;
  font-weight: 600;
}

.close-drawer {
  display: none;
  border: none;
  background: transparent;
  color: var(--accent);
  font-weight: 600;
  font-size: 0.85rem;
}

.nav-stats {
  display: flex;
  justify-content: space-between;
  margin-bottom: 14px;
  font-size: 0.825rem;
  color: var(--text-muted);
}

.nav-grid {
  display: grid;
  grid-template-columns: repeat(5, 1fr);
  gap: 8px;
}

.num-btn {
  min-height: 38px;
  border-radius: var(--radius-sm);
  border: 1px solid var(--border);
  background: var(--bg);
  font-size: 0.85rem;
  font-weight: 600;
}

.num-btn.answered {
  border-color: var(--status-answered);
  background: color-mix(in srgb, var(--status-answered) 16%, transparent);
  color: var(--status-answered);
}

.num-btn.flagged {
  border-color: var(--status-flagged);
  background: color-mix(in srgb, var(--status-flagged) 18%, transparent);
  color: var(--status-flagged);
}

.num-btn.current {
  outline: 2px solid var(--accent);
  outline-offset: 1px;
}

.legend {
  display: flex;
  flex-wrap: wrap;
  gap: 12px;
  margin-top: 14px;
  padding-top: 12px;
  border-top: 1px solid var(--border);
  font-size: 0.78rem;
  color: var(--text-muted);
}

.legend span {
  display: inline-flex;
  align-items: center;
  gap: 6px;
}

.swatch {
  display: inline-block;
  width: 10px;
  height: 10px;
  border-radius: 3px;
  border: 1px solid var(--border);
  background: var(--bg);
}

.swatch.answered {
  border-color: var(--status-answered);
  background: color-mix(in srgb, var(--status-answered) 25%, transparent);
}

.swatch.flagged {
  border-color: var(--status-flagged);
  background: color-mix(in srgb, var(--status-flagged) 25%, transparent);
}

.modal-backdrop {
  position: fixed;
  inset: 0;
  z-index: 50;
  background: var(--overlay-bg);
  backdrop-filter: blur(5px);
  display: flex;
  align-items: center;
  justify-content: center;
  padding: 20px;
}

.modal {
  width: 100%;
  max-width: 420px;
  padding: 24px;
  background: var(--surface-elevated);
  border: 1px solid var(--border-strong);
  border-radius: var(--radius-md);
  box-shadow: var(--shadow-lg);
}

.modal h2 {
  margin: 0 0 8px;
  font-size: 1.15rem;
}

.modal p {
  margin: 0 0 20px;
  color: var(--text-muted);
  font-size: 0.925rem;
}

.modal-actions {
  display: flex;
  justify-content: flex-end;
  gap: 10px;
}

.help-toggle {
  display: inline-flex;
  align-items: center;
  gap: 5px;
  min-height: 36px;
  padding: 0 11px;
  border-radius: var(--radius-sm);
  border: 1px solid var(--border);
  background: var(--surface-inset);
  color: var(--text-secondary);
  font-size: 0.8rem;
  font-weight: 600;
  transition: background-color 150ms ease, border-color 150ms ease, color 150ms ease;
}

.help-toggle:hover {
  background: var(--surface-hover);
  border-color: var(--border-strong);
  color: var(--accent-light);
}

.help-modal {
  max-width: 480px;
}

.help-head {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 10px;
  margin-bottom: 12px;
}

.help-head h2 {
  margin: 0;
  font-size: 1.05rem;
}

.help-close {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  width: 30px;
  height: 30px;
  border-radius: var(--radius-sm);
  border: 1px solid var(--border);
  background: var(--surface-inset);
  color: var(--text-muted);
}

.help-close:hover {
  color: var(--text);
  border-color: var(--border-strong);
}

.help-steps {
  margin: 0 0 18px;
  padding-left: 18px;
  display: flex;
  flex-direction: column;
  gap: 8px;
  font-size: 0.84rem;
  color: var(--text-secondary);
  line-height: 1.55;
}

.help-steps code {
  padding: 1px 5px;
  border-radius: 4px;
  border: 1px solid var(--border);
  background: var(--surface-inset);
  font-family: var(--font-mono);
  font-size: 0.76rem;
}

@media (max-width: 900px) {
  .help-toggle span {
    display: none;
  }

  .help-toggle {
    padding: 0 9px;
  }
  .drawer-toggle {
    display: inline-flex;
    align-items: center;
  }

  .exam-layout {
    grid-template-columns: 1fr;
  }

  .nav-pane {
    display: none;
    position: fixed;
    left: 12px;
    right: 12px;
    bottom: 12px;
    top: auto;
    max-height: 70vh;
    overflow-y: auto;
    z-index: 40;
  }

  .nav-pane.open {
    display: block;
  }

  .close-drawer {
    display: inline-block;
  }

  .save-label,
  .shortcut-hint {
    display: none;
  }
}
</style>
