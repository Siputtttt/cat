-- Performance indexes aligned with active hot queries.
-- Applied idempotently on server startup by db.EnsurePerformanceIndexesSchema.

ALTER TABLE exam_sessions
  ADD KEY idx_exam_sessions_status (status),
  ADD KEY idx_exam_sessions_practice_lb (mode, status, category_filter, finished_at);

ALTER TABLE questions
  ADD KEY idx_questions_active_pool (deleted_at, is_active, category, created_at),
  ADD KEY idx_questions_user_active (deleted_at, user_id, created_at);

ALTER TABLE question_packages
  ADD KEY idx_qpackages_active_created (deleted_at, is_active, created_at);

ALTER TABLE users
  ADD KEY idx_users_created_at (created_at);
