CREATE TABLE IF NOT EXISTS roles (
  id TINYINT UNSIGNED NOT NULL PRIMARY KEY,
  code VARCHAR(32) NOT NULL,
  name VARCHAR(64) NOT NULL,
  description VARCHAR(255) NOT NULL DEFAULT '',
  created_at DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
  UNIQUE KEY uq_roles_code (code)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

CREATE TABLE IF NOT EXISTS users (
  id VARCHAR(36) NOT NULL PRIMARY KEY,
  name VARCHAR(100) NOT NULL,
  email VARCHAR(191) NOT NULL,
  role_id TINYINT UNSIGNED NOT NULL DEFAULT 2,
  password_hash VARCHAR(255) NOT NULL,
  onboarding_completed_at DATETIME(3) NULL,
  created_at DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
  UNIQUE KEY uq_users_email (email),
  KEY idx_users_role_id (role_id),
  CONSTRAINT fk_users_role FOREIGN KEY (role_id) REFERENCES roles (id) ON UPDATE CASCADE ON DELETE RESTRICT
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

CREATE TABLE IF NOT EXISTS auth_sessions (
  token_hash CHAR(64) NOT NULL PRIMARY KEY,
  user_id VARCHAR(36) NOT NULL,
  expires_at DATETIME(3) NOT NULL,
  created_at DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
  KEY idx_auth_sessions_user (user_id),
  KEY idx_auth_sessions_expires (expires_at),
  CONSTRAINT fk_auth_sessions_user FOREIGN KEY (user_id) REFERENCES users (id) ON DELETE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

CREATE TABLE IF NOT EXISTS skd_configs (
  code VARCHAR(32) NOT NULL PRIMARY KEY,
  formation VARCHAR(64) NOT NULL,
  duration_minutes INT NOT NULL,
  twk_count INT NOT NULL,
  twk_pg INT NOT NULL,
  tiu_count INT NOT NULL,
  tiu_pg INT NOT NULL,
  tkp_count INT NOT NULL,
  tkp_pg INT NOT NULL,
  updated_at DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

CREATE TABLE IF NOT EXISTS questions (
  id VARCHAR(64) NOT NULL PRIMARY KEY,
  user_id VARCHAR(36) NULL,
  category ENUM('TWK', 'TIU', 'TKP') NOT NULL,
  topic VARCHAR(120) NOT NULL,
  difficulty ENUM('easy', 'medium', 'hard') NOT NULL DEFAULT 'medium',
  prompt TEXT NOT NULL,
  image_url VARCHAR(512) NULL,
  options JSON NOT NULL,
  explanation TEXT NOT NULL,
  is_active TINYINT UNSIGNED NOT NULL DEFAULT 0,
  review_note VARCHAR(500) NULL,
  deleted_at DATETIME(3) NULL,
  created_at DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
  KEY idx_questions_user_id (user_id),
  KEY idx_questions_category (category),
  KEY idx_questions_topic (topic),
  KEY idx_questions_active_cat (is_active, category),
  KEY idx_questions_deleted_at (deleted_at),
  CONSTRAINT fk_questions_user FOREIGN KEY (user_id) REFERENCES users (id) ON UPDATE CASCADE ON DELETE SET NULL
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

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

CREATE TABLE IF NOT EXISTS exam_sessions (
  id VARCHAR(36) NOT NULL PRIMARY KEY,
  user_id VARCHAR(36) NOT NULL,
  config_code VARCHAR(32) NOT NULL,
  mode ENUM('tryout_skd', 'practice') NOT NULL,
  category_filter ENUM('TWK', 'TIU', 'TKP') NULL,
  title VARCHAR(160) NOT NULL,
  status ENUM('active', 'finished') NOT NULL DEFAULT 'active',
  total_questions INT NOT NULL,
  duration_minutes INT NOT NULL,
  started_at DATETIME(3) NOT NULL,
  expires_at DATETIME(3) NOT NULL,
  finished_at DATETIME(3) NULL,
  twk_score INT NOT NULL DEFAULT 0,
  tiu_score INT NOT NULL DEFAULT 0,
  tkp_score INT NOT NULL DEFAULT 0,
  total_score INT NOT NULL DEFAULT 0,
  passed TINYINT(1) NOT NULL DEFAULT 0,
  twk_pg INT NOT NULL DEFAULT 0,
  tiu_pg INT NOT NULL DEFAULT 0,
  tkp_pg INT NOT NULL DEFAULT 0,
  created_at DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
  KEY idx_exam_sessions_user (user_id, created_at),
  KEY idx_exam_sessions_leaderboard (mode, status, passed, total_score, finished_at),
  CONSTRAINT fk_exam_sessions_user FOREIGN KEY (user_id) REFERENCES users (id) ON DELETE CASCADE,
  CONSTRAINT fk_exam_sessions_config FOREIGN KEY (config_code) REFERENCES skd_configs (code)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

CREATE TABLE IF NOT EXISTS exam_session_questions (
  session_id VARCHAR(36) NOT NULL,
  question_id VARCHAR(64) NOT NULL,
  position INT NOT NULL,
  selected_key ENUM('A', 'B', 'C', 'D', 'E') NULL,
  is_flagged TINYINT(1) NOT NULL DEFAULT 0,
  answered_at DATETIME(3) NULL,
  PRIMARY KEY (session_id, question_id),
  UNIQUE KEY uq_exam_session_position (session_id, position),
  CONSTRAINT fk_esq_session FOREIGN KEY (session_id) REFERENCES exam_sessions (id) ON DELETE CASCADE,
  CONSTRAINT fk_esq_question FOREIGN KEY (question_id) REFERENCES questions (id) ON DELETE RESTRICT
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;
