<script setup lang="ts">
import { ref, watch } from 'vue'
import { RouterLink, useRoute, useRouter } from 'vue-router'
import { ArrowLeft, BookOpen, CheckCircle2, ShieldCheck } from '@lucide/vue'
import { api, ApiError } from '../../lib/api'
import { setCurrentUser } from '../../lib/auth'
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
const errorMsg = ref('')

watch(
  () => props.initialMode,
  (val) => {
    mode.value = val
    errorMsg.value = ''
  },
)

function safeNextPath(): string {
  const next = typeof route.query.next === 'string' ? route.query.next : ''
  if (next.startsWith('/') && !next.startsWith('//')) return next
  return '/dashboard'
}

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
