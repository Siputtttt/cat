export type TourModuleId =
  | 'beranda'
  | 'latihan'
  | 'leaderboard'
  | 'soal'
  | 'bank-soal'
  | 'admin-overview'
  | 'admin-monitoring'
  | 'admin-users'
  | 'admin-soal'
  | 'admin-bank-soal'
  | 'admin-settings'

export type TourMode = 'user' | 'admin'

export interface TourModuleMeta {
  id: TourModuleId
  name: string
  shortDesc: string
  route: string
  mode: TourMode
}

export interface TourStep {
  id: string
  moduleId: TourModuleId
  moduleName: string
  route: string
  mode: TourMode
  selector?: string
  badge: string
  title: string
  description: string
  howToFill?: string[]
  tip?: string
}

export const USER_TOUR_MODULES: TourModuleMeta[] = [
  {
    id: 'beranda',
    name: 'Beranda',
    shortDesc: 'Statistik skor, progres Passing Grade & latihan cepat',
    route: '/dashboard',
    mode: 'user',
  },
  {
    id: 'latihan',
    name: 'Tryout & Latihan',
    shortDesc: 'Cara ikut Tryout SKD, Latihan Subtes, Bank Soal & Riwayat',
    route: '/dashboard/latihan',
    mode: 'user',
  },
  {
    id: 'leaderboard',
    name: 'Adu Skor',
    shortDesc: 'Cara cek & bandingkan peringkat di papan skor',
    route: '/dashboard/leaderboard',
    mode: 'user',
  },
  {
    id: 'soal',
    name: 'Soal',
    shortDesc: 'Cara membuat & mengisi form butir soal satuan',
    route: '/dashboard/soal',
    mode: 'user',
  },
  {
    id: 'bank-soal',
    name: 'Bank Soal',
    shortDesc: 'Cara merakit & mengisi paket tryout utuh',
    route: '/dashboard/bank-soal',
    mode: 'user',
  },
]

export const ADMIN_TOUR_MODULES: TourModuleMeta[] = [
  {
    id: 'admin-overview',
    name: 'Ringkasan Admin',
    shortDesc: 'Pantau metrik platform, grafik trafik & keamanan',
    route: '/admin',
    mode: 'admin',
  },
  {
    id: 'admin-monitoring',
    name: 'Aktivitas Pengguna',
    shortDesc: 'Pantau trafik user aktif, IP & log peringatan',
    route: '/admin/monitoring',
    mode: 'admin',
  },
  {
    id: 'admin-users',
    name: 'Kelola Pengguna',
    shortDesc: 'Cara tambah akun, ubah role & kelola pengguna',
    route: '/admin/users',
    mode: 'admin',
  },
  {
    id: 'admin-soal',
    name: 'Soal (Moderasi)',
    shortDesc: 'Cara review, setujui & beri catatan revisi soal',
    route: '/admin/soal',
    mode: 'admin',
  },
  {
    id: 'admin-bank-soal',
    name: 'Bank Soal (Moderasi)',
    shortDesc: 'Cara kurasi paket tryout & pantau kuota soal',
    route: '/admin/questions',
    mode: 'admin',
  },
  {
    id: 'admin-settings',
    name: 'Pengaturan SKD',
    shortDesc: 'Cara atur durasi, Passing Grade & Paket TO Aktif',
    route: '/admin/settings',
    mode: 'admin',
  },
]

export const ALL_TOUR_MODULES: TourModuleMeta[] = [...USER_TOUR_MODULES, ...ADMIN_TOUR_MODULES]

export const USER_TOUR_STEPS: TourStep[] = [
  // 1. BERANDA
  {
    id: 'beranda-actions',
    moduleId: 'beranda',
    moduleName: 'Beranda',
    route: '/dashboard',
    mode: 'user',
    selector: '[data-tour="dash-hero-actions"]',
    badge: 'Modul 1 · Beranda',
    title: 'Beranda & Pintasan Mulai Cepat',
    description:
      'Beranda adalah halaman ringkasan progres belajarmu setiap kali masuk aplikasi. Dari sini kamu bisa langsung memulai simulasi tanpa perlu mencari menu lagi.',
    howToFill: [
      'Klik "Mulai Tryout SKD" untuk langsung masuk ujian lengkap (atau "Lanjutkan Sesi" jika ada ujian yang masih berjalan).',
      'Klik "Semua Latihan" bila ingin memilih latihan per subtes atau paket bank soal tertentu.',
    ],
  },
  {
    id: 'beranda-kpis',
    moduleId: 'beranda',
    moduleName: 'Beranda',
    route: '/dashboard',
    mode: 'user',
    selector: '[data-tour="dash-kpis"]',
    badge: 'Modul 1 · Beranda',
    title: '4 Angka Utama Progres Belajarmu',
    description:
      'Kartu ini merangkum pencapaianmu secara otomatis setiap kali sesi ujian selesai dinilai oleh server.',
    howToFill: [
      'Total Sesi: jumlah seluruh latihan dan tryout yang pernah kamu kerjakan.',
      'Skor Terbaik SKD: nilai tertinggi dari total maksimal 550 poin.',
      'Lulus Passing Grade & Peringkat: berapa kali kamu lulus ambang batas dan posisimu di papan Adu Skor.',
    ],
  },
  {
    id: 'beranda-pg',
    moduleId: 'beranda',
    moduleName: 'Beranda',
    route: '/dashboard',
    mode: 'user',
    selector: '[data-tour="dash-pg"]',
    badge: 'Modul 1 · Beranda',
    title: 'Target Passing Grade (TWK, TIU, TKP)',
    description:
      'Grafik ini membandingkan rekor terbaikmu di tiap subtes terhadap garis batas kelulusan (Passing Grade / PG) CPNS.',
    howToFill: [
      'TWK (Wawasan Kebangsaan): benar +5, salah/kosong 0 (PG standar 65).',
      'TIU (Intelegensia Umum): benar +5, salah/kosong 0 (PG standar 80).',
      'TKP (Karakteristik Pribadi): semua opsi A–E bernilai 1–5, kosong 0 (PG standar 166).',
    ],
    tip: 'Kamu dinyatakan Lulus PG hanya jika KETIGA subtes sama-sama memenuhi atau melebihi batas minimalnya.',
  },
  {
    id: 'beranda-quick',
    moduleId: 'beranda',
    moduleName: 'Beranda',
    route: '/dashboard',
    mode: 'user',
    selector: '[data-tour="dash-quick"]',
    badge: 'Modul 1 · Beranda',
    title: 'Latihan Cepat & Aktivitas Terbaru',
    description:
      'Punya waktu singkat 15 menit? Kamu bisa langsung mengasah satu subtes dari panel Latihan Cepat.',
    howToFill: [
      'Klik tombol TWK, TIU, atau TKP di sini untuk langsung mengerjakan 10 soal acak selama 15 menit.',
      'Di sebelah kiri (Aktivitas Terbaru), klik sesi mana saja untuk melanjutkan ujian aktif atau membuka pembahasan.',
    ],
  },

  // 2. TRYOUT & LATIHAN
  {
    id: 'latihan-tabs',
    moduleId: 'latihan',
    moduleName: 'Tryout & Latihan',
    route: '/dashboard/latihan',
    mode: 'user',
    selector: '[data-tour="practice-tabs"]',
    badge: 'Modul 2 · Tryout & Latihan',
    title: 'Tab Latihan & Tryout vs Riwayat Sesi',
    description:
      'Halaman ini adalah pusat untuk memilih jenis ujian sekaligus melihat arsip seluruh hasil pengerjaanmu.',
    howToFill: [
      'Tab "Latihan & Tryout": pilih dan mulai Tryout SKD, Latihan per Subtes, atau Bank Soal Disetujui.',
      'Tab "Riwayat Sesi": lihat tabel nilai semua sesi, klik "Lanjutkan" jika masih berlangsung, atau "Pembahasan" untuk mengecek kunci & penjelasan soal.',
    ],
  },
  {
    id: 'latihan-tryout',
    moduleId: 'latihan',
    moduleName: 'Tryout & Latihan',
    route: '/dashboard/latihan',
    mode: 'user',
    selector: '[data-tour="practice-tryout"]',
    badge: 'Cara Ikut Tes · Tryout SKD',
    title: 'Tryout SKD Penuh & Cara Mengisi Tes CAT',
    description:
      'Simulasi lengkap gabungan TWK, TIU, dan TKP dengan timer server serta penilaian Passing Grade otomatis. Skor terbaiknya masuk ke papan Adu Skor.',
    howToFill: [
      'Klik "Mulai Tryout SKD" untuk masuk ruang ujian CAT.',
      'Pilih jawaban dengan klik opsi A–E atau tekan tombol keyboard A–E (otomatis tersimpan ke server).',
      'Jika ragu, klik "Ragu-ragu" (atau tekan F) agar nomor berubah kuning di panel Navigasi Soal.',
      'Pindah soal dengan tombol Sebelumnya/Berikutnya, panah ←/→, atau klik nomor di kanan.',
      'Klik "Selesai / Kumpulkan" jika sudah yakin — skor dan Pembahasan langsung terbuka!',
    ],
    tip: 'Aman walau halaman ter-refresh: jawaban tersimpan otomatis dan sisa waktu mengikuti jam server.',
  },
  {
    id: 'latihan-subtests',
    moduleId: 'latihan',
    moduleName: 'Tryout & Latihan',
    route: '/dashboard/latihan',
    mode: 'user',
    selector: '[data-tour="practice-subtests"]',
    badge: 'Cara Ikut Tes · Latihan Subtes',
    title: 'Latihan Fokus per Subtes (10 Soal · 15 Menit)',
    description:
      'Cocok untuk memperbaiki subtes yang nilainya masih di bawah Passing Grade tanpa harus langsung mengerjakan 110 soal.',
    howToFill: [
      'Klik TWK, TIU, atau TKP untuk langsung memulai 10 soal acak khusus subtes tersebut.',
      'Pada TWK & TIU, cari 1 jawaban paling tepat (+5). Pada TKP, jangan kosongkan soal karena setiap opsi bernilai 1–5.',
      'Setelah selesai, gunakan filter "Belum Maksimal", "Ragu-ragu", atau "Kosong" di halaman Pembahasan untuk evaluasi cepat.',
    ],
  },
  {
    id: 'latihan-bank',
    moduleId: 'latihan',
    moduleName: 'Tryout & Latihan',
    route: '/dashboard/latihan',
    mode: 'user',
    selector: '[data-tour="practice-bank"]',
    badge: 'Cara Ikut Tes · Bank Soal',
    title: 'Bank Soal Disetujui (Paket Tryout)',
    description:
      'Daftar paket tryout utuh buatan admin maupun kontributor yang sudah lolos kurasi. Setiap paket memiliki papan skornya sendiri.',
    howToFill: [
      'Periksa jumlah soal (TWK · TIU · TKP) dan durasi di tiap kartu paket.',
      'Klik tombol "Mulai" pada paket pilihanmu untuk memulai simulasi dengan set soal tersebut.',
      'Paket bertanda "TO Aktif" adalah paket resmi yang dipakai di Tryout SKD utama saat ini.',
    ],
  },

  // 3. ADU SKOR
  {
    id: 'leaderboard-tabs',
    moduleId: 'leaderboard',
    moduleName: 'Adu Skor',
    route: '/dashboard/leaderboard',
    mode: 'user',
    selector: '[data-tour="lb-tabs"]',
    badge: 'Modul 3 · Adu Skor',
    title: 'Pilih Kategori Papan Peringkat',
    description:
      'Modul Adu Skor menampilkan papan peringkat peserta secara transparan agar kamu bisa mengukur kesiapanmu dibanding peserta lain.',
    howToFill: [
      'Tab "Tryout SKD": bandingkan skor Tryout SKD penuh (bisa difilter TO Aktif, acak, atau semua).',
      'Tab "Latihan per Subtes": pilih tombol TWK, TIU, atau TKP untuk melihat skor tertinggi tiap subtes.',
      'Tab "Bank Soal": pilih paket tertentu dari dropdown untuk melihat peringkat khusus paket itu.',
    ],
  },
  {
    id: 'leaderboard-panel',
    moduleId: 'leaderboard',
    moduleName: 'Adu Skor',
    route: '/dashboard/leaderboard',
    mode: 'user',
    selector: '[data-tour="lb-panel"]',
    badge: 'Modul 3 · Adu Skor',
    title: 'Cara Membaca Urutan Peringkat',
    description:
      'Setiap peserta ditampilkan berdasarkan hasil terbaiknya sehingga kamu bisa mengulang tryout untuk memperbaiki peringkat.',
    howToFill: [
      'Urutan prioritas: (1) Status Lulus PG terlebih dahulu, (2) Total skor tertinggi, (3) Durasi pengerjaan paling cepat.',
      'Jika kamu sudah menyelesaikan sesi pada kategori ini, ringkasan peringkat terbaikmu muncul otomatis di atas tabel.',
    ],
  },

  // 4. SOAL (KONTRIBUSI)
  {
    id: 'soal-quota',
    moduleId: 'soal',
    moduleName: 'Soal',
    route: '/dashboard/soal',
    mode: 'user',
    selector: '[data-tour="soal-quota"]',
    badge: 'Modul 4 · Kontribusi Soal',
    title: 'Arti Modul "Soal" & Status Kuota',
    description:
      'Modul "Soal" adalah tempat menyumbang dan mengelola 1 butir pertanyaan satuan (berbeda dengan "Bank Soal" yang merangkai 1 paket utuh). Modul ini opsional jika kamu ingin ikut berkontribusi.',
    howToFill: [
      'Kartu kuota di atas menunjukkan berapa soal Aktif buatanmu per subtes (TWK, TIU, TKP) dibanding target SKD.',
      'Gunakan kotak pencarian & filter di bawahnya untuk menyaring soal berstatus Menunggu Cek, Aktif, atau Perlu Revisi.',
    ],
  },
  {
    id: 'soal-add',
    moduleId: 'soal',
    moduleName: 'Soal',
    route: '/dashboard/soal',
    mode: 'user',
    selector: '[data-tour="soal-add-btn"]',
    badge: 'Cara Mengisi Form · Soal',
    title: 'Cara Mengisi Form "Tambah Soal"',
    description:
      'Klik tombol "Tambah Soal" untuk membuka formulir pembuatan 1 butir soal baru. Ikuti urutan pengisian berikut agar langsung lolos review:',
    howToFill: [
      'Pilih Kategori Subtes (TWK, TIU, atau TKP) — klik ikon "i" jika lupa cakupan materinya.',
      'Isi Topik (bisa pilih dari saran topik) dan Tingkat Kesulitan (Mudah/Sedang/Sulit).',
      'Unggah Gambar Soal jika diperlukan (opsional, JPG/PNG/WebP maks. 2 MB), lalu tulis Pertanyaan dengan jelas.',
      'Isi 5 Pilihan Jawaban (A–E): untuk TWK/TIU tandai tepat 1 jawaban benar (+5); untuk TKP isi skor unik 1–5 di tiap opsi (atau klik tombol "Set 5–1").',
      'Tulis Pembahasan yang mudah dipahami, lalu simpan. Status awal otomatis "Menunggu Cek" hingga disetujui admin.',
    ],
    tip: 'Jika status menjadi "Perlu Revisi", baca catatan review dari admin, klik Edit, perbaiki, lalu simpan ulang.',
  },

  // 5. BANK SOAL (KONTRIBUSI)
  {
    id: 'bank-quota',
    moduleId: 'bank-soal',
    moduleName: 'Bank Soal',
    route: '/dashboard/bank-soal',
    mode: 'user',
    selector: '[data-tour="bank-quota"]',
    badge: 'Modul 5 · Bank Soal (Paket)',
    title: 'Arti Modul "Bank Soal" & Syarat Kuota',
    description:
      'Modul "Bank Soal" digunakan untuk merakit kumpulan soal yang sudah Aktif menjadi 1 paket tryout SKD utuh yang siap dikerjakan peserta lain.',
    howToFill: [
      'Periksa 3 kartu ketersediaan di atas: jumlah soal Aktif TWK, TIU, dan TKP harus memenuhi target kuota agar bisa membuat paket lengkap.',
      'Jika masih kurang, tambahkan soal baru terlebih dahulu di menu "Soal" dan tunggu statusnya menjadi Aktif.',
    ],
  },
  {
    id: 'bank-add',
    moduleId: 'bank-soal',
    moduleName: 'Bank Soal',
    route: '/dashboard/bank-soal',
    mode: 'user',
    selector: '[data-tour="bank-add-btn"]',
    badge: 'Cara Mengisi Form · Bank Soal',
    title: 'Cara Mengisi Form "Tambah Paket"',
    description:
      'Klik tombol "Tambah Paket" untuk menyusun satu paket tryout dari soal aktif yang tersedia:',
    howToFill: [
      'Isi Nama Paket (mis. "Tryout SKD Paket 1"), Durasi dalam menit (10–300, standar BKN 100), dan Deskripsi singkat (opsional).',
      'Pindah ke tab TWK, TIU, dan TKP lalu centang soal aktif yang diinginkan sesuai jumlah kuota tiap tab.',
      'Mau lebih cepat? Klik tombol "Pilih Otomatis" pada masing-masing tab agar sistem memilihkan soal secara acak.',
      'Klik Simpan — setelah disetujui admin (status Aktif), paketmu langsung muncul di menu Tryout & Latihan!',
    ],
  },
]

export const ADMIN_TOUR_STEPS: TourStep[] = [
  {
    id: 'admin-ov-controls',
    moduleId: 'admin-overview',
    moduleName: 'Ringkasan Admin',
    route: '/admin',
    mode: 'admin',
    selector: '[data-tour="admin-ov-controls"]',
    badge: 'Admin · Ringkasan',
    title: 'Filter Rentang Waktu & Muat Ulang',
    description:
      'Halaman Ringkasan Admin memantau statistik pengguna, trafik API, dan deteksi anomali keamanan secara real-time.',
    howToFill: [
      'Pilih rentang 1 Jam, 24 Jam, atau 7 Hari untuk melihat tren trafik sesuai jendela waktu yang dibutuhkan.',
      'Klik "Muat Ulang" kapan saja untuk menarik metrik terbaru dari server.',
    ],
  },
  {
    id: 'admin-ov-tabs',
    moduleId: 'admin-overview',
    moduleName: 'Ringkasan Admin',
    route: '/admin',
    mode: 'admin',
    selector: '[data-tour="admin-ov-tabs"]',
    badge: 'Admin · Ringkasan',
    title: '4 Tab Monitoring Trafik & Keamanan',
    description:
      'Gunakan keempat tab ini untuk mengecek kesehatan sistem secara terpisah tanpa menumpuk informasi.',
    howToFill: [
      'Ringkasan: total akun, soal, sesi aktif/selesai, dan grafik volume permintaan API.',
      'Trafik IP & User Teraktif: identifikasi IP berisiko spam/rate-limit dan pengguna dengan permintaan terbanyak.',
      'Peringatan: daftar kejadian login gagal, akses terlarang (403), atau error 5xx terbaru.',
    ],
  },
  {
    id: 'admin-act-toolbar',
    moduleId: 'admin-monitoring',
    moduleName: 'Aktivitas Pengguna',
    route: '/admin/monitoring',
    mode: 'admin',
    selector: '[data-tour="admin-act-toolbar"]',
    badge: 'Admin · Aktivitas',
    title: 'Cara Menelusuri Aktivitas & Log Keamanan',
    description:
      'Halaman ini menyajikan pencarian detail per akun pengguna, IP, maupun log peringatan keamanan.',
    howToFill: [
      'Pilih tab "Pengguna Aktif", "Log Peringatan", atau "Aktivitas IP".',
      'Ketik nama, email, IP, atau path endpoint di kotak pencarian, lalu saring berdasarkan Role bila perlu.',
    ],
  },
  {
    id: 'admin-users-add',
    moduleId: 'admin-users',
    moduleName: 'Kelola Pengguna',
    route: '/admin/users',
    mode: 'admin',
    selector: '[data-tour="admin-users-add"]',
    badge: 'Admin · Kelola Pengguna',
    title: 'Cara Menambah & Mengatur Akun Pengguna',
    description:
      'Kelola seluruh akun terdaftar langsung dari database MySQL, termasuk pembuatan akun peserta maupun super admin baru.',
    howToFill: [
      'Klik "Tambah Pengguna", lalu isi Nama, Email, pilih Role (User / Super Admin), dan Kata Sandi minimal 8 karakter.',
      'Di tabel di bawah, kamu bisa mengganti role langsung lewat dropdown kolom Role, atau klik tombol Edit / Hapus pada baris akun.',
    ],
  },
  {
    id: 'admin-soal-review',
    moduleId: 'admin-soal',
    moduleName: 'Soal (Moderasi)',
    route: '/admin/soal',
    mode: 'admin',
    selector: '[data-tour="soal-toolbar"]',
    badge: 'Admin · Moderasi Soal',
    title: 'Cara Memeriksa & Menyetujui Soal Kontributor',
    description:
      'Sebagai Super Admin, kamu melihat seluruh soal dari semua pembuat dan menentukan soal mana yang layak masuk bank aktif.',
    howToFill: [
      'Saring status ke "Menunggu Cek" (dan opsional pilih Pembuat) untuk fokus meninjau antrean soal baru.',
      'Ubah status ke "Aktif" agar soal bisa dipakai ujian, atau pilih "Perlu Revisi" lalu isi catatan revisi supaya pembuat tahu bagian yang harus diperbaiki.',
      'Centang beberapa baris sekaligus untuk melakukan persetujuan atau penghapusan massal.',
    ],
  },
  {
    id: 'admin-bank-review',
    moduleId: 'admin-bank-soal',
    moduleName: 'Bank Soal (Moderasi)',
    route: '/admin/questions',
    mode: 'admin',
    selector: '[data-tour="bank-toolbar"]',
    badge: 'Admin · Moderasi Bank Soal',
    title: 'Cara Kurasi Paket Bank Soal',
    description:
      'Tinjau paket tryout yang diajukan kontributor atau buat paket resmi baru dari seluruh soal aktif lintas pembuat.',
    howToFill: [
      'Filter status "Menunggu Cek" untuk melihat paket baru yang siap dikurasi.',
      'Setujui paket ke status "Aktif" agar otomatis tayang di halaman Tryout & Latihan peserta, atau pilih "Perlu Revisi" dengan catatan perbaikan.',
    ],
  },
  {
    id: 'admin-settings-profile',
    moduleId: 'admin-settings',
    moduleName: 'Pengaturan SKD',
    route: '/admin/settings',
    mode: 'admin',
    selector: '[data-tour="settings-profile"]',
    badge: 'Admin · Pengaturan SKD',
    title: 'Cara Mengatur Formasi, Durasi & Paket TO Aktif',
    description:
      'Aturan yang kamu simpan di sini langsung menjadi standar untuk setiap sesi Tryout SKD baru yang dibuat peserta.',
    howToFill: [
      'Isi Nama Formasi (mis. "Umum") dan Durasi Ujian dalam menit (standar BKN: 100 menit).',
      'Pada "Sumber Soal Tryout SKD", pilih satu paket Bank Soal berstatus Aktif agar semua peserta mengerjakan set soal yang sama, atau biarkan acak.',
    ],
  },
  {
    id: 'admin-settings-subtests',
    moduleId: 'admin-settings',
    moduleName: 'Pengaturan SKD',
    route: '/admin/settings',
    mode: 'admin',
    selector: '[data-tour="settings-subtests"]',
    badge: 'Admin · Pengaturan SKD',
    title: 'Cara Mengisi Jumlah Soal & Passing Grade',
    description:
      'Sesuaikan jumlah soal dan ambang batas kelulusan tiap subtes sesuai peraturan MenPANRB terbaru.',
    howToFill: [
      'Masukkan Jumlah Soal dan Passing Grade untuk masing-masing subtes TWK, TIU, dan TKP (skor maksimal terhitung otomatis).',
      'Klik "Default BKN" di kanan atas kapan saja untuk mengembalikan ke standar resmi (30/65, 35/80, 45/166), lalu klik "Simpan Pengaturan".',
    ],
  },
]

export function getStepsForMode(mode: TourMode): TourStep[] {
  return mode === 'admin' ? ADMIN_TOUR_STEPS : USER_TOUR_STEPS
}

export function getStepsForModule(moduleId: TourModuleId): TourStep[] {
  const all = [...USER_TOUR_STEPS, ...ADMIN_TOUR_STEPS]
  return all.filter((s) => s.moduleId === moduleId)
}

export function resolveModuleByPath(path: string): TourModuleMeta | null {
  // Match exact or longest prefix so /dashboard doesn't shadow /dashboard/latihan.
  const sorted = [...ALL_TOUR_MODULES].sort((a, b) => b.route.length - a.route.length)
  for (const mod of sorted) {
    if (mod.route === '/dashboard' || mod.route === '/admin') {
      if (path === mod.route) return mod
    } else if (path === mod.route || path.startsWith(`${mod.route}/`)) {
      return mod
    }
  }
  return null
}
