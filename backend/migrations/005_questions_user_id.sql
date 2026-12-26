-- Tracks the creator (users.id) for each question.
-- Nullable with ON DELETE SET NULL so seeded questions and historical exam records stay intact.
-- Backend startup also applies this transition idempotently via db.EnsureQuestionsUserIDSchema.
ALTER TABLE questions
  ADD COLUMN user_id VARCHAR(36) NULL AFTER id,
  ADD KEY idx_questions_user_id (user_id),
  ADD CONSTRAINT fk_questions_user
    FOREIGN KEY (user_id) REFERENCES users (id)
    ON UPDATE CASCADE ON DELETE SET NULL;
