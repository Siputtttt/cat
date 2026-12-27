<script setup lang="ts">
import { computed, onMounted, reactive, ref } from 'vue'
import { Info, RefreshCw, RotateCcw, Save } from '@lucide/vue'
import { api, ApiError, type QuestionPackage, type SKDConfig, type UpdateSKDConfigPayload } from '../../../lib/api'
import { alertError, confirmAction, toastInfo, toastSuccess } from '../../../lib/alert'

type SubtestCode = 'TWK' | 'TIU' | 'TKP'

const MAX_SCORE_PER_ITEM = 5
const MIN_DURATION = 10
const MAX_DURATION = 300
const MIN_COUNT = 1
const MAX_COUNT = 200
const MIN_FORMATION_LEN = 2
const MAX_FORMATION_LEN = 64

const DEFAULT_BKN_CONFIG: UpdateSKDConfigPayload = {
  formation: 'Umum',
  duration_minutes: 100,
  twk_count: 30,
  twk_pg: 65,
  tiu_count: 35,
  tiu_pg: 80,
  tkp_count: 45,
  tkp_pg: 166,
  active_package_id: null,
}

const SUBTEST_META: Record<SubtestCode, { name: string; scoringRule: string }> = {
  TWK: { name: 'Tes Wawasan Kebangsaan', scoringRule: 'Benar +5, Salah/Kosong 0' },
  TIU: { name: 'Tes Intelegensia Umum', scoringRule: 'Benar +5, Salah/Kosong 0' },
  TKP: { name: 'Tes Karakteristik Pribadi', scoringRule: 'Skala 1–5, Kosong 0' },
}

const savedConfig = ref<SKDConfig | null>(null)
const approvedPackages = ref<QuestionPackage[]>([])
const loading = ref(true)
const refreshing = ref(false)
const saving = ref(false)
const loadError = ref('')

const form = reactive<UpdateSKDConfigPayload>({ ...DEFAULT_BKN_CONFIG })

const dateTimeFmt = new Intl.DateTimeFormat('id-ID', {
  timeZone: 'Asia/Jakarta',
  day: '2-digit',
  month: 'short',
  year: 'numeric',
  hour: '2-digit',
  minute: '2-digit',
})

function extractPayload(cfg: SKDConfig): UpdateSKDConfigPayload {
  const byCode = new Map(cfg.subtests.map((s) => [s.code, s]))
  const twk = byCode.get('TWK')
  const tiu = byCode.get('TIU')
  const tkp = byCode.get('TKP')
  return {
    formation: cfg.formation,
    duration_minutes: cfg.duration_minutes,
    twk_count: twk?.question_count ?? DEFAULT_BKN_CONFIG.twk_count,
    twk_pg: twk?.passing_grade ?? DEFAULT_BKN_CONFIG.twk_pg,
    tiu_count: tiu?.question_count ?? DEFAULT_BKN_CONFIG.tiu_count,
    tiu_pg: tiu?.passing_grade ?? DEFAULT_BKN_CONFIG.tiu_pg,
    tkp_count: tkp?.question_count ?? DEFAULT_BKN_CONFIG.tkp_count,
    tkp_pg: tkp?.passing_grade ?? DEFAULT_BKN_CONFIG.tkp_pg,
    active_package_id: cfg.active_package_id ?? null,
  }
}

function applyConfigToForm(cfg: SKDConfig) {
  Object.assign(form, extractPayload(cfg))
}

async function fetchConfig(isRefresh = false) {
  if (isRefresh) {
    refreshing.value = true
  } else {
    loading.value = true
  }
  loadError.value = ''
  try {
    const [cfg, pkgRes] = await Promise.all([
      api.adminGetSKDConfig(),
      api.adminListPackages({ is_active: '1', limit: 'all' }),
    ])
    savedConfig.value = cfg
    approvedPackages.value = pkgRes.packages
    applyConfigToForm(cfg)
    if (isRefresh) {
      toastSuccess('Pengaturan dimuat ulang', 'Data konfigurasi SKD terbaru berhasil diambil.')
    }
  } catch (err) {
    loadError.value = err instanceof ApiError ? err.message : 'Gagal memuat konfigurasi SKD.'
    if (isRefresh) {
      alertError('Gagal Memuat Pengaturan', loadError.value)
    }
  } finally {
    loading.value = false
    refreshing.value = false
  }
}

function toInt(val: number): number {
  return Number.isFinite(val) ? Math.trunc(val) : 0
}

const subtestRows = computed(() => {
  const twkMax = Math.max(0, toInt(form.twk_count)) * MAX_SCORE_PER_ITEM
  const tiuMax = Math.max(0, toInt(form.tiu_count)) * MAX_SCORE_PER_ITEM
  const tkpMax = Math.max(0, toInt(form.tkp_count)) * MAX_SCORE_PER_ITEM
  return [
    {
      code: 'TWK' as SubtestCode,
      ...SUBTEST_META.TWK,
      count: toInt(form.twk_count),
      pg: toInt(form.twk_pg),
      maxScore: twkMax,
    },
    {
      code: 'TIU' as SubtestCode,
      ...SUBTEST_META.TIU,
      count: toInt(form.tiu_count),
      pg: toInt(form.tiu_pg),
      maxScore: tiuMax,
    },
    {
      code: 'TKP' as SubtestCode,
      ...SUBTEST_META.TKP,
      count: toInt(form.tkp_count),
      pg: toInt(form.tkp_pg),
      maxScore: tkpMax,
    },
  ]
})

const totalQuestions = computed(() => subtestRows.value.reduce((acc, s) => acc + Math.max(0, s.count), 0))
const totalMaxScore = computed(() => totalQuestions.value * MAX_SCORE_PER_ITEM)
const totalPassingGrade = computed(() => subtestRows.value.reduce((acc, s) => acc + Math.max(0, s.pg), 0))

const fieldErrors = computed(() => {
  const errors: Record<string, string> = {}
  const formation = form.formation.trim()
  if (formation.length < MIN_FORMATION_LEN || formation.length > MAX_FORMATION_LEN) {
    errors.formation = `Harus terdiri dari ${MIN_FORMATION_LEN}–${MAX_FORMATION_LEN} karakter.`
  }
  const duration = form.duration_minutes
  if (!Number.isInteger(duration) || duration < MIN_DURATION || duration > MAX_DURATION) {
    errors.duration_minutes = `Harus bilangan bulat ${MIN_DURATION}–${MAX_DURATION} menit.`
  }

  for (const row of subtestRows.value) {
    const countVal = row.code === 'TWK' ? form.twk_count : row.code === 'TIU' ? form.tiu_count : form.tkp_count
    const pgVal = row.code === 'TWK' ? form.twk_pg : row.code === 'TIU' ? form.tiu_pg : form.tkp_pg
    if (!Number.isInteger(countVal) || countVal < MIN_COUNT || countVal > MAX_COUNT) {
      errors[`${row.code}_count`] = `Antara ${MIN_COUNT}–${MAX_COUNT} soal.`
    }
    const maxScore = Math.max(0, row.count) * MAX_SCORE_PER_ITEM
    if (!Number.isInteger(pgVal) || pgVal < 0 || pgVal > maxScore) {
      errors[`${row.code}_pg`] = `Antara 0–${maxScore} poin.`
    }
  }
  return errors
})

const hasErrors = computed(() => Object.keys(fieldErrors.value).length > 0)

const isDirty = computed(() => {
  if (!savedConfig.value) return false
  const baseline = extractPayload(savedConfig.value)
  return (
    form.formation.trim() !== baseline.formation.trim() ||
    form.duration_minutes !== baseline.duration_minutes ||
    form.twk_count !== baseline.twk_count ||
    form.twk_pg !== baseline.twk_pg ||
    form.tiu_count !== baseline.tiu_count ||
    form.tiu_pg !== baseline.tiu_pg ||
    form.tkp_count !== baseline.tkp_count ||
    form.tkp_pg !== baseline.tkp_pg ||
    (form.active_package_id ?? null) !== (baseline.active_package_id ?? null)
  )
})

const selectedPackage = computed(() => {
  if (!form.active_package_id) return null
  return approvedPackages.value.find((p) => p.id === form.active_package_id) ?? null
})

const selectedPackageMismatch = computed(() => {
  const pkg = selectedPackage.value
  if (!pkg) return false
  return (
    pkg.twk_count !== toInt(form.twk_count) ||
    pkg.tiu_count !== toInt(form.tiu_count) ||
    pkg.tkp_count !== toInt(form.tkp_count)
  )
})

const questionCountsChanged = computed(() => {
  if (!savedConfig.value) return false
  const baseline = extractPayload(savedConfig.value)
  return (
    form.twk_count !== baseline.twk_count ||
    form.tiu_count !== baseline.tiu_count ||
    form.tkp_count !== baseline.tkp_count
  )
})

const isAlreadyDefaultBKN = computed(
  () =>
    form.formation.trim() === DEFAULT_BKN_CONFIG.formation &&
    form.duration_minutes === DEFAULT_BKN_CONFIG.duration_minutes &&
    form.twk_count === DEFAULT_BKN_CONFIG.twk_count &&
    form.twk_pg === DEFAULT_BKN_CONFIG.twk_pg &&
    form.tiu_count === DEFAULT_BKN_CONFIG.tiu_count &&
    form.tiu_pg === DEFAULT_BKN_CONFIG.tiu_pg &&
    form.tkp_count === DEFAULT_BKN_CONFIG.tkp_count &&
    form.tkp_pg === DEFAULT_BKN_CONFIG.tkp_pg,
)

const lastUpdatedLabel = computed(() => {
  const iso = savedConfig.value?.updated_at
  if (!iso) return 'Belum tercatat'
  const d = new Date(iso)
  if (Number.isNaN(d.getTime())) return 'Belum tercatat'
  return `${dateTimeFmt.format(d)} WIB`
})

function pgPercent(pg: number, maxScore: number): string {
  if (maxScore <= 0 || pg < 0) return '0%'
  return `${Math.round((pg / maxScore) * 100)}%`
}

function getCount(code: SubtestCode): number {
  if (code === 'TWK') return form.twk_count
  if (code === 'TIU') return form.tiu_count
  return form.tkp_count
}

function setCount(code: SubtestCode, value: number) {
  if (code === 'TWK') form.twk_count = value
  else if (code === 'TIU') form.tiu_count = value
  else form.tkp_count = value
}

function getPG(code: SubtestCode): number {
  if (code === 'TWK') return form.twk_pg
  if (code === 'TIU') return form.tiu_pg
  return form.tkp_pg
}

function setPG(code: SubtestCode, value: number) {
  if (code === 'TWK') form.twk_pg = value
  else if (code === 'TIU') form.tiu_pg = value
  else form.tkp_pg = value
}

function resetToSaved() {
  if (!savedConfig.value) return
  applyConfigToForm(savedConfig.value)
}

function applyDefaultBKN() {
  Object.assign(form, {
    ...DEFAULT_BKN_CONFIG,
    active_package_id: form.active_package_id ?? null,
  })
  toastInfo('Default BKN diterapkan ke formulir', 'Paket tryout aktif tetap dipertahankan. Klik Simpan Pengaturan untuk menyimpan.')
}

async function handleSave() {
  if (hasErrors.value || !isDirty.value || saving.value) return

  if (questionCountsChanged.value) {
    const ok = await confirmAction({
      title: 'Ubah komposisi jumlah soal?',
      text: `Jumlah soal SKD akan berubah menjadi TWK ${form.twk_count}, TIU ${form.tiu_count}, dan TKP ${form.tkp_count} (total ${totalQuestions.value} soal). Validasi kuota paket Bank Soal baru akan langsung mengikuti angka ini.`,
      confirmText: 'Ya, Simpan',
      cancelText: 'Batal',
      icon: 'warning',
    })
    if (!ok) return
  }

  saving.value = true
  try {
    const payload: UpdateSKDConfigPayload = {
      formation: form.formation.trim(),
      duration_minutes: form.duration_minutes,
      twk_count: form.twk_count,
      twk_pg: form.twk_pg,
      tiu_count: form.tiu_count,
      tiu_pg: form.tiu_pg,
      tkp_count: form.tkp_count,
      tkp_pg: form.tkp_pg,
      active_package_id: form.active_package_id || null,
    }
    const updated = await api.adminUpdateSKDConfig(payload)
    savedConfig.value = updated
    applyConfigToForm(updated)
    toastSuccess('Pengaturan SKD disimpan', 'Sesi tryout baru akan menggunakan konfigurasi ini.')
  } catch (err) {
    const msg = err instanceof ApiError ? err.message : 'Gagal menyimpan konfigurasi SKD.'
    alertError('Gagal Menyimpan Pengaturan', msg)
  } finally {
    saving.value = false
  }
}

onMounted(() => {
  fetchConfig()
})
</script>

<template>
  <section class="settings-page">
    <header class="page-header">
      <div class="header-copy">
        <h2>Pengaturan SKD</h2>
        <p>Atur formasi, durasi ujian, jumlah soal, dan passing grade untuk seluruh tryout SKD baru.</p>
      </div>

      <div class="header-actions">
        <button
          type="button"
          class="secondary-btn"
          :disabled="loading || refreshing || saving || isAlreadyDefaultBKN"
          @click="applyDefaultBKN"
        >
          <RotateCcw :size="15" :stroke-width="1.9" aria-hidden="true" />
          <span>Default BKN</span>
        </button>
        <button
          type="button"
          class="secondary-btn"
          :disabled="loading || refreshing || saving"
          @click="fetchConfig(true)"
        >
          <RefreshCw :size="15" :stroke-width="1.9" :class="{ spinning: refreshing }" aria-hidden="true" />
          <span>{{ refreshing ? 'Memuat...' : 'Muat Ulang' }}</span>
        </button>
      </div>
    </header>

    <div v-if="loading" class="state-box" role="status">
      Memuat konfigurasi SKD...
    </div>

    <div v-else-if="loadError" class="state-box state-error" role="alert">
      <p>{{ loadError }}</p>
      <button type="button" class="secondary-btn" @click="fetchConfig()">Coba Lagi</button>
    </div>

    <form v-else class="settings-form" novalidate @submit.prevent="handleSave">
      <!-- Live summary strip -->
      <div class="summary-strip" aria-label="Ringkasan konfigurasi aktif di formulir">
        <div class="summary-item">
          <span class="summary-label">Total Soal</span>
          <strong class="summary-value tabular">{{ totalQuestions }}</strong>
          <span class="summary-hint">TWK + TIU + TKP</span>
        </div>
        <div class="summary-item">
          <span class="summary-label">Durasi Ujian</span>
          <strong class="summary-value tabular">{{ toInt(form.duration_minutes) }} <small>menit</small></strong>
          <span class="summary-hint">Server timer</span>
        </div>
        <div class="summary-item">
          <span class="summary-label">Skor Maksimal</span>
          <strong class="summary-value tabular">{{ totalMaxScore }}</strong>
          <span class="summary-hint">5 poin per soal</span>
        </div>
        <div class="summary-item">
          <span class="summary-label">Total Passing Grade</span>
          <strong class="summary-value tabular">{{ totalPassingGrade }}</strong>
          <span class="summary-hint tabular">{{ pgPercent(totalPassingGrade, totalMaxScore) }} dari skor maks.</span>
        </div>
      </div>

      <!-- Main configuration surface -->
      <div class="panel">
        <div class="panel-section" data-tour="settings-profile">
          <div class="section-head">
            <h3>Profil &amp; Durasi Ujian</h3>
            <p>Label formasi tampil di halaman beranda dan durasi menjadi batas waktu sesi tryout SKD penuh.</p>
          </div>

          <div class="profile-grid">
            <label class="field">
              <span class="field-label">Nama Formasi</span>
              <input
                v-model="form.formation"
                type="text"
                maxlength="64"
                placeholder="Contoh: Umum"
                :aria-invalid="Boolean(fieldErrors.formation)"
              />
              <span v-if="fieldErrors.formation" class="field-error">{{ fieldErrors.formation }}</span>
            </label>

            <label class="field">
              <span class="field-label">Durasi Ujian (menit)</span>
              <input
                v-model.number="form.duration_minutes"
                type="number"
                inputmode="numeric"
                :min="MIN_DURATION"
                :max="MAX_DURATION"
                step="1"
                class="tabular"
                :aria-invalid="Boolean(fieldErrors.duration_minutes)"
              />
              <span v-if="fieldErrors.duration_minutes" class="field-error">{{ fieldErrors.duration_minutes }}</span>
              <span v-else class="field-hint">Rentang {{ MIN_DURATION }}–{{ MAX_DURATION }} menit (standar BKN: 100).</span>
            </label>
          </div>
        </div>

        <div class="divider"></div>

        <div class="panel-section">
          <div class="section-head">
            <h3>Paket Tryout SKD Aktif</h3>
            <p>Pilih satu paket Bank Soal berstatus <strong>Aktif</strong> agar seluruh peserta Tryout SKD mengerjakan soal yang sama persis dan skornya terpisah rapi di halaman Adu Skor.</p>
          </div>

          <label class="field">
            <span class="field-label">Sumber Soal Tryout SKD</span>
            <select
              :value="form.active_package_id ?? ''"
              @change="form.active_package_id = ($event.target as HTMLSelectElement).value || null"
            >
              <option value="">Acak dari bank soal aktif (Default)</option>
              <option v-for="pkg in approvedPackages" :key="pkg.id" :value="pkg.id">
                {{ pkg.title }} ({{ pkg.total_questions }} soal — TWK {{ pkg.twk_count }} · TIU {{ pkg.tiu_count }} · TKP {{ pkg.tkp_count }})
              </option>
            </select>
            <span v-if="approvedPackages.length === 0" class="field-hint">
              Belum ada paket berstatus Aktif. Buat dan setujui paket di menu Bank Soal untuk menggunakannya.
            </span>
            <span v-else-if="selectedPackage && selectedPackageMismatch" class="field-warning">
              Komposisi paket ini (TWK {{ selectedPackage.twk_count }} · TIU {{ selectedPackage.tiu_count }} · TKP {{ selectedPackage.tkp_count }}) berbeda dari target SKD di bawah. Passing grade akan diskalakan otomatis jika total soal lebih kecil.
            </span>
            <span v-else-if="selectedPackage" class="field-hint">
              Semua sesi Tryout SKD baru akan memakai paket <strong>{{ selectedPackage.title }}</strong>. Paket ini juga dikunci agar tidak terhapus atau dinonaktifkan selama masih aktif.
            </span>
            <span v-else class="field-hint">
              Saat tidak memilih paket, Tryout SKD akan mengambil soal acak dari seluruh soal aktif.
            </span>
          </label>
        </div>

        <div class="divider"></div>

        <div class="panel-section" data-tour="settings-subtests">
          <div class="section-head">
            <h3>Komposisi Soal &amp; Passing Grade</h3>
            <p>Peserta dinyatakan lulus SKD hanya jika ketiga subtes mencapai atau melampaui ambang batasnya.</p>
          </div>

          <div class="subtest-list">
            <div v-for="sub in subtestRows" :key="sub.code" class="subtest-row">
              <div class="subtest-info">
                <div class="subtest-title-line">
                  <span class="subtest-code">{{ sub.code }}</span>
                  <span class="subtest-name">{{ sub.name }}</span>
                </div>
                <span class="subtest-rule">{{ sub.scoringRule }} · Skor maks. <strong class="tabular">{{ sub.maxScore }}</strong></span>
              </div>

              <div class="subtest-inputs">
                <label class="field">
                  <span class="field-label">Jumlah Soal</span>
                  <input
                    :value="getCount(sub.code)"
                    type="number"
                    inputmode="numeric"
                    :min="MIN_COUNT"
                    :max="MAX_COUNT"
                    step="1"
                    class="tabular"
                    :aria-invalid="Boolean(fieldErrors[`${sub.code}_count`])"
                    @input="setCount(sub.code, ($event.target as HTMLInputElement).valueAsNumber)"
                  />
                  <span v-if="fieldErrors[`${sub.code}_count`]" class="field-error">
                    {{ fieldErrors[`${sub.code}_count`] }}
                  </span>
                </label>

                <label class="field">
                  <span class="field-label">
                    Passing Grade
                    <span class="label-meta tabular">{{ pgPercent(sub.pg, sub.maxScore) }}</span>
                  </span>
                  <input
                    :value="getPG(sub.code)"
                    type="number"
                    inputmode="numeric"
                    min="0"
                    :max="sub.maxScore"
                    step="1"
                    class="tabular"
                    :aria-invalid="Boolean(fieldErrors[`${sub.code}_pg`])"
                    @input="setPG(sub.code, ($event.target as HTMLInputElement).valueAsNumber)"
                  />
                  <span v-if="fieldErrors[`${sub.code}_pg`]" class="field-error">
                    {{ fieldErrors[`${sub.code}_pg`] }}
                  </span>
                </label>
              </div>
            </div>
          </div>
        </div>
      </div>

      <div class="note-box">
        <Info :size="16" :stroke-width="1.9" aria-hidden="true" />
        <p>
          Perubahan hanya berlaku untuk <strong>sesi tryout baru</strong>—riwayat ujian lama tetap aman karena
          menyimpan snapshot nilai ambang batas dan durasinya sendiri. Kuota paket di menu <strong>Bank Soal</strong>
          juga otomatis mengikuti jumlah soal di atas.
        </p>
      </div>

      <footer class="form-footer">
        <p class="footer-status" :class="{ dirty: isDirty }">
          <template v-if="isDirty">Ada perubahan yang belum disimpan.</template>
          <template v-else>Terakhir diperbarui: {{ lastUpdatedLabel }}</template>
        </p>

        <div class="footer-actions">
          <button
            type="button"
            class="secondary-btn"
            :disabled="!isDirty || saving"
            @click="resetToSaved"
          >
            Batalkan
          </button>
          <button
            type="submit"
            class="primary-btn"
            :disabled="!isDirty || hasErrors || saving"
          >
            <Save :size="15" :stroke-width="2" aria-hidden="true" />
            <span>{{ saving ? 'Menyimpan...' : 'Simpan Pengaturan' }}</span>
          </button>
        </div>
      </footer>
    </form>
  </section>
</template>

<style scoped>
.settings-page {
  display: flex;
  flex-direction: column;
  gap: 16px;
  max-width: 960px;
}

.page-header {
  display: flex;
  align-items: flex-start;
  justify-content: space-between;
  gap: 12px;
  flex-wrap: wrap;
}

.header-copy h2 {
  margin: 0;
  font-family: var(--font-heading);
  font-size: 1.15rem;
  font-weight: 700;
  letter-spacing: -0.02em;
  color: var(--text);
}

.header-copy p {
  margin: 4px 0 0;
  font-size: 0.85rem;
  color: var(--text-muted);
  line-height: 1.5;
}

.header-actions {
  display: flex;
  align-items: center;
  gap: 8px;
  flex-wrap: wrap;
}

.state-box {
  padding: 20px;
  border-radius: var(--radius-md);
  border: 1px solid var(--border);
  background: var(--surface);
  color: var(--text-muted);
  font-size: 0.88rem;
}

.state-error {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 12px;
  flex-wrap: wrap;
  color: var(--status-danger);
}

.state-error p {
  margin: 0;
}

.settings-form {
  display: flex;
  flex-direction: column;
  gap: 16px;
}

.summary-strip {
  display: grid;
  grid-template-columns: repeat(4, minmax(0, 1fr));
  gap: 12px;
}

.summary-item {
  display: flex;
  flex-direction: column;
  gap: 4px;
  padding: 14px 16px;
  background: var(--surface);
  border: 1px solid var(--border);
  border-radius: var(--radius-md);
}

.summary-label {
  font-size: 0.76rem;
  font-weight: 600;
  color: var(--text-muted);
}

.summary-value {
  font-family: var(--font-heading);
  font-size: 1.35rem;
  font-weight: 700;
  letter-spacing: -0.02em;
  color: var(--text);
  line-height: 1.2;
}

.summary-value small {
  font-size: 0.82rem;
  font-weight: 500;
  color: var(--text-muted);
}

.summary-hint {
  font-size: 0.75rem;
  color: var(--text-subtle);
}

.panel {
  background: var(--surface);
  border: 1px solid var(--border);
  border-radius: var(--radius-md);
  overflow: hidden;
}

.panel-section {
  padding: 20px;
  display: flex;
  flex-direction: column;
  gap: 16px;
}

.section-head h3 {
  margin: 0;
  font-family: var(--font-heading);
  font-size: 0.96rem;
  font-weight: 700;
  letter-spacing: -0.015em;
  color: var(--text);
}

.section-head p {
  margin: 4px 0 0;
  font-size: 0.82rem;
  color: var(--text-muted);
  line-height: 1.45;
}

.divider {
  height: 1px;
  background: var(--border);
}

.profile-grid {
  display: grid;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  gap: 16px;
}

.subtest-list {
  display: flex;
  flex-direction: column;
}

.subtest-row {
  display: flex;
  align-items: flex-start;
  justify-content: space-between;
  gap: 16px;
  padding: 16px 0;
  border-top: 1px solid var(--border);
}

.subtest-row:first-child {
  padding-top: 4px;
  border-top: none;
}

.subtest-row:last-child {
  padding-bottom: 4px;
}

.subtest-info {
  display: flex;
  flex-direction: column;
  gap: 4px;
  min-width: 0;
  flex: 1;
}

.subtest-title-line {
  display: flex;
  align-items: center;
  gap: 8px;
  flex-wrap: wrap;
}

.subtest-code {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  padding: 2px 8px;
  border-radius: var(--radius-pill);
  background: var(--accent-soft);
  color: var(--accent);
  font-size: 0.72rem;
  font-weight: 700;
  letter-spacing: 0.03em;
}

.subtest-name {
  font-size: 0.9rem;
  font-weight: 600;
  color: var(--text);
}

.subtest-rule {
  font-size: 0.79rem;
  color: var(--text-muted);
}

.subtest-rule strong {
  color: var(--text);
  font-weight: 600;
}

.subtest-inputs {
  display: grid;
  grid-template-columns: repeat(2, minmax(120px, 148px));
  gap: 12px;
  flex-shrink: 0;
}

.field {
  display: flex;
  flex-direction: column;
  gap: 6px;
}

.field-label {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 8px;
  font-size: 0.78rem;
  font-weight: 600;
  color: var(--text-muted);
}

.label-meta {
  font-weight: 500;
  color: var(--text-subtle);
}

.field input,
.field select {
  min-height: 44px;
  width: 100%;
  padding: 0 12px;
  border: 1px solid var(--border-strong);
  border-radius: var(--radius-sm);
  background: var(--surface-subtle);
  color: var(--text);
  font-family: inherit;
  font-size: 0.9rem;
  transition: border-color 150ms ease, background-color 150ms ease;
}

.field input:hover,
.field select:hover {
  border-color: var(--text-subtle);
}

.field input:focus-visible,
.field select:focus-visible {
  outline: 2px solid var(--accent);
  outline-offset: 1px;
  border-color: var(--accent);
  background: var(--surface);
}

.field input[aria-invalid='true'] {
  border-color: var(--status-danger);
}

.field-hint {
  font-size: 0.75rem;
  color: var(--text-subtle);
  line-height: 1.45;
}

.field-hint strong {
  color: var(--text);
  font-weight: 600;
}

.field-warning {
  font-size: 0.75rem;
  font-weight: 500;
  color: var(--status-flagged);
  line-height: 1.45;
}

.field-error {
  font-size: 0.75rem;
  font-weight: 500;
  color: var(--status-danger);
}

.note-box {
  display: flex;
  align-items: flex-start;
  gap: 10px;
  padding: 12px 14px;
  border-radius: var(--radius-sm);
  background: var(--surface-subtle);
  border: 1px solid var(--border);
  color: var(--text-muted);
  font-size: 0.81rem;
  line-height: 1.5;
}

.note-box :deep(svg) {
  flex-shrink: 0;
  margin-top: 2px;
  color: var(--accent);
}

.note-box p {
  margin: 0;
}

.note-box strong {
  color: var(--text);
  font-weight: 600;
}

.form-footer {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 12px;
  flex-wrap: wrap;
  padding-top: 4px;
}

.footer-status {
  margin: 0;
  font-size: 0.81rem;
  color: var(--text-subtle);
}

.footer-status.dirty {
  color: var(--status-flagged);
  font-weight: 500;
}

.footer-actions {
  display: flex;
  align-items: center;
  gap: 8px;
}

.primary-btn,
.secondary-btn {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  gap: 7px;
  min-height: 44px;
  padding: 0 16px;
  border-radius: var(--radius-sm);
  font-family: inherit;
  font-size: 0.85rem;
  font-weight: 600;
  cursor: pointer;
  transition: background-color 150ms ease, border-color 150ms ease, color 150ms ease, opacity 150ms ease;
}

.primary-btn {
  background: var(--primary);
  color: var(--primary-contrast);
  border: 1px solid var(--primary-border);
}

.primary-btn:hover:not(:disabled) {
  background: var(--primary-hover);
  border-color: var(--border-strong);
}

.secondary-btn {
  background: var(--surface);
  color: var(--text);
  border: 1px solid var(--border-strong);
}

.secondary-btn:hover:not(:disabled) {
  background: var(--surface-muted);
}

.primary-btn:focus-visible,
.secondary-btn:focus-visible {
  outline: 2px solid var(--accent);
  outline-offset: 2px;
}

.primary-btn:disabled,
.secondary-btn:disabled {
  opacity: 0.55;
  cursor: not-allowed;
}

.tabular {
  font-variant-numeric: tabular-nums;
}

.spinning {
  animation: spin 700ms linear infinite;
}

@keyframes spin {
  to {
    transform: rotate(360deg);
  }
}

@media (prefers-reduced-motion: reduce) {
  .spinning {
    animation: none;
  }
  .field input,
  .primary-btn,
  .secondary-btn {
    transition: none;
  }
}

@media (max-width: 900px) {
  .summary-strip {
    grid-template-columns: repeat(2, minmax(0, 1fr));
  }

  .subtest-row {
    flex-direction: column;
    align-items: stretch;
  }

  .subtest-inputs {
    grid-template-columns: repeat(2, minmax(0, 1fr));
  }
}

@media (max-width: 560px) {
  .panel-section {
    padding: 16px;
  }

  .profile-grid {
    grid-template-columns: 1fr;
  }

  .header-actions,
  .footer-actions {
    width: 100%;
  }

  .header-actions > button,
  .footer-actions > button {
    flex: 1;
  }
}
</style>
