---
name: cpns-cat-domain
description: >-
  Defines CPNS CAT SKD exam domain rules, scoring logic, configurable passing grades,
  timer behavior, and question data schema. Use when building question banks, exam
  sessions, scoring calculation, passing grade checks, result review, or analytics
  features for tes-casn.
---

# CPNS CAT Domain Rules

Model the app accurately after Indonesia's CPNS CAT SKD format while keeping exam rules configurable so future MenPANRB updates do not require code rewrites.

## Default SKD Structure (Configurable)

Store these as config/constants (reference: standard SKD CPNS formasi umum):

| Subtest | Default Questions | Scoring | Max Score | Default Passing Grade |
| --- | --- | --- | --- | --- |
| **TWK** (Tes Wawasan Kebangsaan) | 30 | Correct `+5`, Wrong/Blank `0` | 150 | 65 |
| **TIU** (Tes Intelegensia Umum) | 35 | Correct `+5`, Wrong/Blank `0` | 175 | 80 |
| **TKP** (Tes Karakteristik Pribadi) | 45 | Each option scored `1–5`, Blank `0` | 225 | 166 |
| **Total** | **110** | — | **550** | Must pass **all 3** subtests |

- **Default duration**: `100` minutes (allow custom duration for mini-tryout/latihan per topik).
- **Special formations**: Support configuring alternate passing grades (e.g., cumlaude, disabilitas, putra/putri Papua) without hardcoding only one rule.
- **Passing status**: A participant passes SKD only if `twk >= pg.twk && tiu >= pg.tiu && tkp >= pg.tkp`.

## Practice Modes to Support Cleanly

1. **Tryout SKD Penuh**: 110 questions, 100-minute server-validated timer, results revealed only after submission or timeout.
2. **Latihan per Subtes / Topik**: Focused drill (e.g., 10–20 questions of TIU Silogisme or TWK Pilar Negara). Can optionally show instant explanation after answering.
3. **Pembahasan (Review Mode)**: After finishing, show user's answer, correct answer (or 1–5 point breakdown for TKP), and explanation—plus filter by `Salah`, `Ragu-ragu`, or `Kosong`.

## Exam Session Invariants

1. **Server-owned deadline**: Store `started_at` and `expires_at` on the server when a session begins. Compute remaining time from `expires_at - now()`.
2. **Auto-save answers**: Persist each answer selection and `is_flagged` toggle immediately (with debounce or single-upsert endpoint) so refreshing the page never loses progress.
3. **Graceful timeout**: Auto-submit when timer hits `0`. On the backend, reject answer updates after `expires_at` (allow only a tiny network grace window if desired, e.g., `5s`).
4. **Never leak answer keys**: Active exam API responses must omit `is_correct`, `score_weight`, and `explanation`. Return them only after session status is `finished`.
5. **Question schema**: Follow the structure in [question-schema.md](./references/question-schema.md) for consistent imports, validation, and scoring across TWK, TIU, and TKP.
