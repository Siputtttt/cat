<script setup lang="ts">
import { ref, watch } from 'vue'
import { RouterLink, useRoute, useRouter } from 'vue-router'
import { api, ApiError } from '../lib/api'
import { setCurrentUser } from '../lib/auth'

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

async function handleSubmit() {
  errorMsg.value = ''
  loading.value = true
  try {
    const res =
      mode.value === 'register'
        ? await api.register({ name: name.value, email: email.value, password: password.value })
        : await api.login({ email: email.value, password: password.value })
    setCurrentUser(res.user)
    router.push(safeNextPath())
  } catch (err) {
    errorMsg.value = err instanceof ApiError ? err.message : 'Gagal terhubung ke server.'
  } finally {
    loading.value = false
  }
}
</script>

<template>
  <section class="auth-wrap">
    <div class="auth-card">
      <h1>{{ mode === 'register' ? 'Buat akun gratis' : 'Masuk ke tes-casn' }}</h1>
      <p class="lead">
        {{
          mode === 'register'
            ? 'Simpan riwayat latihanmu dan ikut papan peringkat adu skor.'
            : 'Lanjutkan latihan tryout SKD dan pantau progres belajarmu.'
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
                ? 'Daftar Sekarang'
                : 'Masuk'
          }}
        </button>
      </form>

      <p class="switch">
        <template v-if="mode === 'register'">
          Sudah punya akun? <RouterLink to="/login">Masuk di sini</RouterLink>
        </template>
        <template v-else>
          Belum punya akun? <RouterLink to="/register">Daftar gratis</RouterLink>
        </template>
      </p>
    </div>
  </section>
</template>

<style scoped>
.auth-wrap {
  display: flex;
  justify-content: center;
  padding: 56px 0 80px;
}

.auth-card {
  width: 100%;
  max-width: 420px;
  padding: 28px;
  background: var(--surface);
  border: 1px solid var(--border);
  border-radius: var(--radius-md);
}

h1 {
  margin: 0;
  font-size: 1.4rem;
  font-weight: 700;
  letter-spacing: -0.02em;
}

.lead {
  margin: 6px 0 20px;
  font-size: 0.925rem;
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
  font-size: 0.875rem;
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
}

.field input:focus {
  outline: 2px solid var(--accent);
  outline-offset: 1px;
  border-color: var(--accent);
}

.submit-btn {
  margin-top: 6px;
  min-height: 44px;
  border: none;
  border-radius: var(--radius-sm);
  background: var(--accent);
  color: #ffffff;
  font-weight: 600;
  font-size: 0.95rem;
  transition: opacity 150ms ease;
}

[data-theme='dark'] .submit-btn {
  color: #0b1120;
}

.submit-btn:disabled {
  opacity: 0.6;
  cursor: wait;
}

.switch {
  margin: 18px 0 0;
  text-align: center;
  font-size: 0.875rem;
  color: var(--text-muted);
}

.switch a {
  color: var(--accent);
  font-weight: 600;
  text-decoration: none;
}

.switch a:hover {
  text-decoration: underline;
}
</style>
