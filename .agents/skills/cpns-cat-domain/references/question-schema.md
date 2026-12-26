# Question Data Schema Reference

Use a single consistent shape for TWK, TIU, and TKP questions (useful for seed JSON files, database models, and import scripts).

## JSON Example

```json
{
  "id": "tiu-sil-001",
  "category": "TIU",
  "topic": "Silogisme",
  "difficulty": "medium",
  "prompt": "Semua peserta yang lulus SKD berhak mengikuti SKB. Sebagian mahasiswa adalah peserta yang lulus SKD. Kesimpulan yang paling tepat adalah ...",
  "image_url": null,
  "options": [
    { "key": "A", "text": "Semua mahasiswa berhak mengikuti SKB", "score": 0 },
    { "key": "B", "text": "Sebagian mahasiswa berhak mengikuti SKB", "score": 5 },
    { "key": "C", "text": "Semua yang berhak mengikuti SKB adalah mahasiswa", "score": 0 },
    { "key": "D", "text": "Tidak ada mahasiswa yang berhak mengikuti SKB", "score": 0 },
    { "key": "E", "text": "Tidak dapat ditarik kesimpulan", "score": 0 }
  ],
  "explanation": "Karena sebagian mahasiswa termasuk kelompok peserta yang lulus SKD, dan seluruh anggota kelompok tersebut berhak mengikuti SKB, maka sebagian mahasiswa berhak mengikuti SKB."
}
```

## Validation Rules

- `category`: must be one of `TWK`, `TIU`, `TKP`.
- `options`: must contain exactly 5 items with unique keys `A`, `B`, `C`, `D`, `E`.
- Scoring invariant:
  - For `TWK` and `TIU`: exactly one option has `score: 5`, the other four have `score: 0`.
  - For `TKP`: option scores must be a permutation of `[1, 2, 3, 4, 5]`.
- `explanation`: concise, clear reasoning (required for published questions).
- **Security rule**: Strip `score` from every option and omit `explanation` whenever serializing a question for an active exam session.
