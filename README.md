# cat

Aplikasi web gratis untuk latihan tes CPNS (CAT SKD: TWK, TIU, TKP) dengan kode yang simpel, aman, dan tampilan modern minimalis.

## Tech Stack

- **Backend:** Go (`net/http` stdlib)
- **Frontend:** Vue 3 + Vite + TypeScript + Vue Router
- **Database:** SQLite *(disiapkan untuk fase berikutnya, portable ke PostgreSQL)*

## Struktur Folder

- `backend/` — API server, konfigurasi SKD, keamanan header/CORS, dan fondasi engine ujian.
- `frontend/` — Antarmuka latihan soal, tryout CAT, dan pembahasan hasil.
- `.agents/skills/` — Panduan/skill proyek untuk kualitas kode, keamanan, UI, domain CPNS, import soal, dan verifikasi.
- `AGENTS.md` — Aturan dasar yang selalu aktif saat mengembangkan proyek ini.

## Menjalankan Secara Lokal

### Backend (Go)

```bash
cd backend
cp .env.example .env
go run ./cmd/api
```

Server aktif di `http://localhost:8080`:
- `GET /api/health` — Cek status server
- `GET /api/skd-config` — Konfigurasi default SKD (TWK, TIU, TKP)

### Frontend (Vue)

```bash
cd frontend
cp .env.example .env
npm install
npm run dev
```

Buka `http://localhost:5173`. Request `/api/*` otomatis diteruskan ke backend melalui Vite proxy.

## Verifikasi & Validasi

```bash
# Backend
cd backend && go test ./... && go build ./...

# Frontend
cd frontend && npm run build

# Validasi bank soal JSON
python3 .agents/skills/question-bank-import/scripts/validate_questions.py path/to/questions.json
```
