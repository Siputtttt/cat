<script setup lang="ts">
import { onMounted, ref } from 'vue'
import { getHealth, getSKDConfig, type SKDConfig } from '../lib/api'

const FALLBACK_CONFIG: SKDConfig = {
  formation: 'Umum',
  duration_minutes: 100,
  total_questions: 110,
  total_max_score: 550,
  subtests: [
    {
      code: 'TWK',
      name: 'Tes Wawasan Kebangsaan',
      question_count: 30,
      max_score: 150,
      passing_grade: 65,
      scoring_rule: 'Benar +5, Salah/Kosong 0',
    },
    {
      code: 'TIU',
      name: 'Tes Intelegensia Umum',
      question_count: 35,
      max_score: 175,
      passing_grade: 80,
      scoring_rule: 'Benar +5, Salah/Kosong 0',
    },
    {
      code: 'TKP',
      name: 'Tes Karakteristik Pribadi',
      question_count: 45,
      max_score: 225,
      passing_grade: 166,
      scoring_rule: 'Skala 1–5, Kosong 0',
    },
  ],
}

const apiState = ref<'checking' | 'online' | 'offline'>('checking')
const skdConfig = ref<SKDConfig>(FALLBACK_CONFIG)

onMounted(async () => {
  try {
    const [health, config] = await Promise.all([getHealth(), getSKDConfig()])
    apiState.value = health.status === 'ok' ? 'online' : 'offline'
    skdConfig.value = config
  } catch {
    apiState.value = 'offline'
  }
})
</script>

<template>
  <section class="hero">
    <span class="pill" :class="apiState">
      <span class="dot" aria-hidden="true"></span>
      <span v-if="apiState === 'checking'">Mengecek koneksi server...</span>
      <span v-else-if="apiState === 'online'">Server siap digunakan</span>
      <span v-else>Mode pratinjau (backend belum aktif)</span>
    </span>

    <h1 class="title">Latihan CAT SKD CPNS yang tenang & fokus.</h1>
    <p class="subtitle">
      Ruang belajar gratis untuk latihan TWK, TIU, dan TKP. Fondasi backend Go dan frontend Vue
      sudah siap untuk dilanjutkan ke fitur bank soal, sesi tryout, dan pembahasan.
    </p>

    <div class="meta-row tabular-nums">
      <div class="meta-item">
        <span class="meta-value">{{ skdConfig.total_questions }}</span>
        <span class="meta-label">Total soal</span>
      </div>
      <div class="meta-item">
        <span class="meta-value">{{ skdConfig.duration_minutes }} mnt</span>
        <span class="meta-label">Durasi default</span>
      </div>
      <div class="meta-item">
        <span class="meta-value">{{ skdConfig.total_max_score }}</span>
        <span class="meta-label">Skor maksimal</span>
      </div>
    </div>
  </section>

  <section class="subtests" aria-labelledby="subtests-heading">
    <div class="section-header">
      <h2 id="subtests-heading">Struktur SKD (Formasi {{ skdConfig.formation }})</h2>
      <p>Ambang batas dirancang fleksibel dan dapat dikonfigurasi dari server.</p>
    </div>

    <div class="grid">
      <article v-for="item in skdConfig.subtests" :key="item.code" class="card">
        <div class="card-top">
          <span class="code">{{ item.code }}</span>
          <span class="pg tabular-nums">PG {{ item.passing_grade }}</span>
        </div>
        <h3>{{ item.name }}</h3>
        <p class="rule">{{ item.scoring_rule }}</p>
        <div class="card-footer tabular-nums">
          <span>{{ item.question_count }} soal</span>
          <span>Maks {{ item.max_score }}</span>
        </div>
      </article>
    </div>
  </section>
</template>

<style scoped>
.hero {
  padding: 56px 0 40px;
  max-width: 680px;
}

.pill {
  display: inline-flex;
  align-items: center;
  gap: 8px;
  padding: 6px 12px;
  border-radius: var(--radius-pill);
  border: 1px solid var(--border);
  background: var(--surface);
  color: var(--text-muted);
  font-size: 0.8125rem;
  font-weight: 500;
}

.dot {
  width: 8px;
  height: 8px;
  border-radius: 50%;
  background: var(--text-muted);
}

.pill.online .dot {
  background: var(--status-answered);
}

.pill.offline .dot {
  background: var(--status-flagged);
}

.title {
  margin: 20px 0 14px;
  font-size: clamp(1.85rem, 4vw, 2.5rem);
  line-height: 1.2;
  letter-spacing: -0.025em;
  font-weight: 700;
}

.subtitle {
  margin: 0;
  color: var(--text-muted);
  font-size: 1.05rem;
  line-height: 1.65;
}

.meta-row {
  display: flex;
  flex-wrap: wrap;
  gap: 32px;
  margin-top: 32px;
  padding-top: 24px;
  border-top: 1px solid var(--border);
}

.meta-item {
  display: flex;
  flex-direction: column;
  gap: 2px;
}

.meta-value {
  font-size: 1.35rem;
  font-weight: 700;
  color: var(--text);
}

.meta-label {
  font-size: 0.85rem;
  color: var(--text-muted);
}

.subtests {
  padding: 16px 0 64px;
}

.section-header h2 {
  margin: 0;
  font-size: 1.15rem;
  font-weight: 600;
}

.section-header p {
  margin: 4px 0 20px;
  color: var(--text-muted);
  font-size: 0.925rem;
}

.grid {
  display: grid;
  grid-template-columns: repeat(3, minmax(0, 1fr));
  gap: 16px;
}

.card {
  display: flex;
  flex-direction: column;
  gap: 10px;
  padding: 20px;
  background: var(--surface);
  border: 1px solid var(--border);
  border-radius: var(--radius-md);
}

.card-top {
  display: flex;
  align-items: center;
  justify-content: space-between;
}

.code {
  font-size: 0.8rem;
  font-weight: 700;
  color: var(--accent);
  background: var(--accent-soft);
  padding: 4px 10px;
  border-radius: var(--radius-pill);
}

.pg {
  font-size: 0.825rem;
  font-weight: 600;
  color: var(--text-muted);
}

.card h3 {
  margin: 4px 0 0;
  font-size: 1rem;
  line-height: 1.35;
}

.rule {
  margin: 0;
  font-size: 0.875rem;
  color: var(--text-muted);
}

.card-footer {
  display: flex;
  justify-content: space-between;
  margin-top: auto;
  padding-top: 12px;
  border-top: 1px solid var(--border);
  font-size: 0.85rem;
  color: var(--text-muted);
}

@media (max-width: 760px) {
  .hero {
    padding: 36px 0 28px;
  }

  .grid {
    grid-template-columns: 1fr;
  }
}
</style>
