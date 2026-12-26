<script setup lang="ts">
import { computed, nextTick, onBeforeUnmount, onMounted, reactive, ref, watch } from 'vue'
import {
  Check,
  ChevronDown,
  ImagePlus,
  Info,
  Pencil,
  Plus,
  RefreshCw,
  Search,
  Trash2,
  X,
} from '@lucide/vue'
import AppPagination from '../../../components/AppPagination.vue'
import {
  api,
  ApiError,
  QUESTION_STATUS,
  resolveAssetUrl,
  type AdminQuestion,
  type AdminQuestionOption,
  type OptionKey,
  type QuestionCategory,
  type QuestionCategoryQuota,
  type QuestionCreatorOption,
  type QuestionDifficulty,
  type QuestionStatus,
} from '../../../lib/api'
import { currentUser, isSuperAdmin } from '../../../lib/auth'
import { alertError, confirmAction, toastSuccess } from '../../../lib/alert'

const DEFAULT_PAGE_SIZE = 10

const TOPIC_SUGGESTIONS: Record<QuestionCategory, string[]> = {
  TWK: ['Pancasila', 'UUD 1945', 'NKRI', 'Bhinneka Tunggal Ika', 'Nasionalisme', 'Integritas', 'Bela Negara', 'Bahasa Indonesia'],
  TIU: ['Silogisme', 'Analogi', 'Deret Angka', 'Berhitung Cepat', 'Perbandingan', 'Penalaran Analitis', 'Figural'],
  TKP: ['Pelayanan Publik', 'Jejaring Kerja', 'Sosial Budaya', 'TIK', 'Profesionalisme', 'Anti Radikalisme'],
}

interface CategoryGuide {
  title: string
  summary: string
  criteria: string
  scoring: string
}

const CATEGORY_GUIDES: Record<QuestionCategory, CategoryGuide> = {
  TWK: {
    title: 'TWK — Tes Wawasan Kebangsaan',
    summary: 'Menguji pemahaman nilai kebangsaan, konstitusi, dan semangat bela negara sebagai calon ASN.',
    criteria: 'Pancasila, UUD 1945, NKRI, Bhinneka Tunggal Ika, Nasionalisme, Integritas, Bela Negara, Bahasa Indonesia.',
    scoring: 'Tepat 1 jawaban benar bernilai +5; salah atau kosong bernilai 0.',
  },
  TIU: {
    title: 'TIU — Tes Intelegensia Umum',
    summary: 'Menguji kemampuan berpikir logis, verbal, hitungan cepat, serta pola/gambar.',
    criteria: 'Silogisme, Analogi, Deret Angka, Berhitung Cepat, Perbandingan, Penalaran Analitis, Figural.',
    scoring: 'Tepat 1 jawaban benar bernilai +5; salah atau kosong bernilai 0.',
  },
  TKP: {
    title: 'TKP — Tes Karakteristik Pribadi',
    summary: 'Mengukur sikap, perilaku kerja, dan cara mengambil keputusan. Tidak ada jawaban benar/salah mutlak.',
    criteria: 'Pelayanan Publik, Jejaring Kerja, Sosial Budaya, TIK, Profesionalisme, Anti Radikalisme.',
    scoring: 'Setiap opsi A–E diberi skor unik 1 sampai 5 (paling ideal = 5, kurang ideal = 1).',
  },
}

const activeInfoCat = ref<QuestionCategory | null>(null)
const pinnedInfoCat = ref<QuestionCategory | null>(null)

function showCategoryInfo(cat: QuestionCategory) {
  activeInfoCat.value = cat
}

function hideCategoryInfo(cat: QuestionCategory) {
  if (pinnedInfoCat.value === cat) return
  if (activeInfoCat.value === cat) {
    activeInfoCat.value = null
  }
}

function toggleCategoryInfo(cat: QuestionCategory) {
  if (pinnedInfoCat.value === cat) {
    pinnedInfoCat.value = null
    activeInfoCat.value = null
    return
  }
  pinnedInfoCat.value = cat
  activeInfoCat.value = cat
}

// Table & Filter State
const questions = ref<AdminQuestion[]>([])
const summary = ref<QuestionCategoryQuota[]>([])
const creators = ref<QuestionCreatorOption[]>([])
const total = ref(0)
const pageSize = ref<number | 'all'>(DEFAULT_PAGE_SIZE)
const offset = ref(0)
const loading = ref(true)
const refreshing = ref(false)
const togglingId = ref<string | null>(null)
const selectedIds = ref<string[]>([])
const bulkBusy = ref(false)
const errorMsg = ref('')

const searchQuery = ref('')
const filterCategory = ref<QuestionCategory | ''>('')
const filterDifficulty = ref<QuestionDifficulty | ''>('')
const filterStatus = ref<'0' | '1' | '2' | ''>('')
const filterUserId = ref('')
let searchTimer: number | null = null

// Searchable Creator Filter Dropdown State (Superadmin)
const creatorSelectOpen = ref(false)
const creatorSearch = ref('')
const creatorSelectRef = ref<HTMLElement | null>(null)
const creatorSearchInputRef = ref<HTMLInputElement | null>(null)

// Modal State
const modalOpen = ref(false)
const editingId = ref<string | null>(null)
const saving = ref(false)
const modalFormRef = ref<HTMLFormElement | null>(null)

interface FormFieldErrors {
  topic: string
  image_url: string
  prompt: string
  optionTexts: Partial<Record<OptionKey, string>>
  optionsScore: string
  explanation: string
}

const fieldErrors = reactive<FormFieldErrors>({
  topic: '',
  image_url: '',
  prompt: '',
  optionTexts: {},
  optionsScore: '',
  explanation: '',
})

function clearFieldErrors() {
  fieldErrors.topic = ''
  fieldErrors.image_url = ''
  fieldErrors.prompt = ''
  fieldErrors.optionTexts = {}
  fieldErrors.optionsScore = ''
  fieldErrors.explanation = ''
}

const formCategory = ref<QuestionCategory>('TWK')
const formTopic = ref('')
const formDifficulty = ref<QuestionDifficulty>('medium')
const formPrompt = ref('')
const formImageUrl = ref('')
const uploadingImage = ref(false)
const dragOverImage = ref(false)
const imageInputRef = ref<HTMLInputElement | null>(null)
const formExplanation = ref('')
const formStatus = ref<QuestionStatus>(QUESTION_STATUS.PENDING)
const formReviewNote = ref('')
const editingInitialStatus = ref<QuestionStatus>(QUESTION_STATUS.PENDING)
const editingReviewNote = ref<string | null>(null)
const formCorrectKey = ref<OptionKey>('A')

// Superadmin Review / Status Modal State (single or bulk)
const reviewModalOpen = ref(false)
const reviewTargetQuestion = ref<AdminQuestion | null>(null)
const reviewTargetIds = ref<string[]>([])
const reviewStatus = ref<QuestionStatus>(QUESTION_STATUS.ACTIVE)
const reviewNote = ref('')
const reviewSaving = ref(false)
const formOptions = reactive<AdminQuestionOption[]>([
  { key: 'A', text: '', score: 5 },
  { key: 'B', text: '', score: 0 },
  { key: 'C', text: '', score: 0 },
  { key: 'D', text: '', score: 0 },
  { key: 'E', text: '', score: 0 },
])

const activeFilterCount = computed(() => {
  let count = 0
  if (filterCategory.value) count++
  if (filterDifficulty.value) count++
  if (filterStatus.value) count++
  if (isSuperAdmin.value && filterUserId.value) count++
  return count
})

function quotaPercent(item: QuestionCategoryQuota): number {
  if (item.target <= 0) return 0
  return Math.min(100, Math.round((item.active / item.target) * 100))
}

function quotaName(cat: QuestionCategory): string {
  if (cat === 'TWK') return 'Wawasan Kebangsaan'
  if (cat === 'TIU') return 'Intelegensia Umum'
  return 'Karakteristik Pribadi'
}

const hasAnyFilter = computed(() => activeFilterCount.value > 0 || Boolean(searchQuery.value.trim()))

const selectedCreatorLabel = computed(() => {
  if (!filterUserId.value) return 'Semua Pembuat'
  if (filterUserId.value === 'unassigned') return 'Sistem / Seeded'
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

const showUnassignedOption = computed(() => {
  const q = creatorSearch.value.trim().toLowerCase()
  if (!q) return true
  return 'sistem / seeded'.includes(q) || 'sistem'.includes(q) || 'seeded'.includes(q)
})

const currentTopics = computed(() => TOPIC_SUGGESTIONS[formCategory.value])

const suggestedId = computed(() => {
  const prefix = formCategory.value.toLowerCase()
  const topicSlug =
    formTopic.value
      .trim()
      .toLowerCase()
      .replace(/[^a-z0-9]+/g, '')
      .slice(0, 6) || 'umum'
  const suffix = Date.now().toString(36).slice(-4)
  return `${prefix}-${topicSlug}-${suffix}`
})

const effectiveId = computed(() => {
  if (editingId.value) return editingId.value
  return suggestedId.value
})

const isValidImageUrl = computed(() => {
  const raw = formImageUrl.value.trim()
  if (!raw) return true
  if (raw.startsWith('/')) return true
  try {
    const parsed = new URL(raw)
    return parsed.protocol === 'https:' || parsed.protocol === 'http:'
  } catch {
    return false
  }
})

const tkpScoreDuplicates = computed(() => {
  if (formCategory.value !== 'TKP') return []
  const seen = new Set<number>()
  const dup = new Set<number>()
  for (const opt of formOptions) {
    if (seen.has(opt.score)) dup.add(opt.score)
    seen.add(opt.score)
  }
  return [...dup]
})

const tkpScoresValid = computed(() => {
  if (formCategory.value !== 'TKP') return true
  const sorted = formOptions.map((o) => o.score).sort((a, b) => a - b)
  return sorted.join(',') === '1,2,3,4,5'
})

function difficultyLabel(val: QuestionDifficulty): string {
  if (val === 'easy') return 'Mudah'
  if (val === 'hard') return 'Sulit'
  return 'Sedang'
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

function roleLabel(role: string): string {
  if (role === 'superadmin') return 'Super Admin'
  if (role === 'admin') return 'Admin'
  return 'User'
}

function creatorLabel(q: AdminQuestion): string {
  if (q.creator_name) return q.creator_name
  if (q.user_id) return q.user_id.slice(0, 8)
  return 'Sistem / Seeded'
}

function syncBinaryScores() {
  for (const opt of formOptions) {
    opt.score = opt.key === formCorrectKey.value ? 5 : 0
  }
}

function assignSequentialTkpScores() {
  const scores = [5, 4, 3, 2, 1]
  formOptions.forEach((opt, i) => {
    opt.score = scores[i]
  })
  fieldErrors.optionsScore = ''
}

function selectCategory(next: QuestionCategory) {
  const prev = formCategory.value
  if (next === prev) return
  formCategory.value = next
  fieldErrors.optionsScore = ''
  if (next === 'TKP' && prev !== 'TKP') {
    assignSequentialTkpScores()
  } else if (next !== 'TKP' && prev === 'TKP') {
    syncBinaryScores()
  }
}

watch(formCorrectKey, () => {
  if (formCategory.value !== 'TKP') {
    syncBinaryScores()
  }
})

async function fetchQuestions(isRefresh = false) {
  if (isRefresh) {
    refreshing.value = true
  } else {
    loading.value = true
  }
  errorMsg.value = ''
  try {
    const res = await api.adminListQuestions({
      category: filterCategory.value,
      difficulty: filterDifficulty.value,
      is_active: filterStatus.value,
      user_id: isSuperAdmin.value ? filterUserId.value : undefined,
      search: searchQuery.value.trim() || undefined,
      limit: pageSize.value,
      offset: offset.value,
    })
    questions.value = res.questions
    total.value = res.total
    selectedIds.value = []
    if (Array.isArray(res.summary)) {
      summary.value = res.summary
    }
    if (isSuperAdmin.value && Array.isArray(res.creators)) {
      creators.value = res.creators
    }
    if (isRefresh) {
      toastSuccess('Data diperbarui', `${res.total} soal ditemukan.`)
    }
  } catch (err) {
    errorMsg.value = err instanceof ApiError ? err.message : 'Gagal memuat daftar soal.'
    alertError('Gagal Memuat Soal', errorMsg.value)
  } finally {
    loading.value = false
    refreshing.value = false
  }
}

function applyFilters() {
  offset.value = 0
  fetchQuestions(false)
}

function resetFilters() {
  searchQuery.value = ''
  filterCategory.value = ''
  filterDifficulty.value = ''
  filterStatus.value = ''
  filterUserId.value = ''
  creatorSearch.value = ''
  creatorSelectOpen.value = false
  offset.value = 0
  fetchQuestions(false)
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

function handleOutsideClick(e: MouseEvent) {
  const target = e.target as Element | null
  if (creatorSelectOpen.value && creatorSelectRef.value && target && !creatorSelectRef.value.contains(target)) {
    creatorSelectOpen.value = false
  }
  if (pinnedInfoCat.value && (!target || !target.closest('.seg-info-wrap'))) {
    pinnedInfoCat.value = null
    activeInfoCat.value = null
  }
}

function onSearchInput() {
  if (searchTimer !== null) window.clearTimeout(searchTimer)
  searchTimer = window.setTimeout(() => {
    offset.value = 0
    fetchQuestions(false)
  }, 300)
}

function handleOffsetChange(nextOffset: number) {
  offset.value = nextOffset
  fetchQuestions(false)
}

function handleLimitChange(nextLimit: number | 'all') {
  pageSize.value = nextLimit
  offset.value = 0
  fetchQuestions(false)
}

const MAX_IMAGE_BYTES = 2 * 1024 * 1024
const ALLOWED_IMAGE_MIMES = new Set(['image/jpeg', 'image/png', 'image/webp'])

const resolvedPreviewUrl = computed(() => resolveAssetUrl(formImageUrl.value.trim()))

function triggerImagePick() {
  if (uploadingImage.value) return
  imageInputRef.value?.click()
}

function removeQuestionImage() {
  formImageUrl.value = ''
  fieldErrors.image_url = ''
  if (imageInputRef.value) imageInputRef.value.value = ''
}

async function handleImageFile(file: File | undefined) {
  if (!file) return
  fieldErrors.image_url = ''
  if (!ALLOWED_IMAGE_MIMES.has(file.type)) {
    fieldErrors.image_url = 'Format gambar harus JPG, PNG, atau WebP.'
    return
  }
  if (file.size > MAX_IMAGE_BYTES) {
    fieldErrors.image_url = 'Ukuran gambar maksimal 2 MB.'
    return
  }

  uploadingImage.value = true
  try {
    const res = await api.adminUploadQuestionImage(file)
    formImageUrl.value = res.image_url
    toastSuccess('Gambar diunggah', 'Gambar soal siap disimpan.')
  } catch (err) {
    fieldErrors.image_url = err instanceof ApiError ? err.message : 'Gagal mengunggah gambar.'
  } finally {
    uploadingImage.value = false
    if (imageInputRef.value) imageInputRef.value.value = ''
  }
}

function onImageInputChange(e: Event) {
  const input = e.target as HTMLInputElement
  handleImageFile(input.files?.[0])
}

function onImageDrop(e: DragEvent) {
  dragOverImage.value = false
  handleImageFile(e.dataTransfer?.files?.[0])
}

function resetModalFields() {
  formCategory.value = 'TWK'
  formTopic.value = ''
  formDifficulty.value = 'medium'
  formPrompt.value = ''
  formImageUrl.value = ''
  formExplanation.value = ''
  formStatus.value = isSuperAdmin.value ? QUESTION_STATUS.ACTIVE : QUESTION_STATUS.PENDING
  formReviewNote.value = ''
  editingInitialStatus.value = QUESTION_STATUS.PENDING
  editingReviewNote.value = null
  formCorrectKey.value = 'A'
  formOptions.forEach((opt, i) => {
    opt.text = ''
    opt.score = i === 0 ? 5 : 0
  })
  clearFieldErrors()
}

function openCreateModal() {
  editingId.value = null
  resetModalFields()
  modalOpen.value = true
}

function openEditModal(q: AdminQuestion) {
  editingId.value = q.id
  formCategory.value = q.category
  formTopic.value = q.topic
  formDifficulty.value = q.difficulty
  formPrompt.value = q.prompt
  formImageUrl.value = q.image_url ?? ''
  formExplanation.value = q.explanation
  formStatus.value = q.is_active
  formReviewNote.value = q.review_note ?? ''
  editingInitialStatus.value = q.is_active
  editingReviewNote.value = q.review_note ?? null
  clearFieldErrors()

  const keys: OptionKey[] = ['A', 'B', 'C', 'D', 'E']
  let bestKey: OptionKey = 'A'
  keys.forEach((key, idx) => {
    const found = q.options.find((o) => o.key === key)
    formOptions[idx].key = key
    formOptions[idx].text = found?.text ?? ''
    formOptions[idx].score = found?.score ?? (q.category === 'TKP' ? 5 - idx : key === 'A' ? 5 : 0)
    if (q.category !== 'TKP' && found?.score === 5) {
      bestKey = key
    }
  })
  formCorrectKey.value = bestKey
  modalOpen.value = true
}

function closeModal() {
  if (saving.value) return
  modalOpen.value = false
  editingId.value = null
  activeInfoCat.value = null
  pinnedInfoCat.value = null
  clearFieldErrors()
}

function validateForm(): boolean {
  clearFieldErrors()
  let hasError = false

  if (!formTopic.value.trim()) {
    fieldErrors.topic = 'Topik soal wajib diisi.'
    hasError = true
  }
  if (!isValidImageUrl.value) {
    fieldErrors.image_url = 'URL gambar harus diawali http://, https://, atau /.'
    hasError = true
  }
  if (formPrompt.value.trim().length < 10) {
    fieldErrors.prompt = 'Pertanyaan minimal 10 karakter.'
    hasError = true
  }

  for (const opt of formOptions) {
    if (!opt.text.trim()) {
      fieldErrors.optionTexts[opt.key] = `Teks pilihan ${opt.key} wajib diisi.`
      hasError = true
    }
  }

  if (formCategory.value === 'TKP') {
    if (!tkpScoresValid.value) {
      fieldErrors.optionsScore = 'Setiap opsi A–E wajib memiliki skor unik dari 1 sampai 5.'
      hasError = true
    }
  } else {
    const fives = formOptions.filter((o) => o.score === 5).length
    const zeros = formOptions.filter((o) => o.score === 0).length
    if (fives !== 1 || zeros !== 4) {
      fieldErrors.optionsScore = 'Pilih tepat satu jawaban benar (+5). Opsi lain otomatis bernilai 0.'
      hasError = true
    }
  }

  if (formExplanation.value.trim().length < 10) {
    fieldErrors.explanation = 'Pembahasan minimal 10 karakter.'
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

  const cleanId = effectiveId.value
  if (!/^[a-zA-Z0-9_-]{3,64}$/.test(cleanId)) {
    alertError('ID Soal Tidak Valid', 'Format ID soal otomatis tidak valid. Periksa topik soal.')
    return
  }

  saving.value = true
  clearFieldErrors()
  const optionsPayload = formOptions.map((o) => ({
    key: o.key,
    text: o.text.trim(),
    score: formCategory.value === 'TKP' ? o.score : o.key === formCorrectKey.value ? 5 : 0,
  }))
  const commonPayload = {
    category: formCategory.value,
    topic: formTopic.value.trim(),
    difficulty: formDifficulty.value,
    prompt: formPrompt.value.trim(),
    image_url: formImageUrl.value.trim() || null,
    options: optionsPayload,
    explanation: formExplanation.value.trim(),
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
      await api.adminUpdateQuestion(editingId.value, commonPayload)
      toastSuccess(
        'Soal diperbarui',
        isSuperAdmin.value
          ? `Soal "${editingId.value}" berhasil disimpan.`
          : `Soal "${editingId.value}" diajukan ulang untuk pengecekan superadmin.`,
      )
      await fetchQuestions(false)
    } else {
      const res = await api.adminCreateQuestion({ id: cleanId, ...commonPayload })
      toastSuccess(
        'Soal ditambahkan',
        res.question.is_active === QUESTION_STATUS.ACTIVE
          ? `Soal "${res.question.id}" berhasil disimpan dan aktif.`
          : `Soal "${res.question.id}" menunggu pengecekan superadmin.`,
      )
      offset.value = 0
      await fetchQuestions(false)
    }
    saving.value = false
    closeModal()
  } catch (err) {
    const msg = err instanceof ApiError ? err.message : 'Gagal menyimpan soal.'
    alertError('Gagal Menyimpan Soal', msg)
  } finally {
    saving.value = false
  }
}

function openReviewModal(q: AdminQuestion) {
  if (!isSuperAdmin.value) return
  reviewTargetQuestion.value = q
  reviewTargetIds.value = [q.id]
  reviewStatus.value = q.is_active
  reviewNote.value = q.review_note ?? ''
  reviewModalOpen.value = true
}

function openBulkRevisionModal() {
  if (!isSuperAdmin.value || selectedIds.value.length === 0) return
  reviewTargetQuestion.value = null
  reviewTargetIds.value = [...selectedIds.value]
  reviewStatus.value = QUESTION_STATUS.REVISION
  reviewNote.value = ''
  reviewModalOpen.value = true
}

function closeReviewModal() {
  if (reviewSaving.value) return
  reviewModalOpen.value = false
  reviewTargetQuestion.value = null
  reviewTargetIds.value = []
  reviewNote.value = ''
}

async function submitReviewStatus() {
  if (!isSuperAdmin.value || reviewTargetIds.value.length === 0 || reviewSaving.value) return
  const notePayload =
    reviewStatus.value === QUESTION_STATUS.REVISION ? reviewNote.value.trim() : ''

  reviewSaving.value = true
  try {
    if (reviewTargetQuestion.value) {
      const target = reviewTargetQuestion.value
      togglingId.value = target.id
      await api.adminSetQuestionStatus(target.id, reviewStatus.value, notePayload)
      toastSuccess(
        `Status diubah: ${statusLabel(reviewStatus.value)}`,
        reviewStatus.value === QUESTION_STATUS.ACTIVE
          ? `Soal "${target.id}" sudah aktif untuk ujian.`
          : reviewStatus.value === QUESTION_STATUS.REVISION
            ? `Soal "${target.id}" ditandai perlu revisi.`
            : `Soal "${target.id}" kembali menunggu cek superadmin.`,
      )
    } else {
      const res = await api.adminBulkSetQuestionsStatus(
        [...reviewTargetIds.value],
        reviewStatus.value,
        notePayload,
      )
      toastSuccess(
        `Status diperbarui`,
        `${res.affected} soal diubah menjadi ${statusLabel(reviewStatus.value)}.`,
      )
      selectedIds.value = []
    }
    reviewSaving.value = false
    closeReviewModal()
    await fetchQuestions(false)
  } catch (err) {
    const msg = err instanceof ApiError ? err.message : 'Gagal mengubah status soal.'
    alertError('Gagal Mengubah Status', msg)
  } finally {
    reviewSaving.value = false
    togglingId.value = null
  }
}

const allPageSelected = computed(
  () => questions.value.length > 0 && questions.value.every((q) => selectedIds.value.includes(q.id)),
)

const somePageSelected = computed(
  () => selectedIds.value.length > 0 && !allPageSelected.value,
)

function toggleSelectAll() {
  if (allPageSelected.value) {
    selectedIds.value = []
  } else {
    selectedIds.value = questions.value.map((q) => q.id)
  }
}

function toggleRowSelection(id: string) {
  const idx = selectedIds.value.indexOf(id)
  if (idx === -1) {
    selectedIds.value.push(id)
  } else {
    selectedIds.value.splice(idx, 1)
  }
}

function clearSelection() {
  selectedIds.value = []
}

async function bulkSetStatus(status: QuestionStatus) {
  if (!isSuperAdmin.value || selectedIds.value.length === 0 || bulkBusy.value) return
  if (status === QUESTION_STATUS.REVISION) {
    openBulkRevisionModal()
    return
  }
  bulkBusy.value = true
  try {
    const res = await api.adminBulkSetQuestionsStatus([...selectedIds.value], status)
    toastSuccess(
      `Status diperbarui`,
      `${res.affected} soal diubah menjadi ${statusLabel(status)}.`,
    )
    selectedIds.value = []
    await fetchQuestions(false)
  } catch (err) {
    const msg = err instanceof ApiError ? err.message : 'Gagal memperbarui status soal terpilih.'
    alertError('Aksi Massal Gagal', msg)
  } finally {
    bulkBusy.value = false
  }
}

async function bulkDeleteSelected() {
  const count = selectedIds.value.length
  if (count === 0 || bulkBusy.value) return
  const ok = await confirmAction({
    title: `Hapus ${count} Soal Terpilih?`,
    text: 'Soal akan dihapus secara aman (soft delete) dari daftar aktif. Riwayat ujian sebelumnya tetap utuh.',
    confirmText: 'Ya, Hapus',
    cancelText: 'Batal',
    icon: 'warning',
    dangerous: true,
  })
  if (!ok) return

  bulkBusy.value = true
  try {
    const res = await api.adminBulkDeleteQuestions([...selectedIds.value])
    toastSuccess('Soal dihapus', `${res.affected} soal berhasil dihapus.`)
    if (questions.value.length <= res.affected && offset.value > 0) {
      offset.value = pageSize.value === 'all' ? 0 : Math.max(0, offset.value - pageSize.value)
    }
    selectedIds.value = []
    await fetchQuestions(false)
  } catch (err) {
    const msg = err instanceof ApiError ? err.message : 'Gagal menghapus soal terpilih.'
    alertError('Hapus Massal Gagal', msg)
  } finally {
    bulkBusy.value = false
  }
}

async function requestDelete(q: AdminQuestion) {
  const ok = await confirmAction({
    title: 'Hapus Soal?',
    text: `Soal ini akan dihapus secara aman (soft delete) dari daftar aktif. Riwayat ujian sebelumnya tetap utuh.`,
    confirmText: 'Ya, Hapus',
    cancelText: 'Batal',
    icon: 'warning',
    dangerous: true,
  })
  if (!ok) return

  try {
    await api.adminDeleteQuestion(q.id)
    toastSuccess('Soal dihapus', `Soal "${q.id}" telah dihapus.`)
    if (questions.value.length === 1 && offset.value > 0) {
      offset.value = pageSize.value === 'all' ? 0 : Math.max(0, offset.value - pageSize.value)
    }
    await fetchQuestions(false)
  } catch (err) {
    const msg = err instanceof ApiError ? err.message : 'Gagal menghapus soal.'
    alertError('Gagal Menghapus Soal', msg)
  }
}

function handleKeydown(e: KeyboardEvent) {
  if (e.key === 'Escape') {
    if (creatorSelectOpen.value) {
      creatorSelectOpen.value = false
      return
    }
    if (activeInfoCat.value) {
      pinnedInfoCat.value = null
      activeInfoCat.value = null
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
  fetchQuestions(false)
})

onBeforeUnmount(() => {
  window.removeEventListener('keydown', handleKeydown)
  window.removeEventListener('mousedown', handleOutsideClick)
  if (searchTimer !== null) window.clearTimeout(searchTimer)
})
</script>

<template>
  <section class="soal-page" aria-label="Kelola soal">
    <div class="page-header">
      <div class="header-copy">
        <h2>Soal</h2>
        <p>
          {{
            isSuperAdmin
              ? 'Menampilkan seluruh soal dari semua admin dan soal sistem.'
              : `Menampilkan soal yang dibuat oleh ${currentUser?.name || 'Anda'}.`
          }}
        </p>
      </div>
    </div>

    <!-- SKD Quota Summary Strip -->
    <div v-if="summary.length > 0" class="quota-grid" aria-label="Ringkasan kuota bank soal SKD">
      <article v-for="item in summary" :key="item.category" class="quota-card">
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
              ? 'Target SKD terpenuhi'
              : `Kurang ${item.target - item.active} soal aktif`
          }}
          <template v-if="item.pending > 0"> · {{ item.pending }} menunggu cek</template>
          <template v-if="item.revision > 0"> · {{ item.revision }} revisi</template>
        </span>
      </article>
    </div>

    <!-- Inline Filter Toolbar (outside / above table card) -->
    <div class="toolbar" role="search" aria-label="Filter daftar soal">
      <div class="search-wrap">
        <Search :size="15" :stroke-width="2" class="search-icon" aria-hidden="true" />
        <input
          v-model="searchQuery"
          type="search"
          class="search-input"
          placeholder="Cari ID, topik, atau pertanyaan..."
          aria-label="Cari soal"
          @input="onSearchInput"
        />
      </div>

      <select
        v-model="filterCategory"
        class="filter-select"
        aria-label="Filter kategori"
        @change="applyFilters"
      >
        <option value="">Semua Kategori</option>
        <option value="TWK">TWK</option>
        <option value="TIU">TIU</option>
        <option value="TKP">TKP</option>
      </select>

      <select
        v-model="filterDifficulty"
        class="filter-select"
        aria-label="Filter tingkat kesulitan"
        @change="applyFilters"
      >
        <option value="">Semua Kesulitan</option>
        <option value="easy">Mudah</option>
        <option value="medium">Sedang</option>
        <option value="hard">Sulit</option>
      </select>

      <select
        v-model="filterStatus"
        class="filter-select"
        aria-label="Filter status soal"
        @change="applyFilters"
      >
        <option value="">Semua Status</option>
        <option value="0">Menunggu Cek</option>
        <option value="1">Aktif</option>
        <option value="2">Perlu Revisi</option>
      </select>

      <!-- Searchable Creator Select (Superadmin Only) -->
      <div v-if="isSuperAdmin" ref="creatorSelectRef" class="select-search">
        <button
          type="button"
          class="select-search-trigger"
          :class="{ open: creatorSelectOpen, 'has-value': Boolean(filterUserId) }"
          :aria-expanded="creatorSelectOpen"
          aria-haspopup="listbox"
          aria-label="Filter pembuat soal"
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
              v-if="showUnassignedOption"
              type="button"
              class="ss-option"
              :class="{ selected: filterUserId === 'unassigned' }"
              role="option"
              :aria-selected="filterUserId === 'unassigned'"
              @click="pickCreatorFilter('unassigned')"
            >
              <span>Sistem / Seeded</span>
              <Check v-if="filterUserId === 'unassigned'" :size="14" :stroke-width="2.2" aria-hidden="true" />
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

            <p v-if="!showUnassignedOption && filteredCreators.length === 0" class="ss-empty">
              Pembuat tidak ditemukan.
            </p>
          </div>
        </div>
      </div>

      <button
        v-if="hasAnyFilter"
        type="button"
        class="reset-link"
        @click="resetFilters"
      >
        Reset
      </button>
    </div>

    <section class="panel-card">
      <!-- Card Header: Title + Muat Ulang & Tambah Soal right above the table -->
      <div class="card-head">
        <div class="card-title-wrap">
          <h3>Tabel Bank Soal</h3>
          <span class="total-pill tabular-nums">{{ total }} soal</span>
        </div>

        <div class="card-actions">
          <button
            type="button"
            class="secondary-btn with-icon"
            :disabled="loading || refreshing"
            @click="fetchQuestions(true)"
          >
            <RefreshCw :size="15" :stroke-width="2" :class="{ 'icon-spin': refreshing }" aria-hidden="true" />
            <span>{{ refreshing ? 'Memuat...' : 'Muat Ulang' }}</span>
          </button>
          <button type="button" class="primary-btn with-icon" @click="openCreateModal">
            <Plus :size="16" :stroke-width="2.2" aria-hidden="true" />
            <span>Tambah Soal</span>
          </button>
        </div>
      </div>

      <!-- Error / Loading / Empty / Table -->
      <div v-if="errorMsg" class="alert-box" role="alert">
        <span>{{ errorMsg }}</span>
        <button type="button" class="retry-btn" @click="fetchQuestions(false)">Coba Lagi</button>
      </div>

      <div v-else-if="loading" class="state-box">Memuat daftar soal...</div>

      <div v-else-if="questions.length === 0" class="state-box empty-state">
        <p>
          {{
            hasAnyFilter
              ? 'Tidak ada soal yang cocok dengan filter saat ini.'
              : 'Belum ada soal. Klik "Tambah Soal" untuk membuat soal pertama.'
          }}
        </p>
        <button v-if="hasAnyFilter" type="button" class="secondary-btn" @click="resetFilters">
          Reset Filter
        </button>
      </div>

      <template v-else>
        <!-- Bulk Action Bar -->
        <div v-if="selectedIds.length > 0" class="bulk-bar" role="region" aria-label="Aksi massal soal terpilih">
          <span class="bulk-count tabular-nums">
            <strong>{{ selectedIds.length }}</strong> soal dipilih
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
            <button
              type="button"
              class="bulk-btn danger"
              :disabled="bulkBusy"
              @click="bulkDeleteSelected"
            >
              Hapus
            </button>
            <button
              type="button"
              class="bulk-clear"
              :disabled="bulkBusy"
              @click="clearSelection"
            >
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
                    aria-label="Pilih semua soal di halaman ini"
                    @change="toggleSelectAll"
                  />
                </th>
                <th>Kategori</th>
                <th>Topik</th>
                <th>Pertanyaan</th>
                <th>Kesulitan</th>
                <th>Status</th>
                <th v-if="isSuperAdmin">Pembuat</th>
                <th class="actions-col">Aksi</th>
              </tr>
            </thead>
            <tbody>
              <tr
                v-for="q in questions"
                :key="q.id"
                :class="{
                  'row-pending': q.is_active === QUESTION_STATUS.PENDING,
                  'row-revision': q.is_active === QUESTION_STATUS.REVISION,
                  'row-selected': selectedIds.includes(q.id),
                }"
              >
                <td class="check-col">
                  <input
                    type="checkbox"
                    class="row-checkbox"
                    :checked="selectedIds.includes(q.id)"
                    :aria-label="`Pilih soal ${q.topic}`"
                    @change="toggleRowSelection(q.id)"
                  />
                </td>
                <td>
                  <span class="badge tone-accent">{{ q.category }}</span>
                </td>
                <td class="nowrap">{{ q.topic }}</td>
                <td class="prompt-cell">
                  <span class="prompt-text">{{ q.prompt }}</span>
                  <span
                    v-if="q.is_active === QUESTION_STATUS.REVISION && q.review_note"
                    class="revision-inline-note"
                    :title="q.review_note"
                  >
                    Revisi: {{ q.review_note }}
                  </span>
                </td>
                <td class="nowrap">
                  <span class="badge tone-neutral">{{ difficultyLabel(q.difficulty) }}</span>
                </td>
                <td class="nowrap">
                  <button
                    v-if="isSuperAdmin"
                    type="button"
                    class="status-toggle"
                    :class="statusClass(q.is_active)"
                    :disabled="togglingId === q.id"
                    title="Klik untuk memverifikasi atau mengubah status soal"
                    @click="openReviewModal(q)"
                  >
                    <span class="status-dot" aria-hidden="true"></span>
                    <span>{{ togglingId === q.id ? '...' : statusLabel(q.is_active) }}</span>
                  </button>
                  <span
                    v-else
                    class="status-toggle is-readonly"
                    :class="statusClass(q.is_active)"
                    :title="
                      q.is_active === QUESTION_STATUS.REVISION && q.review_note
                        ? `Catatan revisi: ${q.review_note}`
                        : statusLabel(q.is_active)
                    "
                  >
                    <span class="status-dot" aria-hidden="true"></span>
                    <span>{{ statusLabel(q.is_active) }}</span>
                  </span>
                </td>
                <td v-if="isSuperAdmin" class="nowrap muted">
                  {{ creatorLabel(q) }}
                </td>
                <td class="actions-col">
                  <div class="row-actions">
                    <button type="button" class="action-btn with-icon" @click="openEditModal(q)">
                      <Pencil :size="13" :stroke-width="2" aria-hidden="true" />
                      <span>Edit</span>
                    </button>
                    <button type="button" class="action-btn danger with-icon" @click="requestDelete(q)">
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
          item-label="soal"
          :disabled="loading || refreshing"
          @update:offset="handleOffsetChange"
          @update:limit="handleLimitChange"
        />
      </template>
    </section>

    <!-- Modal Tambah / Edit Soal -->
    <div v-if="modalOpen" class="modal-backdrop" @click.self="closeModal">
      <div
        class="modal-card"
        role="dialog"
        aria-modal="true"
        :aria-label="editingId ? 'Edit soal' : 'Tambah soal baru'"
      >
        <div class="modal-head">
          <div>
            <h3>{{ editingId ? 'Edit Soal' : 'Tambah Soal Baru' }}</h3>
            <p class="modal-sub">
              {{ editingId ? `Mengubah soal ${editingId}` : `ID otomatis: ${effectiveId}` }}
            </p>
          </div>
          <button
            type="button"
            class="icon-close"
            aria-label="Tutup modal"
            :disabled="saving"
            @click="closeModal"
          >
            <X :size="18" :stroke-width="2" aria-hidden="true" />
          </button>
        </div>

        <form id="question-modal-form" ref="modalFormRef" class="modal-body" novalidate @submit.prevent="submitForm">
          <div class="field">
            <span class="field-label">Kategori Subtes</span>
            <div class="segmented" role="group" aria-label="Pilih kategori soal">
              <div
                v-for="cat in (['TWK', 'TIU', 'TKP'] as QuestionCategory[])"
                :key="cat"
                class="seg-item"
              >
                <button
                  type="button"
                  class="seg-btn"
                  :class="{ active: formCategory === cat }"
                  @click="selectCategory(cat)"
                >
                  <strong>{{ cat }}</strong>
                  <span>{{ cat === 'TKP' ? 'Skor 1–5' : 'Benar +5 / 0' }}</span>
                </button>

                <div
                  class="seg-info-wrap"
                  @mouseenter="showCategoryInfo(cat)"
                  @mouseleave="hideCategoryInfo(cat)"
                >
                  <button
                    type="button"
                    class="seg-info-btn"
                    :class="{ active: activeInfoCat === cat }"
                    :aria-label="`Penjelasan kategori ${cat}`"
                    :aria-expanded="activeInfoCat === cat"
                    @focus="showCategoryInfo(cat)"
                    @blur="hideCategoryInfo(cat)"
                    @click.stop="toggleCategoryInfo(cat)"
                  >
                    <Info :size="14" :stroke-width="2" aria-hidden="true" />
                  </button>

                  <div
                    v-if="activeInfoCat === cat"
                    class="cat-tooltip"
                    :class="`align-${cat === 'TWK' ? 'left' : cat === 'TIU' ? 'center' : 'right'}`"
                    role="tooltip"
                  >
                    <strong class="tip-title">{{ CATEGORY_GUIDES[cat].title }}</strong>
                    <p class="tip-text">{{ CATEGORY_GUIDES[cat].summary }}</p>
                    <p class="tip-meta">
                      <span>Cakupan:</span> {{ CATEGORY_GUIDES[cat].criteria }}
                    </p>
                    <p class="tip-meta">
                      <span>Skor:</span> {{ CATEGORY_GUIDES[cat].scoring }}
                    </p>
                  </div>
                </div>
              </div>
            </div>
          </div>

          <div class="field-row">
            <label class="field">
              <span class="field-label">Topik</span>
              <input
                v-model="formTopic"
                type="text"
                list="modal-topic-suggestions"
                maxlength="120"
                placeholder="Contoh: Silogisme"
                :class="{ 'is-invalid': Boolean(fieldErrors.topic) }"
                :aria-invalid="Boolean(fieldErrors.topic)"
                @input="fieldErrors.topic = ''"
              />
              <datalist id="modal-topic-suggestions">
                <option v-for="item in currentTopics" :key="item" :value="item" />
              </datalist>
              <span v-if="fieldErrors.topic" class="field-error" role="alert">{{ fieldErrors.topic }}</span>
            </label>

            <label class="field">
              <span class="field-label">Tingkat Kesulitan</span>
              <select v-model="formDifficulty">
                <option value="easy">Mudah</option>
                <option value="medium">Sedang</option>
                <option value="hard">Sulit</option>
              </select>
            </label>
          </div>

          <div class="field">
            <span class="field-label">Gambar Soal (Opsional)</span>

            <input
              ref="imageInputRef"
              type="file"
              accept="image/jpeg,image/png,image/webp"
              class="sr-only"
              @change="onImageInputChange"
            />

            <div v-if="formImageUrl.trim()" class="image-preview-card">
              <img
                :src="resolvedPreviewUrl"
                alt="Pratinjau gambar soal"
                class="preview-img"
              />
              <div class="image-preview-actions">
                <button
                  type="button"
                  class="secondary-btn"
                  :disabled="uploadingImage"
                  @click="triggerImagePick"
                >
                  {{ uploadingImage ? 'Mengunggah...' : 'Ganti Gambar' }}
                </button>
                <button
                  type="button"
                  class="action-btn danger"
                  :disabled="uploadingImage"
                  @click="removeQuestionImage"
                >
                  Hapus Gambar
                </button>
              </div>
            </div>

            <button
              v-else
              type="button"
              class="upload-dropzone"
              :class="{ 'is-dragging': dragOverImage, 'is-invalid': Boolean(fieldErrors.image_url) }"
              :disabled="uploadingImage"
              @click="triggerImagePick"
              @dragover.prevent="dragOverImage = true"
              @dragleave="dragOverImage = false"
              @drop.prevent="onImageDrop"
            >
              <ImagePlus :size="20" :stroke-width="1.8" aria-hidden="true" />
              <strong>{{ uploadingImage ? 'Mengunggah gambar...' : 'Pilih atau tarik gambar ke sini' }}</strong>
              <span>JPG, PNG, atau WebP · Maksimal 2 MB</span>
            </button>

            <span v-if="fieldErrors.image_url" class="field-error" role="alert">{{ fieldErrors.image_url }}</span>
          </div>

          <label class="field">
            <span class="field-label">Pertanyaan</span>
            <textarea
              v-model="formPrompt"
              rows="3"
              placeholder="Tulis pertanyaan soal secara jelas..."
              :class="{ 'is-invalid': Boolean(fieldErrors.prompt) }"
              :aria-invalid="Boolean(fieldErrors.prompt)"
              @input="fieldErrors.prompt = ''"
            ></textarea>
            <span v-if="fieldErrors.prompt" class="field-error" role="alert">{{ fieldErrors.prompt }}</span>
          </label>

          <div class="options-block">
            <div class="options-head">
              <div>
                <span class="field-label">Pilihan Jawaban (A–E)</span>
                <p class="field-hint">
                  {{
                    formCategory === 'TKP'
                      ? 'Setiap opsi wajib bernilai unik dari 1 sampai 5.'
                      : 'Pilih satu jawaban benar (+5). Opsi lain otomatis 0.'
                  }}
                </p>
              </div>
              <button
                v-if="formCategory === 'TKP'"
                type="button"
                class="mini-btn"
                @click="assignSequentialTkpScores"
              >
                Set 5–1
              </button>
            </div>

            <p v-if="formCategory === 'TKP' && tkpScoreDuplicates.length > 0" class="inline-warn" role="alert">
              Bobot kembar: {{ tkpScoreDuplicates.join(', ') }}. Pastikan setiap opsi unik (1–5).
            </p>
            <span v-else-if="fieldErrors.optionsScore" class="field-error" role="alert">
              {{ fieldErrors.optionsScore }}
            </span>

            <div class="options-list">
              <div v-for="opt in formOptions" :key="opt.key" class="option-item">
                <div class="option-row">
                  <span class="opt-key">{{ opt.key }}</span>

                  <input
                    v-model="opt.text"
                    type="text"
                    class="opt-input"
                    :class="{ 'is-invalid': Boolean(fieldErrors.optionTexts[opt.key]) }"
                    :aria-invalid="Boolean(fieldErrors.optionTexts[opt.key])"
                    :placeholder="`Teks pilihan ${opt.key}`"
                    :aria-label="`Teks pilihan ${opt.key}`"
                    @input="delete fieldErrors.optionTexts[opt.key]"
                  />

                  <label
                    v-if="formCategory !== 'TKP'"
                    class="correct-toggle"
                    :class="{ checked: formCorrectKey === opt.key }"
                  >
                    <input
                      v-model="formCorrectKey"
                      type="radio"
                      name="modal-correct-option"
                      :value="opt.key"
                      @change="fieldErrors.optionsScore = ''"
                    />
                    <span>{{ formCorrectKey === opt.key ? 'Benar (+5)' : 'Salah' }}</span>
                  </label>

                  <label v-else class="score-picker">
                    <span class="sr-only">Skor opsi {{ opt.key }}</span>
                    <select
                      v-model.number="opt.score"
                      class="score-select tabular-nums"
                      :class="{ 'is-invalid': tkpScoreDuplicates.includes(opt.score) || Boolean(fieldErrors.optionsScore) }"
                      @change="fieldErrors.optionsScore = ''"
                    >
                      <option :value="5">5 poin</option>
                      <option :value="4">4 poin</option>
                      <option :value="3">3 poin</option>
                      <option :value="2">2 poin</option>
                      <option :value="1">1 poin</option>
                    </select>
                  </label>
                </div>

                <span v-if="fieldErrors.optionTexts[opt.key]" class="field-error option-error" role="alert">
                  {{ fieldErrors.optionTexts[opt.key] }}
                </span>
              </div>
            </div>
          </div>

          <label class="field">
            <span class="field-label">Pembahasan</span>
            <textarea
              v-model="formExplanation"
              rows="3"
              placeholder="Jelaskan alasan jawaban benar atau pertimbangan skor tertinggi..."
              :class="{ 'is-invalid': Boolean(fieldErrors.explanation) }"
              :aria-invalid="Boolean(fieldErrors.explanation)"
              @input="fieldErrors.explanation = ''"
            ></textarea>
            <span v-if="fieldErrors.explanation" class="field-error" role="alert">{{ fieldErrors.explanation }}</span>
          </label>

          <div v-if="isSuperAdmin" class="status-editor-block">
            <span class="field-label">Status Verifikasi Soal</span>
            <div class="status-choice-grid" role="radiogroup" aria-label="Status soal">
              <button
                type="button"
                class="status-choice"
                :class="{ active: formStatus === QUESTION_STATUS.PENDING, 'tone-pending': true }"
                role="radio"
                :aria-checked="formStatus === QUESTION_STATUS.PENDING"
                @click="formStatus = QUESTION_STATUS.PENDING"
              >
                <strong>Menunggu Cek</strong>
                <small>Belum tampil di ujian</small>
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
                <small>Siap dipakai ujian</small>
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
                placeholder="Contoh: Perbaiki kunci jawaban opsi C atau perjelas kalimat pertanyaan..."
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
              <p>Soal baru harus diverifikasi superadmin terlebih dahulu sebelum aktif pada ujian peserta.</p>
            </template>
            <template v-else-if="editingInitialStatus === QUESTION_STATUS.REVISION">
              <strong>Soal ini diminta revisi oleh superadmin</strong>
              <p v-if="editingReviewNote">Catatan: "{{ editingReviewNote }}"</p>
              <p>Setelah perubahan disimpan, status otomatis kembali ke <em>Menunggu Cek</em>.</p>
            </template>
            <template v-else-if="editingInitialStatus === QUESTION_STATUS.ACTIVE">
              <strong>Soal saat ini Aktif</strong>
              <p>Jika Anda menyimpan perubahan, status soal akan kembali ke <em>Menunggu Cek</em> untuk diverifikasi ulang.</p>
            </template>
            <template v-else>
              <strong>Status saat ini: Menunggu Cek Superadmin</strong>
              <p>Anda masih dapat mengedit soal ini selagi menunggu pengecekan.</p>
            </template>
          </div>
        </form>

        <div class="modal-foot">
          <button type="button" class="secondary-btn" :disabled="saving" @click="closeModal">
            Batal
          </button>
          <button
            type="submit"
            form="question-modal-form"
            class="primary-btn"
            :disabled="saving"
          >
            {{
              saving
                ? 'Menyimpan...'
                : editingId
                  ? isSuperAdmin
                    ? 'Simpan Perubahan'
                    : 'Simpan & Ajukan Cek'
                  : 'Simpan Soal'
            }}
          </button>
        </div>
      </div>
    </div>

    <!-- Modal Verifikasi Status Soal (Superadmin Only) -->
    <div v-if="reviewModalOpen && isSuperAdmin" class="modal-backdrop" @click.self="closeReviewModal">
      <div
        class="modal-card review-modal-card"
        role="dialog"
        aria-modal="true"
        aria-label="Ubah status verifikasi soal"
      >
        <div class="modal-head">
          <div>
            <h3>
              {{
                reviewTargetQuestion
                  ? 'Verifikasi Status Soal'
                  : `Ubah Status (${reviewTargetIds.length} Soal)`
              }}
            </h3>
            <p class="modal-sub">
              {{
                reviewTargetQuestion
                  ? `${reviewTargetQuestion.id} · ${reviewTargetQuestion.category}`
                  : 'Terapkan status yang sama ke seluruh soal terpilih'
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

        <form id="review-status-form" class="modal-body" @submit.prevent="submitReviewStatus">
          <p v-if="reviewTargetQuestion" class="review-prompt-preview">
            {{ reviewTargetQuestion.prompt }}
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
              <small>Setujui & tampil di ujian</small>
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
            <span class="field-label">Catatan Revisi untuk Pembuat Soal (Opsional)</span>
            <textarea
              v-model="reviewNote"
              rows="3"
              maxlength="500"
              placeholder="Tuliskan bagian yang perlu diperbaiki, misalnya opsi jawaban atau pembahasan..."
            ></textarea>
          </label>
        </form>

        <div class="modal-foot">
          <button type="button" class="secondary-btn" :disabled="reviewSaving" @click="closeReviewModal">
            Batal
          </button>
          <button
            type="submit"
            form="review-status-form"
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
.soal-page {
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
  letter-spacing: -0.015em;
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

.search-input:focus-visible {
  outline: 2px solid var(--accent);
  outline-offset: 1px;
}

.filter-select {
  flex: 0 1 165px;
  min-width: 145px;
  min-height: 36px;
  padding: 0 10px;
  border-radius: var(--radius-sm);
  border: 1px solid var(--border);
  background: var(--surface);
  color: var(--text);
  font: inherit;
  font-size: 0.82rem;
}

.filter-select:focus-visible {
  outline: 2px solid var(--accent);
  outline-offset: 1px;
}

/* Searchable Select for Creator (Superadmin) */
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
  text-align: left;
  transition: border-color 150ms ease, background-color 150ms ease;
}

.select-search-trigger:hover {
  border-color: var(--border-strong);
}

.select-search-trigger.open,
.select-search-trigger:focus-visible {
  outline: 2px solid var(--accent);
  outline-offset: 1px;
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
  border: 1px solid var(--border);
  background: var(--surface);
  box-shadow: 0 10px 28px rgba(15, 20, 18, 0.12);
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

.ss-input:focus-visible {
  outline: 2px solid var(--accent);
  outline-offset: 0;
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

.ss-opt-copy strong {
  font-weight: 600;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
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
  white-space: nowrap;
}

.reset-link:hover {
  text-decoration: underline;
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
  transition: background-color 150ms ease, border-color 150ms ease, opacity 150ms ease;
}

.primary-btn {
  border: 1px solid var(--accent);
  background: var(--accent);
  color: var(--accent-contrast);
}

.primary-btn:hover:not(:disabled) {
  background: var(--accent-hover);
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

/* Table */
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

.mono {
  font-family: var(--font-mono);
}

.id-cell {
  font-size: 0.78rem;
  color: var(--text-muted);
}

.prompt-cell {
  max-width: 360px;
  min-width: 220px;
  color: var(--text);
}

.prompt-text {
  display: block;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.revision-inline-note {
  display: block;
  margin-top: 3px;
  font-size: 0.72rem;
  color: var(--status-danger);
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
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

.action-btn.danger:hover {
  border-color: color-mix(in srgb, var(--status-danger) 40%, var(--border));
  background: color-mix(in srgb, var(--status-danger) 8%, transparent);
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

/* SKD Quota Summary Strip */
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
  color: var(--text);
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
  color: var(--text);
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

/* Status Toggle Pill */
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
  flex-shrink: 0;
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

/* Checkbox Column & Bulk Action Bar */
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
  color: var(--text);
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

.bulk-btn:hover:not(:disabled) {
  background: var(--surface-muted);
}

.bulk-btn.success {
  color: var(--status-correct);
  border-color: color-mix(in srgb, var(--status-correct) 40%, var(--border));
}

.bulk-btn.warn {
  color: var(--status-flagged);
  border-color: color-mix(in srgb, var(--status-flagged) 40%, var(--border));
}

.bulk-btn.danger {
  color: var(--status-danger);
  border-color: color-mix(in srgb, var(--status-danger) 40%, var(--border));
}

.bulk-btn:disabled,
.bulk-clear:disabled {
  opacity: 0.55;
  cursor: default;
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

.bulk-clear:hover:not(:disabled) {
  color: var(--text);
  text-decoration: underline;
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

/* Modal */
.modal-backdrop {
  position: fixed;
  inset: 0;
  z-index: 60;
  background: rgba(15, 20, 18, 0.48);
  display: flex;
  align-items: center;
  justify-content: center;
  padding: 16px;
}

.modal-card {
  width: min(680px, 100%);
  max-height: min(90vh, 860px);
  display: flex;
  flex-direction: column;
  border-radius: var(--radius-md);
  border: 1px solid var(--border);
  background: var(--surface);
  overflow: hidden;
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
  font-size: 0.76rem;
  color: var(--text-muted);
  font-family: var(--font-mono);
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

.field-hint {
  margin: 2px 0 0;
  font-size: 0.74rem;
  color: var(--text-muted);
}

.field-row {
  display: grid;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  gap: 12px;
}

.field input,
.field select,
.field textarea,
.opt-input,
.score-select {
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

.field input:disabled {
  opacity: 0.65;
  cursor: not-allowed;
}

.field textarea {
  line-height: 1.5;
  resize: vertical;
}

.field input:focus-visible,
.field select:focus-visible,
.field textarea:focus-visible,
.opt-input:focus-visible,
.score-select:focus-visible {
  outline: 2px solid var(--accent);
  outline-offset: 1px;
}

.segmented {
  display: grid;
  grid-template-columns: repeat(3, minmax(0, 1fr));
  gap: 8px;
}

.seg-item {
  position: relative;
}

.seg-btn {
  width: 100%;
  display: flex;
  flex-direction: column;
  align-items: flex-start;
  gap: 2px;
  padding: 8px 34px 8px 12px;
  border-radius: var(--radius-sm);
  border: 1px solid var(--border);
  background: var(--bg);
  color: var(--text-muted);
  cursor: pointer;
  transition: border-color 150ms ease, background-color 150ms ease, color 150ms ease;
}

.seg-btn strong {
  font-size: 0.86rem;
  color: var(--text);
}

.seg-btn span {
  font-size: 0.72rem;
}

.seg-btn.active {
  border-color: var(--accent);
  background: var(--accent-soft);
  color: var(--accent);
}

.seg-btn.active strong {
  color: var(--accent);
}

.seg-info-wrap {
  position: absolute;
  top: 7px;
  right: 7px;
  z-index: 5;
}

.seg-info-btn {
  width: 24px;
  height: 24px;
  padding: 0;
  border: none;
  border-radius: 50%;
  background: transparent;
  color: var(--text-subtle);
  display: inline-flex;
  align-items: center;
  justify-content: center;
  cursor: pointer;
  transition: background-color 150ms ease, color 150ms ease;
}

.seg-info-btn:hover,
.seg-info-btn.active,
.seg-info-btn:focus-visible {
  background: var(--surface-muted);
  color: var(--accent);
  outline: none;
}

.seg-info-btn:focus-visible {
  outline: 2px solid var(--accent);
  outline-offset: 1px;
}

.cat-tooltip {
  position: absolute;
  top: calc(100% + 8px);
  z-index: 25;
  width: 268px;
  padding: 12px 13px;
  border-radius: var(--radius-sm);
  border: 1px solid var(--border);
  background: var(--surface);
  color: var(--text);
  box-shadow: 0 12px 30px rgba(15, 20, 18, 0.14);
  display: flex;
  flex-direction: column;
  gap: 6px;
  font-size: 0.76rem;
  line-height: 1.45;
  animation: tip-fade 150ms ease;
}

.cat-tooltip.align-left {
  left: -120px;
}

.cat-tooltip.align-center {
  left: 50%;
  transform: translateX(-50%);
}

.cat-tooltip.align-right {
  right: -6px;
}

.tip-title {
  font-size: 0.8rem;
  font-weight: 700;
  color: var(--accent);
}

.tip-text {
  margin: 0;
  color: var(--text);
}

.tip-meta {
  margin: 0;
  color: var(--text-muted);
}

.tip-meta span {
  font-weight: 600;
  color: var(--text);
}

@keyframes tip-fade {
  from {
    opacity: 0;
    transform: translateY(-4px);
  }
  to {
    opacity: 1;
    transform: translateY(0);
  }
}

.cat-tooltip.align-center {
  animation-name: tip-fade-center;
}

@keyframes tip-fade-center {
  from {
    opacity: 0;
    transform: translate(-50%, -4px);
  }
  to {
    opacity: 1;
    transform: translate(-50%, 0);
  }
}

@media (prefers-reduced-motion: reduce) {
  .cat-tooltip {
    animation: none;
  }
}

.upload-dropzone {
  width: 100%;
  padding: 20px 16px;
  border-radius: var(--radius-sm);
  border: 1.5px dashed var(--border-strong);
  background: var(--surface-subtle);
  color: var(--text-muted);
  font: inherit;
  display: flex;
  flex-direction: column;
  align-items: center;
  gap: 5px;
  cursor: pointer;
  transition: border-color 150ms ease, background-color 150ms ease, color 150ms ease;
}

.upload-dropzone strong {
  font-size: 0.82rem;
  font-weight: 600;
  color: var(--text);
}

.upload-dropzone span {
  font-size: 0.73rem;
  color: var(--text-muted);
}

.upload-dropzone:hover:not(:disabled),
.upload-dropzone.is-dragging {
  border-color: var(--accent);
  background: var(--accent-soft);
  color: var(--accent);
}

.upload-dropzone.is-invalid {
  border-color: var(--status-danger);
}

.upload-dropzone:disabled {
  opacity: 0.6;
  cursor: default;
}

.image-preview-card {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 14px;
  padding: 10px 12px;
  border-radius: var(--radius-sm);
  border: 1px solid var(--border);
  background: var(--surface-subtle);
  flex-wrap: wrap;
}

.preview-img {
  max-height: 140px;
  max-width: 100%;
  width: auto;
  border-radius: var(--radius-sm);
  border: 1px solid var(--border);
  background: var(--surface);
}

.image-preview-actions {
  display: inline-flex;
  align-items: center;
  gap: 8px;
  flex-wrap: wrap;
}

.options-block {
  display: flex;
  flex-direction: column;
  gap: 10px;
}

.options-head {
  display: flex;
  align-items: flex-start;
  justify-content: space-between;
  gap: 10px;
}

.mini-btn {
  min-height: 30px;
  padding: 0 10px;
  border-radius: var(--radius-sm);
  border: 1px solid var(--border);
  background: var(--surface);
  color: var(--text);
  font: inherit;
  font-size: 0.74rem;
  font-weight: 600;
  cursor: pointer;
  flex-shrink: 0;
}

.mini-btn:hover {
  background: var(--surface-muted);
}

.inline-warn {
  margin: 0;
  font-size: 0.78rem;
  color: var(--status-flagged);
}

.options-list {
  display: flex;
  flex-direction: column;
  gap: 8px;
}

.option-row {
  display: grid;
  grid-template-columns: 30px minmax(0, 1fr) 112px;
  gap: 8px;
  align-items: center;
}

.opt-key {
  width: 30px;
  height: 30px;
  border-radius: var(--radius-sm);
  background: var(--surface-muted);
  color: var(--text);
  font-size: 0.8rem;
  font-weight: 700;
  display: inline-flex;
  align-items: center;
  justify-content: center;
}

.correct-toggle {
  min-height: 38px;
  padding: 0 10px;
  border-radius: var(--radius-sm);
  border: 1px solid var(--border);
  background: var(--bg);
  color: var(--text-muted);
  font-size: 0.76rem;
  font-weight: 600;
  display: inline-flex;
  align-items: center;
  justify-content: center;
  gap: 6px;
  cursor: pointer;
  white-space: nowrap;
}

.correct-toggle input {
  margin: 0;
  accent-color: var(--accent);
}

.correct-toggle.checked {
  border-color: var(--accent);
  background: var(--accent-soft);
  color: var(--accent);
}

.score-select {
  padding: 0 8px;
  font-size: 0.8rem;
}

.field input.is-invalid,
.field select.is-invalid,
.field textarea.is-invalid,
.opt-input.is-invalid,
.score-select.is-invalid {
  border-color: var(--status-danger);
}

.field input.is-invalid:focus-visible,
.field select.is-invalid:focus-visible,
.field textarea.is-invalid:focus-visible,
.opt-input.is-invalid:focus-visible,
.score-select.is-invalid:focus-visible {
  outline-color: var(--status-danger);
}

.field-error {
  font-size: 0.74rem;
  font-weight: 500;
  color: var(--status-danger);
  line-height: 1.35;
}

.option-item {
  display: flex;
  flex-direction: column;
  gap: 4px;
}

.option-error {
  padding-left: 38px;
}

.sr-only {
  position: absolute;
  width: 1px;
  height: 1px;
  padding: 0;
  margin: -1px;
  overflow: hidden;
  clip: rect(0, 0, 0, 0);
  white-space: nowrap;
  border: 0;
}

@media (max-width: 720px) {
  .quota-grid {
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
    max-width: none;
    min-width: 0;
  }

  .select-search-menu {
    left: 0;
    right: 0;
    width: 100%;
  }
}

@media (max-width: 640px) {
  .field-row,
  .segmented,
  .status-choice-grid {
    grid-template-columns: 1fr;
  }

  .cat-tooltip,
  .cat-tooltip.align-left,
  .cat-tooltip.align-center,
  .cat-tooltip.align-right {
    left: auto;
    right: -4px;
    transform: none;
    width: min(270px, calc(100vw - 56px));
    animation-name: tip-fade;
  }

  .option-row {
    grid-template-columns: 28px minmax(0, 1fr);
  }

  .correct-toggle,
  .score-picker {
    grid-column: 2;
    justify-self: start;
  }

  .modal-body,
  .modal-head,
  .modal-foot {
    padding-left: 14px;
    padding-right: 14px;
  }
}
</style>
