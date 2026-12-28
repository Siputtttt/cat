package db

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"os"
	"strings"
	"time"

	_ "github.com/go-sql-driver/mysql"
)

// OpenMySQL initializes a pooled MySQL connection and verifies reachability.
func OpenMySQL(ctx context.Context, dsn string) (*sql.DB, error) {
	if strings.TrimSpace(dsn) == "" {
		return nil, fmt.Errorf("DB_DSN is required")
	}

	conn, err := sql.Open("mysql", dsn)
	if err != nil {
		return nil, fmt.Errorf("open mysql: %w", err)
	}

	conn.SetMaxOpenConns(20)
	conn.SetMaxIdleConns(10)
	conn.SetConnMaxLifetime(30 * time.Minute)
	conn.SetConnMaxIdleTime(5 * time.Minute)

	pingCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	if err := conn.PingContext(pingCtx); err != nil {
		_ = conn.Close()
		return nil, fmt.Errorf("ping mysql: %w", err)
	}

	return conn, nil
}

// ApplySQLFile executes a migration file statement-by-statement with multiStatements kept off.
func ApplySQLFile(ctx context.Context, conn *sql.DB, filePath string) error {
	raw, err := os.ReadFile(filePath)
	if err != nil {
		return fmt.Errorf("read migration %s: %w", filePath, err)
	}

	statements := strings.Split(string(raw), ";")
	for _, stmt := range statements {
		trimmed := strings.TrimSpace(stmt)
		if trimmed == "" {
			continue
		}
		if _, err := conn.ExecContext(ctx, trimmed); err != nil {
			return fmt.Errorf("exec migration statement: %w", err)
		}
	}
	return nil
}

// EnsureRolesSchema ensures the normalized roles table exists with two roles
// (1=superadmin, 2=user), migrates legacy 3-role setups (demoting 'admin' to 'user'
// and renumbering user role_id 3 -> 2), migrates legacy users.role ENUM values,
// drops the redundant users.role column, and adds the fk_users_role foreign key constraint.
func EnsureRolesSchema(ctx context.Context, conn *sql.DB) error {
	if _, err := conn.ExecContext(ctx, `
		CREATE TABLE IF NOT EXISTS roles (
			id TINYINT UNSIGNED NOT NULL PRIMARY KEY,
			code VARCHAR(32) NOT NULL,
			name VARCHAR(64) NOT NULL,
			description VARCHAR(255) NOT NULL DEFAULT '',
			created_at DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
			UNIQUE KEY uq_roles_code (code)
		) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci
	`); err != nil {
		return fmt.Errorf("create roles table: %w", err)
	}

	hasRoleID, err := columnExists(ctx, conn, "users", "role_id")
	if err != nil {
		return err
	}
	if !hasRoleID {
		if _, err := conn.ExecContext(ctx, `
			ALTER TABLE users
			ADD COLUMN role_id TINYINT UNSIGNED NOT NULL DEFAULT 2 AFTER email
		`); err != nil {
			return fmt.Errorf("add users.role_id column: %w", err)
		}
	}

	// Safely migrate legacy 3-role data before seeding (1=superadmin, 2=user)
	// so UNIQUE(code) never collides during id=2/id=3 transition.
	if err := migrateLegacyThreeRoles(ctx, conn); err != nil {
		return err
	}

	if _, err := conn.ExecContext(ctx, `
		INSERT INTO roles (id, code, name, description) VALUES
			(1, 'superadmin', 'Super Admin', 'Akses penuh termasuk monitoring trafik, keamanan, pengguna, bank soal, dan pengaturan SKD.'),
			(2, 'user', 'User', 'Peserta latihan dan tryout SKD.')
		ON DUPLICATE KEY UPDATE
			code = VALUES(code),
			name = VALUES(name),
			description = VALUES(description)
	`); err != nil {
		return fmt.Errorf("seed roles table: %w", err)
	}

	hasLegacyRole, err := columnExists(ctx, conn, "users", "role")
	if err != nil {
		return err
	}
	if hasLegacyRole {
		if _, err := conn.ExecContext(ctx, `
			UPDATE users
			SET role_id = CASE
				WHEN CAST(role AS CHAR) = 'superadmin' THEN 1
				ELSE 2
			END
		`); err != nil {
			return fmt.Errorf("migrate users.role values to role_id: %w", err)
		}
		if _, err := conn.ExecContext(ctx, `ALTER TABLE users DROP COLUMN role`); err != nil {
			return fmt.Errorf("drop legacy users.role column: %w", err)
		}
	}

	var roleDefault sql.NullString
	if err := conn.QueryRowContext(ctx, `
		SELECT COLUMN_DEFAULT
		FROM information_schema.COLUMNS
		WHERE TABLE_SCHEMA = DATABASE()
		  AND TABLE_NAME = 'users'
		  AND COLUMN_NAME = 'role_id'
	`).Scan(&roleDefault); err != nil {
		return fmt.Errorf("inspect users.role_id default: %w", err)
	}
	if !roleDefault.Valid || roleDefault.String != "2" {
		if _, err := conn.ExecContext(ctx, `
			ALTER TABLE users
			MODIFY COLUMN role_id TINYINT UNSIGNED NOT NULL DEFAULT 2
		`); err != nil {
			return fmt.Errorf("set users.role_id default to 2: %w", err)
		}
	}

	hasIndex, err := indexExists(ctx, conn, "users", "idx_users_role_id")
	if err != nil {
		return err
	}
	if !hasIndex {
		if _, err := conn.ExecContext(ctx, `ALTER TABLE users ADD KEY idx_users_role_id (role_id)`); err != nil {
			return fmt.Errorf("add idx_users_role_id index: %w", err)
		}
	}

	hasFK, err := constraintExists(ctx, conn, "users", "fk_users_role")
	if err != nil {
		return err
	}
	if !hasFK {
		if _, err := conn.ExecContext(ctx, `
			ALTER TABLE users
			ADD CONSTRAINT fk_users_role
			FOREIGN KEY (role_id) REFERENCES roles (id)
			ON UPDATE CASCADE ON DELETE RESTRICT
		`); err != nil {
			return fmt.Errorf("add fk_users_role constraint: %w", err)
		}
	}
	return nil
}

func migrateLegacyThreeRoles(ctx context.Context, conn *sql.DB) error {
	var adminRoleID sql.NullInt64
	var userRoleID sql.NullInt64

	if err := conn.QueryRowContext(ctx, `SELECT id FROM roles WHERE code = 'admin' LIMIT 1`).Scan(&adminRoleID); err != nil && err != sql.ErrNoRows {
		return fmt.Errorf("lookup legacy admin role: %w", err)
	}
	if err := conn.QueryRowContext(ctx, `SELECT id FROM roles WHERE code = 'user' LIMIT 1`).Scan(&userRoleID); err != nil && err != sql.ErrNoRows {
		return fmt.Errorf("lookup user role: %w", err)
	}

	if adminRoleID.Valid {
		targetUserID := int64(2)
		if userRoleID.Valid {
			targetUserID = userRoleID.Int64
		}
		if _, err := conn.ExecContext(ctx, `UPDATE users SET role_id = ? WHERE role_id = ?`, targetUserID, adminRoleID.Int64); err != nil {
			return fmt.Errorf("reassign legacy admin users to user role: %w", err)
		}
		if _, err := conn.ExecContext(ctx, `DELETE FROM roles WHERE id = ? AND code = 'admin'`, adminRoleID.Int64); err != nil {
			return fmt.Errorf("delete legacy admin role: %w", err)
		}
	}

	if userRoleID.Valid && userRoleID.Int64 != 2 {
		// fk_users_role uses ON UPDATE CASCADE, so users.role_id updates automatically.
		if _, err := conn.ExecContext(ctx, `UPDATE roles SET id = 2 WHERE id = ? AND code = 'user'`, userRoleID.Int64); err != nil {
			return fmt.Errorf("renumber user role id to 2: %w", err)
		}
	}
	return nil
}

// EnsureQuestionsUserIDSchema idempotently adds questions.user_id with index and foreign key to users(id)
// so each question can record who created it without breaking existing seeded rows.
func EnsureQuestionsUserIDSchema(ctx context.Context, conn *sql.DB) error {
	hasUserID, err := columnExists(ctx, conn, "questions", "user_id")
	if err != nil {
		return err
	}
	if !hasUserID {
		if _, err := conn.ExecContext(ctx, `
			ALTER TABLE questions
			ADD COLUMN user_id VARCHAR(36) NULL AFTER id
		`); err != nil {
			return fmt.Errorf("add questions.user_id column: %w", err)
		}
	}

	hasIndex, err := indexExists(ctx, conn, "questions", "idx_questions_user_id")
	if err != nil {
		return err
	}
	if !hasIndex {
		if _, err := conn.ExecContext(ctx, `ALTER TABLE questions ADD KEY idx_questions_user_id (user_id)`); err != nil {
			return fmt.Errorf("add idx_questions_user_id index: %w", err)
		}
	}

	hasFK, err := constraintExists(ctx, conn, "questions", "fk_questions_user")
	if err != nil {
		return err
	}
	if !hasFK {
		if _, err := conn.ExecContext(ctx, `
			ALTER TABLE questions
			ADD CONSTRAINT fk_questions_user
			FOREIGN KEY (user_id) REFERENCES users (id)
			ON UPDATE CASCADE ON DELETE SET NULL
		`); err != nil {
			return fmt.Errorf("add fk_questions_user constraint: %w", err)
		}
	}
	return nil
}

// EnsureQuestionsOptionsJSONSchema idempotently adds questions.options JSON,
// migrates any legacy rows from question_options into JSON preserving A-E order,
// enforces NOT NULL, and drops the redundant question_options table.
func EnsureQuestionsOptionsJSONSchema(ctx context.Context, conn *sql.DB) error {
	hasOptionsCol, err := columnExists(ctx, conn, "questions", "options")
	if err != nil {
		return err
	}
	if !hasOptionsCol {
		if _, err := conn.ExecContext(ctx, `
			ALTER TABLE questions
			ADD COLUMN options JSON NULL AFTER image_url
		`); err != nil {
			return fmt.Errorf("add questions.options column: %w", err)
		}
	}

	hasLegacyTable, err := tableExists(ctx, conn, "question_options")
	if err != nil {
		return err
	}
	if hasOptionsCol && !hasLegacyTable {
		return nil
	}
	if hasLegacyTable {
		type legacyOption struct {
			Key   string `json:"key"`
			Text  string `json:"text"`
			Score int    `json:"score"`
		}

		rows, err := conn.QueryContext(ctx, `
			SELECT question_id, option_key, option_text, score
			FROM question_options
			ORDER BY question_id ASC, option_key ASC
		`)
		if err != nil {
			return fmt.Errorf("read legacy question_options: %w", err)
		}

		byQuestion := make(map[string][]legacyOption)
		for rows.Next() {
			var qid string
			var opt legacyOption
			if err := rows.Scan(&qid, &opt.Key, &opt.Text, &opt.Score); err != nil {
				_ = rows.Close()
				return fmt.Errorf("scan legacy question_options: %w", err)
			}
			byQuestion[qid] = append(byQuestion[qid], opt)
		}
		if err := rows.Err(); err != nil {
			_ = rows.Close()
			return fmt.Errorf("iterate legacy question_options: %w", err)
		}
		_ = rows.Close()

		tx, err := conn.BeginTx(ctx, nil)
		if err != nil {
			return fmt.Errorf("begin options migration tx: %w", err)
		}
		defer func() { _ = tx.Rollback() }()

		for qid, opts := range byQuestion {
			raw, err := json.Marshal(opts)
			if err != nil {
				return fmt.Errorf("marshal options for %s: %w", qid, err)
			}
			if _, err := tx.ExecContext(ctx, `
				UPDATE questions SET options = ? WHERE id = ? AND options IS NULL
			`, string(raw), qid); err != nil {
				return fmt.Errorf("backfill options for %s: %w", qid, err)
			}
		}

		if _, err := tx.ExecContext(ctx, `UPDATE questions SET options = JSON_ARRAY() WHERE options IS NULL`); err != nil {
			return fmt.Errorf("fill null options with empty array: %w", err)
		}

		if err := tx.Commit(); err != nil {
			return fmt.Errorf("commit options migration tx: %w", err)
		}

		if _, err := conn.ExecContext(ctx, `DROP TABLE IF EXISTS question_options`); err != nil {
			return fmt.Errorf("drop legacy question_options table: %w", err)
		}
	} else {
		if _, err := conn.ExecContext(ctx, `UPDATE questions SET options = JSON_ARRAY() WHERE options IS NULL`); err != nil {
			return fmt.Errorf("fill null options with empty array: %w", err)
		}
	}

	if _, err := conn.ExecContext(ctx, `ALTER TABLE questions MODIFY COLUMN options JSON NOT NULL`); err != nil {
		return fmt.Errorf("set questions.options not null: %w", err)
	}
	return nil
}

// EnsureQuestionsIsActiveSchema idempotently ensures questions.is_active supports
// the 3-state review workflow (0=pending, 1=active, 2=revision) with default 0,
// optional review_note feedback column, and the composite index.
func EnsureQuestionsIsActiveSchema(ctx context.Context, conn *sql.DB) error {
	hasActiveCol, err := columnExists(ctx, conn, "questions", "is_active")
	if err != nil {
		return err
	}
	if !hasActiveCol {
		if _, err := conn.ExecContext(ctx, `
			ALTER TABLE questions
			ADD COLUMN is_active TINYINT UNSIGNED NOT NULL DEFAULT 0 AFTER explanation
		`); err != nil {
			return fmt.Errorf("add questions.is_active column: %w", err)
		}
	} else {
		var colType string
		var colDefault sql.NullString
		err := conn.QueryRowContext(ctx, `
			SELECT COLUMN_TYPE, COLUMN_DEFAULT
			FROM information_schema.COLUMNS
			WHERE TABLE_SCHEMA = DATABASE()
			  AND TABLE_NAME = 'questions'
			  AND COLUMN_NAME = 'is_active'
		`).Scan(&colType, &colDefault)
		if err != nil {
			return fmt.Errorf("inspect questions.is_active column: %w", err)
		}
		if strings.ToLower(colType) != "tinyint unsigned" || !colDefault.Valid || colDefault.String != "0" {
			if _, err := conn.ExecContext(ctx, `
				ALTER TABLE questions
				MODIFY COLUMN is_active TINYINT UNSIGNED NOT NULL DEFAULT 0
			`); err != nil {
				return fmt.Errorf("alter questions.is_active column to 3-state review status: %w", err)
			}
		}
	}

	hasReviewNote, err := columnExists(ctx, conn, "questions", "review_note")
	if err != nil {
		return err
	}
	if !hasReviewNote {
		if _, err := conn.ExecContext(ctx, `
			ALTER TABLE questions
			ADD COLUMN review_note VARCHAR(500) NULL AFTER is_active
		`); err != nil {
			return fmt.Errorf("add questions.review_note column: %w", err)
		}
	}

	hasIndex, err := indexExists(ctx, conn, "questions", "idx_questions_active_cat")
	if err != nil {
		return err
	}
	if !hasIndex {
		if _, err := conn.ExecContext(ctx, `
			ALTER TABLE questions
			ADD KEY idx_questions_active_cat (is_active, category)
		`); err != nil {
			return fmt.Errorf("add idx_questions_active_cat index: %w", err)
		}
	}
	return nil
}

// EnsureQuestionsSoftDeleteSchema idempotently adds questions.deleted_at and its index
// so questions can be soft-deleted without breaking historical exam sessions.
func EnsureQuestionsSoftDeleteSchema(ctx context.Context, conn *sql.DB) error {
	hasDeletedCol, err := columnExists(ctx, conn, "questions", "deleted_at")
	if err != nil {
		return err
	}
	if !hasDeletedCol {
		if _, err := conn.ExecContext(ctx, `
			ALTER TABLE questions
			ADD COLUMN deleted_at DATETIME(3) NULL AFTER is_active
		`); err != nil {
			return fmt.Errorf("add questions.deleted_at column: %w", err)
		}
	}

	hasIndex, err := indexExists(ctx, conn, "questions", "idx_questions_deleted_at")
	if err != nil {
		return err
	}
	if !hasIndex {
		if _, err := conn.ExecContext(ctx, `
			ALTER TABLE questions
			ADD KEY idx_questions_deleted_at (deleted_at)
		`); err != nil {
			return fmt.Errorf("add idx_questions_deleted_at index: %w", err)
		}
	}
	return nil
}

// EnsureQuestionPackagesSchema idempotently creates the question_packages table
// and ensures is_active supports the 3-state review workflow (0=pending, 1=active, 2=revision)
// with default 0 and optional review_note feedback column.
func EnsureQuestionPackagesSchema(ctx context.Context, conn *sql.DB) error {
	if _, err := conn.ExecContext(ctx, `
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
			is_active TINYINT UNSIGNED NOT NULL DEFAULT 0,
			review_note VARCHAR(500) NULL,
			deleted_at DATETIME(3) NULL,
			created_at DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
			KEY idx_qpackages_user_id (user_id),
			KEY idx_qpackages_deleted_at (deleted_at),
			CONSTRAINT fk_qpackages_user FOREIGN KEY (user_id) REFERENCES users (id) ON UPDATE CASCADE ON DELETE SET NULL
		) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci
	`); err != nil {
		return fmt.Errorf("create question_packages table: %w", err)
	}

	var colType string
	var colDefault sql.NullString
	err := conn.QueryRowContext(ctx, `
		SELECT COLUMN_TYPE, COLUMN_DEFAULT
		FROM information_schema.COLUMNS
		WHERE TABLE_SCHEMA = DATABASE()
		  AND TABLE_NAME = 'question_packages'
		  AND COLUMN_NAME = 'is_active'
	`).Scan(&colType, &colDefault)
	if err != nil {
		return fmt.Errorf("inspect question_packages.is_active column: %w", err)
	}
	if strings.ToLower(colType) != "tinyint unsigned" || !colDefault.Valid || colDefault.String != "0" {
		if _, err := conn.ExecContext(ctx, `
			ALTER TABLE question_packages
			MODIFY COLUMN is_active TINYINT UNSIGNED NOT NULL DEFAULT 0
		`); err != nil {
			return fmt.Errorf("alter question_packages.is_active column to 3-state review status: %w", err)
		}
	}

	hasReviewNote, err := columnExists(ctx, conn, "question_packages", "review_note")
	if err != nil {
		return err
	}
	if !hasReviewNote {
		if _, err := conn.ExecContext(ctx, `
			ALTER TABLE question_packages
			ADD COLUMN review_note VARCHAR(500) NULL AFTER is_active
		`); err != nil {
			return fmt.Errorf("add question_packages.review_note column: %w", err)
		}
	}
	return nil
}

// EnsureActiveTryoutPackageSchema idempotently adds skd_configs.active_package_id
// and exam_sessions.package_id with foreign keys and leaderboard index.
func EnsureActiveTryoutPackageSchema(ctx context.Context, conn *sql.DB) error {
	hasActivePkg, err := columnExists(ctx, conn, "skd_configs", "active_package_id")
	if err != nil {
		return err
	}
	if !hasActivePkg {
		if _, err := conn.ExecContext(ctx, `
			ALTER TABLE skd_configs
			ADD COLUMN active_package_id VARCHAR(36) NULL AFTER tkp_pg
		`); err != nil {
			return fmt.Errorf("add skd_configs.active_package_id column: %w", err)
		}
	}

	hasCfgFK, err := constraintExists(ctx, conn, "skd_configs", "fk_skd_configs_active_package")
	if err != nil {
		return err
	}
	if !hasCfgFK {
		if _, err := conn.ExecContext(ctx, `
			ALTER TABLE skd_configs
			ADD CONSTRAINT fk_skd_configs_active_package
			FOREIGN KEY (active_package_id) REFERENCES question_packages (id)
			ON UPDATE CASCADE ON DELETE SET NULL
		`); err != nil {
			return fmt.Errorf("add fk_skd_configs_active_package: %w", err)
		}
	}

	hasSessionPkg, err := columnExists(ctx, conn, "exam_sessions", "package_id")
	if err != nil {
		return err
	}
	if !hasSessionPkg {
		if _, err := conn.ExecContext(ctx, `
			ALTER TABLE exam_sessions
			ADD COLUMN package_id VARCHAR(36) NULL AFTER config_code
		`); err != nil {
			return fmt.Errorf("add exam_sessions.package_id column: %w", err)
		}
	}

	hasSessionIdx, err := indexExists(ctx, conn, "exam_sessions", "idx_exam_sessions_package_lb")
	if err != nil {
		return err
	}
	if !hasSessionIdx {
		if _, err := conn.ExecContext(ctx, `
			ALTER TABLE exam_sessions
			ADD KEY idx_exam_sessions_package_lb (mode, package_id, status, passed, total_score, finished_at)
		`); err != nil {
			return fmt.Errorf("add idx_exam_sessions_package_lb: %w", err)
		}
	}

	hasSessionFK, err := constraintExists(ctx, conn, "exam_sessions", "fk_exam_sessions_package")
	if err != nil {
		return err
	}
	if !hasSessionFK {
		if _, err := conn.ExecContext(ctx, `
			ALTER TABLE exam_sessions
			ADD CONSTRAINT fk_exam_sessions_package
			FOREIGN KEY (package_id) REFERENCES question_packages (id)
			ON UPDATE CASCADE ON DELETE SET NULL
		`); err != nil {
			return fmt.Errorf("add fk_exam_sessions_package: %w", err)
		}
	}
	return nil
}

// EnsureUserOnboardingSchema idempotently adds users.onboarding_completed_at
// so each user sees the first-time tutorial once across devices.
func EnsureUserOnboardingSchema(ctx context.Context, conn *sql.DB) error {
	hasCol, err := columnExists(ctx, conn, "users", "onboarding_completed_at")
	if err != nil {
		return err
	}
	if !hasCol {
		if _, err := conn.ExecContext(ctx, `
			ALTER TABLE users
			ADD COLUMN onboarding_completed_at DATETIME(3) NULL AFTER password_hash
		`); err != nil {
			return fmt.Errorf("add users.onboarding_completed_at column: %w", err)
		}
	}
	return nil
}

// EnsureUserGoogleAuthSchema idempotently allows nullable users.password_hash
// and adds a unique nullable users.google_id column for Google OAuth sign-in.
func EnsureUserGoogleAuthSchema(ctx context.Context, conn *sql.DB) error {
	var isNullable string
	if err := conn.QueryRowContext(ctx, `
		SELECT IS_NULLABLE
		FROM information_schema.COLUMNS
		WHERE TABLE_SCHEMA = DATABASE()
		  AND TABLE_NAME = 'users'
		  AND COLUMN_NAME = 'password_hash'
	`).Scan(&isNullable); err != nil {
		return fmt.Errorf("inspect users.password_hash nullability: %w", err)
	}
	if strings.ToUpper(isNullable) != "YES" {
		if _, err := conn.ExecContext(ctx, `
			ALTER TABLE users
			MODIFY COLUMN password_hash VARCHAR(255) NULL
		`); err != nil {
			return fmt.Errorf("make users.password_hash nullable: %w", err)
		}
	}

	hasGoogleID, err := columnExists(ctx, conn, "users", "google_id")
	if err != nil {
		return err
	}
	if !hasGoogleID {
		if _, err := conn.ExecContext(ctx, `
			ALTER TABLE users
			ADD COLUMN google_id VARCHAR(64) NULL AFTER email
		`); err != nil {
			return fmt.Errorf("add users.google_id column: %w", err)
		}
	}

	hasIndex, err := indexExists(ctx, conn, "users", "uq_users_google_id")
	if err != nil {
		return err
	}
	if !hasIndex {
		if _, err := conn.ExecContext(ctx, `
			ALTER TABLE users
			ADD UNIQUE KEY uq_users_google_id (google_id)
		`); err != nil {
			return fmt.Errorf("add uq_users_google_id unique key: %w", err)
		}
	}

	hasAvatarURL, err := columnExists(ctx, conn, "users", "avatar_url")
	if err != nil {
		return err
	}
	if !hasAvatarURL {
		if _, err := conn.ExecContext(ctx, `
			ALTER TABLE users
			ADD COLUMN avatar_url VARCHAR(512) NULL AFTER google_id
		`); err != nil {
			return fmt.Errorf("add users.avatar_url column: %w", err)
		}
	}
	return nil
}

// EnsurePerformanceIndexesSchema idempotently adds targeted composite and
// single-column indexes used by admin counts, practice leaderboard, question
// pooling/listing, approved packages, and admin user listing.
func EnsurePerformanceIndexesSchema(ctx context.Context, conn *sql.DB) error {
	indexes := []struct {
		table   string
		name    string
		columns string
	}{
		{table: "exam_sessions", name: "idx_exam_sessions_status", columns: "(status)"},
		{table: "exam_sessions", name: "idx_exam_sessions_practice_lb", columns: "(mode, status, category_filter, finished_at)"},
		{table: "questions", name: "idx_questions_active_pool", columns: "(deleted_at, is_active, category, created_at)"},
		{table: "questions", name: "idx_questions_user_active", columns: "(deleted_at, user_id, created_at)"},
		{table: "question_packages", name: "idx_qpackages_active_created", columns: "(deleted_at, is_active, created_at)"},
		{table: "users", name: "idx_users_created_at", columns: "(created_at)"},
	}

	for _, idx := range indexes {
		exists, err := indexExists(ctx, conn, idx.table, idx.name)
		if err != nil {
			return err
		}
		if exists {
			continue
		}
		query := fmt.Sprintf("ALTER TABLE %s ADD KEY %s %s", idx.table, idx.name, idx.columns)
		if _, err := conn.ExecContext(ctx, query); err != nil {
			return fmt.Errorf("add index %s.%s: %w", idx.table, idx.name, err)
		}
	}
	return nil
}

func tableExists(ctx context.Context, conn *sql.DB, tableName string) (bool, error) {
	var count int
	err := conn.QueryRowContext(ctx, `
		SELECT COUNT(*)
		FROM information_schema.TABLES
		WHERE TABLE_SCHEMA = DATABASE()
		  AND TABLE_NAME = ?
	`, tableName).Scan(&count)
	if err != nil {
		return false, fmt.Errorf("check table %s: %w", tableName, err)
	}
	return count > 0, nil
}

func columnExists(ctx context.Context, conn *sql.DB, tableName, columnName string) (bool, error) {
	var count int
	err := conn.QueryRowContext(ctx, `
		SELECT COUNT(*)
		FROM information_schema.COLUMNS
		WHERE TABLE_SCHEMA = DATABASE()
		  AND TABLE_NAME = ?
		  AND COLUMN_NAME = ?
	`, tableName, columnName).Scan(&count)
	if err != nil {
		return false, fmt.Errorf("check column %s.%s: %w", tableName, columnName, err)
	}
	return count > 0, nil
}

func indexExists(ctx context.Context, conn *sql.DB, tableName, indexName string) (bool, error) {
	var count int
	err := conn.QueryRowContext(ctx, `
		SELECT COUNT(*)
		FROM information_schema.STATISTICS
		WHERE TABLE_SCHEMA = DATABASE()
		  AND TABLE_NAME = ?
		  AND INDEX_NAME = ?
	`, tableName, indexName).Scan(&count)
	if err != nil {
		return false, fmt.Errorf("check index %s.%s: %w", tableName, indexName, err)
	}
	return count > 0, nil
}

func constraintExists(ctx context.Context, conn *sql.DB, tableName, constraintName string) (bool, error) {
	var count int
	err := conn.QueryRowContext(ctx, `
		SELECT COUNT(*)
		FROM information_schema.TABLE_CONSTRAINTS
		WHERE TABLE_SCHEMA = DATABASE()
		  AND TABLE_NAME = ?
		  AND CONSTRAINT_NAME = ?
	`, tableName, constraintName).Scan(&count)
	if err != nil {
		return false, fmt.Errorf("check constraint %s.%s: %w", tableName, constraintName, err)
	}
	return count > 0, nil
}
