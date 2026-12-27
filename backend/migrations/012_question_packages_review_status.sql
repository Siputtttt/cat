-- Changes question_packages.is_active from boolean (0/1, default 1) to 3-state review workflow:
--   0 = Menunggu Cek Superadmin
--   1 = Aktif (sudah disetujui)
--   2 = Perlu Revisi (ditolak / diminta edit kembali)
-- Also adds optional review_note for superadmin feedback.
-- Backend startup and cmd/seed apply this idempotently via db.EnsureQuestionPackagesSchema.
ALTER TABLE question_packages
  MODIFY COLUMN is_active TINYINT UNSIGNED NOT NULL DEFAULT 0,
  ADD COLUMN review_note VARCHAR(500) NULL AFTER is_active;
