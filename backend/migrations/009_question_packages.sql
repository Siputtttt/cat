-- Adds question_packages table so admins and superadmins can bundle validated full-SKD question packages.
-- Backend startup and cmd/seed apply this idempotently via db.EnsureQuestionPackagesSchema.
CREATE TABLE IF NOT EXISTS question_packages (
  id VARCHAR(36) NOT NULL PRIMARY KEY,
  user_id VARCHAR(36) NULL,
  title VARCHAR(160) NOT NULL,
  description VARCHAR(500) NOT NULL DEFAULT '',
  duration_minutes INT NOT NULL DEFAULT 100,
  question_ids JSON NOT NULL,
  twk_count INT NOT NULL DEFAULT 0,
  tiu_count INT NOT NULL DEFAULT 0,
  tkp_count INT NOT NULL DEFAULT 0,
  is_active TINYINT(1) NOT NULL DEFAULT 1,
  deleted_at DATETIME(3) NULL,
  created_at DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
  KEY idx_qpackages_user_id (user_id),
  KEY idx_qpackages_deleted_at (deleted_at),
  CONSTRAINT fk_qpackages_user FOREIGN KEY (user_id) REFERENCES users (id) ON UPDATE CASCADE ON DELETE SET NULL
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;
