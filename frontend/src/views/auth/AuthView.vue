<script setup lang="ts">
import { ref, watch } from 'vue'
import { RouterLink, useRoute, useRouter } from 'vue-router'
import { api, ApiError } from '../../lib/api'
import { setCurrentUser } from '../../lib/auth'
import { alertError, toastSuccess } from '../../lib/alert'
import { APP_NAME } from '../../lib/brand'
import BrandMark from '../../components/BrandMark.vue'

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
    <aside class="auth-side" aria-hidden="false">
      <RouterLink to="/" class="side-brand"><BrandMark :size="28" /><span>{{ APP_NAME }}</span></RouterLink>

      <div class="side-copy">
        <span class="side-eyebrow">CAT SKD CPNS · 100% GRATIS</span>
        <h1>Belajar lebih tenang dengan ruang latihan yang rapi.</h1>
        <p>
          Simulasi TWK, TIU, dan TKP terintegrasi dengan timer server, riwayat belajar, dan
          papan peringkat adu skor.
        </p>

        <ul class="side-list">
          <li>Auto-save tiap jawaban secara otomatis</li>
          <li>Pembahasan lengkap setelah sesi selesai</li>
          <li>Akses peran superadmin &amp; user terpisah</li>
        </ul>
      </div>

      <RouterLink to="/" class="back-home">← Kembali ke beranda</RouterLink>
    </aside>

    <section class="auth-main">
      <div class="mobile-top">
        <RouterLink to="/" class="side-brand"><BrandMark :size="28" /><span>{{ APP_NAME }}</span></RouterLink>
        <RouterLink to="/" class="back-home-sm">← Beranda</RouterLink>
      </div>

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

        <h2>{{ mode === 'register' ? 'Buat akun baru' : 'Selamat datang kembali' }}</h2>
        <p class="lead">
          {{
            mode === 'register'
              ? 'Daftar gratis untuk masuk ke dashboard latihan dan adu skor.'
              : 'Masukkan email dan kata sandi untuk melanjutkan ke dashboard.'
          }}
        </p>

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
    </section>
  </div>
</template>

<style scoped>
.auth-page {
  min-height: 100vh;
  display: grid;
  grid-template-columns: 1fr 1.05fr;
  background: var(--bg);
}

.auth-side {
  display: flex;
  flex-direction: column;
  justify-content: space-between;
  padding: 40px 48px;
  background: var(--surface);
  border-right: 1px solid var(--border);
}

.side-brand {
  display: inline-flex;
  align-items: center;
  gap: 9px;
  font-family: var(--font-heading);
  font-size: 1.05rem;
  font-weight: 800;
  letter-spacing: -0.025em;
  color: var(--text);
  text-decoration: none;
  width: fit-content;
}

.side-copy {
  max-width: 440px;
}

.side-eyebrow {
  display: inline-block;
  padding: 4px 10px;
  border-radius: var(--radius-pill);
  background: var(--accent-soft);
  color: var(--accent);
  font-size: 0.74rem;
  font-weight: 700;
  letter-spacing: 0.05em;
  margin-bottom: 16px;
}

.side-copy h1 {
  margin: 0;
  font-size: clamp(1.65rem, 2.8vw, 2.2rem);
  line-height: 1.2;
  letter-spacing: -0.025em;
}

.side-copy p {
  margin: 14px 0 0;
  color: var(--text-muted);
  font-size: 0.96rem;
  line-height: 1.65;
}

.side-list {
  margin: 24px 0 0;
  padding-left: 18px;
  display: flex;
  flex-direction: column;
  gap: 8px;
  font-size: 0.9rem;
  color: var(--text-muted);
}

.back-home,
.back-home-sm {
  font-size: 0.875rem;
  font-weight: 500;
  color: var(--text-muted);
  text-decoration: none;
  width: fit-content;
}

.back-home:hover,
.back-home-sm:hover {
  color: var(--text);
}

.auth-main {
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  padding: 36px 24px;
}

.mobile-top {
  display: none;
}

.auth-card {
  width: 100%;
  max-width: 430px;
  padding: 30px;
  background: var(--surface);
  border: 1px solid var(--border);
  border-radius: 16px;
  animation: fadeUp 420ms cubic-bezier(0.22, 1, 0.36, 1) both;
}

@keyframes fadeUp {
  from {
    opacity: 0;
    transform: translateY(12px);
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
  border-radius: var(--radius-sm);
  background: var(--surface-muted);
  margin-bottom: 22px;
}

.mode-tabs button {
  min-height: 38px;
  border: none;
  border-radius: 6px;
  background: transparent;
  font-size: 0.875rem;
  font-weight: 600;
  color: var(--text-muted);
  transition: background-color 150ms ease, color 150ms ease;
}

.mode-tabs button.active {
  background: var(--surface);
  color: var(--text);
}

h2 {
  margin: 0;
  font-size: 1.35rem;
  font-weight: 700;
  letter-spacing: -0.02em;
}

.lead {
  margin: 6px 0 20px;
  font-size: 0.9rem;
  color: var(--text-muted);
}

.alert {
  margin-bottom: 16px;
  padding: 10px 12px;
  border-radius: var(--radius-sm);
  border: 1px solid var(--status-danger);
  color: var(--status-danger);
  background: color-mix(in srgb, var(--status-danger) 8%, transparent);
  font-size: 0.875rem;
}

.form {
  display: flex;
  flex-direction: column;
  gap: 14px;
}

.field {
  display: flex;
  flex-direction: column;
  gap: 6px;
  font-size: 0.85rem;
  font-weight: 500;
}

.field input {
  min-height: 44px;
  padding: 0 12px;
  border-radius: var(--radius-sm);
  border: 1px solid var(--border);
  background: var(--bg);
  color: var(--text);
  font: inherit;
  transition: border-color 150ms ease;
}

.field input:focus {
  outline: 2px solid var(--accent);
  outline-offset: 1px;
  border-color: var(--accent);
}

.submit-btn {
  margin-top: 8px;
  min-height: 46px;
  border: none;
  border-radius: var(--radius-sm);
  background: var(--accent);
  color: #ffffff;
  font-weight: 600;
  font-size: 0.94rem;
  transition: opacity 150ms ease, transform 150ms ease;
}

[data-theme='dark'] .submit-btn {
  color: #0b1120;
}

.submit-btn:hover:not(:disabled) {
  opacity: 0.93;
  transform: translateY(-1px);
}

.submit-btn:disabled {
  opacity: 0.6;
  cursor: wait;
}

@media (max-width: 860px) {
  .auth-page {
    grid-template-columns: 1fr;
  }

  .auth-side {
    display: none;
  }

  .auth-main {
    justify-content: flex-start;
    padding-top: 24px;
  }

  .mobile-top {
    width: 100%;
    max-width: 430px;
    display: flex;
    align-items: center;
    justify-content: space-between;
    margin-bottom: 24px;
  }
}
</style>
