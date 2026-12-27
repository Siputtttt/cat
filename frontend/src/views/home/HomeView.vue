<script setup lang="ts">
import { computed, onBeforeUnmount, onMounted, ref } from 'vue'
import { RouterLink } from 'vue-router'
import { api, type SKDConfig } from '../../lib/api'
import { currentUser } from '../../lib/auth'
import { APP_NAME } from '../../lib/brand'
import BrandMark from '../../components/BrandMark.vue'
import AmbientSmokeBg from '../../components/AmbientSmokeBg.vue'
import { useScrollReveal } from '../../lib/useScrollReveal'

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

interface MiniQuestion {
  num: number
  category: 'TWK' | 'TIU' | 'TKP'
  prompt: string
  options: { key: 'A' | 'B' | 'C' | 'D' | 'E'; text: string }[]
}

const MINI_QUESTIONS: MiniQuestion[] = [
  {
    num: 1,
    category: 'TWK',
    prompt: 'Nilai Pancasila yang menegaskan persamaan derajat dan keadilan sosial tercermin dalam pengamalan sila…',
    options: [
      { key: 'A', text: 'Pertama' },
      { key: 'B', text: 'Kedua' },
      { key: 'C', text: 'Ketiga' },
      { key: 'D', text: 'Keempat' },
      { key: 'E', text: 'Kelima' },
    ],
  },
  {
    num: 2,
    category: 'TIU',
    prompt: 'Semua ASN wajib menjunjung kode etik. Sebagian peserta diklat adalah ASN. Simpulan yang tepat adalah…',
    options: [
      { key: 'A', text: 'Semua peserta diklat wajib menjunjung kode etik' },
      { key: 'B', text: 'Sebagian peserta diklat wajib menjunjung kode etik' },
      { key: 'C', text: 'Tidak ada peserta diklat yang menjadi ASN' },
      { key: 'D', text: 'Sebagian ASN bebas dari kode etik' },
      { key: 'E', text: 'Semua ASN adalah peserta diklat' },
    ],
  },
  {
    num: 3,
    category: 'TKP',
    prompt: 'Antrean layanan penuh dan seorang warga bingung memakai formulir digital. Langkah Anda?',
    options: [
      { key: 'A', text: 'Menunjuk papan panduan di sudut ruangan' },
      { key: 'B', text: 'Memintanya bertanya pada pengunjung lain' },
      { key: 'C', text: 'Memandu langkah pengisian dengan tenang sampai tuntas' },
      { key: 'D', text: 'Menyarankannya datang besok pagi' },
      { key: 'E', text: 'Melayani nomor antrean berikutnya saja' },
    ],
  },
]

const SUBTEST_EDITORIAL: Record<'TWK' | 'TIU' | 'TKP', { lead: string; topics: string }> = {
  TWK: {
    lead: 'Membaca ulang dasar kebangsaan, integritas pelayanan, bela negara, dan kaidah bahasa Indonesia tanpa hafalan kaku.',
    topics: 'Nasionalisme · Integritas · Bela Negara · Pilar Negara · Bahasa Indonesia',
  },
  TIU: {
    lead: 'Melatih ketajaman verbal, hitungan cepat, serta penalaran logis di bawah tekanan waktu ujian sesungguhnya.',
    topics: 'Analogi · Silogisme · Deret Angka · Berhitung Cepat · Penalaran Analitis',
  },
  TKP: {
    lead: 'Menilai kecenderungan sikap kerja dalam situasi pelayanan publik nyata. Tidak ada nilai nol selama opsi dipilih.',
    topics: 'Pelayanan Publik · Jejaring Kerja · Sosial Budaya · TIK · Profesionalisme · Anti-Radikalisme',
  },
}

const PRINCIPLES = [
  {
    title: 'Timer di server',
    body: 'Sisa waktu dihitung dari batas akhir pada server. Refresh browser atau ganti tab tidak mereset durasi ujian.',
  },
  {
    title: 'Kunci tertutup saat aktif',
    body: 'Payload soal aktif tidak pernah memuat kunci jawaban, bobot poin TKP, maupun pembahasan hingga sesi disubmit.',
  },
  {
    title: 'Auto-save per pilihan',
    body: 'Setiap klik opsi A–E dan tanda ragu-ragu langsung disimpan ke database agar progres tidak hilang di tengah jalan.',
  },
  {
    title: 'Pembahasan & filter',
    body: 'Setelah selesai, saring soal salah, kosong, atau ragu-ragu lengkap dengan rincian skor TKP skala 1–5.',
  },
  {
    title: 'Adu skor transparan',
    body: 'Satu skor terbaik per peserta, diurutkan dari kelulusan passing grade, total nilai, lalu durasi tercepat.',
  },
  {
    title: 'Dua peran terpisah',
    body: 'Akses superadmin dan user terpisah jelas—lengkap dengan tombol pindah mode untuk pengelola.',
  },
]

const { scrollY } = useScrollReveal()

const apiState = ref<'checking' | 'online' | 'offline'>('checking')
const skdConfig = ref<SKDConfig>(FALLBACK_CONFIG)

// Interactive CAT worksheet preview
const activeIdx = ref(0)
const sheetAnswers = ref<Record<number, 'A' | 'B' | 'C' | 'D' | 'E'>>({ 1: 'E', 4: 'B', 5: 'C', 7: 'A' })
const sheetFlags = ref<Record<number, boolean>>({ 2: true, 6: true })
const sheetNumbers = [1, 2, 3, 4, 5, 6, 7, 8, 9, 10]
const mockSeconds = ref(5922) // 01:38:42
let clockId: number | undefined

const currentQuestion = computed(() => MINI_QUESTIONS[activeIdx.value % MINI_QUESTIONS.length])
const currentNum = computed(() => currentQuestion.value.num)
const formattedMockClock = computed(() => {
  const s = Math.max(0, mockSeconds.value)
  const h = Math.floor(s / 3600)
  const m = Math.floor((s % 3600) / 60)
  const sec = s % 60
  const pad = (n: number) => String(n).padStart(2, '0')
  return `${pad(h)}:${pad(m)}:${pad(sec)}`
})

function pickSheetOption(key: 'A' | 'B' | 'C' | 'D' | 'E') {
  sheetAnswers.value = { ...sheetAnswers.value, [currentNum.value]: key }
}

function toggleSheetFlag() {
  const n = currentNum.value
  sheetFlags.value = { ...sheetFlags.value, [n]: !sheetFlags.value[n] }
}

function jumpSheetNumber(n: number) {
  const found = MINI_QUESTIONS.findIndex((q) => q.num === n)
  if (found >= 0) {
    activeIdx.value = found
  } else {
    activeIdx.value = (n - 1) % MINI_QUESTIONS.length
  }
}

function tileState(n: number) {
  if (currentNum.value === n) return 'current'
  if (sheetFlags.value[n]) return 'flagged'
  if (sheetAnswers.value[n]) return 'answered'
  return 'empty'
}

// Scroll-driven sticky chapter tracking
const activeChapter = ref<'TWK' | 'TIU' | 'TKP'>('TWK')
const chapterEls = ref<Record<string, HTMLElement | null>>({})
let chapterObserver: IntersectionObserver | null = null

const activeChapterCfg = computed(
  () => skdConfig.value.subtests.find((s) => s.code === activeChapter.value) ?? skdConfig.value.subtests[0],
)

function setChapterRef(code: string, el: unknown) {
  chapterEls.value[code] = el instanceof HTMLElement ? el : null
}

function scrollToChapter(code: 'TWK' | 'TIU' | 'TKP') {
  activeChapter.value = code
  chapterEls.value[code]?.scrollIntoView({ behavior: 'smooth', block: 'center' })
}

// Passing grade simulator with threshold ticks
const simTWK = ref(90)
const simTIU = ref(110)
const simTKP = ref(178)

const subTWK = computed(() => skdConfig.value.subtests.find((s) => s.code === 'TWK') ?? FALLBACK_CONFIG.subtests[0])
const subTIU = computed(() => skdConfig.value.subtests.find((s) => s.code === 'TIU') ?? FALLBACK_CONFIG.subtests[1])
const subTKP = computed(() => skdConfig.value.subtests.find((s) => s.code === 'TKP') ?? FALLBACK_CONFIG.subtests[2])

const simTotal = computed(() => simTWK.value + simTIU.value + simTKP.value)
const simPassTWK = computed(() => simTWK.value >= subTWK.value.passing_grade)
const simPassTIU = computed(() => simTIU.value >= subTIU.value.passing_grade)
const simPassTKP = computed(() => simTKP.value >= subTKP.value.passing_grade)
const simAllPass = computed(() => simPassTWK.value && simPassTIU.value && simPassTKP.value)

function pgPct(pg: number, maxScore: number) {
  return maxScore > 0 ? Math.min(100, Math.round((pg / maxScore) * 100)) : 0
}

// Subtle scroll-linked transforms
const tickerShift = computed(() => `translate3d(${-(scrollY.value * 0.18) % 600}px, 0, 0)`)
const sheetParallax = computed(() => `translate3d(0, ${Math.min(34, scrollY.value * 0.055)}px, 0)`)
const orbParallax = computed(() => `translate3d(0, ${Math.min(72, scrollY.value * 0.14)}px, 0)`)

onMounted(async () => {
  const prefersReduced = window.matchMedia('(prefers-reduced-motion: reduce)').matches
  if (!prefersReduced) {
    clockId = window.setInterval(() => {
      if (mockSeconds.value > 0) mockSeconds.value -= 1
    }, 1000)
  }

  if ('IntersectionObserver' in window) {
    chapterObserver = new IntersectionObserver(
      (entries) => {
        for (const entry of entries) {
          if (entry.isIntersecting) {
            const code = (entry.target as HTMLElement).dataset.chapter as 'TWK' | 'TIU' | 'TKP' | undefined
            if (code) activeChapter.value = code
          }
        }
      },
      { rootMargin: '-38% 0px -42% 0px', threshold: 0.1 },
    )
    for (const code of ['TWK', 'TIU', 'TKP']) {
      const el = chapterEls.value[code]
      if (el) chapterObserver.observe(el)
    }
  }

  try {
    const [health, config] = await Promise.all([api.health(), api.skdConfig()])
    apiState.value = health.status === 'ok' ? 'online' : 'offline'
    skdConfig.value = config
  } catch {
    apiState.value = 'offline'
  }
})

onBeforeUnmount(() => {
  if (clockId) window.clearInterval(clockId)
  chapterObserver?.disconnect()
})
</script>

<template>
  <div class="editorial">
    <!-- Fixed Tectra-inspired blue ambient grid & glow -->
    <div class="landing-ambient" aria-hidden="true">
      <div class="landing-grid"></div>
      <div class="landing-orb" :style="{ transform: orbParallax }"></div>
    </div>

    <!-- HERO -->
    <section class="hero-band">
      <AmbientSmokeBg variant="hero" />
      <div class="hero wrap">
      <div class="hero-left">
        <p class="hero-kicker mono hero-in" :class="apiState">
          <span class="dot" aria-hidden="true"></span>
          <span v-if="apiState === 'online'">API &amp; MySQL aktif — Formasi {{ skdConfig.formation }}</span>
          <span v-else-if="apiState === 'offline'">Mode pratinjau — Formasi {{ skdConfig.formation }}</span>
          <span v-else>Memuat konfigurasi SKD…</span>
        </p>

        <h1 class="display hero-in d1">
          Latihan SKD<br />
          yang <span class="underline-word">jernih</span><br />
          dan terukur.
        </h1>

        <p class="hero-desc hero-in d2">
          Simulasi CAT CPNS gratis untuk TWK, TIU, dan TKP. Tanpa pop-up, tanpa gangguan—hanya
          lembar soal, timer dari server, dan pembahasan setelah selesai.
        </p>

        <div class="hero-cta hero-in d3">
          <RouterLink :to="currentUser ? '/dashboard' : '/login'" class="cta-solid">
            {{ currentUser ? 'Buka Dashboard' : 'Masuk' }}
          </RouterLink>
          <RouterLink v-if="!currentUser" to="/register" class="cta-line">
            Buat akun gratis
          </RouterLink>
          <RouterLink to="/leaderboard" class="cta-quiet">
            Adu skor →
          </RouterLink>
        </div>

        <dl class="hero-spec mono tabular-nums hero-in d4">
          <div>
            <dt>SOAL</dt>
            <dd>{{ skdConfig.total_questions }}</dd>
          </div>
          <div>
            <dt>DURASI</dt>
            <dd>{{ skdConfig.duration_minutes }}m</dd>
          </div>
          <div>
            <dt>MAKS</dt>
            <dd>{{ skdConfig.total_max_score }}</dd>
          </div>
        </dl>
      </div>

      <!-- INTERACTIVE CAT WORKSHEET -->
      <div class="hero-right hero-in d2" :style="{ transform: sheetParallax }">
        <div class="sheet" role="region" aria-label="Contoh lembar simulasi CAT interaktif">
          <div class="sheet-bar mono tabular-nums">
            <span>{{ currentQuestion.category }} · NO {{ String(currentNum).padStart(2, '0') }}</span>
            <span class="sheet-clock">{{ formattedMockClock }}</span>
          </div>

          <transition name="swap" mode="out-in">
            <div :key="currentNum" class="sheet-body">
              <p class="sheet-prompt">{{ currentQuestion.prompt }}</p>

              <div class="sheet-opts">
                <button
                  v-for="opt in currentQuestion.options"
                  :key="opt.key"
                  type="button"
                  class="sheet-opt"
                  :class="{ chosen: sheetAnswers[currentNum] === opt.key }"
                  @click="pickSheetOption(opt.key)"
                >
                  <span class="opt-letter mono">{{ opt.key }}</span>
                  <span>{{ opt.text }}</span>
                </button>
              </div>
            </div>
          </transition>

          <div class="sheet-controls">
            <button
              type="button"
              class="flag-toggle mono"
              :class="{ active: sheetFlags[currentNum] }"
              @click="toggleSheetFlag"
            >
              {{ sheetFlags[currentNum] ? '■ Ragu-ragu' : '□ Tandai ragu' }}
            </button>
            <button
              type="button"
              class="next-mini mono"
              @click="activeIdx = (activeIdx + 1) % MINI_QUESTIONS.length"
            >
              Berikutnya →
            </button>
          </div>

          <div class="sheet-grid mono tabular-nums" aria-label="Navigasi contoh nomor soal">
            <button
              v-for="n in sheetNumbers"
              :key="n"
              type="button"
              class="tile"
              :class="tileState(n)"
              @click="jumpSheetNumber(n)"
            >
              {{ n }}
            </button>
          </div>
          <div class="sheet-legend mono">
            <span><i class="lg-ans"></i>Terjawab</span>
            <span><i class="lg-flg"></i>Ragu</span>
            <span><i class="lg-emp"></i>Kosong</span>
          </div>
        </div>
      </div>
      </div>
    </section>

    <!-- SCROLL-LINKED TYPOGRAPHY TICKER -->
    <div class="ticker" aria-hidden="true">
      <div class="ticker-track mono tabular-nums" :style="{ transform: tickerShift }">
        <span v-for="i in 6" :key="i" class="ticker-chunk">
          TWK {{ subTWK.question_count }} SOAL · PG {{ subTWK.passing_grade }}
          <b>/</b>
          TIU {{ subTIU.question_count }} SOAL · PG {{ subTIU.passing_grade }}
          <b>/</b>
          TKP {{ subTKP.question_count }} SOAL · PG {{ subTKP.passing_grade }}
          <b>/</b>
          {{ skdConfig.duration_minutes }} MENIT
          <b>/</b>
          SKOR MAKS {{ skdConfig.total_max_score }}
          <b>/</b>
        </span>
      </div>
    </div>

    <!-- STICKY SPLIT: FORMAT SKD -->
    <section id="struktur" class="wrap chapter-section">
      <div class="chapter-sticky">
        <span class="chapter-index mono tabular-nums">
          {{ activeChapter === 'TWK' ? '01' : activeChapter === 'TIU' ? '02' : '03' }} / 03
        </span>
        <h2 class="chapter-big">{{ activeChapter }}</h2>
        <p class="chapter-sub">
          {{ activeChapterCfg.name }}
        </p>

        <div class="chapter-nav mono">
          <button
            v-for="sub in skdConfig.subtests"
            :key="sub.code"
            type="button"
            :class="{ active: activeChapter === sub.code }"
            @click="scrollToChapter(sub.code)"
          >
            {{ sub.code }}
          </button>
        </div>

        <div class="chapter-meter tabular-nums">
          <div class="meter-row mono">
            <span>Ambang batas</span>
            <span>{{ activeChapterCfg.passing_grade }} / {{ activeChapterCfg.max_score }}</span>
          </div>
          <div class="meter-track">
            <div
              class="meter-fill"
              :style="{ width: `${pgPct(activeChapterCfg.passing_grade, activeChapterCfg.max_score)}%` }"
            ></div>
          </div>
        </div>
      </div>

      <div class="chapter-list">
        <article
          v-for="sub in skdConfig.subtests"
          :key="sub.code"
          :ref="(el) => setChapterRef(sub.code, el)"
          :data-chapter="sub.code"
          class="chapter-item"
          data-reveal
        >
          <div class="chapter-head mono tabular-nums">
            <span>{{ sub.code }}</span>
            <span>{{ sub.question_count }} soal · PG {{ sub.passing_grade }}</span>
          </div>
          <h3>{{ sub.name }}</h3>
          <p class="chapter-lead">{{ SUBTEST_EDITORIAL[sub.code].lead }}</p>
          <div class="chapter-meta">
            <div>
              <span class="meta-k mono">CAKUPAN</span>
              <span class="meta-v">{{ SUBTEST_EDITORIAL[sub.code].topics }}</span>
            </div>
            <div>
              <span class="meta-k mono">PENILAIAN</span>
              <span class="meta-v">{{ sub.scoring_rule }}</span>
            </div>
          </div>
        </article>
      </div>
    </section>

    <!-- OPEN PASSING GRADE LEDGER -->
    <section id="simulasi-pg" class="ledger-band">
      <div class="wrap ledger-grid">
        <div class="ledger-score" data-reveal>
          <span class="mono ledger-label">SIMULASI AMBANG BATAS</span>
          <div class="score-figure tabular-nums" :class="simAllPass ? 'ok' : 'low'">
            {{ simTotal }}
          </div>
          <p class="score-verdict" :class="simAllPass ? 'ok' : 'low'">
            {{ simAllPass ? 'Lulus ketiga ambang batas SKD' : 'Ada subtes di bawah ambang batas' }}
          </p>
          <p class="score-note">
            Geser tiap nilai untuk melihat posisi skor terhadap garis passing grade formasi
            {{ skdConfig.formation }}.
          </p>
        </div>

        <div class="ledger-sliders" data-reveal style="--reveal-delay: 80ms">
          <div class="rail">
            <div class="rail-head mono tabular-nums">
              <span class="rail-name">TWK</span>
              <span :class="simPassTWK ? 'ok' : 'low'">{{ simTWK }} <small>/ {{ subTWK.max_score }}</small></span>
            </div>
            <div class="rail-wrap">
              <input v-model.number="simTWK" type="range" min="0" :max="subTWK.max_score" step="5" aria-label="Skor TWK" />
              <span
                class="pg-mark mono"
                :style="{ left: `${pgPct(subTWK.passing_grade, subTWK.max_score)}%` }"
              >
                PG {{ subTWK.passing_grade }}
              </span>
            </div>
          </div>

          <div class="rail">
            <div class="rail-head mono tabular-nums">
              <span class="rail-name">TIU</span>
              <span :class="simPassTIU ? 'ok' : 'low'">{{ simTIU }} <small>/ {{ subTIU.max_score }}</small></span>
            </div>
            <div class="rail-wrap">
              <input v-model.number="simTIU" type="range" min="0" :max="subTIU.max_score" step="5" aria-label="Skor TIU" />
              <span
                class="pg-mark mono"
                :style="{ left: `${pgPct(subTIU.passing_grade, subTIU.max_score)}%` }"
              >
                PG {{ subTIU.passing_grade }}
              </span>
            </div>
          </div>

          <div class="rail">
            <div class="rail-head mono tabular-nums">
              <span class="rail-name">TKP</span>
              <span :class="simPassTKP ? 'ok' : 'low'">{{ simTKP }} <small>/ {{ subTKP.max_score }}</small></span>
            </div>
            <div class="rail-wrap">
              <input v-model.number="simTKP" type="range" min="0" :max="subTKP.max_score" step="1" aria-label="Skor TKP" />
              <span
                class="pg-mark mono"
                :style="{ left: `${pgPct(subTKP.passing_grade, subTKP.max_score)}%` }"
              >
                PG {{ subTKP.passing_grade }}
              </span>
            </div>
          </div>
        </div>
      </div>
    </section>

    <!-- ALUR / CARA KERJA: EDITORIAL LEDGER (NO ICON BOXES) -->
    <section id="alur" class="wrap principles-section">
      <div class="principles-head" data-reveal>
        <h2>Dirancang sederhana supaya kamu fokus mengerjakan soal.</h2>
        <p>Setiap keputusan teknis dibuat untuk menjaga integritas simulasi dan kenyamanan baca panjang.</p>
      </div>

      <div class="principles-rows">
        <div
          v-for="(item, idx) in PRINCIPLES"
          :key="item.title"
          class="p-row"
          data-reveal
          :style="{ '--reveal-delay': `${idx * 45}ms` }"
        >
          <span class="p-idx mono tabular-nums">{{ String(idx + 1).padStart(2, '0') }}</span>
          <h3>{{ item.title }}</h3>
          <p>{{ item.body }}</p>
        </div>
      </div>
    </section>

    <!-- OPEN CLOSING CTA -->
    <section class="closing">
      <div class="wrap closing-inner" data-reveal>
        <h2 class="closing-title">Mulai dari satu sesi pendek hari ini.</h2>
        <div class="closing-actions">
          <RouterLink :to="currentUser ? '/dashboard' : '/login'" class="cta-solid">
            {{ currentUser ? 'Buka Dashboard' : 'Masuk ke Dashboard' }}
          </RouterLink>
          <RouterLink v-if="!currentUser" to="/register" class="cta-line">
            Daftar gratis
          </RouterLink>
        </div>
      </div>
    </section>

    <footer class="foot">
      <div class="wrap foot-inner mono">
        <strong class="foot-brand"><BrandMark :size="20" /><span>{{ APP_NAME }}</span></strong>
        <span>Simulasi CAT SKD CPNS Gratis · TWK / TIU / TKP</span>
        <div class="foot-links">
          <RouterLink to="/leaderboard">Adu Skor</RouterLink>
          <RouterLink to="/privacy">Kebijakan Privasi</RouterLink>
          <RouterLink :to="currentUser ? '/dashboard' : '/login'">{{ currentUser ? 'Dashboard' : 'Masuk' }}</RouterLink>
        </div>
      </div>
    </footer>
  </div>
</template>

<style scoped>
.editorial {
  position: relative;
  overflow-x: clip;
  background: var(--bg);
}

.landing-ambient {
  position: fixed;
  inset: 0;
  z-index: 0;
  pointer-events: none;
  overflow: hidden;
}

.landing-grid {
  position: absolute;
  inset: 0;
  background-image:
    linear-gradient(to right, var(--grid-line) 1px, transparent 1px),
    linear-gradient(to bottom, var(--grid-line) 1px, transparent 1px);
  background-size: 64px 64px;
  mask-image: radial-gradient(ellipse 80% 62% at 50% 20%, #000 32%, transparent 100%);
  -webkit-mask-image: radial-gradient(ellipse 80% 62% at 50% 20%, #000 32%, transparent 100%);
}

.landing-orb {
  position: absolute;
  top: -190px;
  right: -120px;
  width: 600px;
  height: 600px;
  border-radius: 50%;
  background: radial-gradient(circle, var(--orb-color) 0%, transparent 68%);
  filter: blur(95px);
  will-change: transform;
}

.mono {
  font-family: var(--font-mono);
}

.wrap {
  position: relative;
  z-index: 1;
  width: 100%;
  max-width: 1120px;
  margin: 0 auto;
  padding: 0 24px;
}

/* Scroll reveal */
[data-reveal] {
  opacity: 0;
  transform: translate3d(0, 20px, 0);
  transition:
    opacity 560ms cubic-bezier(0.22, 1, 0.36, 1),
    transform 560ms cubic-bezier(0.22, 1, 0.36, 1);
  transition-delay: var(--reveal-delay, 0ms);
}

[data-reveal].is-visible {
  opacity: 1;
  transform: translate3d(0, 0, 0);
}

.hero-in {
  animation: liftIn 640ms cubic-bezier(0.22, 1, 0.36, 1) both;
}
.d1 { animation-delay: 60ms; }
.d2 { animation-delay: 130ms; }
.d3 { animation-delay: 200ms; }
.d4 { animation-delay: 260ms; }

@keyframes liftIn {
  from { opacity: 0; transform: translate3d(0, 16px, 0); }
  to { opacity: 1; transform: translate3d(0, 0, 0); }
}

.swap-enter-active,
.swap-leave-active {
  transition: opacity 170ms ease, transform 170ms ease;
}
.swap-enter-from { opacity: 0; transform: translateY(5px); }
.swap-leave-to { opacity: 0; transform: translateY(-5px); }

/* HERO */
.hero-band {
  position: relative;
  overflow: hidden;
}

.hero {
  position: relative;
  z-index: 1;
  display: grid;
  grid-template-columns: 1.05fr 0.95fr;
  align-items: center;
  gap: 52px;
  padding-top: 60px;
  padding-bottom: 72px;
}

.hero-kicker {
  display: inline-flex;
  align-items: center;
  gap: 8px;
  margin: 0 0 24px;
  font-size: 0.78rem;
  color: var(--text-muted);
  letter-spacing: 0.02em;
}

.dot {
  width: 7px;
  height: 7px;
  border-radius: 50%;
  background: var(--text-muted);
}
.hero-kicker.online .dot { background: var(--status-answered); }
.hero-kicker.offline .dot { background: var(--status-flagged); }

.display {
  margin: 0;
  font-size: clamp(2.75rem, 6.2vw, 4.75rem);
  line-height: 1.02;
  letter-spacing: -0.04em;
  font-weight: 800;
  color: var(--text);
}

.underline-word {
  position: relative;
  display: inline-block;
}

.underline-word::after {
  content: '';
  position: absolute;
  left: 0;
  right: 0;
  bottom: 0.06em;
  height: 0.12em;
  background: var(--accent);
  z-index: -1;
  opacity: 0.28;
}

.hero-desc {
  margin: 24px 0 0;
  max-width: 480px;
  font-size: 1.04rem;
  line-height: 1.65;
  color: var(--text-muted);
}

.hero-cta {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 14px;
  margin-top: 30px;
}

.cta-solid,
.cta-line,
.cta-quiet {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  min-height: 46px;
  font-size: 0.94rem;
  font-weight: 600;
  text-decoration: none;
  border-radius: var(--radius-sm);
  transition: transform 150ms ease, opacity 150ms ease, border-color 150ms ease;
}

.cta-solid {
  padding: 0 22px;
  background: var(--primary);
  color: var(--primary-contrast);
  border: 1px solid var(--primary-border);
  box-shadow: 0 8px 22px -10px rgba(37, 99, 235, 0.65);
}

.cta-solid:hover {
  background: var(--primary-hover);
  transform: translateY(-1px);
}

.cta-line {
  padding: 0 20px;
  border: 1px solid var(--border);
  color: var(--text);
  background: color-mix(in srgb, var(--surface) 75%, transparent);
}

.cta-line:hover {
  border-color: var(--border-strong);
  background: var(--surface-hover);
}

.cta-quiet {
  padding: 0 6px;
  color: var(--text-muted);
}

.cta-quiet:hover {
  color: var(--text);
}

.hero-spec {
  display: flex;
  gap: 36px;
  margin: 44px 0 0;
  padding-top: 20px;
  border-top: 1px solid var(--border);
}

.hero-spec div {
  display: flex;
  flex-direction: column;
  gap: 2px;
}

.hero-spec dt {
  font-size: 0.7rem;
  letter-spacing: 0.08em;
  color: var(--text-muted);
}

.hero-spec dd {
  margin: 0;
  font-size: 1.2rem;
  font-weight: 600;
  color: var(--text);
}

/* CAT WORKSHEET */
.hero-right {
  will-change: transform;
  transition: transform 100ms linear;
}

.sheet {
  border: 1px solid var(--accent-border);
  background: color-mix(in srgb, var(--surface) 90%, transparent);
  backdrop-filter: blur(14px);
  -webkit-backdrop-filter: blur(14px);
  border-radius: 14px;
  box-shadow: var(--shadow-lg);
  overflow: hidden;
}

.sheet-bar {
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding: 12px 18px;
  border-bottom: 1px solid var(--border);
  font-size: 0.75rem;
  font-weight: 600;
  letter-spacing: 0.04em;
  color: var(--text-muted);
}

.sheet-clock {
  color: var(--text);
}

.sheet-body {
  padding: 20px 18px 16px;
}

.sheet-prompt {
  margin: 0 0 16px;
  font-size: 0.94rem;
  line-height: 1.6;
  color: var(--text);
  min-height: 48px;
}

.sheet-opts {
  display: flex;
  flex-direction: column;
}

.sheet-opt {
  display: flex;
  align-items: center;
  gap: 12px;
  width: 100%;
  min-height: 42px;
  padding: 8px 10px;
  text-align: left;
  background: transparent;
  border: none;
  border-top: 1px solid var(--border);
  font-size: 0.87rem;
  color: var(--text);
  transition: background-color 120ms ease;
}

.sheet-opt:last-child {
  border-bottom: 1px solid var(--border);
}

.sheet-opt:hover {
  background: var(--surface-muted);
}

.sheet-opt.chosen {
  background: var(--accent-soft);
  color: var(--text);
  font-weight: 500;
}

.opt-letter {
  flex-shrink: 0;
  width: 24px;
  font-size: 0.78rem;
  font-weight: 600;
  color: var(--text-muted);
}

.sheet-opt.chosen .opt-letter {
  color: var(--accent);
}

.sheet-controls {
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding: 12px 18px;
  border-bottom: 1px solid var(--border);
}

.flag-toggle,
.next-mini {
  border: none;
  background: transparent;
  padding: 4px 0;
  font-size: 0.76rem;
  font-weight: 500;
  color: var(--text-muted);
}

.flag-toggle.active {
  color: var(--status-flagged);
  font-weight: 600;
}

.next-mini {
  color: var(--text);
  font-weight: 600;
}

.sheet-grid {
  display: grid;
  grid-template-columns: repeat(10, minmax(0, 1fr));
  gap: 6px;
  padding: 14px 18px 8px;
}

.tile {
  aspect-ratio: 1;
  border: 1px solid var(--border);
  border-radius: 3px;
  background: var(--bg);
  font-size: 0.74rem;
  font-weight: 600;
  color: var(--text-muted);
  transition: all 120ms ease;
}

.tile.answered {
  background: var(--status-answered);
  border-color: var(--status-answered);
  color: #ffffff;
}

.tile.flagged {
  background: var(--status-flagged);
  border-color: var(--status-flagged);
  color: #ffffff;
}

.tile.current {
  border: 2px solid var(--text);
  color: var(--text);
  background: var(--surface);
}

.sheet-legend {
  display: flex;
  gap: 16px;
  padding: 6px 18px 14px;
  font-size: 0.68rem;
  color: var(--text-muted);
}

.sheet-legend span {
  display: inline-flex;
  align-items: center;
  gap: 6px;
}

.sheet-legend i {
  display: inline-block;
  width: 8px;
  height: 8px;
  border-radius: 2px;
}
.lg-ans { background: var(--status-answered); }
.lg-flg { background: var(--status-flagged); }
.lg-emp { background: var(--bg); border: 1px solid var(--border); }

/* SCROLL TICKER */
.ticker {
  position: relative;
  z-index: 1;
  border-top: 1px solid var(--border);
  border-bottom: 1px solid var(--border);
  background: color-mix(in srgb, var(--surface) 88%, transparent);
  backdrop-filter: blur(8px);
  overflow: hidden;
  padding: 14px 0;
}

.ticker-track {
  display: flex;
  width: max-content;
  white-space: nowrap;
  will-change: transform;
  font-size: 0.78rem;
  letter-spacing: 0.06em;
  color: var(--text-muted);
}

.ticker-chunk b {
  margin: 0 22px;
  color: var(--accent);
  font-weight: 600;
}

/* STICKY CHAPTER SPLIT */
.chapter-section {
  scroll-margin-top: 90px;
  display: grid;
  grid-template-columns: 0.8fr 1.2fr;
  gap: 64px;
  padding-top: 96px;
  padding-bottom: 96px;
  align-items: start;
}

.chapter-sticky {
  position: sticky;
  top: 108px;
}

.chapter-index {
  font-size: 0.78rem;
  color: var(--text-muted);
}

.chapter-big {
  margin: 8px 0 4px;
  font-size: clamp(3rem, 6vw, 5rem);
  font-weight: 800;
  letter-spacing: -0.04em;
  line-height: 0.95;
  color: var(--text);
}

.chapter-sub {
  margin: 0;
  font-size: 1rem;
  color: var(--text-muted);
}

.chapter-nav {
  display: flex;
  gap: 16px;
  margin-top: 28px;
}

.chapter-nav button {
  padding: 6px 0;
  border: none;
  border-bottom: 2px solid transparent;
  background: transparent;
  font-size: 0.82rem;
  font-weight: 600;
  color: var(--text-muted);
  transition: color 150ms ease, border-color 150ms ease;
}

.chapter-nav button.active {
  color: var(--text);
  border-bottom-color: var(--accent);
}

.chapter-meter {
  margin-top: 28px;
  max-width: 280px;
}

.meter-row {
  display: flex;
  justify-content: space-between;
  font-size: 0.74rem;
  color: var(--text-muted);
  margin-bottom: 8px;
}

.meter-track {
  height: 4px;
  background: var(--border);
  overflow: hidden;
}

.meter-fill {
  height: 100%;
  background: var(--accent);
  transition: width 360ms cubic-bezier(0.22, 1, 0.36, 1);
}

.chapter-list {
  display: flex;
  flex-direction: column;
}

.chapter-item {
  padding: 40px 0;
  border-top: 1px solid var(--border);
}

.chapter-item:last-child {
  border-bottom: 1px solid var(--border);
}

.chapter-head {
  display: flex;
  justify-content: space-between;
  font-size: 0.78rem;
  color: var(--accent);
  font-weight: 600;
  margin-bottom: 12px;
}

.chapter-item h3 {
  margin: 0;
  font-size: clamp(1.4rem, 2.6vw, 1.9rem);
  letter-spacing: -0.025em;
  line-height: 1.2;
}

.chapter-lead {
  margin: 12px 0 24px;
  max-width: 560px;
  font-size: 0.98rem;
  line-height: 1.65;
  color: var(--text-muted);
}

.chapter-meta {
  display: grid;
  grid-template-columns: 1.3fr 0.7fr;
  gap: 24px;
}

.meta-k {
  display: block;
  font-size: 0.68rem;
  letter-spacing: 0.08em;
  color: var(--text-muted);
  margin-bottom: 4px;
}

.meta-v {
  font-size: 0.87rem;
  color: var(--text);
  line-height: 1.5;
}

/* PASSING GRADE LEDGER */
.ledger-band {
  position: relative;
  z-index: 1;
  scroll-margin-top: 84px;
  border-top: 1px solid var(--accent-border);
  border-bottom: 1px solid var(--accent-border);
  background: color-mix(in srgb, var(--surface) 88%, transparent);
  backdrop-filter: blur(10px);
  padding: 84px 0;
}

.ledger-grid {
  display: grid;
  grid-template-columns: 0.9fr 1.1fr;
  gap: 64px;
  align-items: center;
}

.ledger-label {
  font-size: 0.74rem;
  letter-spacing: 0.08em;
  color: var(--text-muted);
}

.score-figure {
  margin-top: 8px;
  font-size: clamp(4rem, 8vw, 6.2rem);
  font-weight: 800;
  letter-spacing: -0.05em;
  line-height: 0.95;
}

.score-figure.ok,
.score-verdict.ok,
.rail-head .ok {
  color: var(--status-correct);
}

.score-figure.low,
.score-verdict.low,
.rail-head .low {
  color: var(--status-danger);
}

.score-verdict {
  margin: 12px 0 0;
  font-size: 1rem;
  font-weight: 600;
}

.score-note {
  margin: 10px 0 0;
  max-width: 360px;
  font-size: 0.9rem;
  color: var(--text-muted);
  line-height: 1.6;
}

.ledger-sliders {
  display: flex;
  flex-direction: column;
  gap: 36px;
}

.rail-head {
  display: flex;
  justify-content: space-between;
  align-items: baseline;
  margin-bottom: 10px;
  font-size: 0.92rem;
  font-weight: 600;
}

.rail-name {
  color: var(--text);
  letter-spacing: 0.04em;
}

.rail-head small {
  color: var(--text-muted);
  font-weight: 400;
}

.rail-wrap {
  position: relative;
  padding-bottom: 24px;
}

.rail-wrap input[type='range'] {
  width: 100%;
  accent-color: var(--primary);
  cursor: pointer;
}

.pg-mark {
  position: absolute;
  bottom: 0;
  transform: translateX(-50%);
  font-size: 0.68rem;
  color: var(--text-muted);
  white-space: nowrap;
}

.pg-mark::before {
  content: '';
  display: block;
  width: 1px;
  height: 8px;
  background: var(--text-muted);
  margin: 0 auto 2px;
}

/* PRINCIPLES LEDGER */
.principles-section {
  scroll-margin-top: 84px;
  padding-top: 96px;
  padding-bottom: 96px;
}

.principles-head {
  max-width: 620px;
  margin-bottom: 48px;
}

.principles-head h2 {
  margin: 0;
  font-size: clamp(1.75rem, 3.2vw, 2.5rem);
  line-height: 1.15;
  letter-spacing: -0.03em;
}

.principles-head p {
  margin: 12px 0 0;
  color: var(--text-muted);
  font-size: 0.98rem;
}

.principles-rows {
  border-top: 1px solid var(--border);
}

.p-row {
  display: grid;
  grid-template-columns: 56px 240px 1fr;
  gap: 24px;
  align-items: baseline;
  padding: 24px 0;
  border-bottom: 1px solid var(--border);
}

.p-idx {
  font-size: 0.78rem;
  color: var(--text-muted);
}

.p-row h3 {
  margin: 0;
  font-size: 1.05rem;
  font-weight: 700;
  letter-spacing: -0.01em;
}

.p-row p {
  margin: 0;
  font-size: 0.94rem;
  line-height: 1.6;
  color: var(--text-muted);
  max-width: 560px;
}

/* CLOSING */
.closing {
  border-top: 1px solid var(--border);
  padding: 88px 0;
}

.closing-inner {
  display: flex;
  flex-wrap: wrap;
  align-items: flex-end;
  justify-content: space-between;
  gap: 28px;
}

.closing-title {
  margin: 0;
  max-width: 520px;
  font-size: clamp(1.9rem, 4vw, 3rem);
  line-height: 1.08;
  letter-spacing: -0.035em;
  font-weight: 800;
}

.closing-actions {
  display: flex;
  flex-wrap: wrap;
  gap: 12px;
}

/* FOOTER */
.foot {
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
  gap: 12px;
  font-size: 0.76rem;
  color: var(--text-muted);
}

.foot-brand {
  display: inline-flex;
  align-items: center;
  gap: 7px;
  color: var(--text);
}

.foot-links {
  display: flex;
  gap: 18px;
}

.foot-links a {
  color: var(--text-muted);
  text-decoration: none;
}

.foot-links a:hover {
  color: var(--text);
}

/* RESPONSIVE */
@media (max-width: 960px) {
  .hero {
    grid-template-columns: 1fr;
    padding-top: 40px;
    padding-bottom: 52px;
    gap: 40px;
  }

  .chapter-section {
    grid-template-columns: 1fr;
    gap: 32px;
    padding-top: 64px;
    padding-bottom: 64px;
  }

  .chapter-sticky {
    position: static;
  }

  .ledger-grid {
    grid-template-columns: 1fr;
    gap: 40px;
  }

  .p-row {
    grid-template-columns: 40px 1fr;
    gap: 8px 16px;
  }

  .p-row p {
    grid-column: 2;
  }
}

@media (max-width: 600px) {
  .wrap {
    padding: 0 18px;
  }

  .sheet-grid {
    grid-template-columns: repeat(5, minmax(0, 1fr));
  }

  .chapter-meta {
    grid-template-columns: 1fr;
    gap: 14px;
  }

  .hero-spec {
    gap: 24px;
  }

  .ledger-band,
  .principles-section,
  .closing {
    padding-top: 60px;
    padding-bottom: 60px;
  }
}
</style>
