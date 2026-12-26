---
name: quick-verify
description: >-
  Runs a fast, practical verification checklist after implementing or changing a
  feature in tes-casn. Use before declaring a feature done to verify build/lint,
  exam security invariants, scoring accuracy, and responsive UI quality.
---

# Quick Verify

Run only the checks relevant to what changed. Report exact results—never claim something passed without running it.

## 1. Automated Checks

Run whichever exist in the touched directory (`backend/` or `frontend/`):
- Type-check / compile / build
- Linter / formatter check
- Unit tests (especially scoring logic for TWK, TIU, TKP, and passing grade checks)

## 2. Security & Integrity Spot-Check

- Active exam API payload does **not** include `score`, `is_correct`, or `explanation`.
- Submitting answers after `expires_at` is rejected on the server.
- No hardcoded secrets, API keys, or unparameterized SQL strings in changed files.
- Error responses do not leak stack traces or internal DB details.

## 3. UI & UX Spot-Check (When Frontend Changed)

- Primary user flow works end-to-end (start session -> answer -> flag -> refresh page -> state persists -> submit -> view score & explanation).
- Timer and numbers use `tabular-nums` and stay readable on desktop (`1280px`) and mobile (`375px`).
- Loading, empty, and error states are handled cleanly.
- Console has no uncaught errors or warnings caused by the change.

## 4. Reporting

Keep the summary short:
- What passed (exact command or check)
- What failed or was skipped (and why)
- Any follow-up needed
