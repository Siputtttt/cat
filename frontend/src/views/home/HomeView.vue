<script setup lang="ts">
import { onMounted, ref } from 'vue'
import { RouterLink } from 'vue-router'
import {
  ArrowRight,
  BookOpen,
  CheckCircle2,
  Clock,
  FilePlus2,
  ShieldCheck,
} from '@lucide/vue'
import { api, type SKDConfig } from '../../lib/api'
import { currentUser } from '../../lib/auth'
import { APP_NAME } from '../../lib/brand'
import BrandMark from '../../components/BrandMark.vue'

const FALLBACK_CONFIG: SKDConfig = {
  code: 'umum',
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

const HIGHLIGHTS = [
  {
    icon: Clock,
    title: 'Timer dari server',
    body: 'Sisa waktu mengikuti batas akhir di server. Refresh halaman atau ganti tab tidak mereset durasi ujian.',
  },
  {
    icon: ShieldCheck,
    title: 'Kunci aman saat aktif',
    body: 'Kunci jawaban, bobot poin TKP, dan pembahasan hanya terbuka setelah sesi selesai dikumpulkan.',
  },
  {
    icon: CheckCircle2,
    title: 'Auto-save & pembahasan',
    body: 'Setiap pilihan A–E dan tanda ragu-ragu tersimpan otomatis, lengkap dengan evaluasi skor setelah selesai.',
  },
]

const skdConfig = ref<SKDConfig>(FALLBACK_CONFIG)

onMounted(async () => {
  try {
    skdConfig.value = await api.skdConfig()
  } catch {
    // Keep fallback SKD config when API is unreachable in preview mode.
  }
})
</script>

<template>
  <div class="landing">
    <div class="ambient" aria-hidden="true">
      <div class="ambient-grid"></div>
      <div class="ambient-orb"></div>
    </div>

    <!-- HERO -->
    <section class="hero wrap">
      <div class="hero-copy">
        <p class="hero-badge">
          <span class="badge-dot" aria-hidden="true"></span>
          <span>100% Gratis · Terbuka untuk Kontribusi Soal</span>
        </p>

        <h1 class="hero-title">
          Latihan SKD CPNS<br />
          gratis dan fokus.
        </h1>

        <p class="hero-desc">
          Simulasi CAT untuk TWK, TIU, dan TKP. Tanpa biaya dan tanpa gangguan—cukup lembar soal,
          timer dari server, serta pembahasan setelah selesai.
        </p>

        <div class="hero-actions">
          <RouterLink :to="currentUser ? '/dashboard' : '/register'" class="btn-primary">
            <span>{{ currentUser ? 'Buka Dashboard' : 'Mulai Gratis' }}</span>
            <ArrowRight :size="16" :stroke-width="2" aria-hidden="true" />
          </RouterLink>
          <RouterLink
            :to="currentUser ? '/dashboard/soal' : '/login'"
            class="btn-secondary"
          >
            {{ currentUser ? 'Kontribusi Soal' : 'Masuk' }}
          </RouterLink>
        </div>

        <p class="hero-note tabular-nums">
          Gratis tanpa langganan · {{ skdConfig.total_questions }} soal · {{ skdConfig.duration_minutes }} menit ·
          Skor maks {{ skdConfig.total_max_score }}
        </p>
      </div>

      <!-- COMPACT SKD FORMAT SUMMARY -->
      <aside class="format-card" aria-label="Ringkasan format SKD">
        <div class="format-head">
          <span class="format-kicker mono">FORMAT SKD · {{ skdConfig.formation.toUpperCase() }}</span>
          <span class="format-duration mono tabular-nums">{{ skdConfig.duration_minutes }} menit</span>
        </div>

        <ul class="format-list">
          <li v-for="sub in skdConfig.subtests" :key="sub.code" class="format-row">
            <div class="format-sub">
              <span class="sub-code mono">{{ sub.code }}</span>
              <div>
                <p class="sub-name">{{ sub.name }}</p>
                <p class="sub-rule">{{ sub.scoring_rule }}</p>
              </div>
            </div>
            <div class="format-nums tabular-nums">
              <strong>{{ sub.question_count }} soal</strong>
              <span class="sub-pg mono">PG {{ sub.passing_grade }}</span>
            </div>
          </li>
        </ul>

        <div class="format-foot mono tabular-nums">
          <span>Total {{ skdConfig.total_questions }} soal</span>
          <span>Maks {{ skdConfig.total_max_score }}</span>
        </div>
      </aside>
    </section>

    <!-- SIMPLE HIGHLIGHTS -->
    <section id="format" class="section-band">
      <div class="wrap">
        <div class="section-head">
          <h2>Sederhana agar fokus mengerjakan soal.</h2>
          <p>Dirancang tenang dan ringan untuk latihan rutin maupun tryout penuh.</p>
        </div>

        <div class="highlights-grid">
          <article v-for="item in HIGHLIGHTS" :key="item.title" class="highlight-item">
            <div class="highlight-icon" aria-hidden="true">
              <component :is="item.icon" :size="18" :stroke-width="1.9" />
            </div>
            <h3>{{ item.title }}</h3>
            <p>{{ item.body }}</p>
          </article>
        </div>
      </div>
    </section>

    <!-- FREE & CONTRIBUTION -->
    <section id="kontribusi" class="wrap contribute-section">
      <div class="contribute-card">
        <div class="contribute-copy">
          <p class="eyebrow mono">GRATIS &amp; KOMUNITAS</p>
          <h2>Gratis dipakai, bisa ikut kontribusi soal.</h2>
          <p class="contribute-desc">
            {{ APP_NAME }} gratis untuk semua peserta tanpa biaya langganan. Kamu juga bisa ikut
            menyumbang soal latihan supaya bank soal makin lengkap dan bermanfaat untuk pejuang
            CASN lainnya.
          </p>

          <div class="contribute-actions">
            <RouterLink
              :to="currentUser ? '/dashboard/soal' : '/register?next=/dashboard/soal'"
              class="btn-primary"
            >
              <span>{{ currentUser ? 'Kontribusi Soal' : 'Daftar & Kontribusi Soal' }}</span>
              <ArrowRight :size="16" :stroke-width="2" aria-hidden="true" />
            </RouterLink>
            <RouterLink
              :to="currentUser ? '/dashboard/bank-soal' : '/leaderboard'"
              class="btn-secondary"
            >
              {{ currentUser ? 'Bank Soal' : 'Lihat Adu Skor' }}
            </RouterLink>
          </div>
        </div>

        <div class="contribute-points">
          <div class="point-row">
            <div class="point-icon" aria-hidden="true">
              <FilePlus2 :size="18" :stroke-width="1.9" />
            </div>
            <div>
              <h3>Sumbang soal satuan</h3>
              <p>Tambahkan butir TWK, TIU, atau TKP lengkap dengan kunci jawaban atau bobot 1–5 dan pembahasan.</p>
            </div>
          </div>

          <div class="point-row">
            <div class="point-icon" aria-hidden="true">
              <BookOpen :size="18" :stroke-width="1.9" />
            </div>
            <div>
              <h3>Rangkai paket tryout</h3>
              <p>Susun soal menjadi paket latihan utuh yang bisa dikerjakan bersama setelah dikurasi.</p>
            </div>
          </div>
        </div>
      </div>
    </section>

    <!-- FOOTER -->
    <footer class="foot">
      <div class="wrap foot-inner">
        <div class="foot-left">
          <strong class="foot-brand">
            <BrandMark :size="20" />
            <span>{{ APP_NAME }}</span>
          </strong>
          <span class="foot-tagline">Gratis untuk latihan &amp; kontribusi soal CAT SKD CPNS</span>
        </div>

        <nav class="foot-links" aria-label="Tautan bawah">
          <RouterLink to="/leaderboard">Adu Skor</RouterLink>
          <RouterLink to="/privacy">Kebijakan Privasi</RouterLink>
          <RouterLink :to="currentUser ? '/dashboard' : '/login'">
            {{ currentUser ? 'Dashboard' : 'Masuk' }}
          </RouterLink>
        </nav>
      </div>
    </footer>
  </div>
</template>

<style scoped>
.landing {
  position: relative;
  min-height: calc(100vh - 56px);
  display: flex;
  flex-direction: column;
  overflow-x: clip;
  background: var(--bg);
}

.ambient {
  position: fixed;
  inset: 0;
  z-index: 0;
  pointer-events: none;
  overflow: hidden;
}

.ambient-grid {
  position: absolute;
  inset: 0;
  background-image:
    linear-gradient(to right, var(--grid-line) 1px, transparent 1px),
    linear-gradient(to bottom, var(--grid-line) 1px, transparent 1px);
  background-size: 64px 64px;
  mask-image: radial-gradient(ellipse 78% 58% at 50% 18%, #000 28%, transparent 100%);
  -webkit-mask-image: radial-gradient(ellipse 78% 58% at 50% 18%, #000 28%, transparent 100%);
}

.ambient-orb {
  position: absolute;
  top: -180px;
  right: -120px;
  width: 520px;
  height: 520px;
  border-radius: 50%;
  background: radial-gradient(circle, var(--orb-color) 0%, transparent 68%);
  filter: blur(88px);
}

.wrap {
  position: relative;
  z-index: 1;
  width: 100%;
  max-width: 1080px;
  margin: 0 auto;
  padding: 0 24px;
}

.mono {
  font-family: var(--font-mono);
}

/* HERO */
.hero {
  display: grid;
  grid-template-columns: 1.08fr 0.92fr;
  align-items: center;
  gap: 56px;
  padding-top: 72px;
  padding-bottom: 72px;
}

.hero-badge {
  display: inline-flex;
  align-items: center;
  gap: 8px;
  margin: 0 0 20px;
  padding: 6px 12px;
  border-radius: var(--radius-pill);
  border: 1px solid var(--border);
  background: var(--surface);
  font-size: 0.78rem;
  font-weight: 600;
  color: var(--text-secondary);
}

.badge-dot {
  width: 7px;
  height: 7px;
  border-radius: 50%;
  background: var(--status-correct);
  flex-shrink: 0;
}

.hero-title {
  margin: 0;
  font-size: clamp(2.4rem, 5vw, 3.8rem);
  line-height: 1.06;
  letter-spacing: -0.04em;
  font-weight: 800;
  color: var(--text);
}

.hero-desc {
  margin: 20px 0 0;
  max-width: 470px;
  font-size: 1rem;
  line-height: 1.65;
  color: var(--text-muted);
}

.hero-actions {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 12px;
  margin-top: 28px;
}

.btn-primary,
.btn-secondary {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  gap: 8px;
  min-height: 44px;
  padding: 0 20px;
  border-radius: var(--radius-sm);
  font-size: 0.9rem;
  font-weight: 600;
  text-decoration: none;
  transition: background-color 160ms ease, border-color 160ms ease, transform 150ms ease;
}

.btn-primary {
  background: var(--primary);
  color: var(--primary-contrast);
  border: 1px solid var(--primary-border);
}

.btn-primary:hover {
  background: var(--primary-hover);
  transform: translateY(-1px);
}

.btn-secondary {
  background: var(--surface);
  color: var(--text);
  border: 1px solid var(--border);
}

.btn-secondary:hover {
  background: var(--surface-hover);
  border-color: var(--border-strong);
}

.hero-note {
  margin: 20px 0 0;
  font-size: 0.82rem;
  color: var(--text-muted);
}

/* SKD FORMAT CARD */
.format-card {
  border: 1px solid var(--border);
  border-radius: var(--radius-md);
  background: var(--surface);
  overflow: hidden;
}

.format-head {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 12px;
  padding: 14px 20px;
  border-bottom: 1px solid var(--border);
  background: var(--surface-subtle);
}

.format-kicker {
  font-size: 0.72rem;
  font-weight: 600;
  letter-spacing: 0.06em;
  color: var(--text-muted);
}

.format-duration {
  font-size: 0.76rem;
  font-weight: 600;
  color: var(--accent-light);
}

.format-list {
  list-style: none;
  margin: 0;
  padding: 0;
}

.format-row {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 16px;
  padding: 16px 20px;
  border-bottom: 1px solid var(--border-subtle);
}

.format-row:last-child {
  border-bottom: none;
}

.format-sub {
  display: flex;
  align-items: flex-start;
  gap: 12px;
  min-width: 0;
}

.sub-code {
  flex-shrink: 0;
  min-width: 44px;
  padding: 3px 8px;
  border-radius: var(--radius-pill);
  background: var(--accent-soft);
  color: var(--accent-light);
  font-size: 0.72rem;
  font-weight: 700;
  text-align: center;
}

.sub-name {
  margin: 0;
  font-size: 0.9rem;
  font-weight: 600;
  color: var(--text);
  line-height: 1.35;
}

.sub-rule {
  margin: 2px 0 0;
  font-size: 0.78rem;
  color: var(--text-muted);
}

.format-nums {
  flex-shrink: 0;
  text-align: right;
  display: flex;
  flex-direction: column;
  gap: 2px;
}

.format-nums strong {
  font-size: 0.88rem;
  font-weight: 600;
  color: var(--text);
}

.sub-pg {
  font-size: 0.72rem;
  color: var(--text-muted);
}

.format-foot {
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding: 12px 20px;
  border-top: 1px solid var(--border);
  background: var(--surface-subtle);
  font-size: 0.76rem;
  font-weight: 600;
  color: var(--text-secondary);
}

/* HIGHLIGHTS */
.section-band {
  position: relative;
  z-index: 1;
  scroll-margin-top: 72px;
  border-top: 1px solid var(--border);
  border-bottom: 1px solid var(--border);
  background: color-mix(in srgb, var(--surface) 72%, transparent);
  padding: 64px 0;
}

.section-head {
  max-width: 540px;
  margin-bottom: 36px;
}

.section-head h2 {
  margin: 0;
  font-size: clamp(1.5rem, 3vw, 2rem);
  letter-spacing: -0.03em;
  line-height: 1.2;
}

.section-head p {
  margin: 8px 0 0;
  font-size: 0.94rem;
  color: var(--text-muted);
}

.highlights-grid {
  display: grid;
  grid-template-columns: repeat(3, minmax(0, 1fr));
  gap: 32px;
}

.highlight-item {
  display: flex;
  flex-direction: column;
  align-items: flex-start;
}

.highlight-icon {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  width: 36px;
  height: 36px;
  border-radius: var(--radius-sm);
  background: var(--accent-soft);
  color: var(--accent-light);
  margin-bottom: 14px;
}

.highlight-item h3 {
  margin: 0;
  font-size: 1rem;
  font-weight: 700;
  letter-spacing: -0.01em;
}

.highlight-item p {
  margin: 6px 0 0;
  font-size: 0.9rem;
  line-height: 1.6;
  color: var(--text-muted);
}

/* CONTRIBUTE */
.contribute-section {
  scroll-margin-top: 72px;
  padding-top: 64px;
  padding-bottom: 72px;
}

.contribute-card {
  display: grid;
  grid-template-columns: 1.05fr 0.95fr;
  gap: 48px;
  align-items: center;
  padding: 40px;
  border: 1px solid var(--border);
  border-radius: var(--radius-lg);
  background: var(--surface);
}

.eyebrow {
  margin: 0 0 10px;
  font-size: 0.72rem;
  font-weight: 600;
  letter-spacing: 0.08em;
  color: var(--accent-light);
}

.contribute-copy h2 {
  margin: 0;
  font-size: clamp(1.5rem, 2.8vw, 2.05rem);
  line-height: 1.16;
  letter-spacing: -0.03em;
}

.contribute-desc {
  margin: 12px 0 0;
  font-size: 0.94rem;
  line-height: 1.65;
  color: var(--text-muted);
  max-width: 480px;
}

.contribute-actions {
  display: flex;
  flex-wrap: wrap;
  gap: 12px;
  margin-top: 24px;
}

.contribute-points {
  display: flex;
  flex-direction: column;
  gap: 24px;
  padding-left: 36px;
  border-left: 1px solid var(--border-subtle);
}

.point-row {
  display: flex;
  align-items: flex-start;
  gap: 14px;
}

.point-icon {
  flex-shrink: 0;
  display: inline-flex;
  align-items: center;
  justify-content: center;
  width: 36px;
  height: 36px;
  border-radius: var(--radius-sm);
  background: var(--surface-muted);
  color: var(--accent-light);
}

.point-row h3 {
  margin: 0;
  font-size: 0.95rem;
  font-weight: 700;
}

.point-row p {
  margin: 4px 0 0;
  font-size: 0.86rem;
  line-height: 1.55;
  color: var(--text-muted);
}

/* FOOTER */
.foot {
  margin-top: auto;
  position: relative;
  z-index: 1;
  border-top: 1px solid var(--border);
  background: var(--sidebar-bg);
  padding: 22px 0;
}

.foot-inner {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  justify-content: space-between;
  gap: 12px 24px;
  font-size: 0.8rem;
  color: var(--text-muted);
}

.foot-left {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 10px 16px;
}

.foot-brand {
  display: inline-flex;
  align-items: center;
  gap: 7px;
  color: var(--text);
  font-family: var(--font-heading);
  font-weight: 800;
}

.foot-tagline {
  font-size: 0.78rem;
  color: var(--text-muted);
}

.foot-links {
  display: flex;
  align-items: center;
  gap: 18px;
}

.foot-links a {
  color: var(--text-muted);
  text-decoration: none;
  transition: color 150ms ease;
}

.foot-links a:hover {
  color: var(--text);
}

/* RESPONSIVE */
@media (max-width: 900px) {
  .hero {
    grid-template-columns: 1fr;
    gap: 36px;
    padding-top: 48px;
    padding-bottom: 52px;
  }

  .highlights-grid {
    grid-template-columns: 1fr;
    gap: 24px;
  }

  .contribute-card {
    grid-template-columns: 1fr;
    gap: 32px;
    padding: 28px 24px;
  }

  .contribute-points {
    padding-left: 0;
    padding-top: 24px;
    border-left: none;
    border-top: 1px solid var(--border-subtle);
  }
}

@media (max-width: 600px) {
  .wrap {
    padding: 0 18px;
  }

  .hero {
    padding-top: 36px;
    padding-bottom: 44px;
  }

  .section-band {
    padding: 48px 0;
  }

  .contribute-section {
    padding-top: 48px;
    padding-bottom: 52px;
  }

  .format-row {
    padding: 14px 16px;
  }

  .format-head,
  .format-foot {
    padding: 12px 16px;
  }

  .hero-actions,
  .contribute-actions {
    flex-direction: column;
    align-items: stretch;
  }

  .btn-primary,
  .btn-secondary {
    width: 100%;
  }
}
</style>
