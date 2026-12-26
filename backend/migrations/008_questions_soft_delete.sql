-- Adds soft-delete support on questions so deleted questions remain intact for historical exam sessions.
-- Backend startup and cmd/seed apply this idempotently via db.EnsureQuestionsSoftDeleteSchema.
ALTER TABLE questions
  ADD COLUMN deleted_at DATETIME(3) NULL AFTER is_active,
  ADD KEY idx_questions_deleted_at (deleted_at);
