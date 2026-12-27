<script setup lang="ts">
import { onBeforeUnmount, onMounted } from 'vue'
import { RouterLink } from 'vue-router'
import { ArrowLeft, ExternalLink, Lock, ShieldCheck } from '@lucide/vue'
import { APP_NAME } from '../../lib/brand'
import BrandMark from '../../components/BrandMark.vue'

const SITE_URL = 'https://karsa.muhputra.com'
const LAST_UPDATED = '27 Desember 2026'

const SECTIONS = [
  { id: 'ringkasan', label: 'Ringkasan' },
  { id: 'data-dikumpulkan', label: 'Data yang Dikumpulkan' },
  { id: 'penggunaan-data', label: 'Penggunaan Data' },
  { id: 'login-google', label: 'Kebijakan Login Google' },
  { id: 'cookie', label: 'Cookie & Penyimpanan Browser' },
  { id: 'keamanan-retensi', label: 'Keamanan & Retensi Data' },
  { id: 'pihak-ketiga', label: 'Berbagi Data' },
  { id: 'hak-pengguna', label: 'Hak Pengguna' },
  { id: 'kontak', label: 'Perubahan & Kontak' },
] as const

let previousTitle = ''

onMounted(() => {
  previousTitle = document.title
  document.title = `Kebijakan Privasi — ${APP_NAME}`
})

onBeforeUnmount(() => {
  if (previousTitle) {
    document.title = previousTitle
  }
})
</script>

<template>
  <div class="privacy-page">
    <div class="privacy-ambient" aria-hidden="true">
      <div class="privacy-grid"></div>
    </div>

    <div class="privacy-wrap">
      <header class="privacy-header">
        <RouterLink to="/" class="back-home">
          <ArrowLeft :size="15" :stroke-width="2" aria-hidden="true" />
          <span>Kembali ke Beranda</span>
        </RouterLink>

        <div class="header-meta mono tabular-nums">
          <span class="meta-badge">
            <ShieldCheck :size="14" :stroke-width="2" aria-hidden="true" />
            <span>Dokumen Resmi</span>
          </span>
          <span class="meta-date">Diperbarui: {{ LAST_UPDATED }}</span>
        </div>

        <h1 class="privacy-title">Kebijakan Privasi</h1>
        <p class="privacy-lead">
          Kebijakan ini menjelaskan bagaimana <strong>{{ APP_NAME }}</strong> ({{ SITE_URL }})
          mengumpulkan, menggunakan, menyimpan, dan melindungi informasi Anda saat menggunakan
          layanan latihan dan simulasi CAT SKD CPNS, termasuk ketika Anda masuk menggunakan akun Google.
        </p>
      </header>

      <div class="privacy-layout">
        <aside class="privacy-toc" aria-label="Daftar isi kebijakan privasi">
          <span class="toc-label mono">Daftar Isi</span>
          <nav class="toc-nav">
            <a v-for="(sec, idx) in SECTIONS" :key="sec.id" :href="`#${sec.id}`" class="toc-link">
              <span class="toc-num mono tabular-nums">{{ String(idx + 1).padStart(2, '0') }}</span>
              <span>{{ sec.label }}</span>
            </a>
          </nav>
        </aside>

        <article class="privacy-body">
          <section id="ringkasan" class="policy-section">
            <h2><span class="sec-num mono tabular-nums">01</span>Ringkasan</h2>
            <p>
              <strong>{{ APP_NAME }}</strong> adalah aplikasi web gratis untuk membantu peserta
              berlatih menghadapi seleksi CAT SKD CPNS (TWK, TIU, dan TKP). Kami hanya mengumpulkan
              data yang benar-benar dibutuhkan agar akun Anda berjalan aman, progres latihan tersimpan
              dengan rapi, dan hasil tryout dapat dievaluasi dengan akurat.
            </p>
            <div class="highlight-note">
              <Lock :size="16" :stroke-width="2" class="highlight-icon" aria-hidden="true" />
              <p>
                Kami tidak menjual, menyewakan, atau menggunakan data pribadi maupun informasi akun
                Google Anda untuk tujuan periklanan atau pemasaran pihak ketiga.
              </p>
            </div>
          </section>

          <section id="data-dikumpulkan" class="policy-section">
            <h2><span class="sec-num mono tabular-nums">02</span>Data yang Dikumpulkan</h2>
            <p>Saat Anda menggunakan layanan {{ APP_NAME }}, kami dapat memproses jenis data berikut:</p>

            <h3>A. Informasi Akun &amp; Login Google</h3>
            <p>
              Jika Anda memilih masuk atau mendaftar melalui <strong>Google OAuth 2.0</strong>,
              kami hanya meminta izin akses dasar (<code>openid</code>, <code>email</code>, dan
              <code>profile</code>) yang mencakup:
            </p>
            <ul>
              <li>ID unik akun Google (<code>sub</code>) untuk mengenali akun Anda secara aman.</li>
              <li>Alamat email dan status verifikasi email (<code>email</code>, <code>email_verified</code>).</li>
              <li>Nama tampilan (<code>name</code>) sebagai identitas profil dan papan skor.</li>
              <li>URL foto profil (<code>picture</code>, apabila tersedia pada akun Google Anda).</li>
            </ul>
            <p>
              Apabila Anda mendaftar menggunakan email dan kata sandi, kami menyimpan nama tampilan,
              alamat email, dan kata sandi dalam bentuk <em>hash</em> kriptografis (<code>bcrypt</code>)—kata
              sandi asli tidak pernah disimpan.
            </p>

            <h3>B. Aktivitas Latihan &amp; Kontribusi</h3>
            <ul>
              <li>Riwayat sesi tryout dan latihan, jawaban yang dipilih, serta tanda ragu-ragu.</li>
              <li>Skor TWK, TIU, TKP, total nilai, status kelulusan ambang batas, dan durasi pengerjaan.</li>
              <li>Status penyelesaian panduan awal penggunaan aplikasi.</li>
              <li>Soal atau paket soal yang Anda buat maupun kontribusikan ke dalam platform.</li>
            </ul>

            <h3>C. Log Teknis &amp; Keamanan</h3>
            <p>
              Untuk menjaga keandalan sistem dan mencegah penyalahgunaan (seperti pembatasan laju
              permintaan/<em>rate limiting</em>), server mencatat metadata teknis permintaan API:
              alamat IP, metode dan jalur endpoint, kode status HTTP, durasi respons, informasi
              peramban (<em>user agent</em>), serta ID pengguna apabila Anda sedang masuk.
            </p>
          </section>

          <section id="penggunaan-data" class="policy-section">
            <h2><span class="sec-num mono tabular-nums">03</span>Penggunaan Data</h2>
            <p>Informasi yang dikumpulkan digunakan semata-mata untuk keperluan berikut:</p>
            <ul>
              <li>Mengautentikasi identitas Anda dan mengelola sesi masuk yang aman.</li>
              <li>Menyimpan jawaban secara otomatis saat simulasi ujian berlangsung agar progres tidak hilang.</li>
              <li>Menghitung skor, memeriksa ambang batas, dan menampilkan pembahasan setelah sesi selesai.</li>
              <li>Menampilkan nama tampilan serta skor terbaik pada papan peringkat publik <strong>Adu Skor</strong>.</li>
              <li>Melindungi layanan dari penyalahgunaan, gangguan teknis, serta memantau kinerja sistem.</li>
            </ul>
          </section>

          <section id="login-google" class="policy-section">
            <h2><span class="sec-num mono tabular-nums">04</span>Kebijakan Login Google (Limited Use)</h2>
            <p>
              Penggunaan dan pemindahan informasi yang diterima dari Google API oleh
              <strong>{{ APP_NAME }}</strong> ke aplikasi lain mematuhi
              <a
                href="https://developers.google.com/terms/api-services-user-data-policy"
                target="_blank"
                rel="noopener noreferrer"
                class="ext-link"
              >
                Google API Services User Data Policy
                <ExternalLink :size="13" aria-hidden="true" />
              </a>, termasuk persyaratan <strong>Limited Use</strong>.
            </p>
            <ul>
              <li>Kami <strong>tidak</strong> meminta akses ke Gmail, Google Drive, Google Kontak, Kalender, maupun layanan Google lainnya.</li>
              <li>Kami <strong>tidak</strong> menyimpan <em>access token</em> maupun <em>refresh token</em> Google setelah proses verifikasi login selesai.</li>
              <li>Data profil Google hanya digunakan untuk menyediakan fitur akun di {{ APP_NAME }}, bukan untuk iklan bertarget, pemrofilan komersial, atau dijual kepada pihak ketiga.</li>
              <li>Proses login Google dilengkapi perlindungan keamanan standar berupa <code>state</code> (anti-CSRF) dan <code>PKCE (S256)</code>.</li>
            </ul>
          </section>

          <section id="cookie" class="policy-section">
            <h2><span class="sec-num mono tabular-nums">05</span>Cookie &amp; Penyimpanan Browser</h2>
            <p>Kami menggunakan cookie fungsional dan penyimpanan lokal browser (<code>localStorage</code>) tanpa cookie pelacak iklan:</p>
            <ul>
              <li>
                <strong>Cookie sesi login (<code>HttpOnly</code>):</strong> menjaga status login Anda
                dengan aman (token asli tidak disimpan di database, hanya nilai <em>hash</em> SHA-256).
                Secara bawaan sesi berlaku hingga <strong>7 hari</strong> atau sampai Anda keluar.
              </li>
              <li>
                <strong>Cookie verifikasi Google sementara:</strong> cookie jangka pendek (maksimal
                5 menit) khusus selama proses autentikasi Google berlangsung, lalu langsung dihapus.
              </li>
              <li>
                <strong>Penyimpanan lokal (<code>localStorage</code>):</strong> menyimpan preferensi
                tampilan seperti tema terang/gelap, kondisi sidebar, serta cache ringan profil pengguna
                selama 5 menit agar navigasi lebih cepat.
              </li>
            </ul>
          </section>

          <section id="keamanan-retensi" class="policy-section">
            <h2><span class="sec-num mono tabular-nums">06</span>Keamanan &amp; Retensi Data</h2>
            <p>
              Kami menerapkan langkah pengamanan teknis yang wajar untuk melindungi data Anda, termasuk
              komunikasi terenkripsi (HTTPS), penyimpanan sandi dengan <code>bcrypt</code>, token sesi
              ter-<em>hash</em> SHA-256, kueri database berparameter, serta pemisahan hak akses antar
              pengguna dan pengelola.
            </p>
            <ul>
              <li><strong>Data akun &amp; riwayat latihan:</strong> disimpan selama akun Anda aktif atau hingga Anda meminta penghapusan.</li>
              <li><strong>Log trafik &amp; keamanan API:</strong> dihapus secara otomatis setelah <strong>30 hari</strong>.</li>
            </ul>
          </section>

          <section id="pihak-ketiga" class="policy-section">
            <h2><span class="sec-num mono tabular-nums">07</span>Berbagi Data dengan Pihak Ketiga</h2>
            <p>
              Kami tidak menjual atau membagikan data pribadi Anda kepada pihak ketiga untuk kepentingan
              komersial. Data hanya dapat diproses oleh penyedia infrastruktur yang diperlukan untuk
              menjalankan layanan (misalnya autentikasi Google saat Anda memilih login Google dan layanan
              hosting server/database), atau apabila diwajibkan oleh ketentuan hukum yang berlaku.
            </p>
            <p>
              Perlu diperhatikan bahwa <strong>nama tampilan</strong>, <strong>skor terbaik</strong>,
              dan <strong>durasi pengerjaan</strong> dari sesi yang memenuhi syarat dapat terlihat
              oleh pengguna lain pada halaman publik <strong>Adu Skor</strong>. Kami menyarankan Anda
              tidak menggunakan informasi pribadi sensitif sebagai nama tampilan.
            </p>
          </section>

          <section id="hak-pengguna" class="policy-section">
            <h2><span class="sec-num mono tabular-nums">08</span>Hak Pengguna &amp; Penghapusan Data</h2>
            <p>Anda memiliki kendali atas data pribadi Anda dan dapat:</p>
            <ul>
              <li>
                Mencabut izin akses <strong>{{ APP_NAME }}</strong> dari akun Google kapan saja melalui
                halaman keamanan akun Google:
                <a
                  href="https://myaccount.google.com/permissions"
                  target="_blank"
                  rel="noopener noreferrer"
                  class="ext-link"
                >
                  myaccount.google.com/permissions
                  <ExternalLink :size="13" aria-hidden="true" />
                </a>.
              </li>
              <li>Keluar dari sesi aktif kapan saja melalui tombol <strong>Keluar</strong> di aplikasi.</li>
              <li>Mengajukan permintaan pembaruan atau penghapusan akun beserta data latihan terkait kepada pengelola {{ APP_NAME }}.</li>
            </ul>
          </section>

          <section id="kontak" class="policy-section">
            <h2><span class="sec-num mono tabular-nums">09</span>Perubahan Kebijakan &amp; Kontak</h2>
            <p>
              Kebijakan Privasi ini dapat diperbarui sewaktu-waktu seiring pengembangan fitur atau
              penyesuaian regulasi. Setiap pembaruan akan ditampilkan pada halaman ini beserta tanggal
              revisi terbaru di bagian atas dokumen.
            </p>
            <p>
              Untuk pertanyaan, masukan, atau permintaan terkait privasi dan penghapusan data di
              <strong>{{ APP_NAME }}</strong>, silakan hubungi pengelola melalui kanal kontak resmi
              yang tercantum pada halaman persetujuan Google OAuth atau domain utama
              <a :href="SITE_URL" class="ext-link">
                {{ SITE_URL }}
                <ExternalLink :size="13" aria-hidden="true" />
              </a>.
            </p>
          </section>
        </article>
      </div>
    </div>

    <footer class="privacy-foot">
      <div class="privacy-foot-inner mono">
        <strong class="foot-brand"><BrandMark :size="20" /><span>{{ APP_NAME }}</span></strong>
        <span>Simulasi CAT SKD CPNS Gratis · TWK / TIU / TKP</span>
        <div class="foot-links">
          <RouterLink to="/">Beranda</RouterLink>
          <RouterLink to="/leaderboard">Adu Skor</RouterLink>
          <RouterLink to="/login">Masuk</RouterLink>
        </div>
      </div>
    </footer>
  </div>
</template>

<style scoped>
.privacy-page {
  position: relative;
  min-height: calc(100vh - 56px);
  display: flex;
  flex-direction: column;
}

.privacy-ambient {
  position: fixed;
  inset: 0;
  z-index: 0;
  pointer-events: none;
  overflow: hidden;
}

.privacy-grid {
  position: absolute;
  inset: 0;
  background-image:
    linear-gradient(to right, var(--grid-line) 1px, transparent 1px),
    linear-gradient(to bottom, var(--grid-line) 1px, transparent 1px);
  background-size: 64px 64px;
  mask-image: radial-gradient(ellipse 75% 50% at 50% 0%, #000 20%, transparent 100%);
  -webkit-mask-image: radial-gradient(ellipse 75% 50% at 50% 0%, #000 20%, transparent 100%);
}

.mono {
  font-family: var(--font-mono);
}

.privacy-wrap {
  position: relative;
  z-index: 1;
  flex: 1;
  width: 100%;
  max-width: 1040px;
  margin: 0 auto;
  padding: 40px 0 80px;
}

.privacy-header {
  max-width: 720px;
  padding-bottom: 32px;
  border-bottom: 1px solid var(--border);
}

.back-home {
  display: inline-flex;
  align-items: center;
  gap: 7px;
  min-height: 36px;
  margin-bottom: 20px;
  font-size: 0.84rem;
  font-weight: 600;
  color: var(--text-muted);
  text-decoration: none;
  transition: color 150ms ease;
}

.back-home:hover {
  color: var(--text);
}

.header-meta {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 12px;
  margin-bottom: 14px;
  font-size: 0.74rem;
  color: var(--text-muted);
}

.meta-badge {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  padding: 4px 10px;
  border-radius: var(--radius-pill);
  background: var(--accent-soft);
  border: 1px solid var(--accent-border);
  color: var(--accent-light);
  font-weight: 600;
}

.privacy-title {
  margin: 0;
  font-size: clamp(2rem, 4.5vw, 2.85rem);
  line-height: 1.08;
  letter-spacing: -0.035em;
  font-weight: 800;
  color: var(--text);
}

.privacy-lead {
  margin: 16px 0 0;
  font-size: 1rem;
  line-height: 1.68;
  color: var(--text-secondary);
}

.privacy-layout {
  display: grid;
  grid-template-columns: 220px minmax(0, 1fr);
  gap: 56px;
  padding-top: 36px;
  align-items: start;
}

.privacy-toc {
  position: sticky;
  top: 84px;
}

.toc-label {
  display: block;
  margin-bottom: 12px;
  font-size: 0.72rem;
  font-weight: 600;
  text-transform: uppercase;
  letter-spacing: 0.08em;
  color: var(--text-subtle);
}

.toc-nav {
  display: flex;
  flex-direction: column;
  gap: 2px;
  border-left: 1px solid var(--border);
  padding-left: 12px;
}

.toc-link {
  display: flex;
  align-items: baseline;
  gap: 8px;
  padding: 6px 0;
  font-size: 0.83rem;
  line-height: 1.4;
  color: var(--text-muted);
  text-decoration: none;
  transition: color 150ms ease;
}

.toc-link:hover {
  color: var(--text);
}

.toc-num {
  font-size: 0.7rem;
  color: var(--text-subtle);
  flex-shrink: 0;
}

.privacy-body {
  max-width: 72ch;
}

.policy-section {
  scroll-margin-top: 84px;
  padding: 28px 0;
  border-bottom: 1px solid var(--border-subtle);
}

.policy-section:first-child {
  padding-top: 0;
}

.policy-section:last-child {
  border-bottom: none;
}

.policy-section h2 {
  display: flex;
  align-items: baseline;
  gap: 12px;
  margin: 0 0 14px;
  font-size: 1.28rem;
  font-weight: 700;
  line-height: 1.3;
  letter-spacing: -0.02em;
  color: var(--text);
}

.sec-num {
  font-size: 0.78rem;
  font-weight: 600;
  color: var(--accent);
}

.policy-section h3 {
  margin: 22px 0 8px;
  font-size: 0.96rem;
  font-weight: 700;
  color: var(--text);
}

.policy-section p {
  margin: 0 0 12px;
  font-size: 0.95rem;
  line-height: 1.72;
  color: var(--text-secondary);
}

.policy-section p:last-child {
  margin-bottom: 0;
}

.policy-section ul {
  margin: 8px 0 14px;
  padding-left: 20px;
  display: flex;
  flex-direction: column;
  gap: 8px;
}

.policy-section li {
  font-size: 0.94rem;
  line-height: 1.68;
  color: var(--text-secondary);
}

.policy-section code {
  font-family: var(--font-mono);
  font-size: 0.84em;
  padding: 1px 5px;
  border-radius: 5px;
  background: var(--surface-muted);
  border: 1px solid var(--border-subtle);
  color: var(--text);
}

.highlight-note {
  display: flex;
  align-items: flex-start;
  gap: 12px;
  margin-top: 16px;
  padding: 14px 16px;
  border-radius: var(--radius-md);
  background: var(--accent-soft);
  border: 1px solid var(--accent-border);
}

.highlight-icon {
  flex-shrink: 0;
  margin-top: 3px;
  color: var(--accent);
}

.highlight-note p {
  margin: 0;
  font-size: 0.9rem;
  line-height: 1.6;
  color: var(--text);
}

.ext-link {
  display: inline-flex;
  align-items: center;
  gap: 4px;
  color: var(--accent);
  font-weight: 600;
  text-decoration: underline;
  text-decoration-color: color-mix(in srgb, var(--accent) 45%, transparent);
  text-underline-offset: 3px;
  transition: color 150ms ease, text-decoration-color 150ms ease;
}

.ext-link:hover {
  color: var(--accent-hover);
  text-decoration-color: currentColor;
}

.privacy-foot {
  position: relative;
  z-index: 1;
  margin-top: auto;
  border-top: 1px solid var(--border);
  background: transparent;
  padding: 22px 0 28px;
}

.privacy-foot-inner {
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

@media (max-width: 860px) {
  .privacy-layout {
    grid-template-columns: 1fr;
    gap: 24px;
    padding-top: 24px;
  }

  .privacy-toc {
    position: static;
    padding-bottom: 20px;
    border-bottom: 1px solid var(--border-subtle);
  }

  .toc-nav {
    display: grid;
    grid-template-columns: repeat(2, minmax(0, 1fr));
    gap: 2px 16px;
    border-left: none;
    padding-left: 0;
  }

  .privacy-wrap {
    padding-top: 28px;
    padding-bottom: 56px;
  }
}

@media (max-width: 520px) {
  .toc-nav {
    grid-template-columns: 1fr;
  }

  .policy-section h2 {
    font-size: 1.16rem;
  }
}
</style>
