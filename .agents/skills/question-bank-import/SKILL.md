---
name: question-bank-import
description: >-
  Validates and prepares CPNS question bank JSON files before seeding or importing
  into tes-casn. Use when creating sample questions, adding or editing question JSON
  files, or building/running question import scripts.
---

# Question Bank Import & Validation

Always validate question data before seeding a database or exposing it to the exam engine. Follow the schema in [question-schema.md](../cpns-cat-domain/references/question-schema.md).

## Workflow

1. **Format questions** as a JSON array following `question-schema.md` (categories: `TWK`, `TIU`, `TKP`).
2. **Run the validator script** on every question JSON file:
   ```bash
   python3 .agents/skills/question-bank-import/scripts/validate_questions.py path/to/questions.json
   ```
   You can pass multiple files at once to also catch duplicate IDs across files.
3. **Fix all reported errors** before importing. Do not bypass failed scoring invariants.
4. **Check answer quality** manually when authoring new questions:
   - Prompt is unambiguous and self-contained.
   - `TWK`/`TIU`: exactly one clearly correct option (`score: 5`), others `0`.
   - `TKP`: scores `1–5` reflect realistic ASN core values (pelayanan publik, akuntabilitas, integritas, kolaborasi, adaptif, dll.).
   - `explanation` clearly justifies why the best answer wins.
5. **Confirm summary output** shows expected counts per category before finishing.

## Rules Enforced by Validator

- Unique non-empty `id` across all passed files
- `category` is `TWK`, `TIU`, or `TKP`
- Non-empty `topic`, `prompt`, and `explanation`
- Optional `difficulty` is `easy`, `medium`, or `hard`
- Optional `image_url` is `null` or starts with `/`, `https://`, or `http://`
- Exactly 5 options with unique keys `A`–`E` and non-empty `text`
- Scoring invariant:
  - `TWK` / `TIU`: option scores are `[0, 0, 0, 0, 5]`
  - `TKP`: option scores are `[1, 2, 3, 4, 5]`
