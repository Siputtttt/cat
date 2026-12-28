package store

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"math/rand/v2"
	"net/url"
	"sort"
	"strings"
	"time"

	"github.com/go-sql-driver/mysql"

	"github.com/Siputtttt/cat/backend/internal/auth"
	"github.com/Siputtttt/cat/backend/internal/config"
	"github.com/Siputtttt/cat/backend/internal/domain"
)

const (
	defaultConfigCode = "umum"
	maxScorePerItem   = 5
)

// MySQLStore implements persistence for users, question banks, exams, and leaderboard.
type MySQLStore struct {
	db *sql.DB
}

func NewMySQLStore(db *sql.DB) *MySQLStore {
	return &MySQLStore{db: db}
}

func (s *MySQLStore) Ping(ctx context.Context) error {
	return s.db.PingContext(ctx)
}

func (s *MySQLStore) CountQuestions(ctx context.Context) (int, error) {
	var total int
	err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM questions WHERE deleted_at IS NULL`).Scan(&total)
	return total, err
}

func (s *MySQLStore) SeedDefaultSKDConfig(ctx context.Context) error {
	_, err := s.db.ExecContext(ctx, `
		INSERT INTO skd_configs (code, formation, duration_minutes, twk_count, twk_pg, tiu_count, tiu_pg, tkp_count, tkp_pg)
		VALUES (?, 'Umum', 100, 30, 65, 35, 80, 45, 166)
		ON DUPLICATE KEY UPDATE code = code
	`, defaultConfigCode)
	return err
}

func (s *MySQLStore) GetSKDConfig(ctx context.Context, code string) (SKDConfig, error) {
	if code == "" {
		code = defaultConfigCode
	}
	var cfgCode, formation string
	var duration, twkCount, twkPG, tiuCount, tiuPG, tkpCount, tkpPG int
	var activePkgID, activePkgTitle sql.NullString
	var updatedAt sql.NullTime
	err := s.db.QueryRowContext(ctx, `
		SELECT sc.code, sc.formation, sc.duration_minutes,
		       sc.twk_count, sc.twk_pg, sc.tiu_count, sc.tiu_pg, sc.tkp_count, sc.tkp_pg,
		       qp.id, qp.title, sc.updated_at
		FROM skd_configs sc
		LEFT JOIN question_packages qp
		       ON qp.id = sc.active_package_id
		      AND qp.is_active = 1
		      AND qp.deleted_at IS NULL
		WHERE sc.code = ?
	`, code).Scan(
		&cfgCode, &formation, &duration,
		&twkCount, &twkPG, &tiuCount, &tiuPG, &tkpCount, &tkpPG,
		&activePkgID, &activePkgTitle, &updatedAt,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return SKDConfig{}, ErrNotFound
	}
	if err != nil {
		return SKDConfig{}, err
	}

	var activePkgIDPtr, activePkgTitlePtr *string
	if activePkgID.Valid && activePkgTitle.Valid {
		id := activePkgID.String
		title := activePkgTitle.String
		activePkgIDPtr = &id
		activePkgTitlePtr = &title
	}

	var updatedPtr *time.Time
	if updatedAt.Valid {
		t := updatedAt.Time
		updatedPtr = &t
	}

	return SKDConfig{
		Code:               cfgCode,
		Formation:          formation,
		DurationMinutes:    duration,
		TotalQuestions:     twkCount + tiuCount + tkpCount,
		TotalMaxScore:      (twkCount * maxScorePerItem) + (tiuCount * maxScorePerItem) + (tkpCount * maxScorePerItem),
		ActivePackageID:    activePkgIDPtr,
		ActivePackageTitle: activePkgTitlePtr,
		UpdatedAt:          updatedPtr,
		Subtests: []SubtestConfig{
			{
				Code:          domain.CategoryTWK,
				Name:          "Tes Wawasan Kebangsaan",
				QuestionCount: twkCount,
				MaxScore:      twkCount * maxScorePerItem,
				PassingGrade:  twkPG,
				ScoringRule:   "Benar +5, Salah/Kosong 0",
			},
			{
				Code:          domain.CategoryTIU,
				Name:          "Tes Intelegensia Umum",
				QuestionCount: tiuCount,
				MaxScore:      tiuCount * maxScorePerItem,
				PassingGrade:  tiuPG,
				ScoringRule:   "Benar +5, Salah/Kosong 0",
			},
			{
				Code:          domain.CategoryTKP,
				Name:          "Tes Karakteristik Pribadi",
				QuestionCount: tkpCount,
				MaxScore:      tkpCount * maxScorePerItem,
				PassingGrade:  tkpPG,
				ScoringRule:   "Skala 1–5, Kosong 0",
			},
		},
	}, nil
}

// UpdateSKDConfig updates the target SKD configuration row and returns the refreshed config.
func (s *MySQLStore) UpdateSKDConfig(ctx context.Context, code string, in SKDConfigUpdate) (SKDConfig, error) {
	if code == "" {
		code = defaultConfigCode
	}
	var activePkgVal sql.NullString
	if in.ActivePackageID != nil {
		trimmed := strings.TrimSpace(*in.ActivePackageID)
		if trimmed != "" {
			var foundID string
			err := s.db.QueryRowContext(ctx, `
				SELECT id
				FROM question_packages
				WHERE id = ? AND is_active = 1 AND deleted_at IS NULL
			`, trimmed).Scan(&foundID)
			if errors.Is(err, sql.ErrNoRows) {
				return SKDConfig{}, ErrInvalidInput
			}
			if err != nil {
				return SKDConfig{}, err
			}
			activePkgVal = sql.NullString{String: foundID, Valid: true}
		}
	}

	_, err := s.db.ExecContext(ctx, `
		UPDATE skd_configs
		SET formation = ?,
		    duration_minutes = ?,
		    twk_count = ?,
		    twk_pg = ?,
		    tiu_count = ?,
		    tiu_pg = ?,
		    tkp_count = ?,
		    tkp_pg = ?,
		    active_package_id = ?
		WHERE code = ?
	`, in.Formation, in.DurationMinutes, in.TWKCount, in.TWKPG, in.TIUCount, in.TIUPG, in.TKPCount, in.TKPPG, activePkgVal, code)
	if err != nil {
		return SKDConfig{}, err
	}
	return s.GetSKDConfig(ctx, code)
}

func (s *MySQLStore) SeedQuestions(ctx context.Context, questions []domain.QuestionInput) error {
	for _, q := range questions {
		if err := domain.ValidateQuestion(q); err != nil {
			return err
		}
	}

	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()

	for _, q := range questions {
		diff := q.Difficulty
		if diff == "" {
			diff = "medium"
		}
		var userID sql.NullString
		if q.UserID != nil && strings.TrimSpace(*q.UserID) != "" {
			userID = sql.NullString{String: strings.TrimSpace(*q.UserID), Valid: true}
		}
		var img sql.NullString
		if q.ImageURL != nil && strings.TrimSpace(*q.ImageURL) != "" {
			img = sql.NullString{String: strings.TrimSpace(*q.ImageURL), Valid: true}
		}

		optsJSON, err := marshalSortedOptions(q.Options)
		if err != nil {
			return err
		}

		_, err = tx.ExecContext(ctx, `
			INSERT INTO questions (id, user_id, category, topic, difficulty, prompt, image_url, options, explanation, is_active)
			VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
			ON DUPLICATE KEY UPDATE
				user_id = COALESCE(VALUES(user_id), user_id),
				category = VALUES(category),
				topic = VALUES(topic),
				difficulty = VALUES(difficulty),
				prompt = VALUES(prompt),
				image_url = VALUES(image_url),
				options = VALUES(options),
				explanation = VALUES(explanation)
		`, q.ID, userID, q.Category, q.Topic, diff, q.Prompt, img, optsJSON, q.Explanation, domain.QuestionStatusActive)
		if err != nil {
			return err
		}
	}

	return tx.Commit()
}

func (s *MySQLStore) CreateUser(ctx context.Context, name, email, passwordHash string) (auth.User, error) {
	id, err := auth.NewID()
	if err != nil {
		return auth.User{}, err
	}
	now := config.Now()
	_, err = s.db.ExecContext(ctx, `
		INSERT INTO users (id, name, email, role_id, password_hash, created_at)
		VALUES (?, ?, ?, ?, ?, ?)
	`, id, name, email, auth.RoleIDUser, passwordHash, now)
	if err != nil {
		var mysqlErr *mysql.MySQLError
		if errors.As(err, &mysqlErr) && mysqlErr.Number == 1062 {
			return auth.User{}, ErrDuplicate
		}
		return auth.User{}, err
	}
	return auth.User{ID: id, Name: name, Email: email, RoleID: auth.RoleIDUser, Role: auth.RoleUser, CreatedAt: now}, nil
}

// EnsurePrivilegedUser creates a superadmin account if missing, or updates its role_id if needed.
func (s *MySQLStore) EnsurePrivilegedUser(ctx context.Context, name, email, passwordHash, role string) error {
	if !auth.IsSuperAdminRole(role) {
		return ErrInvalidInput
	}
	roleID, ok := auth.RoleIDByCode(role)
	if !ok {
		return ErrInvalidInput
	}
	existing, err := s.GetUserByEmail(ctx, email)
	if err == nil {
		if existing.RoleID == roleID {
			return nil
		}
		_, err = s.db.ExecContext(ctx, `UPDATE users SET role_id = ? WHERE id = ?`, roleID, existing.ID)
		return err
	}
	if !errors.Is(err, ErrNotFound) {
		return err
	}

	id, err := auth.NewID()
	if err != nil {
		return err
	}
	now := config.Now()
	_, err = s.db.ExecContext(ctx, `
		INSERT INTO users (id, name, email, role_id, password_hash, created_at)
		VALUES (?, ?, ?, ?, ?, ?)
	`, id, name, email, roleID, passwordHash, now)
	return err
}

func (s *MySQLStore) GetUserByEmail(ctx context.Context, email string) (UserRow, error) {
	var u UserRow
	var googleID sql.NullString
	var avatarURL sql.NullString
	var passwordHash sql.NullString
	var onboardingAt sql.NullTime
	err := s.db.QueryRowContext(ctx, `
		SELECT u.id, u.name, u.email, u.google_id, u.avatar_url, u.role_id, r.code, u.password_hash, u.onboarding_completed_at, u.created_at
		FROM users u
		JOIN roles r ON r.id = u.role_id
		WHERE u.email = ?
	`, email).Scan(&u.ID, &u.Name, &u.Email, &googleID, &avatarURL, &u.RoleID, &u.Role, &passwordHash, &onboardingAt, &u.CreatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return UserRow{}, ErrNotFound
	}
	if err != nil {
		return UserRow{}, err
	}
	if googleID.Valid {
		u.GoogleID = googleID.String
	}
	if avatarURL.Valid {
		a := avatarURL.String
		u.AvatarURL = &a
	}
	if passwordHash.Valid {
		u.PasswordHash = passwordHash.String
	}
	if onboardingAt.Valid {
		t := onboardingAt.Time
		u.OnboardingCompletedAt = &t
	}
	return u, nil
}

// FindOrCreateGoogleUser looks up a user by Google subject ID, safely links an existing
// verified email account if unlinked, refreshes avatar_url when provided, or creates a new regular user.
func (s *MySQLStore) FindOrCreateGoogleUser(ctx context.Context, googleID, name, email, avatarURL string) (auth.User, bool, error) {
	googleID = strings.TrimSpace(googleID)
	email = strings.ToLower(strings.TrimSpace(email))
	if googleID == "" || email == "" {
		return auth.User{}, false, ErrInvalidInput
	}
	displayName := sanitizeGoogleDisplayName(name, email)
	cleanAvatar := sanitizeAvatarURL(avatarURL)
	var avatarArg sql.NullString
	if cleanAvatar != nil {
		avatarArg = sql.NullString{String: *cleanAvatar, Valid: true}
	}

	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return auth.User{}, false, err
	}
	defer func() { _ = tx.Rollback() }()

	if u, found, err := findAuthUserByGoogleIDTx(ctx, tx, googleID); err != nil {
		return auth.User{}, false, err
	} else if found {
		if cleanAvatar != nil && (u.AvatarURL == nil || *u.AvatarURL != *cleanAvatar) {
			if _, err := tx.ExecContext(ctx, `UPDATE users SET avatar_url = ? WHERE id = ?`, avatarArg, u.ID); err != nil {
				return auth.User{}, false, err
			}
			u.AvatarURL = cleanAvatar
		}
		if err := tx.Commit(); err != nil {
			return auth.User{}, false, err
		}
		return u, false, nil
	}

	var existingID, existingName, existingEmail, existingRole string
	var existingRoleID uint8
	var existingGoogleID sql.NullString
	var existingAvatar sql.NullString
	var existingOnboarding sql.NullTime
	var existingCreatedAt time.Time
	err = tx.QueryRowContext(ctx, `
		SELECT u.id, u.name, u.email, u.google_id, u.avatar_url, u.role_id, r.code, u.onboarding_completed_at, u.created_at
		FROM users u
		JOIN roles r ON r.id = u.role_id
		WHERE u.email = ?
		FOR UPDATE
	`, email).Scan(&existingID, &existingName, &existingEmail, &existingGoogleID, &existingAvatar, &existingRoleID, &existingRole, &existingOnboarding, &existingCreatedAt)
	if err == nil {
		if existingGoogleID.Valid && existingGoogleID.String != "" && existingGoogleID.String != googleID {
			return auth.User{}, false, ErrConflict
		}
		if !existingGoogleID.Valid || existingGoogleID.String == "" {
			if cleanAvatar != nil {
				if _, err := tx.ExecContext(ctx, `
					UPDATE users SET google_id = ?, avatar_url = ? WHERE id = ? AND google_id IS NULL
				`, googleID, avatarArg, existingID); err != nil {
					var mysqlErr *mysql.MySQLError
					if errors.As(err, &mysqlErr) && mysqlErr.Number == 1062 {
						return auth.User{}, false, ErrConflict
					}
					return auth.User{}, false, err
				}
				existingAvatar = avatarArg
			} else if _, err := tx.ExecContext(ctx, `
				UPDATE users SET google_id = ? WHERE id = ? AND google_id IS NULL
			`, googleID, existingID); err != nil {
				var mysqlErr *mysql.MySQLError
				if errors.As(err, &mysqlErr) && mysqlErr.Number == 1062 {
					return auth.User{}, false, ErrConflict
				}
				return auth.User{}, false, err
			}
		} else if cleanAvatar != nil && (!existingAvatar.Valid || existingAvatar.String != *cleanAvatar) {
			if _, err := tx.ExecContext(ctx, `UPDATE users SET avatar_url = ? WHERE id = ?`, avatarArg, existingID); err != nil {
				return auth.User{}, false, err
			}
			existingAvatar = avatarArg
		}
		if err := tx.Commit(); err != nil {
			return auth.User{}, false, err
		}
		u := auth.User{
			ID:        existingID,
			Name:      existingName,
			Email:     existingEmail,
			RoleID:    existingRoleID,
			Role:      existingRole,
			CreatedAt: existingCreatedAt,
		}
		if existingAvatar.Valid {
			a := existingAvatar.String
			u.AvatarURL = &a
		}
		if existingOnboarding.Valid {
			t := existingOnboarding.Time
			u.OnboardingCompletedAt = &t
		}
		return u, false, nil
	}
	if !errors.Is(err, sql.ErrNoRows) {
		return auth.User{}, false, err
	}

	id, err := auth.NewID()
	if err != nil {
		return auth.User{}, false, err
	}
	now := config.Now()
	_, err = tx.ExecContext(ctx, `
		INSERT INTO users (id, name, email, google_id, avatar_url, role_id, password_hash, created_at)
		VALUES (?, ?, ?, ?, ?, ?, NULL, ?)
	`, id, displayName, email, googleID, avatarArg, auth.RoleIDUser, now)
	if err != nil {
		var mysqlErr *mysql.MySQLError
		if errors.As(err, &mysqlErr) && mysqlErr.Number == 1062 {
			_ = tx.Rollback()
			if u, found, lookupErr := s.findAuthUserByGoogleID(ctx, googleID); lookupErr == nil && found {
				return u, false, nil
			}
			return auth.User{}, false, ErrDuplicate
		}
		return auth.User{}, false, err
	}

	if err := tx.Commit(); err != nil {
		return auth.User{}, false, err
	}
	return auth.User{
		ID:        id,
		Name:      displayName,
		Email:     email,
		AvatarURL: cleanAvatar,
		RoleID:    auth.RoleIDUser,
		Role:      auth.RoleUser,
		CreatedAt: now,
	}, true, nil
}

func (s *MySQLStore) findAuthUserByGoogleID(ctx context.Context, googleID string) (auth.User, bool, error) {
	var u auth.User
	var avatarURL sql.NullString
	var onboardingAt sql.NullTime
	err := s.db.QueryRowContext(ctx, `
		SELECT u.id, u.name, u.email, u.avatar_url, u.role_id, r.code, u.onboarding_completed_at, u.created_at
		FROM users u
		JOIN roles r ON r.id = u.role_id
		WHERE u.google_id = ?
	`, googleID).Scan(&u.ID, &u.Name, &u.Email, &avatarURL, &u.RoleID, &u.Role, &onboardingAt, &u.CreatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return auth.User{}, false, nil
	}
	if err != nil {
		return auth.User{}, false, err
	}
	if avatarURL.Valid {
		a := avatarURL.String
		u.AvatarURL = &a
	}
	if onboardingAt.Valid {
		t := onboardingAt.Time
		u.OnboardingCompletedAt = &t
	}
	return u, true, nil
}

func findAuthUserByGoogleIDTx(ctx context.Context, tx *sql.Tx, googleID string) (auth.User, bool, error) {
	var u auth.User
	var avatarURL sql.NullString
	var onboardingAt sql.NullTime
	err := tx.QueryRowContext(ctx, `
		SELECT u.id, u.name, u.email, u.avatar_url, u.role_id, r.code, u.onboarding_completed_at, u.created_at
		FROM users u
		JOIN roles r ON r.id = u.role_id
		WHERE u.google_id = ?
	`, googleID).Scan(&u.ID, &u.Name, &u.Email, &avatarURL, &u.RoleID, &u.Role, &onboardingAt, &u.CreatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return auth.User{}, false, nil
	}
	if err != nil {
		return auth.User{}, false, err
	}
	if avatarURL.Valid {
		a := avatarURL.String
		u.AvatarURL = &a
	}
	if onboardingAt.Valid {
		t := onboardingAt.Time
		u.OnboardingCompletedAt = &t
	}
	return u, true, nil
}

func sanitizeAvatarURL(raw string) *string {
	clean := strings.TrimSpace(raw)
	if clean == "" || len(clean) > 512 {
		return nil
	}
	parsed, err := url.Parse(clean)
	if err != nil || parsed.Scheme != "https" || parsed.Host == "" {
		return nil
	}
	return &clean
}

func sanitizeGoogleDisplayName(name, email string) string {
	clean := strings.TrimSpace(name)
	if len([]rune(clean)) < 2 {
		local, _, _ := strings.Cut(email, "@")
		clean = strings.TrimSpace(local)
	}
	runes := []rune(clean)
	if len(runes) < 2 {
		return "Peserta"
	}
	if len(runes) > 100 {
		return string(runes[:100])
	}
	return clean
}

func (s *MySQLStore) CreateAuthSession(ctx context.Context, tokenHash, userID string, expiresAt time.Time) error {
	_, err := s.db.ExecContext(ctx, `
		INSERT INTO auth_sessions (token_hash, user_id, expires_at)
		VALUES (?, ?, ?)
	`, tokenHash, userID, expiresAt.In(config.JakartaLocation()))
	return err
}

func (s *MySQLStore) GetUserBySessionTokenHash(ctx context.Context, tokenHash string) (auth.User, error) {
	var u auth.User
	var avatarURL sql.NullString
	var onboardingAt sql.NullTime
	err := s.db.QueryRowContext(ctx, `
		SELECT u.id, u.name, u.email, u.avatar_url, u.role_id, r.code, u.onboarding_completed_at, u.created_at
		FROM auth_sessions s
		JOIN users u ON u.id = s.user_id
		JOIN roles r ON r.id = u.role_id
		WHERE s.token_hash = ? AND s.expires_at > NOW(3)
	`, tokenHash).Scan(&u.ID, &u.Name, &u.Email, &avatarURL, &u.RoleID, &u.Role, &onboardingAt, &u.CreatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return auth.User{}, ErrNotFound
	}
	if err != nil {
		return auth.User{}, err
	}
	if avatarURL.Valid {
		a := avatarURL.String
		u.AvatarURL = &a
	}
	if onboardingAt.Valid {
		t := onboardingAt.Time
		u.OnboardingCompletedAt = &t
	}
	return u, nil
}

// CompleteUserOnboarding idempotently records when the user finished or dismissed onboarding.
func (s *MySQLStore) CompleteUserOnboarding(ctx context.Context, userID string) (time.Time, error) {
	now := config.Now()
	res, err := s.db.ExecContext(ctx, `
		UPDATE users
		SET onboarding_completed_at = COALESCE(onboarding_completed_at, ?)
		WHERE id = ?
	`, now, userID)
	if err != nil {
		return time.Time{}, err
	}
	var completedAt sql.NullTime
	if err := s.db.QueryRowContext(ctx, `
		SELECT onboarding_completed_at FROM users WHERE id = ?
	`, userID).Scan(&completedAt); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return time.Time{}, ErrNotFound
		}
		return time.Time{}, err
	}
	if completedAt.Valid {
		return completedAt.Time, nil
	}
	if rows, _ := res.RowsAffected(); rows == 0 {
		return time.Time{}, ErrNotFound
	}
	return now, nil
}

func (s *MySQLStore) DeleteAuthSession(ctx context.Context, tokenHash string) error {
	_, err := s.db.ExecContext(ctx, `DELETE FROM auth_sessions WHERE token_hash = ?`, tokenHash)
	return err
}

func (s *MySQLStore) ListAdminUsers(ctx context.Context) ([]AdminUserEntry, error) {
	rows, err := s.db.QueryContext(ctx, `
		SELECT
			u.id,
			u.name,
			u.email,
			u.role_id,
			r.code,
			(SELECT COUNT(*) FROM exam_sessions es WHERE es.user_id = u.id) AS total_sessions,
			u.created_at,
			(SELECT MAX(tl.created_at) FROM traffic_logs tl WHERE tl.user_id = u.id) AS last_active_at
		FROM users u
		JOIN roles r ON r.id = u.role_id
		ORDER BY u.created_at DESC
	`)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()

	items := make([]AdminUserEntry, 0)
	for rows.Next() {
		var u AdminUserEntry
		var lastActive sql.NullTime
		if err := rows.Scan(
			&u.ID,
			&u.Name,
			&u.Email,
			&u.RoleID,
			&u.Role,
			&u.TotalSessions,
			&u.CreatedAt,
			&lastActive,
		); err != nil {
			return nil, err
		}
		if lastActive.Valid {
			t := lastActive.Time
			u.LastActiveAt = &t
		}
		items = append(items, u)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return items, nil
}

func (s *MySQLStore) CreateAdminUser(ctx context.Context, params AdminCreateUserParams) (AdminUserEntry, error) {
	roleID, ok := auth.RoleIDByCode(params.Role)
	if !ok {
		return AdminUserEntry{}, ErrInvalidInput
	}
	id, err := auth.NewID()
	if err != nil {
		return AdminUserEntry{}, err
	}
	now := config.Now()
	_, err = s.db.ExecContext(ctx, `
		INSERT INTO users (id, name, email, role_id, password_hash, created_at)
		VALUES (?, ?, ?, ?, ?, ?)
	`, id, params.Name, params.Email, roleID, params.PasswordHash, now)
	if err != nil {
		var mysqlErr *mysql.MySQLError
		if errors.As(err, &mysqlErr) && mysqlErr.Number == 1062 {
			return AdminUserEntry{}, ErrDuplicate
		}
		return AdminUserEntry{}, err
	}
	return AdminUserEntry{
		ID:            id,
		Name:          params.Name,
		Email:         params.Email,
		RoleID:        roleID,
		Role:          params.Role,
		TotalSessions: 0,
		CreatedAt:     now,
	}, nil
}

func (s *MySQLStore) UpdateAdminUser(ctx context.Context, params AdminUpdateUserParams) (AdminUserEntry, error) {
	roleID, ok := auth.RoleIDByCode(params.Role)
	if !ok {
		return AdminUserEntry{}, ErrInvalidInput
	}

	var res sql.Result
	var err error
	if params.PasswordHash != "" {
		res, err = s.db.ExecContext(ctx, `
			UPDATE users
			SET name = ?, email = ?, role_id = ?, password_hash = ?
			WHERE id = ?
		`, params.Name, params.Email, roleID, params.PasswordHash, params.ID)
	} else {
		res, err = s.db.ExecContext(ctx, `
			UPDATE users
			SET name = ?, email = ?, role_id = ?
			WHERE id = ?
		`, params.Name, params.Email, roleID, params.ID)
	}
	if err != nil {
		var mysqlErr *mysql.MySQLError
		if errors.As(err, &mysqlErr) && mysqlErr.Number == 1062 {
			return AdminUserEntry{}, ErrDuplicate
		}
		return AdminUserEntry{}, err
	}
	if affected, _ := res.RowsAffected(); affected == 0 {
		var exists int
		if qErr := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM users WHERE id = ?`, params.ID).Scan(&exists); qErr != nil {
			return AdminUserEntry{}, qErr
		}
		if exists == 0 {
			return AdminUserEntry{}, ErrNotFound
		}
	}

	var u AdminUserEntry
	var lastActive sql.NullTime
	err = s.db.QueryRowContext(ctx, `
		SELECT
			u.id,
			u.name,
			u.email,
			u.role_id,
			r.code,
			(SELECT COUNT(*) FROM exam_sessions es WHERE es.user_id = u.id) AS total_sessions,
			u.created_at,
			(SELECT MAX(tl.created_at) FROM traffic_logs tl WHERE tl.user_id = u.id) AS last_active_at
		FROM users u
		JOIN roles r ON r.id = u.role_id
		WHERE u.id = ?
	`, params.ID).Scan(&u.ID, &u.Name, &u.Email, &u.RoleID, &u.Role, &u.TotalSessions, &u.CreatedAt, &lastActive)
	if errors.Is(err, sql.ErrNoRows) {
		return AdminUserEntry{}, ErrNotFound
	}
	if err != nil {
		return AdminUserEntry{}, err
	}
	if lastActive.Valid {
		t := lastActive.Time
		u.LastActiveAt = &t
	}
	return u, nil
}

func (s *MySQLStore) DeleteAdminUser(ctx context.Context, id string) error {
	res, err := s.db.ExecContext(ctx, `DELETE FROM users WHERE id = ?`, id)
	if err != nil {
		return err
	}
	affected, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if affected == 0 {
		return ErrNotFound
	}
	return nil
}

func (s *MySQLStore) CreateExamSession(ctx context.Context, params CreateSessionParams) (SessionSummary, error) {
	cfg, err := s.GetSKDConfig(ctx, defaultConfigCode)
	if err != nil {
		return SessionSummary{}, err
	}

	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return SessionSummary{}, err
	}
	defer func() { _ = tx.Rollback() }()

	var questionIDs []string
	var title string
	var durationMinutes int
	var catFilter sql.NullString
	var packageID sql.NullString
	pg := domain.PassingGrades{
		TWK: cfg.Subtests[0].PassingGrade,
		TIU: cfg.Subtests[1].PassingGrade,
		TKP: cfg.Subtests[2].PassingGrade,
	}

	switch params.Mode {
	case domain.ModeTryoutSKD:
		explicitPkgID := strings.TrimSpace(params.PackageID)
		targetPkgID := explicitPkgID
		if targetPkgID == "" && cfg.ActivePackageID != nil && *cfg.ActivePackageID != "" {
			targetPkgID = *cfg.ActivePackageID
		}
		if targetPkgID != "" {
			pkgTitle, pkgDuration, pkgQIDs, err := loadActivePackageQuestionsTx(ctx, tx, targetPkgID)
			if err != nil {
				if errors.Is(err, ErrNotFound) && explicitPkgID == "" {
					return SessionSummary{}, ErrNoQuestions
				}
				return SessionSummary{}, err
			}
			if len(pkgQIDs) == 0 {
				return SessionSummary{}, ErrNoQuestions
			}
			questionIDs = pkgQIDs
			packageID = sql.NullString{String: targetPkgID, Valid: true}
			title = clampRunes(fmt.Sprintf("Tryout SKD: %s", pkgTitle), 160)
			baseDuration := cfg.DurationMinutes
			if pkgDuration >= 10 && pkgDuration <= 300 {
				baseDuration = pkgDuration
			}
			if len(questionIDs) < cfg.TotalQuestions {
				pg = scalePassingGrades(ctx, tx, questionIDs, pg, cfg)
				durationMinutes = max(25, (len(questionIDs)*baseDuration)/cfg.TotalQuestions)
			} else {
				durationMinutes = baseDuration
			}
		} else {
			for _, sub := range cfg.Subtests {
				ids, err := pickRandomQuestions(ctx, tx, sub.Code, sub.QuestionCount)
				if err != nil {
					return SessionSummary{}, err
				}
				questionIDs = append(questionIDs, ids...)
			}
			if len(questionIDs) == 0 {
				return SessionSummary{}, ErrNoQuestions
			}
			// Scale passing grades proportionally only when starter bank is smaller than full 110-question SKD.
			if len(questionIDs) < cfg.TotalQuestions {
				pg = scalePassingGrades(ctx, tx, questionIDs, pg, cfg)
				title = fmt.Sprintf("Tryout SKD Mini (%d Soal)", len(questionIDs))
				durationMinutes = max(10, (len(questionIDs)*cfg.DurationMinutes)/cfg.TotalQuestions)
				if durationMinutes < 25 {
					durationMinutes = 25
				}
			} else {
				title = "Tryout SKD Penuh"
				durationMinutes = cfg.DurationMinutes
			}
		}

	case domain.ModePractice:
		if strings.TrimSpace(params.PackageID) != "" {
			return SessionSummary{}, ErrInvalidInput
		}
		if !domain.IsValidCategory(params.CategoryFilter) {
			return SessionSummary{}, ErrInvalidInput
		}
		count := params.QuestionCount
		if count <= 0 {
			count = 10
		}
		if count > 45 {
			count = 45
		}
		ids, err := pickRandomQuestions(ctx, tx, params.CategoryFilter, count)
		if err != nil {
			return SessionSummary{}, err
		}
		if len(ids) == 0 {
			return SessionSummary{}, ErrNoQuestions
		}
		questionIDs = ids
		catFilter = sql.NullString{String: params.CategoryFilter, Valid: true}
		title = fmt.Sprintf("Latihan %s (%d Soal)", params.CategoryFilter, len(ids))
		durationMinutes = params.DurationMinutes
		if durationMinutes <= 0 {
			durationMinutes = max(10, len(ids)*2)
		}
		if durationMinutes > 180 {
			durationMinutes = 180
		}
		pg = domain.PassingGrades{}

	default:
		return SessionSummary{}, ErrInvalidInput
	}

	sessionID, err := auth.NewID()
	if err != nil {
		return SessionSummary{}, err
	}
	now := config.Now()
	expiresAt := now.Add(time.Duration(durationMinutes) * time.Minute)

	_, err = tx.ExecContext(ctx, `
		INSERT INTO exam_sessions (
			id, user_id, config_code, package_id, mode, category_filter, title, status,
			total_questions, duration_minutes, started_at, expires_at,
			twk_pg, tiu_pg, tkp_pg
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
	`, sessionID, params.UserID, defaultConfigCode, packageID, params.Mode, catFilter, title,
		domain.StatusActive, len(questionIDs), durationMinutes, now, expiresAt,
		pg.TWK, pg.TIU, pg.TKP)
	if err != nil {
		return SessionSummary{}, err
	}

	for i, qid := range questionIDs {
		_, err := tx.ExecContext(ctx, `
			INSERT INTO exam_session_questions (session_id, question_id, position)
			VALUES (?, ?, ?)
		`, sessionID, qid, i+1)
		if err != nil {
			return SessionSummary{}, err
		}
	}

	if err := tx.Commit(); err != nil {
		return SessionSummary{}, err
	}

	var cf *string
	if catFilter.Valid {
		v := catFilter.String
		cf = &v
	}
	var pkgPtr *string
	if packageID.Valid {
		v := packageID.String
		pkgPtr = &v
	}
	return SessionSummary{
		ID:              sessionID,
		PackageID:       pkgPtr,
		Mode:            params.Mode,
		CategoryFilter:  cf,
		Title:           title,
		Status:          domain.StatusActive,
		TotalQuestions:  len(questionIDs),
		DurationMinutes: durationMinutes,
		StartedAt:       now,
		ExpiresAt:       expiresAt,
		PassingGrades:   pg,
	}, nil
}

func loadActivePackageQuestionsTx(ctx context.Context, tx *sql.Tx, packageID string) (string, int, []string, error) {
	var title string
	var durationMinutes int
	var rawIDs []byte
	err := tx.QueryRowContext(ctx, `
		SELECT title, duration_minutes, question_ids
		FROM question_packages
		WHERE id = ? AND is_active = 1 AND deleted_at IS NULL
	`, packageID).Scan(&title, &durationMinutes, &rawIDs)
	if errors.Is(err, sql.ErrNoRows) {
		return "", 0, nil, ErrNotFound
	}
	if err != nil {
		return "", 0, nil, err
	}

	var qids []string
	if len(rawIDs) > 0 {
		if err := json.Unmarshal(rawIDs, &qids); err != nil {
			return "", 0, nil, err
		}
	}
	if len(qids) == 0 {
		return title, durationMinutes, nil, nil
	}

	// Verify questions still exist (not soft-deleted) while preserving package order.
	placeholders, args := buildIDPlaceholders(qids)
	rows, err := tx.QueryContext(ctx, `
		SELECT id FROM questions
		WHERE id IN (`+placeholders+`) AND deleted_at IS NULL
	`, args...)
	if err != nil {
		return "", 0, nil, err
	}
	defer rows.Close()

	validSet := make(map[string]struct{}, len(qids))
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			return "", 0, nil, err
		}
		validSet[id] = struct{}{}
	}
	if err := rows.Err(); err != nil {
		return "", 0, nil, err
	}

	filtered := make([]string, 0, len(validSet))
	seen := make(map[string]struct{}, len(validSet))
	for _, id := range qids {
		if _, ok := validSet[id]; !ok {
			continue
		}
		if _, dup := seen[id]; dup {
			continue
		}
		seen[id] = struct{}{}
		filtered = append(filtered, id)
	}
	return title, durationMinutes, filtered, nil
}

func clampRunes(s string, maxLen int) string {
	runes := []rune(s)
	if len(runes) <= maxLen {
		return s
	}
	return string(runes[:maxLen])
}

func pickRandomQuestions(ctx context.Context, tx *sql.Tx, category string, limit int) ([]string, error) {
	if limit <= 0 {
		return nil, nil
	}
	rows, err := tx.QueryContext(ctx, `
		SELECT id FROM questions
		WHERE category = ? AND is_active = 1 AND deleted_at IS NULL
	`, category)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var ids []string
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			return nil, err
		}
		ids = append(ids, id)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	if len(ids) <= limit {
		rand.Shuffle(len(ids), func(i, j int) { ids[i], ids[j] = ids[j], ids[i] })
		return ids, nil
	}
	// Partial Fisher-Yates avoids MySQL ORDER BY RAND() temp tables/filesort.
	for i := 0; i < limit; i++ {
		j := i + rand.IntN(len(ids)-i)
		ids[i], ids[j] = ids[j], ids[i]
	}
	return ids[:limit], nil
}

func scalePassingGrades(ctx context.Context, tx *sql.Tx, qids []string, base domain.PassingGrades, cfg SKDConfig) domain.PassingGrades {
	counts := map[string]int{}
	if len(qids) > 0 {
		placeholders := strings.TrimRight(strings.Repeat("?,", len(qids)), ",")
		args := make([]any, len(qids))
		for i, qid := range qids {
			args[i] = qid
		}
		rows, err := tx.QueryContext(ctx, `
			SELECT category, COUNT(*)
			FROM questions
			WHERE id IN (`+placeholders+`)
			GROUP BY category
		`, args...)
		if err == nil {
			for rows.Next() {
				var cat string
				var n int
				if scanErr := rows.Scan(&cat, &n); scanErr == nil {
					counts[cat] = n
				}
			}
			_ = rows.Close()
		}
	}
	scale := func(actual, full, fullPG int) int {
		if actual <= 0 || full <= 0 {
			return 0
		}
		return (actual*fullPG + full - 1) / full
	}
	return domain.PassingGrades{
		TWK: scale(counts[domain.CategoryTWK], cfg.Subtests[0].QuestionCount, base.TWK),
		TIU: scale(counts[domain.CategoryTIU], cfg.Subtests[1].QuestionCount, base.TIU),
		TKP: scale(counts[domain.CategoryTKP], cfg.Subtests[2].QuestionCount, base.TKP),
	}
}

func (s *MySQLStore) ListUserSessions(ctx context.Context, userID string, limit int) ([]SessionSummary, error) {
	if limit <= 0 || limit > 50 {
		limit = 20
	}
	rows, err := s.db.QueryContext(ctx, `
		SELECT id, package_id, mode, category_filter, title, status, total_questions, duration_minutes,
		       started_at, expires_at, finished_at,
		       twk_score, tiu_score, tkp_score, total_score, passed,
		       twk_pg, tiu_pg, tkp_pg
		FROM exam_sessions
		WHERE user_id = ?
		ORDER BY created_at DESC
		LIMIT ?
	`, userID, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	out := make([]SessionSummary, 0)
	for rows.Next() {
		item, err := scanSessionSummary(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, item)
	}
	return out, rows.Err()
}

func (s *MySQLStore) GetSessionDetail(ctx context.Context, sessionID, userID string) (SessionDetail, error) {
	summary, ownerID, err := s.loadSessionSummary(ctx, sessionID)
	if err != nil {
		return SessionDetail{}, err
	}
	if ownerID != userID {
		return SessionDetail{}, ErrForbidden
	}

	now := config.Now()
	if summary.Status == domain.StatusActive && now.After(summary.ExpiresAt) {
		summary, err = s.SubmitSession(ctx, sessionID, userID)
		if err != nil {
			return SessionDetail{}, err
		}
	}

	isFinished := summary.Status == domain.StatusFinished
	rows, err := s.db.QueryContext(ctx, `
		SELECT esq.position, q.id, q.category, q.topic, q.prompt, q.image_url, q.options, q.explanation,
		       esq.selected_key, esq.is_flagged
		FROM exam_session_questions esq
		JOIN questions q ON q.id = esq.question_id
		WHERE esq.session_id = ?
		ORDER BY esq.position ASC
	`, sessionID)
	if err != nil {
		return SessionDetail{}, err
	}
	defer rows.Close()

	questions := make([]SessionQuestionDTO, 0, summary.TotalQuestions)
	for rows.Next() {
		var q SessionQuestionDTO
		var img, sel sql.NullString
		var rawOpts []byte
		var explanation string
		var flagged int
		if err := rows.Scan(&q.Position, &q.ID, &q.Category, &q.Topic, &q.Prompt, &img, &rawOpts, &explanation, &sel, &flagged); err != nil {
			return SessionDetail{}, err
		}
		if img.Valid {
			v := img.String
			q.ImageURL = &v
		}
		if sel.Valid {
			v := sel.String
			q.SelectedKey = &v
		}
		q.IsFlagged = flagged == 1

		parsedOpts, err := unmarshalSortedOptions(rawOpts)
		if err != nil {
			return SessionDetail{}, err
		}

		// Strip score completely while session is active to prevent leaking answer keys.
		q.Options = make([]QuestionOptionDTO, 0, len(parsedOpts))
		var bestKey string
		var bestScore int
		scoreLookup := make(map[string]int, len(parsedOpts))
		for i, o := range parsedOpts {
			dto := QuestionOptionDTO{Key: o.Key, Text: o.Text}
			if isFinished {
				sVal := o.Score
				dto.Score = &sVal
				if i == 0 || o.Score > bestScore {
					bestKey = o.Key
					bestScore = o.Score
				}
				scoreLookup[o.Key] = o.Score
			}
			q.Options = append(q.Options, dto)
		}

		if isFinished {
			exp := explanation
			q.Explanation = &exp
			if bestKey != "" {
				k := bestKey
				q.CorrectKey = &k
			}
			earned := 0
			if q.SelectedKey != nil {
				earned = scoreLookup[*q.SelectedKey]
			}
			q.EarnedScore = &earned
		}
		questions = append(questions, q)
	}
	if err := rows.Err(); err != nil {
		return SessionDetail{}, err
	}

	remaining := 0
	if !isFinished {
		remaining = domain.RemainingSeconds(summary.ExpiresAt, now)
	}
	return SessionDetail{
		Session:          summary,
		ServerNow:        now,
		RemainingSeconds: remaining,
		Questions:        questions,
	}, nil
}

func (s *MySQLStore) SaveAnswer(ctx context.Context, sessionID, userID, questionID string, selectedKey *string, isFlagged bool) error {
	if selectedKey != nil && *selectedKey != "" && !domain.IsValidOptionKey(*selectedKey) {
		return ErrInvalidInput
	}

	var ownerID, status string
	var expiresAt time.Time
	err := s.db.QueryRowContext(ctx, `
		SELECT user_id, status, expires_at
		FROM exam_sessions WHERE id = ?
	`, sessionID).Scan(&ownerID, &status, &expiresAt)
	if errors.Is(err, sql.ErrNoRows) {
		return ErrNotFound
	}
	if err != nil {
		return err
	}
	if ownerID != userID {
		return ErrForbidden
	}
	if status != domain.StatusActive {
		return ErrNotActive
	}
	if config.Now().After(expiresAt.Add(domain.SubmitGraceWindow)) {
		_, _ = s.SubmitSession(ctx, sessionID, userID)
		return ErrExpired
	}

	var keyVal sql.NullString
	var answeredAt sql.NullTime
	if selectedKey != nil && *selectedKey != "" {
		keyVal = sql.NullString{String: *selectedKey, Valid: true}
		answeredAt = sql.NullTime{Time: config.Now(), Valid: true}
	}
	flagVal := 0
	if isFlagged {
		flagVal = 1
	}

	res, err := s.db.ExecContext(ctx, `
		UPDATE exam_session_questions
		SET selected_key = ?, is_flagged = ?, answered_at = ?
		WHERE session_id = ? AND question_id = ?
	`, keyVal, flagVal, answeredAt, sessionID, questionID)
	if err != nil {
		return err
	}
	affected, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if affected == 0 {
		// Distinguish "row unchanged" from "question not in session"
		var exists int
		if err := s.db.QueryRowContext(ctx, `
			SELECT 1 FROM exam_session_questions WHERE session_id = ? AND question_id = ?
		`, sessionID, questionID).Scan(&exists); errors.Is(err, sql.ErrNoRows) {
			return ErrNotFound
		}
	}
	return nil
}

// SaveAnswersBatch persists multiple answer/flag updates for an active session in one transaction.
func (s *MySQLStore) SaveAnswersBatch(ctx context.Context, sessionID, userID string, items []AnswerBatchItem) error {
	if len(items) == 0 {
		return nil
	}
	for _, item := range items {
		if strings.TrimSpace(item.QuestionID) == "" {
			return ErrInvalidInput
		}
		if item.SelectedKey != nil && *item.SelectedKey != "" && !domain.IsValidOptionKey(*item.SelectedKey) {
			return ErrInvalidInput
		}
	}

	var ownerID, status string
	var expiresAt time.Time
	err := s.db.QueryRowContext(ctx, `
		SELECT user_id, status, expires_at
		FROM exam_sessions WHERE id = ?
	`, sessionID).Scan(&ownerID, &status, &expiresAt)
	if errors.Is(err, sql.ErrNoRows) {
		return ErrNotFound
	}
	if err != nil {
		return err
	}
	if ownerID != userID {
		return ErrForbidden
	}
	if status != domain.StatusActive {
		return ErrNotActive
	}
	if config.Now().After(expiresAt.Add(domain.SubmitGraceWindow)) {
		_, _ = s.SubmitSession(ctx, sessionID, userID)
		return ErrExpired
	}

	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()

	stmt, err := tx.PrepareContext(ctx, `
		UPDATE exam_session_questions
		SET selected_key = ?, is_flagged = ?, answered_at = ?
		WHERE session_id = ? AND question_id = ?
	`)
	if err != nil {
		return err
	}
	defer func() { _ = stmt.Close() }()

	now := config.Now()
	for _, item := range items {
		var keyVal sql.NullString
		var answeredAt sql.NullTime
		if item.SelectedKey != nil && *item.SelectedKey != "" {
			keyVal = sql.NullString{String: *item.SelectedKey, Valid: true}
			answeredAt = sql.NullTime{Time: now, Valid: true}
		}
		flagVal := 0
		if item.IsFlagged {
			flagVal = 1
		}

		res, err := stmt.ExecContext(ctx, keyVal, flagVal, answeredAt, sessionID, item.QuestionID)
		if err != nil {
			return err
		}
		affected, err := res.RowsAffected()
		if err != nil {
			return err
		}
		if affected == 0 {
			var exists int
			if err := tx.QueryRowContext(ctx, `
				SELECT 1 FROM exam_session_questions WHERE session_id = ? AND question_id = ?
			`, sessionID, item.QuestionID).Scan(&exists); errors.Is(err, sql.ErrNoRows) {
				return ErrNotFound
			} else if err != nil {
				return err
			}
		}
	}

	return tx.Commit()
}

func (s *MySQLStore) SubmitSession(ctx context.Context, sessionID, userID string) (SessionSummary, error) {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return SessionSummary{}, err
	}
	defer func() { _ = tx.Rollback() }()

	var ownerID, mode, status string
	var pg domain.PassingGrades
	var expiresAt time.Time
	err = tx.QueryRowContext(ctx, `
		SELECT user_id, mode, status, expires_at, twk_pg, tiu_pg, tkp_pg
		FROM exam_sessions
		WHERE id = ?
		FOR UPDATE
	`, sessionID).Scan(&ownerID, &mode, &status, &expiresAt, &pg.TWK, &pg.TIU, &pg.TKP)
	if errors.Is(err, sql.ErrNoRows) {
		return SessionSummary{}, ErrNotFound
	}
	if err != nil {
		return SessionSummary{}, err
	}
	if ownerID != userID {
		return SessionSummary{}, ErrForbidden
	}

	if status == domain.StatusActive {
		rows, err := tx.QueryContext(ctx, `
			SELECT q.category, q.options, esq.selected_key
			FROM exam_session_questions esq
			JOIN questions q ON q.id = esq.question_id
			WHERE esq.session_id = ?
		`, sessionID)
		if err != nil {
			return SessionSummary{}, err
		}

		items := make([]domain.AnsweredItem, 0)
		for rows.Next() {
			var category string
			var rawOpts []byte
			var sel sql.NullString
			if err := rows.Scan(&category, &rawOpts, &sel); err != nil {
				_ = rows.Close()
				return SessionSummary{}, err
			}
			selectedScore := 0
			if sel.Valid {
				opts, err := unmarshalSortedOptions(rawOpts)
				if err != nil {
					_ = rows.Close()
					return SessionSummary{}, err
				}
				for _, opt := range opts {
					if opt.Key == sel.String {
						selectedScore = opt.Score
						break
					}
				}
			}
			items = append(items, domain.AnsweredItem{
				Category:      category,
				SelectedScore: selectedScore,
			})
		}
		if err := rows.Close(); err != nil {
			return SessionSummary{}, err
		}

		breakdown := domain.ComputeScore(items, pg, mode == domain.ModeTryoutSKD)
		finishedAt := config.Now()
		if finishedAt.After(expiresAt) {
			finishedAt = expiresAt
		}
		passedInt := 0
		if breakdown.Passed {
			passedInt = 1
		}

		_, err = tx.ExecContext(ctx, `
			UPDATE exam_sessions
			SET status = ?, finished_at = ?,
			    twk_score = ?, tiu_score = ?, tkp_score = ?, total_score = ?, passed = ?
			WHERE id = ?
		`, domain.StatusFinished, finishedAt,
			breakdown.TWKScore, breakdown.TIUScore, breakdown.TKPScore, breakdown.TotalScore, passedInt,
			sessionID)
		if err != nil {
			return SessionSummary{}, err
		}
	}

	if err := tx.Commit(); err != nil {
		return SessionSummary{}, err
	}
	summary, _, err := s.loadSessionSummary(ctx, sessionID)
	return summary, err
}

func (s *MySQLStore) GetLeaderboard(ctx context.Context, mode, packageFilter, categoryFilter string, limit int, currentUserID string) (LeaderboardResponse, error) {
	if mode != domain.ModeTryoutSKD && mode != domain.ModePractice {
		mode = domain.ModeTryoutSKD
	}
	if limit <= 0 || limit > 100 {
		limit = 20
	}
	packageFilter = strings.TrimSpace(packageFilter)
	categoryFilter = strings.ToUpper(strings.TrimSpace(categoryFilter))

	resp := LeaderboardResponse{
		Mode:     mode,
		Entries:  make([]LeaderboardEntry, 0),
		Packages: make([]LeaderboardPackageOption, 0),
	}

	conds := []string{"es.mode = ?", "es.status = 'finished'", "es.finished_at IS NOT NULL"}
	args := []any{mode}
	if mode == domain.ModeTryoutSKD {
		pkgs, err := s.listLeaderboardPackages(ctx)
		if err != nil {
			return LeaderboardResponse{}, err
		}
		resp.Packages = pkgs

		if packageFilter == "random" {
			conds = append(conds, "es.package_id IS NULL")
			v := "random"
			resp.PackageID = &v
		} else if packageFilter != "" {
			conds = append(conds, "es.package_id = ?")
			args = append(args, packageFilter)
			v := packageFilter
			resp.PackageID = &v
		}
	} else if mode == domain.ModePractice && domain.IsValidCategory(categoryFilter) {
		conds = append(conds, "es.category_filter = ?")
		args = append(args, categoryFilter)
		v := categoryFilter
		resp.Category = &v
	}

	// MySQL 8 window function ranks each user's single best finished attempt.
	query := `
		WITH ranked AS (
			SELECT
				es.user_id,
				u.name AS user_name,
				es.twk_score,
				es.tiu_score,
				es.tkp_score,
				es.total_score,
				es.total_questions,
				es.passed,
				TIMESTAMPDIFF(SECOND, es.started_at, es.finished_at) AS duration_seconds,
				es.finished_at,
				ROW_NUMBER() OVER (
					PARTITION BY es.user_id
					ORDER BY es.passed DESC, es.total_score DESC,
					         TIMESTAMPDIFF(SECOND, es.started_at, es.finished_at) ASC,
					         es.finished_at ASC
				) AS rn
			FROM exam_sessions es
			JOIN users u ON u.id = es.user_id
			WHERE ` + strings.Join(conds, " AND ") + `
		),
		best_per_user AS (
			SELECT
				ROW_NUMBER() OVER (
					ORDER BY passed DESC, total_score DESC, duration_seconds ASC, finished_at ASC
				) AS rank_num,
				user_id, user_name, twk_score, tiu_score, tkp_score, total_score,
				total_questions, passed, duration_seconds, finished_at
			FROM ranked
			WHERE rn = 1
		)
		SELECT rank_num, user_id, user_name, twk_score, tiu_score, tkp_score,
		       total_score, total_questions, passed, duration_seconds, finished_at
		FROM best_per_user
		WHERE rank_num <= ? OR user_id = ?
		ORDER BY rank_num ASC
	`

	args = append(args, limit, currentUserID)
	rows, err := s.db.QueryContext(ctx, query, args...)
	if err != nil {
		return LeaderboardResponse{}, err
	}
	defer rows.Close()

	for rows.Next() {
		var e LeaderboardEntry
		var passedInt int
		if err := rows.Scan(
			&e.Rank, &e.UserID, &e.UserName,
			&e.TWKScore, &e.TIUScore, &e.TKPScore,
			&e.TotalScore, &e.TotalQuestions, &passedInt,
			&e.DurationSeconds, &e.FinishedAt,
		); err != nil {
			return LeaderboardResponse{}, err
		}
		e.Passed = passedInt == 1
		e.IsMe = currentUserID != "" && e.UserID == currentUserID
		if e.Rank <= limit {
			resp.Entries = append(resp.Entries, e)
		}
		if e.IsMe {
			copyEntry := e
			resp.MyBest = &copyEntry
		}
	}
	return resp, rows.Err()
}

func (s *MySQLStore) listLeaderboardPackages(ctx context.Context) ([]LeaderboardPackageOption, error) {
	rows, err := s.db.QueryContext(ctx, `
		SELECT
			qp.id,
			qp.title,
			COUNT(DISTINCT es.user_id) AS participant_count,
			CASE WHEN cfg.active_package_id = qp.id THEN 1 ELSE 0 END AS is_active_tryout
		FROM question_packages qp
		LEFT JOIN skd_configs cfg ON cfg.code = ?
		LEFT JOIN exam_sessions es
		       ON es.package_id = qp.id
		      AND es.mode = 'tryout_skd'
		      AND es.status = 'finished'
		      AND es.finished_at IS NOT NULL
		WHERE qp.deleted_at IS NULL
		  AND (qp.is_active = 1 OR cfg.active_package_id = qp.id OR es.id IS NOT NULL)
		GROUP BY qp.id, qp.title, cfg.active_package_id, qp.created_at
		ORDER BY is_active_tryout DESC, qp.created_at DESC
	`, defaultConfigCode)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	out := make([]LeaderboardPackageOption, 0)
	for rows.Next() {
		var opt LeaderboardPackageOption
		var isActiveInt int
		if err := rows.Scan(&opt.ID, &opt.Title, &opt.ParticipantCnt, &isActiveInt); err != nil {
			return nil, err
		}
		opt.IsActiveTryout = isActiveInt == 1
		out = append(out, opt)
	}
	return out, rows.Err()
}

func (s *MySQLStore) loadSessionSummary(ctx context.Context, sessionID string) (SessionSummary, string, error) {
	var item SessionSummary
	var ownerID string
	var pkgID, catFilter sql.NullString
	var finishedAt sql.NullTime
	var passedInt int
	err := s.db.QueryRowContext(ctx, `
		SELECT user_id, id, package_id, mode, category_filter, title, status, total_questions, duration_minutes,
		       started_at, expires_at, finished_at,
		       twk_score, tiu_score, tkp_score, total_score, passed,
		       twk_pg, tiu_pg, tkp_pg
		FROM exam_sessions
		WHERE id = ?
	`, sessionID).Scan(
		&ownerID, &item.ID, &pkgID, &item.Mode, &catFilter, &item.Title, &item.Status,
		&item.TotalQuestions, &item.DurationMinutes,
		&item.StartedAt, &item.ExpiresAt, &finishedAt,
		&item.TWKScore, &item.TIUScore, &item.TKPScore, &item.TotalScore, &passedInt,
		&item.PassingGrades.TWK, &item.PassingGrades.TIU, &item.PassingGrades.TKP,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return SessionSummary{}, "", ErrNotFound
	}
	if err != nil {
		return SessionSummary{}, "", err
	}
	if pkgID.Valid {
		v := pkgID.String
		item.PackageID = &v
	}
	if catFilter.Valid {
		v := catFilter.String
		item.CategoryFilter = &v
	}
	if finishedAt.Valid {
		t := finishedAt.Time
		item.FinishedAt = &t
	}
	item.Passed = passedInt == 1
	return item, ownerID, nil
}

func scanSessionSummary(rows *sql.Rows) (SessionSummary, error) {
	var item SessionSummary
	var pkgID, catFilter sql.NullString
	var finishedAt sql.NullTime
	var passedInt int
	err := rows.Scan(
		&item.ID, &pkgID, &item.Mode, &catFilter, &item.Title, &item.Status,
		&item.TotalQuestions, &item.DurationMinutes,
		&item.StartedAt, &item.ExpiresAt, &finishedAt,
		&item.TWKScore, &item.TIUScore, &item.TKPScore, &item.TotalScore, &passedInt,
		&item.PassingGrades.TWK, &item.PassingGrades.TIU, &item.PassingGrades.TKP,
	)
	if err != nil {
		return SessionSummary{}, err
	}
	if pkgID.Valid {
		v := pkgID.String
		item.PackageID = &v
	}
	if catFilter.Valid {
		v := catFilter.String
		item.CategoryFilter = &v
	}
	if finishedAt.Valid {
		t := finishedAt.Time
		item.FinishedAt = &t
	}
	item.Passed = passedInt == 1
	return item, nil
}

func marshalSortedOptions(opts []domain.OptionInput) (string, error) {
	sorted := append([]domain.OptionInput(nil), opts...)
	sort.Slice(sorted, func(i, j int) bool {
		return sorted[i].Key < sorted[j].Key
	})
	raw, err := json.Marshal(sorted)
	if err != nil {
		return "", err
	}
	return string(raw), nil
}

func unmarshalSortedOptions(raw []byte) ([]AdminQuestionOption, error) {
	if len(raw) == 0 {
		return make([]AdminQuestionOption, 0), nil
	}
	var opts []AdminQuestionOption
	if err := json.Unmarshal(raw, &opts); err != nil {
		return nil, err
	}
	sort.Slice(opts, func(i, j int) bool {
		return opts[i].Key < opts[j].Key
	})
	return opts, nil
}
