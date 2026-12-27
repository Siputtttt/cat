<script setup lang="ts">
import { computed, nextTick, onBeforeUnmount, onMounted, reactive, ref } from 'vue'
import { useRouter } from 'vue-router'
import {
  AlertTriangle,
  ArrowRight,
  Check,
  ChevronDown,
  Pencil,
  Plus,
  RefreshCw,
  Search,
  Shuffle,
  Trash2,
  X,
} from '@lucide/vue'
import AppPagination from '../../../components/AppPagination.vue'
import {
  api,
  ApiError,
  QUESTION_STATUS,
  type PackagePoolQuestion,
  type QuestionCategory,
  type QuestionCategoryQuota,
  type QuestionCreatorOption,
  type QuestionPackage,
  type QuestionStatus,
} from '../../../lib/api'
import { currentUser, isSuperAdmin } from '../../../lib/auth'
import { alertError, confirmAction, toastSuccess } from '../../../lib/alert'

const router = useRouter()
const DEFAULT_PAGE_SIZE = 10

// List & Filter State
const packages = ref<QuestionPackage[]>([])
const availability = ref<QuestionCategoryQuota[]>([])
const creators = ref<QuestionCreatorOption[]>([])
const defaultDuration = ref(100)
const total = ref(0)
const pageSize = ref<number | 'all'>(DEFAULT_PAGE_SIZE)
const offset = ref(0)
const loading = ref(true)
const refreshing = ref(false)
const togglingId = ref<string | null>(null)
const selectedPkgIds = ref<string[]>([])
const bulkBusy = ref(false)
const errorMsg = ref('')

const searchQuery = ref('')
const filterStatus = ref<'0' | '1' | '2' | ''>('')
const filterUserId = ref('')
let searchTimer: number | null = null

// Searchable Creator Filter Dropdown (Superadmin)
const creatorSelectOpen = ref(false)
const creatorSearch = ref('')
const creatorSelectRef = ref<HTMLElement | null>(null)
const creatorSearchInputRef = ref<HTMLInputElement | null>(null)

// Shortage Guard Modal State
const shortageModalOpen = ref(false)

// Create / Edit Modal State
const modalOpen = ref(false)
const editingId = ref<string | null>(null)
const saving = ref(false)
const poolLoading = ref(false)
const poolQuestions = ref<PackagePoolQuestion[]>([])
const modalFormRef = ref<HTMLFormElement | null>(null)

const formTitle = ref('')
const formDescription = ref('')
const formDuration = ref(100)
const formStatus = ref<QuestionStatus>(QUESTION_STATUS.PENDING)
const formReviewNote = ref('')
const editingInitialStatus = ref<QuestionStatus>(QUESTION_STATUS.PENDING)
const editingReviewNote = ref<string | null>(null)
const formSelectedQIDs = ref<string[]>([])
const pickerTab = ref<QuestionCategory>('TWK')
const pickerSearch = ref('')

// Superadmin Review / Status Modal State (single or bulk)
const reviewModalOpen = ref(false)
const reviewTargetPackage = ref<QuestionPackage | null>(null)
const reviewTargetIds = ref<string[]>([])
const reviewStatus = ref<QuestionStatus>(QUESTION_STATUS.ACTIVE)
const reviewNote = ref('')
const reviewSaving = ref(false)

const fieldErrors = reactive({
  title: '',
  duration: '',
  questions: '',
})

function clearFieldErrors() {
  fieldErrors.title = ''
  fieldErrors.duration = ''
  fieldErrors.questions = ''
}

const activeFilterCount = computed(() => {
  let count = 0
  if (filterStatus.value) count++
  if (isSuperAdmin.value && filterUserId.value) count++
  return count
})

const hasAnyFilter = computed(() => activeFilterCount.value > 0 || Boolean(searchQuery.value.trim()))

const missingSubtests = computed(() =>
  availability.value
    .filter((item) => item.active < item.target)
    .map((item) => ({
      ...item,
      missing: item.target - item.active,
    })),
)

const canCreatePackage = computed(() => availability.value.length > 0 && missingSubtests.value.length === 0)

const targetByCategory = computed<Record<QuestionCategory, number>>(() => {
  const map: Record<QuestionCategory, number> = { TWK: 30, TIU: 35, TKP: 45 }
  for (const item of availability.value) {
    map[item.category] = item.target
  }
  return map
})

const selectedCounts = computed<Record<QuestionCategory, number>>(() => {
  const counts: Record<QuestionCategory, number> = { TWK: 0, TIU: 0, TKP: 0 }
  const idSet = new Set(formSelectedQIDs.value)
  for (const q of poolQuestions.value) {
    if (idSet.has(q.id)) counts[q.category]++
  }
  return counts
})

const poolByActiveTab = computed(() => {
  const term = pickerSearch.value.trim().toLowerCase()
  return poolQuestions.value.filter((q) => {
    if (q.category !== pickerTab.value) return false
    if (!term) return true
    return (
      q.topic.toLowerCase().includes(term) ||
      q.prompt.toLowerCase().includes(term) ||
      (q.creator_name?.toLowerCase().includes(term) ?? false)
    )
  })
})

const selectedCreatorLabel = computed(() => {
  if (!filterUserId.value) return 'Semua Pembuat'
  if (filterUserId.value === 'unassigned') return 'Sistem'
  const found = creators.value.find((c) => c.id === filterUserId.value)
  return found ? `${found.name} (${roleLabel(found.role)})` : 'Pembuat terpilih'
})

const filteredCreators = computed(() => {
  const q = creatorSearch.value.trim().toLowerCase()
  if (!q) return creators.value
  return creators.value.filter(
    (c) => c.name.toLowerCase().includes(q) || roleLabel(c.role).toLowerCase().includes(q),
  )
})

const allPageSelected = computed(
  () => packages.value.length > 0 && packages.value.every((p) => selectedPkgIds.value.includes(p.id)),
)

const somePageSelected = computed(
  () => selectedPkgIds.value.length > 0 && !allPageSelected.value,
)

function roleLabel(role: string): string {
  return role === 'superadmin' ? 'Super Admin' : 'User'
}

function statusLabel(status: QuestionStatus): string {
  if (status === QUESTION_STATUS.ACTIVE) return 'Aktif'
  if (status === QUESTION_STATUS.REVISION) return 'Perlu Revisi'
  return 'Menunggu Cek'
}

function statusClass(status: QuestionStatus): string {
  if (status === QUESTION_STATUS.ACTIVE) return 'is-active'
  if (status === QUESTION_STATUS.REVISION) return 'is-revision'
  return 'is-pending'
}

function difficultyLabel(val: string): string {
  if (val === 'easy') return 'Mudah'
  if (val === 'hard') return 'Sulit'
  return 'Sedang'
}

function quotaName(cat: QuestionCategory): string {
  if (cat === 'TWK') return 'Wawasan Kebangsaan'
  if (cat === 'TIU') return 'Intelegensia Umum'
  return 'Karakteristik Pribadi'
}

function quotaPercent(item: QuestionCategoryQuota): number {
  if (item.target <= 0) return 0
  return Math.min(100, Math.round((item.active / item.target) * 100))
}

function creatorLabel(p: QuestionPackage): string {
  if (p.creator_name) return p.creator_name
  if (p.user_id) return p.user_id.slice(0, 8)
  return 'Sistem'
}

async function fetchPackages(isRefresh = false) {
  if (isRefresh) {
    refreshing.value = true
  } else {
    loading.value = true
  }
  errorMsg.value = ''
  try {
    const res = await api.adminListPackages({
      is_active: filterStatus.value,
      user_id: isSuperAdmin.value ? filterUserId.value : undefined,
      search: searchQuery.value.trim() || undefined,
      limit: pageSize.value,
      offset: offset.value,
    })
    packages.value = res.packages
    total.value = res.total
    selectedPkgIds.value = []
    defaultDuration.value = res.default_duration || 100
    if (Array.isArray(res.availability)) {
      availability.value = res.availability
    }
    if (isSuperAdmin.value && Array.isArray(res.creators)) {
      creators.value = res.creators
    }
    if (isRefresh) {
      toastSuccess('Data diperbarui', `${res.total} paket ditemukan.`)
    }
  } catch (err) {
    errorMsg.value = err instanceof ApiError ? err.message : 'Gagal memuat daftar paket bank soal.'
    alertError('Gagal Memuat Bank Soal', errorMsg.value)
  } finally {
    loading.value = false
    refreshing.value = false
  }
}

function applyFilters() {
  offset.value = 0
  fetchPackages(false)
}

function resetFilters() {
  searchQuery.value = ''
  filterStatus.value = ''
  filterUserId.value = ''
  creatorSearch.value = ''
  creatorSelectOpen.value = false
  offset.value = 0
  fetchPackages(false)
}

function onSearchInput() {
  if (searchTimer !== null) window.clearTimeout(searchTimer)
  searchTimer = window.setTimeout(() => {
    offset.value = 0
    fetchPackages(false)
  }, 300)
}

function handleOffsetChange(nextOffset: number) {
  offset.value = nextOffset
  fetchPackages(false)
}

function handleLimitChange(nextLimit: number | 'all') {
  pageSize.value = nextLimit
  offset.value = 0
  fetchPackages(false)
}

function toggleCreatorSelect() {
  creatorSelectOpen.value = !creatorSelectOpen.value
  if (creatorSelectOpen.value) {
    creatorSearch.value = ''
    window.setTimeout(() => {
      creatorSearchInputRef.value?.focus()
    }, 0)
  }
}

function pickCreatorFilter(userId: string) {
  filterUserId.value = userId
  creatorSelectOpen.value = false
  creatorSearch.value = ''
  applyFilters()
}

function toggleSelectAll() {
  if (allPageSelected.value) {
    selectedPkgIds.value = []
  } else {
    selectedPkgIds.value = packages.value.map((p) => p.id)
  }
}

function toggleRowSelection(id: string) {
  const idx = selectedPkgIds.value.indexOf(id)
  if (idx === -1) selectedPkgIds.value.push(id)
  else selectedPkgIds.value.splice(idx, 1)
}

function clearSelection() {
  selectedPkgIds.value = []
}

async function loadPoolQuestions() {
  poolLoading.value = true
  try {
    const res = await api.adminListPackagePool()
    poolQuestions.value = res.questions
    if (Array.isArray(res.targets)) {
      availability.value = res.targets
    }
    if (res.default_duration) {
      defaultDuration.value = res.default_duration
    }
  } catch (err) {
    const msg = err instanceof ApiError ? err.message : 'Gagal memuat daftar soal tersedia.'
    alertError('Gagal Memuat Soal', msg)
  } finally {
    poolLoading.value = false
  }
}

async function openCreateModal() {
  if (!canCreatePackage.value) {
    shortageModalOpen.value = true
    return
  }
  editingId.value = null
  formTitle.value = ''
  formDescription.value = ''
  formDuration.value = defaultDuration.value
  formStatus.value = isSuperAdmin.value ? QUESTION_STATUS.ACTIVE : QUESTION_STATUS.PENDING
  formReviewNote.value = ''
  editingInitialStatus.value = QUESTION_STATUS.PENDING
  editingReviewNote.value = null
  formSelectedQIDs.value = []
  pickerTab.value = 'TWK'
  pickerSearch.value = ''
  clearFieldErrors()
  modalOpen.value = true
  await loadPoolQuestions()
  if (missingSubtests.value.length > 0) {
    modalOpen.value = false
    shortageModalOpen.value = true
  }
}

async function openEditModal(pkg: QuestionPackage) {
  editingId.value = pkg.id
  formTitle.value = pkg.title
  formDescription.value = pkg.description
  formDuration.value = pkg.duration_minutes
  formStatus.value = pkg.is_active
  formReviewNote.value = pkg.review_note ?? ''
  editingInitialStatus.value = pkg.is_active
  editingReviewNote.value = pkg.review_note ?? null
  formSelectedQIDs.value = [...pkg.question_ids]
  pickerTab.value = 'TWK'
  pickerSearch.value = ''
  clearFieldErrors()
  modalOpen.value = true
  await loadPoolQuestions()
}

function closeModal() {
  if (saving.value) return
  modalOpen.value = false
  editingId.value = null
  clearFieldErrors()
}

function goToQuestionsMenu() {
  shortageModalOpen.value = false
  router.push(isSuperAdmin.value ? '/admin/soal' : '/dashboard/soal')
}

function isQuestionSelected(id: string): boolean {
  return formSelectedQIDs.value.includes(id)
}

function toggleQuestionSelection(q: PackagePoolQuestion) {
  const idx = formSelectedQIDs.value.indexOf(q.id)
  if (idx !== -1) {
    formSelectedQIDs.value.splice(idx, 1)
    fieldErrors.questions = ''
    return
  }
  const target = targetByCategory.value[q.category]
  if (selectedCounts.value[q.category] >= target) {
    fieldErrors.questions = `Jumlah soal ${q.category} sudah penuh (${target}/${target}). Hapus salah satu dulu untuk mengganti.`
    return
  }
  formSelectedQIDs.value.push(q.id)
  fieldErrors.questions = ''
}

function autoPickForActiveTab() {
  const cat = pickerTab.value
  const target = targetByCategory.value[cat]
  const need = target - selectedCounts.value[cat]
  if (need <= 0) return

  const selectedSet = new Set(formSelectedQIDs.value)
  const candidates = poolQuestions.value.filter((q) => q.category === cat && !selectedSet.has(q.id))
  for (let i = candidates.length - 1; i > 0; i--) {
    const j = Math.floor(Math.random() * (i + 1))
    const tmp = candidates[i]
    candidates[i] = candidates[j]
    candidates[j] = tmp
  }
  candidates.slice(0, need).forEach((q) => {
    formSelectedQIDs.value.push(q.id)
  })
  fieldErrors.questions = ''
}

function validateForm(): boolean {
  clearFieldErrors()
  let hasError = false

  if (formTitle.value.trim().length < 3) {
    fieldErrors.title = 'Nama paket minimal 3 karakter.'
    hasError = true
  }
  if (!Number.isFinite(formDuration.value) || formDuration.value < 10 || formDuration.value > 300) {
    fieldErrors.duration = 'Durasi paket harus antara 10–300 menit.'
    hasError = true
  }

  const mismatch: string[] = []
  for (const cat of ['TWK', 'TIU', 'TKP'] as QuestionCategory[]) {
    const have = selectedCounts.value[cat]
    const need = targetByCategory.value[cat]
    if (have < need) mismatch.push(`${cat} kurang ${need - have} (${have}/${need})`)
    else if (have > need) mismatch.push(`${cat} berlebih ${have - need} (${have}/${need})`)
  }
  if (mismatch.length > 0) {
    fieldErrors.questions = `Komposisi belum lengkap: ${mismatch.join(', ')}.`
    hasError = true
  }
  return !hasError
}

async function submitForm() {
  if (!validateForm()) {
    await nextTick()
    const firstInvalid = modalFormRef.value?.querySelector<HTMLElement>('.is-invalid')
    firstInvalid?.scrollIntoView({ behavior: 'smooth', block: 'center' })
    firstInvalid?.focus({ preventScroll: true })
    return
  }

  saving.value = true
  clearFieldErrors()
  const payload = {
    title: formTitle.value.trim(),
    description: formDescription.value.trim(),
    duration_minutes: Math.round(formDuration.value),
    question_ids: [...formSelectedQIDs.value],
    ...(isSuperAdmin.value
      ? {
          is_active: formStatus.value,
          review_note:
            formStatus.value === QUESTION_STATUS.REVISION ? formReviewNote.value.trim() : '',
        }
      : {}),
  }

  try {
    if (editingId.value) {
      await api.adminUpdatePackage(editingId.value, payload)
      toastSuccess(
        'Paket diperbarui',
        isSuperAdmin.value
          ? `"${payload.title}" berhasil disimpan.`
          : `"${payload.title}" diajukan ulang untuk pengecekan superadmin.`,
      )
    } else {
      const res = await api.adminCreatePackage(payload)
      toastSuccess(
        'Paket ditambahkan',
        res.package.is_active === QUESTION_STATUS.ACTIVE
          ? `"${payload.title}" berhasil dibuat dan aktif.`
          : `"${payload.title}" menunggu pengecekan superadmin.`,
      )
      offset.value = 0
    }
    saving.value = false
    closeModal()
    await fetchPackages(false)
  } catch (err) {
    const msg = err instanceof ApiError ? err.message : 'Gagal menyimpan paket bank soal.'
    alertError('Gagal Menyimpan Paket', msg)
  } finally {
    saving.value = false
  }
}

function openReviewModal(pkg: QuestionPackage) {
  if (!isSuperAdmin.value) return
  reviewTargetPackage.value = pkg
  reviewTargetIds.value = [pkg.id]
  reviewStatus.value = pkg.is_active
  reviewNote.value = pkg.review_note ?? ''
  reviewModalOpen.value = true
}

function openBulkRevisionModal() {
  if (!isSuperAdmin.value || selectedPkgIds.value.length === 0) return
  reviewTargetPackage.value = null
  reviewTargetIds.value = [...selectedPkgIds.value]
  reviewStatus.value = QUESTION_STATUS.REVISION
  reviewNote.value = ''
  reviewModalOpen.value = true
}

function closeReviewModal() {
  if (reviewSaving.value) return
  reviewModalOpen.value = false
  reviewTargetPackage.value = null
  reviewTargetIds.value = []
  reviewNote.value = ''
}

async function submitReviewStatus() {
  if (!isSuperAdmin.value || reviewTargetIds.value.length === 0 || reviewSaving.value) return
  const notePayload =
    reviewStatus.value === QUESTION_STATUS.REVISION ? reviewNote.value.trim() : ''

  reviewSaving.value = true
  try {
    if (reviewTargetPackage.value) {
      const target = reviewTargetPackage.value
      togglingId.value = target.id
      await api.adminSetPackageStatus(target.id, reviewStatus.value, notePayload)
      toastSuccess(
        `Status diubah: ${statusLabel(reviewStatus.value)}`,
        reviewStatus.value === QUESTION_STATUS.ACTIVE
          ? `Paket "${target.title}" sudah aktif.`
          : reviewStatus.value === QUESTION_STATUS.REVISION
            ? `Paket "${target.title}" ditandai perlu revisi.`
            : `Paket "${target.title}" kembali menunggu cek superadmin.`,
      )
    } else {
      const res = await api.adminBulkSetPackagesStatus(
        [...reviewTargetIds.value],
        reviewStatus.value,
        notePayload,
      )
      toastSuccess(
        'Status diperbarui',
        `${res.affected} paket diubah menjadi ${statusLabel(reviewStatus.value)}.`,
      )
      selectedPkgIds.value = []
    }
    reviewSaving.value = false
    closeReviewModal()
    await fetchPackages(false)
  } catch (err) {
    const msg = err instanceof ApiError ? err.message : 'Gagal mengubah status paket.'
    alertError('Gagal Mengubah Status', msg)
  } finally {
    reviewSaving.value = false
    togglingId.value = null
  }
}

async function bulkSetStatus(status: QuestionStatus) {
  if (!isSuperAdmin.value || selectedPkgIds.value.length === 0 || bulkBusy.value) return
  if (status === QUESTION_STATUS.REVISION) {
    openBulkRevisionModal()
    return
  }
  bulkBusy.value = true
  try {
    const res = await api.adminBulkSetPackagesStatus([...selectedPkgIds.value], status)
    toastSuccess(
      'Status diperbarui',
      `${res.affected} paket diubah menjadi ${statusLabel(status)}.`,
    )
    selectedPkgIds.value = []
    await fetchPackages(false)
  } catch (err) {
    const msg = err instanceof ApiError ? err.message : 'Gagal memperbarui status paket terpilih.'
    alertError('Aksi Massal Gagal', msg)
  } finally {
    bulkBusy.value = false
  }
}

async function bulkDeleteSelected() {
  const count = selectedPkgIds.value.length
  if (count === 0 || bulkBusy.value) return
  const ok = await confirmAction({
    title: `Hapus ${count} Paket Terpilih?`,
    text: 'Paket dihapus secara aman (soft delete). Soal di dalamnya tidak ikut terhapus.',
    confirmText: 'Ya, Hapus',
    cancelText: 'Batal',
    icon: 'warning',
    dangerous: true,
  })
  if (!ok) return

  bulkBusy.value = true
  try {
    const res = await api.adminBulkDeletePackages([...selectedPkgIds.value])
    toastSuccess('Paket dihapus', `${res.affected} paket berhasil dihapus.`)
    if (packages.value.length <= res.affected && offset.value > 0) {
      offset.value = pageSize.value === 'all' ? 0 : Math.max(0, offset.value - pageSize.value)
    }
    selectedPkgIds.value = []
    await fetchPackages(false)
  } catch (err) {
    const msg = err instanceof ApiError ? err.message : 'Gagal menghapus paket terpilih.'
    alertError('Hapus Massal Gagal', msg)
  } finally {
    bulkBusy.value = false
  }
}

async function requestDelete(pkg: QuestionPackage) {
  const ok = await confirmAction({
    title: 'Hapus Paket?',
    text: `Paket "${pkg.title}" akan dihapus (soft delete). Soal di dalamnya tetap aman.`,
    confirmText: 'Ya, Hapus',
    cancelText: 'Batal',
    icon: 'warning',
    dangerous: true,
  })
  if (!ok) return

  try {
    await api.adminBulkDeletePackages([pkg.id])
    toastSuccess('Paket dihapus', `"${pkg.title}" berhasil dihapus.`)
    if (packages.value.length === 1 && offset.value > 0) {
      offset.value = pageSize.value === 'all' ? 0 : Math.max(0, offset.value - pageSize.value)
    }
    await fetchPackages(false)
  } catch (err) {
    const msg = err instanceof ApiError ? err.message : 'Gagal menghapus paket.'
    alertError('Gagal Menghapus Paket', msg)
  }
}

function handleOutsideClick(e: MouseEvent) {
  if (!creatorSelectOpen.value) return
  const target = e.target as Node | null
  if (creatorSelectRef.value && target && !creatorSelectRef.value.contains(target)) {
    creatorSelectOpen.value = false
  }
}

function handleKeydown(e: KeyboardEvent) {
  if (e.key === 'Escape') {
    if (creatorSelectOpen.value) {
      creatorSelectOpen.value = false
      return
    }
    if (shortageModalOpen.value) {
      shortageModalOpen.value = false
      return
    }
    if (reviewModalOpen.value && !reviewSaving.value) {
      closeReviewModal()
      return
    }
    if (modalOpen.value && !saving.value) {
      closeModal()
    }
  }
}

onMounted(() => {
  window.addEventListener('keydown', handleKeydown)
  window.addEventListener('mousedown', handleOutsideClick)
  fetchPackages(false)
})

onBeforeUnmount(() => {
  window.removeEventListener('keydown', handleKeydown)
  window.removeEventListener('mousedown', handleOutsideClick)
  if (searchTimer !== null) window.clearTimeout(searchTimer)
})
</script>

<template>
  <section class="bank-page" aria-label="Kelola bank soal per paket">
    <div class="page-header">
      <div class="header-copy">
        <h2>Bank Soal (Paket)</h2>
        <p>
          {{
            isSuperAdmin
              ? 'Kelompokkan soal dari seluruh pembuat ke dalam paket SKD lengkap.'
              : `Buat paket SKD lengkap dari soal aktif yang dibuat oleh ${currentUser?.name || 'Anda'}.`
          }}
        </p>
      </div>
    </div>

    <!-- Actor-scoped Question Availability Strip -->
    <div v-if="availability.length > 0" class="quota-grid" data-tour="bank-quota" aria-label="Ketersediaan soal aktif untuk paket">
      <article v-for="item in availability" :key="item.category" class="quota-card">
        <div class="quota-top">
          <div class="quota-label">
            <strong>{{ item.category }}</strong>
            <span>{{ quotaName(item.category) }}</span>
          </div>
          <span class="quota-count tabular-nums" :class="{ ready: item.active >= item.target }">
            {{ item.active }} / {{ item.target }}
          </span>
        </div>
        <div class="quota-track" aria-hidden="true">
          <div
            class="quota-fill"
            :class="{ ready: item.active >= item.target }"
            :style="{ width: `${quotaPercent(item)}%` }"
          ></div>
        </div>
        <span class="quota-hint tabular-nums">
          {{
            item.active >= item.target
              ? 'Siap dipakai buat paket'
              : `Kurang ${item.target - item.active} soal aktif`
          }}
          <template v-if="item.pending > 0"> · {{ item.pending }} menunggu cek</template>
          <template v-if="item.revision > 0"> · {{ item.revision }} revisi</template>
        </span>
      </article>
    </div>

    <!-- Inline Filter Toolbar (outside / above table card) -->
    <div class="toolbar" data-tour="bank-toolbar" role="search" aria-label="Filter paket bank soal">
      <div class="search-wrap">
        <Search :size="15" :stroke-width="2" class="search-icon" aria-hidden="true" />
        <input
          v-model="searchQuery"
          type="search"
          class="search-input"
          placeholder="Cari nama atau deskripsi paket..."
          aria-label="Cari paket"
          @input="onSearchInput"
        />
      </div>

      <select
        v-model="filterStatus"
        class="filter-select"
        aria-label="Filter status paket"
        @change="applyFilters"
      >
        <option value="">Semua Status</option>
        <option value="0">Menunggu Cek</option>
        <option value="1">Aktif</option>
        <option value="2">Perlu Revisi</option>
      </select>

      <div v-if="isSuperAdmin" ref="creatorSelectRef" class="select-search">
        <button
          type="button"
          class="select-search-trigger"
          :class="{ open: creatorSelectOpen, 'has-value': Boolean(filterUserId) }"
          :aria-expanded="creatorSelectOpen"
          aria-haspopup="listbox"
          aria-label="Filter pembuat paket"
          @click="toggleCreatorSelect"
        >
          <span class="trigger-text">{{ selectedCreatorLabel }}</span>
          <ChevronDown :size="15" :stroke-width="2" class="trigger-icon" aria-hidden="true" />
        </button>

        <div v-if="creatorSelectOpen" class="select-search-menu" role="listbox" aria-label="Daftar pembuat">
          <div class="select-search-box">
            <Search :size="14" :stroke-width="2" class="ss-icon" aria-hidden="true" />
            <input
              ref="creatorSearchInputRef"
              v-model="creatorSearch"
              type="text"
              class="ss-input"
              placeholder="Cari pembuat..."
              aria-label="Cari nama pembuat"
            />
          </div>

          <div class="ss-options">
            <button
              type="button"
              class="ss-option"
              :class="{ selected: filterUserId === '' }"
              role="option"
              :aria-selected="filterUserId === ''"
              @click="pickCreatorFilter('')"
            >
              <span>Semua Pembuat</span>
              <Check v-if="filterUserId === ''" :size="14" :stroke-width="2.2" aria-hidden="true" />
            </button>

            <button
              v-for="c in filteredCreators"
              :key="c.id"
              type="button"
              class="ss-option"
              :class="{ selected: filterUserId === c.id }"
              role="option"
              :aria-selected="filterUserId === c.id"
              @click="pickCreatorFilter(c.id)"
            >
              <span class="ss-opt-copy">
                <strong>{{ c.name }}</strong>
                <small>{{ roleLabel(c.role) }}</small>
              </span>
              <Check v-if="filterUserId === c.id" :size="14" :stroke-width="2.2" aria-hidden="true" />
            </button>

            <p v-if="filteredCreators.length === 0" class="ss-empty">
              Pembuat tidak ditemukan.
            </p>
          </div>
        </div>
      </div>

      <button v-if="hasAnyFilter" type="button" class="reset-link" @click="resetFilters">
        Reset
      </button>
    </div>

    <!-- Main Table Card -->
    <section class="panel-card">
      <div class="card-head">
        <div class="card-title-wrap">
          <h3>Daftar Paket Bank Soal</h3>
          <span class="total-pill tabular-nums">{{ total }} paket</span>
        </div>

        <div class="card-actions">
          <button
            type="button"
            class="secondary-btn with-icon"
            :disabled="loading || refreshing"
            @click="fetchPackages(true)"
          >
            <RefreshCw :size="15" :stroke-width="2" :class="{ 'icon-spin': refreshing }" aria-hidden="true" />
            <span>{{ refreshing ? 'Memuat...' : 'Muat Ulang' }}</span>
          </button>
          <button type="button" class="primary-btn with-icon" data-tour="bank-add-btn" @click="openCreateModal">
            <Plus :size="16" :stroke-width="2.2" aria-hidden="true" />
            <span>Tambah Paket</span>
          </button>
        </div>
      </div>

      <div v-if="errorMsg" class="alert-box" role="alert">
        <span>{{ errorMsg }}</span>
        <button type="button" class="retry-btn" @click="fetchPackages(false)">Coba Lagi</button>
      </div>

      <div v-else-if="loading" class="state-box">Memuat daftar paket...</div>

      <div v-else-if="packages.length === 0" class="state-box empty-state">
        <p>
          {{
            hasAnyFilter
              ? 'Tidak ada paket yang cocok dengan filter saat ini.'
              : 'Belum ada paket bank soal. Klik "Tambah Paket" untuk membuat paket pertama.'
          }}
        </p>
        <button v-if="hasAnyFilter" type="button" class="secondary-btn" @click="resetFilters">
          Reset Filter
        </button>
      </div>

      <template v-else>
        <div v-if="selectedPkgIds.length > 0" class="bulk-bar" role="region" aria-label="Aksi massal paket terpilih">
          <span class="bulk-count tabular-nums">
            <strong>{{ selectedPkgIds.length }}</strong> paket dipilih
          </span>
          <div class="bulk-actions">
            <template v-if="isSuperAdmin">
              <button
                type="button"
                class="bulk-btn success"
                :disabled="bulkBusy"
                @click="bulkSetStatus(QUESTION_STATUS.ACTIVE)"
              >
                Aktifkan
              </button>
              <button
                type="button"
                class="bulk-btn"
                :disabled="bulkBusy"
                @click="bulkSetStatus(QUESTION_STATUS.PENDING)"
              >
                Menunggu Cek
              </button>
              <button
                type="button"
                class="bulk-btn warn"
                :disabled="bulkBusy"
                @click="bulkSetStatus(QUESTION_STATUS.REVISION)"
              >
                Perlu Revisi
              </button>
            </template>
            <button type="button" class="bulk-btn danger" :disabled="bulkBusy" @click="bulkDeleteSelected">
              Hapus
            </button>
            <button type="button" class="bulk-clear" :disabled="bulkBusy" @click="clearSelection">
              Batal
            </button>
          </div>
        </div>

        <div class="table-wrap">
          <table>
            <thead>
              <tr>
                <th class="check-col">
                  <input
                    type="checkbox"
                    class="row-checkbox"
                    :checked="allPageSelected"
                    :indeterminate="somePageSelected"
                    aria-label="Pilih semua paket di halaman ini"
                    @change="toggleSelectAll"
                  />
                </th>
                <th>Nama Paket</th>
                <th>Komposisi Soal</th>
                <th>Durasi</th>
                <th>Status</th>
                <th v-if="isSuperAdmin">Pembuat</th>
                <th class="actions-col">Aksi</th>
              </tr>
            </thead>
            <tbody>
              <tr
                v-for="pkg in packages"
                :key="pkg.id"
                :class="{
                  'row-pending': pkg.is_active === QUESTION_STATUS.PENDING,
                  'row-revision': pkg.is_active === QUESTION_STATUS.REVISION,
                  'row-selected': selectedPkgIds.includes(pkg.id),
                }"
              >
                <td class="check-col">
                  <input
                    type="checkbox"
                    class="row-checkbox"
                    :checked="selectedPkgIds.includes(pkg.id)"
                    :aria-label="`Pilih paket ${pkg.title}`"
                    @change="toggleRowSelection(pkg.id)"
                  />
                </td>
                <td>
                  <div class="pkg-title-cell">
                    <div class="pkg-title-row">
                      <strong>{{ pkg.title }}</strong>
                      <span
                        v-if="pkg.is_active_tryout"
                        class="tryout-active-badge"
                        title="Paket ini sedang digunakan untuk Tryout SKD aktif"
                      >
                        Aktif untuk TO
                      </span>
                    </div>
                    <span v-if="pkg.description">{{ pkg.description }}</span>
                    <span
                      v-if="pkg.is_active === QUESTION_STATUS.REVISION && pkg.review_note"
                      class="revision-inline-note"
                      :title="pkg.review_note"
                    >
                      Revisi: {{ pkg.review_note }}
                    </span>
                  </div>
                </td>
                <td class="nowrap">
                  <div class="comp-pills tabular-nums">
                    <span class="badge tone-accent">TWK {{ pkg.twk_count }}</span>
                    <span class="badge tone-accent">TIU {{ pkg.tiu_count }}</span>
                    <span class="badge tone-accent">TKP {{ pkg.tkp_count }}</span>
                  </div>
                </td>
                <td class="nowrap tabular-nums muted">{{ pkg.duration_minutes }} menit</td>
                <td class="nowrap">
                  <button
                    v-if="isSuperAdmin"
                    type="button"
                    class="status-toggle"
                    :class="statusClass(pkg.is_active)"
                    :disabled="togglingId === pkg.id"
                    title="Klik untuk memverifikasi atau mengubah status paket"
                    @click="openReviewModal(pkg)"
                  >
                    <span class="status-dot" aria-hidden="true"></span>
                    <span>{{ togglingId === pkg.id ? '...' : statusLabel(pkg.is_active) }}</span>
                  </button>
                  <span
                    v-else
                    class="status-toggle is-readonly"
                    :class="statusClass(pkg.is_active)"
                    :title="
                      pkg.is_active === QUESTION_STATUS.REVISION && pkg.review_note
                        ? `Catatan revisi: ${pkg.review_note}`
                        : statusLabel(pkg.is_active)
                    "
                  >
                    <span class="status-dot" aria-hidden="true"></span>
                    <span>{{ statusLabel(pkg.is_active) }}</span>
                  </span>
                </td>
                <td v-if="isSuperAdmin" class="nowrap muted">{{ creatorLabel(pkg) }}</td>
                <td class="actions-col">
                  <div class="row-actions">
                    <button type="button" class="action-btn with-icon" @click="openEditModal(pkg)">
                      <Pencil :size="13" :stroke-width="2" aria-hidden="true" />
                      <span>Edit</span>
                    </button>
                    <button type="button" class="action-btn danger with-icon" @click="requestDelete(pkg)">
                      <Trash2 :size="13" :stroke-width="2" aria-hidden="true" />
                      <span>Hapus</span>
                    </button>
                  </div>
                </td>
              </tr>
            </tbody>
          </table>
        </div>

        <AppPagination
          :total="total"
          :limit="pageSize"
          :offset="offset"
          item-label="paket"
          :disabled="loading || refreshing"
          @update:offset="handleOffsetChange"
          @update:limit="handleLimitChange"
        />
      </template>
    </section>

    <!-- Shortage Warning Modal -->
    <div v-if="shortageModalOpen" class="modal-backdrop" @click.self="shortageModalOpen = false">
      <div class="modal-card modal-sm" role="dialog" aria-modal="true" aria-label="Soal belum lengkap">
        <div class="modal-head">
          <div class="shortage-head">
            <span class="warn-icon" aria-hidden="true">
              <AlertTriangle :size="18" :stroke-width="2" />
            </span>
            <div>
              <h3>Soal Belum Mencukupi</h3>
              <p class="modal-sub">Lengkapi dulu kategori berikut sebelum membuat paket.</p>
            </div>
          </div>
          <button type="button" class="icon-close" aria-label="Tutup" @click="shortageModalOpen = false">
            <X :size="18" :stroke-width="2" aria-hidden="true" />
          </button>
        </div>

        <div class="modal-body">
          <p class="shortage-intro">
            {{
              isSuperAdmin
                ? 'Total soal aktif yang tersedia saat ini masih kurang untuk 1 paket SKD penuh:'
                : 'Soal aktif yang Anda buat saat ini masih kurang untuk 1 paket SKD penuh:'
            }}
          </p>

          <ul class="shortage-list">
            <li v-for="item in missingSubtests" :key="item.category" class="shortage-item">
              <div>
                <strong>{{ item.category }}</strong>
                <span class="muted"> · {{ quotaName(item.category) }}</span>
              </div>
              <span class="shortage-badge tabular-nums">
                {{ item.active }}/{{ item.target }} (kurang {{ item.missing }})
              </span>
            </li>
          </ul>
        </div>

        <div class="modal-foot">
          <button type="button" class="secondary-btn" @click="shortageModalOpen = false">Tutup</button>
          <button type="button" class="primary-btn with-icon" @click="goToQuestionsMenu">
            <span>Tambah Soal Dulu</span>
            <ArrowRight :size="15" :stroke-width="2" aria-hidden="true" />
          </button>
        </div>
      </div>
    </div>

    <!-- Create / Edit Package Modal -->
    <div v-if="modalOpen" class="modal-backdrop" @click.self="closeModal">
      <div
        class="modal-card modal-lg"
        role="dialog"
        aria-modal="true"
        :aria-label="editingId ? 'Edit paket bank soal' : 'Tambah paket bank soal'"
      >
        <div class="modal-head">
          <div>
            <h3>{{ editingId ? 'Edit Paket Bank Soal' : 'Tambah Paket Bank Soal' }}</h3>
            <p class="modal-sub">
              {{
                isSuperAdmin
                  ? 'Pilih soal aktif dari seluruh pembuat sesuai standar SKD.'
                  : 'Hanya menampilkan soal aktif yang Anda buat.'
              }}
            </p>
          </div>
          <button type="button" class="icon-close" aria-label="Tutup modal" :disabled="saving" @click="closeModal">
            <X :size="18" :stroke-width="2" aria-hidden="true" />
          </button>
        </div>

        <form id="package-modal-form" ref="modalFormRef" class="modal-body" novalidate @submit.prevent="submitForm">
          <div class="field-row">
            <label class="field">
              <span class="field-label">Nama Paket</span>
              <input
                v-model="formTitle"
                type="text"
                maxlength="160"
                placeholder="Contoh: Tryout SKD Paket 1"
                :class="{ 'is-invalid': Boolean(fieldErrors.title) }"
                :aria-invalid="Boolean(fieldErrors.title)"
                @input="fieldErrors.title = ''"
              />
              <span v-if="fieldErrors.title" class="field-error" role="alert">{{ fieldErrors.title }}</span>
            </label>

            <label class="field duration-field">
              <span class="field-label">Durasi (Menit)</span>
              <input
                v-model.number="formDuration"
                type="number"
                min="10"
                max="300"
                class="tabular-nums"
                :class="{ 'is-invalid': Boolean(fieldErrors.duration) }"
                :aria-invalid="Boolean(fieldErrors.duration)"
                @input="fieldErrors.duration = ''"
              />
              <span v-if="fieldErrors.duration" class="field-error" role="alert">{{ fieldErrors.duration }}</span>
            </label>
          </div>

          <label class="field">
            <span class="field-label">Deskripsi (Opsional)</span>
            <textarea
              v-model="formDescription"
              rows="2"
              maxlength="500"
              placeholder="Catatan singkat tentang tingkat kesulitan atau fokus paket ini..."
            ></textarea>
          </label>

          <!-- Subtest Question Picker -->
          <div class="picker-block" :class="{ 'is-invalid': Boolean(fieldErrors.questions) }">
            <div class="picker-tabs" role="tablist" aria-label="Pilih subtes">
              <button
                v-for="cat in (['TWK', 'TIU', 'TKP'] as QuestionCategory[])"
                :key="cat"
                type="button"
                role="tab"
                class="picker-tab"
                :class="{
                  active: pickerTab === cat,
                  complete: selectedCounts[cat] === targetByCategory[cat],
                }"
                :aria-selected="pickerTab === cat"
                @click="pickerTab = cat"
              >
                <strong>{{ cat }}</strong>
                <span class="tabular-nums">{{ selectedCounts[cat] }} / {{ targetByCategory[cat] }}</span>
              </button>
            </div>

            <div class="picker-toolbar">
              <div class="search-wrap picker-search">
                <Search :size="14" :stroke-width="2" class="search-icon" aria-hidden="true" />
                <input
                  v-model="pickerSearch"
                  type="search"
                  class="search-input"
                  :placeholder="`Cari soal ${pickerTab}...`"
                />
              </div>
              <button
                type="button"
                class="secondary-btn with-icon auto-pick-btn"
                :disabled="poolLoading || selectedCounts[pickerTab] >= targetByCategory[pickerTab]"
                @click="autoPickForActiveTab"
              >
                <Shuffle :size="14" :stroke-width="2" aria-hidden="true" />
                <span>Pilih Otomatis</span>
              </button>
            </div>

            <div v-if="poolLoading" class="picker-state">Memuat daftar soal aktif...</div>
            <div v-else-if="poolByActiveTab.length === 0" class="picker-state">
              Tidak ada soal {{ pickerTab }} yang cocok.
            </div>
            <div v-else class="picker-list">
              <label
                v-for="q in poolByActiveTab"
                :key="q.id"
                class="picker-item"
                :class="{ selected: isQuestionSelected(q.id) }"
              >
                <input
                  type="checkbox"
                  class="row-checkbox"
                  :checked="isQuestionSelected(q.id)"
                  @change="toggleQuestionSelection(q)"
                />
                <div class="picker-copy">
                  <div class="picker-meta">
                    <span class="badge tone-neutral">{{ q.topic }}</span>
                    <span class="badge tone-neutral">{{ difficultyLabel(q.difficulty) }}</span>
                    <span v-if="isSuperAdmin && q.creator_name" class="creator-tag">{{ q.creator_name }}</span>
                  </div>
                  <p>{{ q.prompt }}</p>
                </div>
              </label>
            </div>
          </div>
          <span v-if="fieldErrors.questions" class="field-error" role="alert">{{ fieldErrors.questions }}</span>

          <div v-if="isSuperAdmin" class="status-editor-block">
            <span class="field-label">Status Verifikasi Paket</span>
            <div class="status-choice-grid" role="radiogroup" aria-label="Status paket">
              <button
                type="button"
                class="status-choice"
                :class="{ active: formStatus === QUESTION_STATUS.PENDING, 'tone-pending': true }"
                role="radio"
                :aria-checked="formStatus === QUESTION_STATUS.PENDING"
                @click="formStatus = QUESTION_STATUS.PENDING"
              >
                <strong>Menunggu Cek</strong>
                <small>Tahan untuk dicek</small>
              </button>
              <button
                type="button"
                class="status-choice"
                :class="{ active: formStatus === QUESTION_STATUS.ACTIVE, 'tone-active': true }"
                role="radio"
                :aria-checked="formStatus === QUESTION_STATUS.ACTIVE"
                @click="formStatus = QUESTION_STATUS.ACTIVE"
              >
                <strong>Aktif</strong>
                <small>Disetujui & siap dipakai</small>
              </button>
              <button
                type="button"
                class="status-choice"
                :class="{ active: formStatus === QUESTION_STATUS.REVISION, 'tone-revision': true }"
                role="radio"
                :aria-checked="formStatus === QUESTION_STATUS.REVISION"
                @click="formStatus = QUESTION_STATUS.REVISION"
              >
                <strong>Perlu Revisi</strong>
                <small>Minta edit ulang</small>
              </button>
            </div>
            <label v-if="formStatus === QUESTION_STATUS.REVISION" class="field">
              <span class="field-label">Catatan Revisi (Opsional)</span>
              <textarea
                v-model="formReviewNote"
                rows="2"
                maxlength="500"
                placeholder="Contoh: Ganti soal TIU no 5 atau sesuaikan nama dan deskripsi paket..."
              ></textarea>
            </label>
          </div>

          <div
            v-else
            class="review-info-banner"
            :class="{
              'is-revision': editingId && editingInitialStatus === QUESTION_STATUS.REVISION,
              'is-pending': !editingId || editingInitialStatus === QUESTION_STATUS.PENDING,
              'is-active': editingId && editingInitialStatus === QUESTION_STATUS.ACTIVE,
            }"
            role="note"
          >
            <template v-if="!editingId">
              <strong>Status otomatis: Menunggu Cek Superadmin</strong>
              <p>Paket baru harus diperiksa superadmin terlebih dahulu sebelum aktif.</p>
            </template>
            <template v-else-if="editingInitialStatus === QUESTION_STATUS.REVISION">
              <strong>Paket ini diminta revisi oleh superadmin</strong>
              <p v-if="editingReviewNote">Catatan: "{{ editingReviewNote }}"</p>
              <p>Setelah perubahan disimpan, status otomatis kembali ke <em>Menunggu Cek</em>.</p>
            </template>
            <template v-else-if="editingInitialStatus === QUESTION_STATUS.ACTIVE">
              <strong>Paket saat ini Aktif</strong>
              <p>Jika Anda menyimpan perubahan, status paket akan kembali ke <em>Menunggu Cek</em> untuk diverifikasi ulang.</p>
            </template>
            <template v-else>
              <strong>Status saat ini: Menunggu Cek Superadmin</strong>
              <p>Anda masih dapat mengedit paket ini selagi menunggu pengecekan.</p>
            </template>
          </div>
        </form>

        <div class="modal-foot">
          <button type="button" class="secondary-btn" :disabled="saving" @click="closeModal">Batal</button>
          <button type="submit" form="package-modal-form" class="primary-btn" :disabled="saving">
            {{
              saving
                ? 'Menyimpan...'
                : editingId
                  ? isSuperAdmin
                    ? 'Simpan Perubahan'
                    : 'Simpan & Ajukan Cek'
                  : 'Simpan Paket'
            }}
          </button>
        </div>
      </div>
    </div>

    <!-- Modal Verifikasi Status Paket (Superadmin Only) -->
    <div v-if="reviewModalOpen && isSuperAdmin" class="modal-backdrop" @click.self="closeReviewModal">
      <div
        class="modal-card review-modal-card"
        role="dialog"
        aria-modal="true"
        aria-label="Ubah status verifikasi paket"
      >
        <div class="modal-head">
          <div>
            <h3>
              {{
                reviewTargetPackage
                  ? 'Verifikasi Status Paket'
                  : `Ubah Status (${reviewTargetIds.length} Paket)`
              }}
            </h3>
            <p class="modal-sub">
              {{
                reviewTargetPackage
                  ? `${reviewTargetPackage.title} · ${reviewTargetPackage.total_questions} soal`
                  : 'Terapkan status yang sama ke seluruh paket terpilih'
              }}
            </p>
          </div>
          <button
            type="button"
            class="icon-close"
            aria-label="Tutup modal verifikasi"
            :disabled="reviewSaving"
            @click="closeReviewModal"
          >
            <X :size="18" :stroke-width="2" aria-hidden="true" />
          </button>
        </div>

        <form id="review-package-status-form" class="modal-body" @submit.prevent="submitReviewStatus">
          <p v-if="reviewTargetPackage && reviewTargetPackage.description" class="review-prompt-preview">
            {{ reviewTargetPackage.description }}
          </p>

          <div class="status-choice-grid" role="radiogroup" aria-label="Pilih status verifikasi">
            <button
              type="button"
              class="status-choice"
              :class="{ active: reviewStatus === QUESTION_STATUS.PENDING, 'tone-pending': true }"
              role="radio"
              :aria-checked="reviewStatus === QUESTION_STATUS.PENDING"
              @click="reviewStatus = QUESTION_STATUS.PENDING"
            >
              <strong>Menunggu Cek</strong>
              <small>Tahan untuk dicek ulang</small>
            </button>
            <button
              type="button"
              class="status-choice"
              :class="{ active: reviewStatus === QUESTION_STATUS.ACTIVE, 'tone-active': true }"
              role="radio"
              :aria-checked="reviewStatus === QUESTION_STATUS.ACTIVE"
              @click="reviewStatus = QUESTION_STATUS.ACTIVE"
            >
              <strong>Aktif</strong>
              <small>Setujui & siap dipakai</small>
            </button>
            <button
              type="button"
              class="status-choice"
              :class="{ active: reviewStatus === QUESTION_STATUS.REVISION, 'tone-revision': true }"
              role="radio"
              :aria-checked="reviewStatus === QUESTION_STATUS.REVISION"
              @click="reviewStatus = QUESTION_STATUS.REVISION"
            >
              <strong>Perlu Revisi</strong>
              <small>Tolak & minta edit kembali</small>
            </button>
          </div>

          <label v-if="reviewStatus === QUESTION_STATUS.REVISION" class="field">
            <span class="field-label">Catatan Revisi untuk Pembuat Paket (Opsional)</span>
            <textarea
              v-model="reviewNote"
              rows="3"
              maxlength="500"
              placeholder="Tuliskan bagian yang perlu diperbaiki, misalnya komposisi soal atau deskripsi paket..."
            ></textarea>
          </label>
        </form>

        <div class="modal-foot">
          <button type="button" class="secondary-btn" :disabled="reviewSaving" @click="closeReviewModal">
            Batal
          </button>
          <button
            type="submit"
            form="review-package-status-form"
            class="primary-btn"
            :disabled="reviewSaving"
          >
            {{ reviewSaving ? 'Menyimpan...' : 'Simpan Status' }}
          </button>
        </div>
      </div>
    </div>
  </section>
</template>

<style scoped>
.bank-page {
  display: flex;
  flex-direction: column;
  gap: 16px;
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
  font-size: 1.15rem;
  font-weight: 700;
  letter-spacing: -0.02em;
}

.header-copy p {
  margin: 4px 0 0;
  font-size: 0.84rem;
  color: var(--text-muted);
}

/* Availability Strip */
.quota-grid {
  display: grid;
  grid-template-columns: repeat(3, minmax(0, 1fr));
  gap: 10px;
}

.quota-card {
  padding: 13px 15px;
  border-radius: var(--radius-md);
  border: 1px solid var(--border);
  background: var(--surface);
  display: flex;
  flex-direction: column;
  gap: 8px;
}

.quota-top {
  display: flex;
  align-items: baseline;
  justify-content: space-between;
  gap: 8px;
}

.quota-label {
  display: flex;
  flex-direction: column;
  gap: 1px;
  min-width: 0;
}

.quota-label strong {
  font-size: 0.88rem;
  font-weight: 700;
}

.quota-label span {
  font-size: 0.72rem;
  color: var(--text-muted);
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
}

.quota-count {
  font-size: 0.96rem;
  font-weight: 700;
  white-space: nowrap;
}

.quota-count.ready {
  color: var(--status-correct);
}

.quota-track {
  width: 100%;
  height: 5px;
  border-radius: var(--radius-pill);
  background: var(--surface-muted);
  overflow: hidden;
}

.quota-fill {
  height: 100%;
  border-radius: var(--radius-pill);
  background: var(--accent);
  transition: width 220ms ease;
}

.quota-fill.ready {
  background: var(--status-correct);
}

.quota-hint {
  font-size: 0.72rem;
  color: var(--text-muted);
}

/* Toolbar */
.toolbar {
  display: flex;
  align-items: center;
  gap: 10px;
  flex-wrap: wrap;
}

.search-wrap {
  position: relative;
  flex: 1 1 220px;
  min-width: 180px;
}

.search-icon {
  position: absolute;
  left: 11px;
  top: 50%;
  transform: translateY(-50%);
  color: var(--text-muted);
  pointer-events: none;
}

.search-input {
  width: 100%;
  min-height: 36px;
  padding: 0 12px 0 34px;
  border-radius: var(--radius-sm);
  border: 1px solid var(--border);
  background: var(--surface);
  color: var(--text);
  font: inherit;
  font-size: 0.83rem;
}

.search-input:focus-visible,
.filter-select:focus-visible {
  outline: 2px solid var(--accent);
  outline-offset: 1px;
}

.filter-select {
  flex: 0 1 160px;
  min-width: 140px;
  min-height: 36px;
  padding: 0 10px;
  border-radius: var(--radius-sm);
  border: 1px solid var(--border);
  background: var(--surface);
  color: var(--text);
  font: inherit;
  font-size: 0.82rem;
}

.select-search {
  position: relative;
  flex: 0 1 220px;
  min-width: 190px;
}

.select-search-trigger {
  width: 100%;
  min-height: 36px;
  padding: 0 10px 0 12px;
  border-radius: var(--radius-sm);
  border: 1px solid var(--border);
  background: var(--surface);
  color: var(--text);
  font: inherit;
  font-size: 0.82rem;
  display: inline-flex;
  align-items: center;
  justify-content: space-between;
  gap: 8px;
  cursor: pointer;
}

.select-search-trigger.has-value {
  border-color: color-mix(in srgb, var(--accent) 55%, var(--border));
  background: var(--accent-soft);
  color: var(--accent);
  font-weight: 600;
}

.trigger-text {
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.trigger-icon {
  flex-shrink: 0;
  color: var(--text-muted);
  transition: transform 150ms ease;
}

.select-search-trigger.open .trigger-icon {
  transform: rotate(180deg);
}

.select-search-menu {
  position: absolute;
  top: calc(100% + 6px);
  right: 0;
  z-index: 40;
  width: min(280px, 90vw);
  border-radius: var(--radius-sm);
  border: 1px solid var(--border-strong);
  background: var(--surface-elevated);
  box-shadow: var(--shadow-md);
  overflow: hidden;
}

.select-search-box {
  position: relative;
  padding: 8px;
  border-bottom: 1px solid var(--border);
  background: var(--surface-subtle);
}

.ss-icon {
  position: absolute;
  left: 17px;
  top: 50%;
  transform: translateY(-50%);
  color: var(--text-muted);
  pointer-events: none;
}

.ss-input {
  width: 100%;
  min-height: 32px;
  padding: 0 10px 0 30px;
  border-radius: var(--radius-sm);
  border: 1px solid var(--border);
  background: var(--surface);
  color: var(--text);
  font: inherit;
  font-size: 0.8rem;
}

.ss-options {
  max-height: 220px;
  overflow-y: auto;
  padding: 4px;
  display: flex;
  flex-direction: column;
  gap: 2px;
}

.ss-option {
  width: 100%;
  padding: 7px 10px;
  border: none;
  border-radius: 6px;
  background: transparent;
  color: var(--text);
  font: inherit;
  font-size: 0.81rem;
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 8px;
  text-align: left;
  cursor: pointer;
}

.ss-option:hover {
  background: var(--surface-muted);
}

.ss-option.selected {
  background: var(--accent-soft);
  color: var(--accent);
  font-weight: 600;
}

.ss-opt-copy {
  display: flex;
  flex-direction: column;
  min-width: 0;
}

.ss-opt-copy small {
  font-size: 0.71rem;
  color: var(--text-muted);
}

.ss-empty {
  margin: 0;
  padding: 12px 10px;
  text-align: center;
  font-size: 0.78rem;
  color: var(--text-muted);
}

.reset-link {
  min-height: 36px;
  padding: 0 8px;
  border: none;
  background: transparent;
  color: var(--accent);
  font: inherit;
  font-size: 0.8rem;
  font-weight: 600;
  cursor: pointer;
}

/* Card & Table */
.panel-card {
  border-radius: var(--radius-md);
  border: 1px solid var(--border);
  background: var(--surface);
  overflow: hidden;
}

.card-head {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 12px;
  padding: 14px 16px;
  border-bottom: 1px solid var(--border);
  flex-wrap: wrap;
}

.card-title-wrap {
  display: inline-flex;
  align-items: center;
  gap: 8px;
}

.card-title-wrap h3 {
  margin: 0;
  font-size: 0.94rem;
  font-weight: 700;
}

.total-pill {
  padding: 2px 8px;
  border-radius: var(--radius-pill);
  background: var(--surface-muted);
  color: var(--text-muted);
  font-size: 0.72rem;
  font-weight: 600;
}

.card-actions {
  display: flex;
  align-items: center;
  gap: 8px;
  flex-wrap: wrap;
}

.primary-btn,
.secondary-btn {
  min-height: 38px;
  padding: 0 14px;
  border-radius: var(--radius-sm);
  font: inherit;
  font-size: 0.82rem;
  font-weight: 600;
  cursor: pointer;
  transition: background-color 150ms ease, opacity 150ms ease;
}

.primary-btn {
  border: 1px solid var(--primary-border);
  background: var(--primary);
  color: var(--primary-contrast);
}

.primary-btn:hover:not(:disabled) {
  background: var(--primary-hover);
}

.secondary-btn {
  border: 1px solid var(--border);
  background: var(--surface);
  color: var(--text);
}

.secondary-btn:hover:not(:disabled) {
  background: var(--surface-muted);
}

.primary-btn:disabled,
.secondary-btn:disabled {
  opacity: 0.55;
  cursor: default;
}

.with-icon {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  gap: 6px;
}

.icon-spin {
  animation: spin 0.8s linear infinite;
}

@keyframes spin {
  to {
    transform: rotate(360deg);
  }
}

.alert-box,
.state-box {
  padding: 20px 16px;
  font-size: 0.85rem;
  color: var(--text-muted);
  text-align: center;
}

.alert-box {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 12px;
  color: var(--status-danger);
  text-align: left;
}

.empty-state {
  display: flex;
  flex-direction: column;
  align-items: center;
  gap: 10px;
}

.empty-state p {
  margin: 0;
}

.retry-btn {
  min-height: 32px;
  padding: 0 12px;
  border-radius: var(--radius-sm);
  border: 1px solid currentColor;
  background: transparent;
  color: inherit;
  font: inherit;
  font-size: 0.8rem;
  font-weight: 600;
  cursor: pointer;
}

.bulk-bar {
  margin: 14px 16px 0;
  padding: 10px 14px;
  border-radius: var(--radius-sm);
  border: 1px solid color-mix(in srgb, var(--accent) 35%, var(--border));
  background: var(--accent-soft);
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 10px;
  flex-wrap: wrap;
}

.bulk-count {
  font-size: 0.82rem;
}

.bulk-actions {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  flex-wrap: wrap;
}

.bulk-btn {
  min-height: 30px;
  padding: 0 11px;
  border-radius: var(--radius-sm);
  border: 1px solid var(--border);
  background: var(--surface);
  color: var(--text);
  font: inherit;
  font-size: 0.76rem;
  font-weight: 600;
  cursor: pointer;
}

.bulk-btn.success {
  color: var(--status-correct);
  border-color: color-mix(in srgb, var(--status-correct) 40%, var(--border));
}

.bulk-btn.warn {
  color: var(--status-flagged);
  border-color: color-mix(in srgb, var(--status-flagged) 42%, var(--border));
}

.bulk-btn.danger {
  color: var(--status-danger);
  border-color: color-mix(in srgb, var(--status-danger) 40%, var(--border));
}

.bulk-clear {
  min-height: 30px;
  padding: 0 8px;
  border: none;
  background: transparent;
  color: var(--text-muted);
  font: inherit;
  font-size: 0.76rem;
  font-weight: 600;
  cursor: pointer;
}

.table-wrap {
  margin: 14px 16px;
  border: 1px solid var(--border);
  border-radius: var(--radius-sm);
  overflow-x: auto;
}

table {
  width: 100%;
  border-collapse: collapse;
  font-size: 0.84rem;
}

thead {
  background: var(--surface-subtle);
}

th,
td {
  padding: 12px 16px;
  text-align: left;
  border-bottom: 1px solid var(--border);
  vertical-align: middle;
}

th {
  font-size: 0.74rem;
  font-weight: 600;
  text-transform: uppercase;
  letter-spacing: 0.04em;
  color: var(--text-muted);
  white-space: nowrap;
}

tbody tr:last-child td {
  border-bottom: none;
}

tbody tr:hover {
  background: var(--surface-subtle);
}

.check-col {
  width: 44px;
  padding-left: 14px;
  padding-right: 6px;
  text-align: center;
}

.row-checkbox {
  width: 16px;
  height: 16px;
  margin: 0;
  accent-color: var(--accent);
  cursor: pointer;
  vertical-align: middle;
}

.row-pending td {
  opacity: 0.88;
}

.row-revision td {
  background: color-mix(in srgb, var(--status-danger) 3%, transparent);
}

.row-selected td {
  background: color-mix(in srgb, var(--accent-soft) 55%, transparent);
}

.pkg-title-cell {
  display: flex;
  flex-direction: column;
  gap: 2px;
  min-width: 180px;
}

.pkg-title-row {
  display: flex;
  align-items: center;
  gap: 8px;
  flex-wrap: wrap;
}

.pkg-title-row strong {
  font-weight: 600;
}

.tryout-active-badge {
  display: inline-flex;
  align-items: center;
  padding: 2px 8px;
  border-radius: var(--radius-pill);
  background: var(--accent-soft);
  color: var(--accent);
  border: 1px solid color-mix(in srgb, var(--accent) 28%, transparent);
  font-size: 0.7rem;
  font-weight: 700;
  white-space: nowrap;
}

.pkg-title-cell span:not(.tryout-active-badge) {
  font-size: 0.75rem;
  color: var(--text-muted);
  max-width: 320px;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.pkg-title-cell span.revision-inline-note {
  margin-top: 2px;
  font-size: 0.72rem;
  color: var(--status-danger);
}

.comp-pills {
  display: inline-flex;
  align-items: center;
  gap: 5px;
}

.nowrap {
  white-space: nowrap;
}

.muted {
  color: var(--text-muted);
}

.actions-col {
  width: 1%;
  text-align: right;
  white-space: nowrap;
}

.row-actions {
  display: inline-flex;
  align-items: center;
  gap: 6px;
}

.action-btn {
  min-height: 30px;
  padding: 0 10px;
  border-radius: var(--radius-sm);
  border: 1px solid var(--border);
  background: var(--surface);
  color: var(--text);
  font: inherit;
  font-size: 0.76rem;
  font-weight: 600;
  cursor: pointer;
}

.action-btn:hover {
  background: var(--surface-muted);
}

.action-btn.danger {
  color: var(--status-danger);
}

.badge {
  display: inline-flex;
  align-items: center;
  padding: 2px 8px;
  border-radius: var(--radius-pill);
  font-size: 0.72rem;
  font-weight: 600;
  white-space: nowrap;
}

.tone-accent {
  background: var(--accent-soft);
  color: var(--accent);
}

.tone-neutral {
  background: var(--surface-muted);
  color: var(--text-muted);
}

.status-toggle {
  min-height: 26px;
  padding: 0 9px;
  border-radius: var(--radius-pill);
  border: 1px solid var(--border);
  background: var(--surface);
  font: inherit;
  font-size: 0.72rem;
  font-weight: 600;
  display: inline-flex;
  align-items: center;
  gap: 6px;
  cursor: pointer;
  transition: background-color 150ms ease, border-color 150ms ease, color 150ms ease;
}

.status-toggle:disabled {
  opacity: 0.55;
  cursor: default;
}

.status-toggle.is-active {
  border-color: color-mix(in srgb, var(--status-correct) 35%, var(--border));
  background: color-mix(in srgb, var(--status-correct) 10%, transparent);
  color: var(--status-correct);
}

.status-toggle.is-pending {
  border-color: color-mix(in srgb, var(--status-flagged) 38%, var(--border));
  background: color-mix(in srgb, var(--status-flagged) 10%, transparent);
  color: var(--status-flagged);
}

.status-toggle.is-revision {
  border-color: color-mix(in srgb, var(--status-danger) 38%, var(--border));
  background: color-mix(in srgb, var(--status-danger) 10%, transparent);
  color: var(--status-danger);
}

.status-toggle.is-readonly {
  cursor: default;
}

.status-dot {
  width: 6px;
  height: 6px;
  border-radius: 50%;
  background: currentColor;
}

/* Modals */
.modal-backdrop {
  position: fixed;
  inset: 0;
  z-index: 60;
  background: var(--overlay-bg);
  backdrop-filter: blur(6px);
  display: flex;
  align-items: center;
  justify-content: center;
  padding: 16px;
}

.modal-card {
  width: min(680px, 100%);
  max-height: min(92vh, 880px);
  display: flex;
  flex-direction: column;
  border-radius: var(--radius-md);
  border: 1px solid var(--border-strong);
  background: var(--surface-elevated);
  box-shadow: var(--shadow-lg);
  overflow: hidden;
}

.modal-sm {
  width: min(460px, 100%);
}

.modal-lg {
  width: min(760px, 100%);
}

.modal-head {
  display: flex;
  align-items: flex-start;
  justify-content: space-between;
  gap: 12px;
  padding: 16px 20px;
  border-bottom: 1px solid var(--border);
}

.modal-head h3 {
  margin: 0;
  font-size: 1rem;
  font-weight: 700;
}

.modal-sub {
  margin: 2px 0 0;
  font-size: 0.78rem;
  color: var(--text-muted);
}

.shortage-head {
  display: flex;
  align-items: flex-start;
  gap: 10px;
}

.warn-icon {
  width: 34px;
  height: 34px;
  border-radius: var(--radius-sm);
  background: color-mix(in srgb, var(--status-flagged) 14%, transparent);
  color: var(--status-flagged);
  display: inline-flex;
  align-items: center;
  justify-content: center;
  flex-shrink: 0;
}

.shortage-intro {
  margin: 0;
  font-size: 0.84rem;
  color: var(--text);
  line-height: 1.5;
}

.shortage-list {
  margin: 0;
  padding: 0;
  list-style: none;
  display: flex;
  flex-direction: column;
  gap: 8px;
}

.shortage-item {
  padding: 10px 12px;
  border-radius: var(--radius-sm);
  border: 1px solid var(--border);
  background: var(--surface-subtle);
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 10px;
  font-size: 0.83rem;
}

.shortage-badge {
  font-size: 0.76rem;
  font-weight: 600;
  color: var(--status-danger);
  white-space: nowrap;
}

.icon-close {
  width: 34px;
  height: 34px;
  border: none;
  border-radius: var(--radius-sm);
  background: transparent;
  color: var(--text-muted);
  display: inline-flex;
  align-items: center;
  justify-content: center;
  cursor: pointer;
}

.icon-close:hover:not(:disabled) {
  background: var(--surface-muted);
  color: var(--text);
}

.modal-body {
  padding: 18px 20px;
  overflow-y: auto;
  display: flex;
  flex-direction: column;
  gap: 14px;
}

.modal-foot {
  display: flex;
  align-items: center;
  justify-content: flex-end;
  gap: 8px;
  padding: 14px 20px;
  border-top: 1px solid var(--border);
  background: var(--surface-subtle);
}

.field {
  display: flex;
  flex-direction: column;
  gap: 6px;
}

.field-label {
  font-size: 0.78rem;
  font-weight: 600;
  color: var(--text-muted);
}

.field-row {
  display: grid;
  grid-template-columns: minmax(0, 1fr) 150px;
  gap: 12px;
}

.field input,
.field textarea {
  width: 100%;
  min-height: 38px;
  padding: 8px 11px;
  border-radius: var(--radius-sm);
  border: 1px solid var(--border);
  background: var(--bg);
  color: var(--text);
  font: inherit;
  font-size: 0.84rem;
}

.field textarea {
  line-height: 1.5;
  resize: vertical;
}

.field input.is-invalid,
.picker-block.is-invalid {
  border-color: var(--status-danger);
}

.field-error {
  font-size: 0.74rem;
  font-weight: 500;
  color: var(--status-danger);
}

/* Subtest Picker */
.picker-block {
  border: 1px solid var(--border);
  border-radius: var(--radius-sm);
  overflow: hidden;
  display: flex;
  flex-direction: column;
}

.picker-tabs {
  display: grid;
  grid-template-columns: repeat(3, minmax(0, 1fr));
  border-bottom: 1px solid var(--border);
  background: var(--surface-subtle);
}

.picker-tab {
  padding: 10px 12px;
  border: none;
  border-right: 1px solid var(--border);
  background: transparent;
  color: var(--text-muted);
  font: inherit;
  display: flex;
  align-items: center;
  justify-content: center;
  gap: 8px;
  cursor: pointer;
}

.picker-tab:last-child {
  border-right: none;
}

.picker-tab strong {
  font-size: 0.84rem;
  color: var(--text);
}

.picker-tab span {
  font-size: 0.76rem;
  font-weight: 600;
}

.picker-tab.complete span {
  color: var(--status-correct);
}

.picker-tab.active {
  background: var(--accent-soft);
  color: var(--accent);
}

.picker-tab.active strong {
  color: var(--accent);
}

.picker-toolbar {
  display: flex;
  align-items: center;
  gap: 8px;
  padding: 10px 12px;
  border-bottom: 1px solid var(--border);
  flex-wrap: wrap;
}

.picker-search {
  min-width: 160px;
}

.auto-pick-btn {
  min-height: 36px;
  font-size: 0.78rem;
  padding: 0 12px;
}

.picker-state {
  padding: 20px 14px;
  text-align: center;
  font-size: 0.82rem;
  color: var(--text-muted);
}

.picker-list {
  max-height: 280px;
  overflow-y: auto;
  display: flex;
  flex-direction: column;
}

.picker-item {
  display: flex;
  align-items: flex-start;
  gap: 10px;
  padding: 10px 12px;
  border-bottom: 1px solid var(--border);
  cursor: pointer;
}

.picker-item:last-child {
  border-bottom: none;
}

.picker-item:hover {
  background: var(--surface-subtle);
}

.picker-item.selected {
  background: color-mix(in srgb, var(--accent-soft) 50%, transparent);
}

.picker-item .row-checkbox {
  margin-top: 3px;
  flex-shrink: 0;
}

.picker-copy {
  display: flex;
  flex-direction: column;
  gap: 4px;
  min-width: 0;
  flex: 1;
}

.picker-meta {
  display: flex;
  align-items: center;
  gap: 6px;
  flex-wrap: wrap;
}

.creator-tag {
  font-size: 0.72rem;
  color: var(--text-muted);
}

.picker-copy p {
  margin: 0;
  font-size: 0.82rem;
  line-height: 1.45;
  color: var(--text);
}

/* 3-State Review Status Controls inside Modal */
.status-editor-block {
  display: flex;
  flex-direction: column;
  gap: 8px;
}

.status-choice-grid {
  display: grid;
  grid-template-columns: repeat(3, minmax(0, 1fr));
  gap: 8px;
}

.status-choice {
  display: flex;
  flex-direction: column;
  align-items: flex-start;
  gap: 2px;
  padding: 10px 12px;
  border-radius: var(--radius-sm);
  border: 1px solid var(--border);
  background: var(--bg);
  color: var(--text-muted);
  font: inherit;
  text-align: left;
  cursor: pointer;
  transition: border-color 150ms ease, background-color 150ms ease, color 150ms ease;
}

.status-choice strong {
  font-size: 0.81rem;
  font-weight: 700;
  color: var(--text);
}

.status-choice small {
  font-size: 0.71rem;
  color: var(--text-muted);
}

.status-choice.active.tone-pending {
  border-color: var(--status-flagged);
  background: color-mix(in srgb, var(--status-flagged) 10%, transparent);
}

.status-choice.active.tone-pending strong {
  color: var(--status-flagged);
}

.status-choice.active.tone-active {
  border-color: var(--status-correct);
  background: color-mix(in srgb, var(--status-correct) 10%, transparent);
}

.status-choice.active.tone-active strong {
  color: var(--status-correct);
}

.status-choice.active.tone-revision {
  border-color: var(--status-danger);
  background: color-mix(in srgb, var(--status-danger) 10%, transparent);
}

.status-choice.active.tone-revision strong {
  color: var(--status-danger);
}

.review-info-banner {
  padding: 11px 13px;
  border-radius: var(--radius-sm);
  border: 1px solid var(--border);
  background: var(--surface-subtle);
  display: flex;
  flex-direction: column;
  gap: 3px;
}

.review-info-banner strong {
  font-size: 0.82rem;
  color: var(--text);
}

.review-info-banner p {
  margin: 0;
  font-size: 0.76rem;
  line-height: 1.45;
  color: var(--text-muted);
}

.review-info-banner.is-pending {
  border-color: color-mix(in srgb, var(--status-flagged) 38%, var(--border));
  background: color-mix(in srgb, var(--status-flagged) 8%, transparent);
}

.review-info-banner.is-pending strong {
  color: var(--status-flagged);
}

.review-info-banner.is-revision {
  border-color: color-mix(in srgb, var(--status-danger) 40%, var(--border));
  background: color-mix(in srgb, var(--status-danger) 8%, transparent);
}

.review-info-banner.is-revision strong {
  color: var(--status-danger);
}

.review-info-banner.is-active {
  border-color: color-mix(in srgb, var(--status-correct) 38%, var(--border));
  background: color-mix(in srgb, var(--status-correct) 8%, transparent);
}

.review-info-banner.is-active strong {
  color: var(--status-correct);
}

.review-modal-card {
  width: min(520px, 100%);
}

.review-prompt-preview {
  margin: 0;
  padding: 10px 12px;
  border-radius: var(--radius-sm);
  border: 1px solid var(--border);
  background: var(--surface-subtle);
  font-size: 0.82rem;
  line-height: 1.5;
  color: var(--text);
  display: -webkit-box;
  -webkit-line-clamp: 3;
  -webkit-box-orient: vertical;
  overflow: hidden;
}

@media (max-width: 720px) {
  .quota-grid,
  .field-row,
  .status-choice-grid {
    grid-template-columns: 1fr;
  }

  .card-head {
    align-items: stretch;
  }

  .card-actions {
    width: 100%;
  }

  .card-actions .primary-btn,
  .card-actions .secondary-btn {
    flex: 1 1 auto;
  }

  .search-wrap,
  .filter-select,
  .select-search {
    flex: 1 1 100%;
    min-width: 0;
  }

  .select-search-menu {
    left: 0;
    right: 0;
    width: 100%;
  }
}
</style>
