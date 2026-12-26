# tes-casn

Free web app for practicing Indonesia's CPNS CAT SKD exam (TWK, TIU, TKP) for multiple users.

## Structure

- `backend/` — Go API server (`net/http` stdlib), exam session engine, scoring, and question storage.
- `frontend/` — Vue 3 + Vite + TypeScript minimalist web UI for practice, timed tryouts, and review.
- `.agents/skills/` — On-demand guides for coding, UI, domain rules, question validation, and verification.

## Always-On Rules

- **Keep code simple & secure**: Follow `clean-secure-code`. No over-engineering, no hardcoded secrets, validate inputs at boundaries, enforce user ownership (multi-user ready), and never leak answer keys or explanations during an active exam.
- **UI & language**: Write user-facing UI text in natural Bahasa Indonesia. Keep code identifiers, filenames, and API fields in consistent English (except official CPNS terms like `TWK`, `TIU`, `TKP`, `SKD`, `SKB`).
- **Design**: Follow `modern-minimalist-ui`—calm neutral surfaces, generous whitespace, one primary accent, `tabular-nums` for timers/scores, mobile-first layout.
- **Domain accuracy**: Follow `cpns-cat-domain`—scoring rules and passing grades must stay configurable, and timer/scoring truth always lives on the server.
- **Verify before done**: Run `quick-verify` after finishing any feature or meaningful change. Report exact commands run and any skipped checks.

## Tech Stack

- Backend: Go 1.27 (`net/http` stdlib, `go-sql-driver/mysql`, `golang.org/x/crypto/bcrypt`)
- Frontend: Vue 3 + Vite 6 + TypeScript + Vue Router
- Database: MySQL 8 (`utf8mb4_unicode_ci`, parameterized queries, InnoDB transactions)

## Common Commands

- Backend test & build: `cd backend && go test ./... && go vet ./... && go build ./...`
- Backend run (auto-load `.env`, migrate & auto-seed sample questions): `cd backend && go run main.go`
- Backend import extra questions: `cd backend && go run ./cmd/seed -file data/sample_questions.json`
- Frontend dev: `cd frontend && npm run dev`
- Frontend build: `cd frontend && npm run build`
- Validate question bank JSON: `python3 .agents/skills/question-bank-import/scripts/validate_questions.py <path-to-json>`
