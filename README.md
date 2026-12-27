# Karsa

Aplikasi web **gratis** untuk latihan tes CPNS (CAT SKD: TWK, TIU, TKP) multi-user dengan fitur **Adu Skor (Leaderboard)**, kode simpel & aman, dan tampilan modern minimalis.

Siapapun bebas memakai dan menjalankan aplikasi ini kalau dirasa berguna untuk persiapan CPNS.

> **Langsung ikut di satu server:** Kalau tidak mau repot setup sendiri dan ingin langsung latihan bareng di server yang sama, bisa daftar atau masuk lewat **https://karsa.muhputra.com/login**.

## Tech Stack

- **Backend:** Go (`net/http` stdlib, `go-sql-driver/mysql`, `bcrypt`)
- **Frontend:** Vue 3 + Vite 6 + TypeScript + Vue Router
- **Database:** MySQL 8 (`utf8mb4_unicode_ci`)

## Fitur MVP

- **Autentikasi aman:** Daftar / masuk dengan bcrypt & opaque session cookie (`HttpOnly`, `SameSite=Lax`).
- **Bank soal contoh (30 soal):** 10 TWK, 10 TIU, 10 TKP tervalidasi schema.
- **Mode ujian bebas distraksi:** Tryout SKD (masuk papan skor) & latihan per subtes (TWK/TIU/TKP) dengan timer dari server, auto-save jawaban, ragu-ragu, dan pintasan keyboard (`A–E`, `←/→`, `F`).
- **Pembahasan lengkap:** Skor per subtes vs passing grade, status lulus/belum lulus, filter soal, dan rincian poin 1–5 untuk TKP.
- **Adu Skor (Leaderboard):** Peringkat publik berdasarkan skor terbaik tiap peserta (`passed DESC, total_score DESC, duration ASC`) tanpa membocorkan email.

## Menjalankan Secara Lokal

### 1. Siapkan MySQL 8

Gunakan MySQL 8 yang sudah tersedia di lokal atau server, lalu buat database `tes-casn` (contoh lokal: user `root` tanpa password, atau disarankan buat user khusus di server produksi):

```sql
CREATE DATABASE `tes-casn` CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci;
```

### 2. Jalankan Backend (Go)

Cukup `go run main.go` — backend otomatis membaca `.env`, membuat tabel MySQL, dan mengisi 30 soal contoh bila tabel `questions` masih kosong:

```bash
cd backend
cp .env.example .env
# Edit DB_HOST, DB_PORT, DB_USER, DB_PASSWORD, DB_NAME sesuai MySQL kamu, lalu jalankan:
go run main.go
```

Atau jalankan backend Go lewat Docker (semua file Docker ada di folder `backend/`):

```bash
cd backend
# Pastikan backend/.env sudah ada; bila MySQL ada di host, pakai DB_HOST=host.docker.internal
docker compose up -d --build
```

Server aktif di `http://localhost:8080`. Untuk import/update file soal tambahan secara manual:

```bash
cd backend && go run ./cmd/seed -file data/path_soal_lain.json
```

### 3. Jalankan Frontend (Vue)

```bash
cd frontend
cp .env.example .env
npm install
npm run dev
```

Buka `http://localhost:5173`. Request `/api/*` otomatis diteruskan ke backend melalui Vite proxy.

## Endpoint Utama

- `GET /api/health` — Cek status API & koneksi MySQL
- `GET /api/skd-config` — Konfigurasi default SKD dari MySQL
- `POST /api/auth/register`, `POST /api/auth/login`, `POST /api/auth/logout`, `GET /api/auth/me`
- `POST /api/sessions`, `GET /api/sessions`, `GET /api/sessions/{id}`
- `PUT /api/sessions/{id}/answers/{questionId}`, `POST /api/sessions/{id}/submit`
- `GET /api/leaderboard?mode=tryout_skd&limit=25`

## Verifikasi & Validasi

```bash
# Backend
cd backend && go test ./... && go vet ./... && go build ./...

# Frontend
cd frontend && npm run build

# Validasi bank soal JSON
python3 .agents/skills/question-bank-import/scripts/validate_questions.py backend/data/sample_questions.json
```
