<script setup lang="ts">
import { computed, onBeforeUnmount, onMounted, ref, watch } from 'vue'
import { RouterLink, useRoute, useRouter } from 'vue-router'
import { ArrowLeft, BookOpen, CheckCircle2, ShieldCheck } from '@lucide/vue'
import { api, ApiError } from '../../lib/api'
import { currentUser, loadCurrentUser, setCurrentUser } from '../../lib/auth'
import { alertError, toastSuccess } from '../../lib/alert'
import { APP_NAME } from '../../lib/brand'
import BrandMark from '../../components/BrandMark.vue'
import ThemeToggle from '../../components/ThemeToggle.vue'

const props = defineProps<{
  initialMode: 'login' | 'register'
}>()

const route = useRoute()
const router = useRouter()

const mode = ref<'login' | 'register'>(props.initialMode)
const name = ref('')
const email = ref('')
const password = ref('')
const loading = ref(false)
const googleLoading = ref(false)
const errorMsg = ref('')

let googlePopup: Window | null = null
let googlePopupTimer: number | null = null
let googleAuthChannel: BroadcastChannel | null = null
let handlingGoogleResult = false

const OAUTH_MESSAGE_TYPE = 'tes-casn:google-auth'
const OAUTH_ERROR_MESSAGES: Record<string, string> = {
  cancelled: 'Proses masuk dengan Google dibatalkan.',
  invalid_state: 'Sesi verifikasi Google tidak valid atau kedaluwarsa. Silakan coba lagi.',
  unverified_email: 'Email Google kamu belum terverifikasi. Verifikasi dulu lalu coba lagi.',
  account_conflict: 'Email ini sudah terhubung dengan akun Google lain.',
  unavailable: 'Login Google belum diaktifkan di server.',
  failed: 'Gagal masuk dengan Google. Silakan coba lagi beberapa saat.',
}

// Use Vite's /api proxy in dev so the popup stays on the frontend origin (matches GOOGLE_REDIRECT_URL).
const authApiBase = import.meta.env.DEV ? '' : (import.meta.env.VITE_API_BASE_URL ?? '').replace(/\/$/, '')

const allowedOAuthOrigins = computed(() => {
  const origins = new Set<string>()
  if (typeof window !== 'undefined') origins.add(window.location.origin)
  if (authApiBase) {
    try {
      origins.add(new URL(authApiBase).origin)
    } catch {
      // Ignore invalid URL config.
    }
  }
  return origins
})

function safeNextPath(candidate?: string): string {
  const next = typeof candidate === 'string' ? candidate : typeof route.query.next === 'string' ? route.query.next : ''
  if (next.startsWith('/') && !next.startsWith('//') && !next.includes('\\')) return next
  return '/dashboard'
}

function buildGoogleAuthUrl(popup: boolean): string {
  const params = new URLSearchParams({ next: safeNextPath() })
  if (popup) params.set('mode', 'popup')
  return `${authApiBase}/api/auth/google?${params.toString()}`
}

function cleanupGooglePopupWatcher() {
  if (googlePopupTimer !== null) {
    window.clearInterval(googlePopupTimer)
    googlePopupTimer = null
  }
  googlePopup = null
  googleLoading.value = false
}

function handleGoogleAuth() {
  errorMsg.value = ''
  handlingGoogleResult = false
  const width = 500
  const height = 620
  const left = Math.max(0, Math.round(window.screenX + (window.outerWidth - width) / 2))
  const top = Math.max(0, Math.round(window.screenY + (window.outerHeight - height) / 2))
  const features = `popup=yes,width=${width},height=${height},left=${left},top=${top}`

  const popup = window.open(buildGoogleAuthUrl(true), 'tes-casn-google-auth', features)
  if (!popup) {
    // Fallback to standard redirect if browser blocks popups.
    window.location.href = buildGoogleAuthUrl(false)
    return
  }

  cleanupGooglePopupWatcher()
  googlePopup = popup
  googleLoading.value = true
  popup.focus()

  googlePopupTimer = window.setInterval(() => {
    if (!googlePopup || googlePopup.closed) {
      cleanupGooglePopupWatcher()
    }
  }, 400)
}

async function processGoogleAuthPayload(data: { type?: string; ok?: boolean; next?: string; error?: string } | null) {
  if (!data || data.type !== OAUTH_MESSAGE_TYPE) return
  if (handlingGoogleResult) return
  handlingGoogleResult = true

  const popupRef = googlePopup
  cleanupGooglePopupWatcher()
  if (popupRef && !popupRef.closed) {
    try {
      popupRef.close()
    } catch {
      // Ignore if browser restricts closing the popup from opener.
    }
  }

  if (data.ok) {
    await loadCurrentUser(true)
    if (currentUser.value) {
      toastSuccess('Berhasil masuk', `Halo kembali, ${currentUser.value.name}!`)
      router.push(safeNextPath(data.next))
      return
    }
    handlingGoogleResult = false
    errorMsg.value = OAUTH_ERROR_MESSAGES.failed
    return
  }

  handlingGoogleResult = false
  const code = typeof data.error === 'string' ? data.error : 'failed'
  errorMsg.value = OAUTH_ERROR_MESSAGES[code] ?? OAUTH_ERROR_MESSAGES.failed
}

async function handleGoogleMessage(event: MessageEvent) {
  if (!allowedOAuthOrigins.value.has(event.origin)) return
  if (googlePopup && event.source !== googlePopup) return
  await processGoogleAuthPayload(event.data as { type?: string; ok?: boolean; next?: string; error?: string } | null)
}

function consumeOAuthError() {
  const raw = typeof route.query.oauth_error === 'string' ? route.query.oauth_error : ''
  if (!raw) return
  errorMsg.value = OAUTH_ERROR_MESSAGES[raw] ?? OAUTH_ERROR_MESSAGES.failed
  const { oauth_error: _ignored, ...restQuery } = route.query
  router.replace({ path: route.path, query: restQuery })
}

onMounted(() => {
  window.addEventListener('message', handleGoogleMessage)
  if (typeof BroadcastChannel === 'function') {
    googleAuthChannel = new BroadcastChannel(OAUTH_MESSAGE_TYPE)
    googleAuthChannel.onmessage = (event: MessageEvent) => {
      void processGoogleAuthPayload(event.data as { type?: string; ok?: boolean; next?: string; error?: string } | null)
    }
  }
  consumeOAuthError()
})

onBeforeUnmount(() => {
  window.removeEventListener('message', handleGoogleMessage)
  if (googleAuthChannel) {
    googleAuthChannel.close()
    googleAuthChannel = null
  }
  cleanupGooglePopupWatcher()
})

watch(
  () => route.query.oauth_error,
  () => {
    consumeOAuthError()
  },
)

watch(
  () => props.initialMode,
  (val) => {
    mode.value = val
    errorMsg.value = ''
  },
)

function switchTab(next: 'login' | 'register') {
  if (mode.value === next) return
  router.replace(next === 'login' ? '/login' : '/register')
}

async function handleSubmit() {
  errorMsg.value = ''
  loading.value = true
  try {
    const res =
      mode.value === 'register'
        ? await api.register({ name: name.value, email: email.value, password: password.value })
        : await api.login({ email: email.value, password: password.value })
    setCurrentUser(res.user)
    if (mode.value === 'register') {
      toastSuccess('Akun berhasil dibuat', `Selamat datang, ${res.user.name}!`)
    } else {
      toastSuccess('Berhasil masuk', `Halo kembali, ${res.user.name}!`)
    }
    router.push(safeNextPath())
  } catch (err) {
    errorMsg.value = err instanceof ApiError ? err.message : 'Gagal terhubung ke server.'
    alertError(mode.value === 'register' ? 'Pendaftaran Gagal' : 'Gagal Masuk', errorMsg.value)
  } finally {
    loading.value = false
  }
}
</script>

<template>
  <div class="auth-page">
    <!-- Left Brand Aside matching Tectra Obsidian/Glacial Blue -->
    <aside class="auth-side" aria-hidden="false">
      <div class="aside-grid" aria-hidden="true"></div>
      <div class="aside-orb" aria-hidden="true"></div>

      <RouterLink to="/" class="side-brand">
        <BrandMark :size="30" />
        <span class="side-brand-text">{{ APP_NAME }}</span>
        <span class="brand-chip">CAT SKD</span>
      </RouterLink>

      <div class="side-copy">
        <span class="side-eyebrow">Simulasi CAT SKD CPNS · Gratis</span>
        <h1>Belajar lebih tenang dengan ruang latihan yang terukur.</h1>
        <p>
          Simulasi TWK, TIU, dan TKP terintegrasi dengan timer server, riwayat belajar, dan
          papan peringkat adu skor.
        </p>

        <ul class="side-points">
          <li>
            <span class="point-icon"><CheckCircle2 :size="15" aria-hidden="true" /></span>
            <span>Auto-save tiap jawaban dan tanda ragu secara otomatis</span>
          </li>
          <li>
            <span class="point-icon"><BookOpen :size="15" aria-hidden="true" /></span>
            <span>Pembahasan lengkap &amp; filter soal setelah sesi selesai</span>
          </li>
          <li>
            <span class="point-icon"><ShieldCheck :size="15" aria-hidden="true" /></span>
            <span>Timer server &amp; akses peran superadmin dan peserta terpisah</span>
          </li>
        </ul>
      </div>

      <p class="aside-footer">© {{ new Date().getFullYear() }} {{ APP_NAME }} · Simulasi CAT SKD CPNS</p>
    </aside>

    <!-- Right Form Panel -->
    <main class="auth-main">
      <div class="auth-bg-orb" aria-hidden="true"></div>

      <div class="auth-topbar">
        <RouterLink to="/" class="mobile-brand">
          <BrandMark :size="26" />
          <span>{{ APP_NAME }}</span>
        </RouterLink>

        <div class="topbar-controls">
          <RouterLink to="/" class="back-link">
            <ArrowLeft :size="15" aria-hidden="true" />
            <span>Kembali ke Beranda</span>
          </RouterLink>
          <ThemeToggle compact />
        </div>
      </div>

      <div class="auth-card-wrap">
        <div class="auth-card">
          <div class="mode-tabs" role="tablist" aria-label="Pilih masuk atau daftar">
            <button
              type="button"
              role="tab"
              :aria-selected="mode === 'login'"
              :class="{ active: mode === 'login' }"
              @click="switchTab('login')"
            >
              Masuk
            </button>
            <button
              type="button"
              role="tab"
              :aria-selected="mode === 'register'"
              :class="{ active: mode === 'register' }"
              @click="switchTab('register')"
            >
              Daftar
            </button>
          </div>

          <div class="auth-heading">
            <h2>{{ mode === 'register' ? 'Buat akun baru' : 'Selamat datang kembali' }}</h2>
            <p class="lead">
              {{
                mode === 'register'
                  ? 'Daftar gratis untuk masuk ke dashboard latihan dan adu skor.'
                  : 'Masukkan email dan kata sandi untuk melanjutkan ke dashboard.'
              }}
            </p>
          </div>

          <div v-if="errorMsg" class="alert" role="alert">{{ errorMsg }}</div>

          <button
            type="button"
            class="google-btn"
            :disabled="loading || googleLoading"
            @click="handleGoogleAuth"
          >
            <svg class="google-icon" viewBox="0 0 24 24" aria-hidden="true">
              <path
                fill="#4285F4"
                d="M23.49 12.27c0-.79-.07-1.54-.19-2.27H12v4.51h6.47c-.29 1.48-1.14 2.73-2.4 3.58v3h3.86c2.26-2.09 3.56-5.17 3.56-8.82z"
              />
              <path
                fill="#34A853"
                d="M12 24c3.24 0 5.95-1.08 7.93-2.91l-3.86-3c-1.08.72-2.45 1.16-4.07 1.16-3.13 0-5.78-2.11-6.73-4.96H1.29v3.09C3.26 21.3 7.31 24 12 24z"
              />
              <path
                fill="#FBBC05"
                d="M5.27 14.29c-.25-.72-.38-1.49-.38-2.29s.14-1.57.38-2.29V6.62H1.29C.47 8.24 0 10.06 0 12s.47 3.76 1.29 5.38l3.98-3.09z"
              />
              <path
                fill="#EA4335"
                d="M12 4.75c1.77 0 3.35.61 4.6 1.8l3.42-3.42C17.95 1.19 15.24 0 12 0 7.31 0 3.26 2.7 1.29 6.62l3.98 3.09c.95-2.85 3.6-4.96 6.73-4.96z"
              />
            </svg>
            <span>
              {{
                googleLoading
                  ? 'Menghubungkan ke Google...'
                  : mode === 'register'
                    ? 'Daftar dengan Google'
                    : 'Masuk dengan Google'
              }}
            </span>
          </button>

          <div class="divider" role="separator">
            <span>atau</span>
          </div>

          <form class="form" @submit.prevent="handleSubmit">
            <label v-if="mode === 'register'" class="field">
              <span>Nama tampilan (untuk papan skor)</span>
              <input
                v-model.trim="name"
                type="text"
                required
                minlength="2"
                maxlength="100"
                autocomplete="name"
                placeholder="Contoh: Budi Santoso"
              />
            </label>

            <label class="field">
              <span>Email</span>
              <input
                v-model.trim="email"
                type="email"
                required
                autocomplete="email"
                placeholder="nama@email.com"
              />
            </label>

            <label class="field">
              <span>Kata sandi</span>
              <input
                v-model="password"
                type="password"
                required
                :minlength="mode === 'register' ? 8 : 1"
                maxlength="72"
                :autocomplete="mode === 'register' ? 'new-password' : 'current-password'"
                :placeholder="mode === 'register' ? 'Minimal 8 karakter' : 'Masukkan kata sandi'"
              />
            </label>

            <button type="submit" class="submit-btn" :disabled="loading">
              {{
                loading
                  ? 'Memproses...'
                  : mode === 'register'
                    ? 'Daftar & Masuk Dashboard'
                    : 'Masuk ke Dashboard'
              }}
            </button>
          </form>

          <p class="auth-legal">
            Dengan masuk atau mendaftar, Anda menyetujui
            <RouterLink to="/privacy">Kebijakan Privasi</RouterLink> {{ APP_NAME }}.
          </p>
        </div>
      </div>
    </main>
  </div>
</template>

<style scoped>
.auth-page {
  min-height: 100vh;
  min-height: 100dvh;
  display: grid;
  grid-template-columns: 430px 1fr;
  background: var(--bg);
}

/* Left Panel */
.auth-side {
  position: relative;
  overflow: hidden;
  display: flex;
  flex-direction: column;
  justify-content: space-between;
  padding: 28px 34px;
  background: var(--sidebar-bg);
  border-right: 1px solid var(--border);
}

.aside-grid {
  position: absolute;
  inset: 0;
  background-image:
    linear-gradient(to right, var(--grid-line) 1px, transparent 1px),
    linear-gradient(to bottom, var(--grid-line) 1px, transparent 1px);
  background-size: 48px 48px;
  mask-image: radial-gradient(ellipse 90% 80% at 30% 45%, #000 30%, transparent 100%);
  -webkit-mask-image: radial-gradient(ellipse 90% 80% at 30% 45%, #000 30%, transparent 100%);
  pointer-events: none;
}

.aside-orb {
  position: absolute;
  bottom: -140px;
  left: -100px;
  width: 360px;
  height: 360px;
  border-radius: 50%;
  background: radial-gradient(circle, var(--orb-color) 0%, transparent 70%);
  filter: blur(60px);
  pointer-events: none;
}

.side-brand {
  position: relative;
  display: inline-flex;
  align-items: center;
  gap: 9px;
  text-decoration: none;
  width: fit-content;
}

.side-brand-text {
  font-family: var(--font-heading);
  font-size: 1.15rem;
  font-weight: 800;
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

.side-copy {
  position: relative;
  max-width: 380px;
}

.side-eyebrow {
  display: inline-block;
  font-size: 0.72rem;
  font-weight: 700;
  text-transform: uppercase;
  letter-spacing: 0.08em;
  color: var(--accent-light);
  margin-bottom: 12px;
}

.side-copy h1 {
  margin: 0;
  font-size: clamp(1.45rem, 2.2vw, 1.85rem);
  line-height: 1.22;
  letter-spacing: -0.025em;
  color: var(--text);
}

.side-copy p {
  margin: 12px 0 0;
  color: var(--text-muted);
  font-size: 0.88rem;
  line-height: 1.6;
}

.side-points {
  list-style: none;
  margin: 22px 0 0;
  padding: 0;
  display: flex;
  flex-direction: column;
  gap: 11px;
}

.side-points li {
  display: flex;
  align-items: center;
  gap: 10px;
  font-size: 0.84rem;
  font-weight: 500;
  color: var(--text-secondary);
}

.point-icon {
  width: 28px;
  height: 28px;
  border-radius: 8px;
  background: var(--accent-soft);
  border: 1px solid var(--accent-border);
  color: var(--accent-light);
  display: inline-flex;
  align-items: center;
  justify-content: center;
  flex-shrink: 0;
}

.aside-footer {
  position: relative;
  margin: 0;
  font-size: 0.76rem;
  color: var(--text-subtle);
}

/* Right Panel */
.auth-main {
  position: relative;
  overflow: hidden;
  display: flex;
  flex-direction: column;
  padding: 22px 32px;
  background: var(--bg);
}

.auth-bg-orb {
  position: absolute;
  top: -160px;
  right: -120px;
  width: 440px;
  height: 440px;
  border-radius: 50%;
  background: radial-gradient(circle, var(--orb-color) 0%, transparent 70%);
  filter: blur(60px);
  pointer-events: none;
}

.auth-topbar {
  position: relative;
  display: flex;
  align-items: center;
  justify-content: flex-end;
  gap: 12px;
}

.mobile-brand {
  display: none;
  align-items: center;
  gap: 8px;
  font-family: var(--font-heading);
  font-weight: 800;
  font-size: 1rem;
  color: var(--text);
  text-decoration: none;
}

.topbar-controls {
  display: inline-flex;
  align-items: center;
  gap: 10px;
}

.back-link {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  font-size: 0.82rem;
  font-weight: 600;
  color: var(--text-muted);
  text-decoration: none;
  padding: 6px 11px;
  border-radius: 8px;
  border: 1px solid transparent;
  transition: background-color 150ms ease, border-color 150ms ease, color 150ms ease;
}

.back-link:hover {
  background: var(--surface-hover);
  border-color: var(--border-strong);
  color: var(--text);
}

.auth-card-wrap {
  position: relative;
  flex: 1;
  display: flex;
  align-items: center;
  justify-content: center;
  padding: 24px 0;
}

.auth-card {
  width: 100%;
  max-width: 416px;
  padding: 26px 28px;
  background: var(--surface);
  border: 1px solid var(--border);
  border-radius: 14px;
  box-shadow: var(--card-shadow);
  animation: fadeUp 340ms cubic-bezier(0.22, 1, 0.36, 1) both;
}

@keyframes fadeUp {
  from {
    opacity: 0;
    transform: translateY(10px);
  }
  to {
    opacity: 1;
    transform: translateY(0);
  }
}

.mode-tabs {
  display: grid;
  grid-template-columns: 1fr 1fr;
  gap: 4px;
  padding: 4px;
  border-radius: 9px;
  background: var(--surface-inset);
  border: 1px solid var(--border);
  margin-bottom: 20px;
}

.mode-tabs button {
  min-height: 36px;
  border: none;
  border-radius: 6px;
  background: transparent;
  font-size: 0.84rem;
  font-weight: 700;
  color: var(--text-muted);
  transition: background-color 150ms ease, color 150ms ease;
}

.mode-tabs button:hover:not(.active) {
  color: var(--text);
}

.mode-tabs button.active {
  background: var(--primary);
  color: var(--primary-contrast);
}

.auth-heading h2 {
  margin: 0;
  font-size: 1.32rem;
  font-weight: 800;
  letter-spacing: -0.02em;
}

.lead {
  margin: 5px 0 18px;
  font-size: 0.85rem;
  color: var(--text-muted);
  line-height: 1.5;
}

.alert {
  margin-bottom: 14px;
  padding: 10px 12px;
  border-radius: var(--radius-sm);
  border: 1px solid color-mix(in srgb, var(--status-danger) 40%, transparent);
  color: var(--status-danger);
  background: color-mix(in srgb, var(--status-danger) 10%, transparent);
  font-size: 0.84rem;
  font-weight: 600;
}

.google-btn {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  gap: 10px;
  width: 100%;
  min-height: 44px;
  padding: 0 14px;
  border-radius: 9px;
  border: 1px solid var(--border);
  background: var(--surface-inset);
  color: var(--text);
  font: inherit;
  font-size: 0.88rem;
  font-weight: 700;
  cursor: pointer;
  transition: background-color 150ms ease, border-color 150ms ease, transform 150ms ease;
}

.google-btn:hover:not(:disabled) {
  background: var(--surface);
  border-color: var(--accent-border);
  transform: translateY(-1px);
}

.google-btn:disabled {
  opacity: 0.65;
  cursor: wait;
}

.google-btn:focus-visible {
  outline: none;
  border-color: var(--accent-bright);
  box-shadow: 0 0 0 3px rgba(37, 99, 235, 0.2);
}

.google-icon {
  width: 18px;
  height: 18px;
  flex-shrink: 0;
}

.divider {
  display: flex;
  align-items: center;
  gap: 10px;
  margin: 14px 0;
  font-size: 0.76rem;
  font-weight: 600;
  color: var(--text-muted);
}

.divider::before,
.divider::after {
  content: '';
  flex: 1;
  height: 1px;
  background: var(--border);
}

.form {
  display: flex;
  flex-direction: column;
  gap: 13px;
}

.field {
  display: flex;
  flex-direction: column;
  gap: 5px;
  font-size: 0.8rem;
  font-weight: 600;
  color: var(--text-secondary);
}

.field input {
  min-height: 42px;
  padding: 0 12px;
  border-radius: var(--radius-sm);
  border: 1px solid var(--border);
  background: var(--surface-inset);
  color: var(--text);
  font: inherit;
  font-size: 0.88rem;
  font-weight: 500;
  transition: border-color 150ms ease, box-shadow 150ms ease, background-color 150ms ease;
}

.field input:focus {
  outline: none;
  border-color: var(--accent-bright);
  background: var(--surface);
  box-shadow: 0 0 0 3px rgba(37, 99, 235, 0.2);
}

.submit-btn {
  margin-top: 6px;
  min-height: 44px;
  border: 1px solid var(--primary-border);
  border-radius: 9px;
  background: var(--primary);
  color: var(--primary-contrast);
  font-weight: 700;
  font-size: 0.9rem;
  box-shadow: 0 8px 20px -10px rgba(37, 99, 235, 0.65);
  transition: background-color 150ms ease, transform 150ms ease;
}

.submit-btn:hover:not(:disabled) {
  background: var(--primary-hover);
  transform: translateY(-1px);
}

.submit-btn:disabled {
  opacity: 0.6;
  cursor: wait;
}

.auth-legal {
  margin: 16px 0 0;
  text-align: center;
  font-size: 0.78rem;
  line-height: 1.5;
  color: var(--text-muted);
}

.auth-legal a {
  color: var(--accent);
  font-weight: 600;
  text-decoration: underline;
  text-underline-offset: 2px;
}

.auth-legal a:hover {
  color: var(--accent-hover);
}

@media (max-width: 920px) {
  .auth-page {
    grid-template-columns: 1fr;
  }

  .auth-side {
    display: none;
  }

  .auth-topbar {
    justify-content: space-between;
  }

  .mobile-brand {
    display: inline-flex;
  }

  .auth-main {
    padding: 16px 18px 24px;
  }
}

@media (max-width: 480px) {
  .auth-card {
    padding: 22px 18px;
  }

  .back-link span {
    display: none;
  }
}
</style>
