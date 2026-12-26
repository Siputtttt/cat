<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import { RouterLink, useRoute, useRouter } from 'vue-router'
import { api, ApiError, type SessionDetail, type SessionQuestion } from '../lib/api'

const route = useRoute()
const router = useRouter()
const sessionId = String(route.params.id)

const detail = ref<SessionDetail | null>(null)
const loading = ref(true)
const errorMsg = ref('')
const filter = ref<'all' | 'wrong' | 'flagged' | 'blank'>('all')

function isWrong(q: SessionQuestion): boolean {
  if (q.selected_key === null) return false
  if (q.category === 'TKP') return (q.earned_score ?? 0) < 5
  return q.selected_key !== q.correct_key
}

const filteredQuestions = computed(() => {
  if (!detail.value) return []
  return detail.value.questions.filter((q) => {
    if (filter.value === 'wrong') return isWrong(q)
    if (filter.value === 'flagged') return q.is_flagged
    if (filter.value === 'blank') return q.selected_key === null
    return true
  })
})

async function loadReview() {
  loading.value = true
  errorMsg.value = ''
  try {
    const res = await api.getSession(sessionId)
    if (res.session.status === 'active') {
      router.replace(`/exam/${sessionId}`)
      return
    }
    detail.value = res
  } catch (err) {
    errorMsg.value = err instanceof ApiError ? err.message : 'Gagal memuat pembahasan.'
  } finally {
    loading.value = false
  }
}

onMounted(loadReview)
</script>

<template>
  <section class="page">
    <div v-if="loading" class="empty">Memuat hasil & pembahasan...</div>
    <div v-else-if="errorMsg" class="alert" role="alert">{{ errorMsg }}</div>

    <template v-else-if="detail">
      <div class="top-row">
        <div>
          <RouterLink to="/dashboard" class="back-link">← Kembali ke Latihan</RouterLink>
          <h1>{{ detail.session.title }}</h1>
        </div>
        <div class="top-actions">
          <span v-if="detail.session.mode === 'tryout_skd'" class="status-pill" :class="detail.session.passed ? 'pass' : 'fail'">
            {{ detail.session.passed ? 'Lulus Passing Grade' : 'Belum Lulus PG' }}
          </span>
          <RouterLink to="/leaderboard" class="btn-secondary">Lihat Adu Skor</RouterLink>
        </div>
      </div>

      <div class="summary-grid tabular-nums">
        <div class="stat-card">
          <span class="label">Total Skor</span>
          <span class="val accent">{{ detail.session.total_score }}</span>
        </div>
        <div class="stat-card">
          <span class="label">TWK</span>
          <span class="val">{{ detail.session.twk_score }}</span>
          <span v-if="detail.session.passing_grades.twk > 0" class="pg">
            PG {{ detail.session.passing_grades.twk }}
          </span>
        </div>
        <div class="stat-card">
          <span class="label">TIU</span>
          <span class="val">{{ detail.session.tiu_score }}</span>
          <span v-if="detail.session.passing_grades.tiu > 0" class="pg">
            PG {{ detail.session.passing_grades.tiu }}
          </span>
        </div>
        <div class="stat-card">
          <span class="label">TKP</span>
          <span class="val">{{ detail.session.tkp_score }}</span>
          <span v-if="detail.session.passing_grades.tkp > 0" class="pg">
            PG {{ detail.session.passing_grades.tkp }}
          </span>
        </div>
      </div>

      <div class="filters">
        <button type="button" :class="{ active: filter === 'all' }" @click="filter = 'all'">
          Semua ({{ detail.questions.length }})
        </button>
        <button type="button" :class="{ active: filter === 'wrong' }" @click="filter = 'wrong'">
          Belum Maksimal
        </button>
        <button type="button" :class="{ active: filter === 'flagged' }" @click="filter = 'flagged'">
          Ragu-ragu
        </button>
        <button type="button" :class="{ active: filter === 'blank' }" @click="filter = 'blank'">
          Kosong
        </button>
      </div>

      <div v-if="filteredQuestions.length === 0" class="empty">
        Tidak ada soal pada filter ini.
      </div>

      <div v-else class="review-list">
        <article v-for="q in filteredQuestions" :key="q.id" class="q-card">
          <div class="q-head">
            <span class="q-pos tabular-nums">No. {{ q.position }} · {{ q.category }} · {{ q.topic }}</span>
            <span class="q-score tabular-nums">Skor +{{ q.earned_score ?? 0 }}</span>
          </div>

          <p class="prompt">{{ q.prompt }}</p>

          <ul class="opts">
            <li
              v-for="opt in q.options"
              :key="opt.key"
              :class="{
                correct: opt.key === q.correct_key,
                picked: opt.key === q.selected_key && opt.key !== q.correct_key,
              }"
            >
              <span class="opt-key">{{ opt.key }}</span>
              <span class="opt-text">{{ opt.text }}</span>
              <span class="opt-score tabular-nums">
                {{ q.category === 'TKP' ? `Poin ${opt.score ?? 0}` : opt.score === 5 ? '+5' : '0' }}
              </span>
            </li>
          </ul>

          <div class="explanation">
            <strong>Pembahasan:</strong>
            <span>{{ q.explanation }}</span>
          </div>
        </article>
      </div>
    </template>
  </section>
</template>

<style scoped>
.page {
  padding: 32px 0 72px;
}

.top-row {
  display: flex;
  flex-wrap: wrap;
  justify-content: space-between;
  align-items: flex-end;
  gap: 16px;
  margin-bottom: 24px;
}

.back-link {
  display: inline-block;
  margin-bottom: 6px;
  font-size: 0.85rem;
  color: var(--accent);
  text-decoration: none;
  font-weight: 500;
}

h1 {
  margin: 0;
  font-size: 1.45rem;
  font-weight: 700;
}

.top-actions {
  display: flex;
  align-items: center;
  gap: 10px;
}

.status-pill {
  padding: 6px 12px;
  border-radius: var(--radius-pill);
  font-size: 0.825rem;
  font-weight: 700;
}

.status-pill.pass {
  background: color-mix(in srgb, var(--status-correct) 14%, transparent);
  color: var(--status-correct);
}

.status-pill.fail {
  background: color-mix(in srgb, var(--status-danger) 12%, transparent);
  color: var(--status-danger);
}

.btn-secondary {
  min-height: 38px;
  display: inline-flex;
  align-items: center;
  padding: 0 14px;
  border-radius: var(--radius-sm);
  border: 1px solid var(--border);
  background: var(--surface);
  color: var(--text);
  font-size: 0.85rem;
  font-weight: 600;
  text-decoration: none;
}

.summary-grid {
  display: grid;
  grid-template-columns: repeat(4, minmax(0, 1fr));
  gap: 14px;
  margin-bottom: 24px;
}

.stat-card {
  padding: 18px;
  background: var(--surface);
  border: 1px solid var(--border);
  border-radius: var(--radius-md);
  display: flex;
  flex-direction: column;
  gap: 4px;
}

.label {
  font-size: 0.8rem;
  color: var(--text-muted);
}

.val {
  font-size: 1.5rem;
  font-weight: 700;
}

.val.accent {
  color: var(--accent);
}

.pg {
  font-size: 0.78rem;
  color: var(--text-muted);
}

.filters {
  display: flex;
  flex-wrap: wrap;
  gap: 8px;
  margin-bottom: 18px;
}

.filters button {
  min-height: 36px;
  padding: 0 12px;
  border-radius: var(--radius-pill);
  border: 1px solid var(--border);
  background: var(--surface);
  color: var(--text-muted);
  font-size: 0.825rem;
  font-weight: 600;
}

.filters button.active {
  border-color: var(--accent);
  background: var(--accent-soft);
  color: var(--accent);
}

.review-list {
  display: flex;
  flex-direction: column;
  gap: 16px;
}

.q-card {
  padding: 20px;
  background: var(--surface);
  border: 1px solid var(--border);
  border-radius: var(--radius-md);
}

.q-head {
  display: flex;
  justify-content: space-between;
  gap: 8px;
  margin-bottom: 10px;
  font-size: 0.825rem;
  color: var(--text-muted);
}

.q-score {
  font-weight: 700;
  color: var(--text);
}

.prompt {
  margin: 0 0 14px;
  line-height: 1.6;
}

.opts {
  list-style: none;
  margin: 0;
  padding: 0;
  display: flex;
  flex-direction: column;
  gap: 8px;
}

.opts li {
  display: flex;
  align-items: flex-start;
  gap: 10px;
  padding: 10px 12px;
  border-radius: var(--radius-sm);
  border: 1px solid var(--border);
  font-size: 0.9rem;
}

.opts li.correct {
  border-color: var(--status-correct);
  background: color-mix(in srgb, var(--status-correct) 10%, transparent);
}

.opts li.picked {
  border-color: var(--status-danger);
  background: color-mix(in srgb, var(--status-danger) 8%, transparent);
}

.opt-key {
  font-weight: 700;
  flex-shrink: 0;
}

.opt-text {
  flex: 1;
}

.opt-score {
  font-size: 0.78rem;
  font-weight: 600;
  color: var(--text-muted);
  white-space: nowrap;
}

.explanation {
  margin-top: 14px;
  padding: 12px 14px;
  border-radius: var(--radius-sm);
  background: var(--surface-muted);
  font-size: 0.875rem;
  line-height: 1.55;
  display: flex;
  flex-direction: column;
  gap: 4px;
}

.empty {
  padding: 36px;
  background: var(--surface);
  border: 1px solid var(--border);
  border-radius: var(--radius-md);
  text-align: center;
  color: var(--text-muted);
}

.alert {
  padding: 12px 14px;
  border-radius: var(--radius-sm);
  border: 1px solid var(--status-danger);
  color: var(--status-danger);
}

@media (max-width: 720px) {
  .summary-grid {
    grid-template-columns: repeat(2, minmax(0, 1fr));
  }
}
</style>
