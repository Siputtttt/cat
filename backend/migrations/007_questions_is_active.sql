-- Adds soft active/inactive flag on questions so admins can deactivate questions
-- without breaking historical exam records (exam_session_questions uses ON DELETE RESTRICT).
-- Backend startup and cmd/seed apply this idempotently via db.EnsureQuestionsIsActiveSchema.
ALTER TABLE questions
  ADD COLUMN is_active TINYINT(1) NOT NULL DEFAULT 1 AFTER explanation,
  ADD KEY idx_questions_active_cat (is_active, category);
