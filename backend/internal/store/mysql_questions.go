package store

import (
	"context"
	"database/sql"
	"errors"
	"strings"

	"github.com/go-sql-driver/mysql"

	"github.com/Siputtttt/cat/backend/internal/config"
	"github.com/Siputtttt/cat/backend/internal/domain"
)

const QuestionUserUnassigned = "unassigned"

func (s *MySQLStore) ListAdminQuestions(ctx context.Context, filter AdminQuestionFilter, includeCreators bool) (AdminQuestionsResponse, error) {
	limit := filter.Limit
	if limit <= 0 {
		limit = 20
	}
	if limit > 1000 {
		limit = 1000
	}
	offset := filter.Offset
	if offset < 0 {
		offset = 0
	}

	conds := []string{"q.deleted_at IS NULL"}
	args := make([]any, 0, 7)

	if uid := strings.TrimSpace(filter.UserID); uid != "" {
		if uid == QuestionUserUnassigned {
			conds = append(conds, "q.user_id IS NULL")
		} else {
			conds = append(conds, "q.user_id = ?")
			args = append(args, uid)
		}
	}
	if cat := strings.ToUpper(strings.TrimSpace(filter.Category)); domain.IsValidCategory(cat) {
		conds = append(conds, "q.category = ?")
		args = append(args, cat)
	}
	if diff := strings.ToLower(strings.TrimSpace(filter.Difficulty)); diff == "easy" || diff == "medium" || diff == "hard" {
		conds = append(conds, "q.difficulty = ?")
		args = append(args, diff)
	}
	if filter.IsActive != nil {
		if domain.IsValidQuestionStatus(*filter.IsActive) {
			conds = append(conds, "q.is_active = ?")
			args = append(args, *filter.IsActive)
		}
	}
	if q := strings.TrimSpace(filter.Search); q != "" {
		pattern := "%" + escapeLike(q) + "%"
		conds = append(conds, "(q.id LIKE ? ESCAPE '\\\\' OR q.topic LIKE ? ESCAPE '\\\\' OR q.prompt LIKE ? ESCAPE '\\\\')")
		args = append(args, pattern, pattern, pattern)
	}

	whereClause := "WHERE " + strings.Join(conds, " AND ")

	var total int
	countQuery := "SELECT COUNT(*) FROM questions q " + whereClause
	if err := s.db.QueryRowContext(ctx, countQuery, args...).Scan(&total); err != nil {
		return AdminQuestionsResponse{}, err
	}

	summaryUserID := ""
	if !includeCreators {
		summaryUserID = strings.TrimSpace(filter.UserID)
	}
	summary, err := s.getQuestionQuotaSummary(ctx, summaryUserID)
	if err != nil {
		return AdminQuestionsResponse{}, err
	}

	resp := AdminQuestionsResponse{
		Questions: make([]AdminQuestionEntry, 0),
		Total:     total,
		Limit:     limit,
		Offset:    offset,
		Summary:   summary,
	}

	if total > 0 && offset < total {
		listQuery := `
			SELECT q.id, q.user_id, u.name, r.code, q.category, q.topic, q.difficulty,
			       q.prompt, q.image_url, q.options, q.explanation, q.is_active, q.review_note, q.created_at
			FROM questions q
			LEFT JOIN users u ON u.id = q.user_id
			LEFT JOIN roles r ON r.id = u.role_id
			` + whereClause + `
			ORDER BY q.created_at DESC, q.id ASC
			LIMIT ? OFFSET ?
		`
		listArgs := append(append([]any(nil), args...), limit, offset)
		rows, err := s.db.QueryContext(ctx, listQuery, listArgs...)
		if err != nil {
			return AdminQuestionsResponse{}, err
		}
		defer func() { _ = rows.Close() }()

		for rows.Next() {
			entry, err := scanAdminQuestionRow(rows)
			if err != nil {
				return AdminQuestionsResponse{}, err
			}
			resp.Questions = append(resp.Questions, entry)
		}
		if err := rows.Err(); err != nil {
			return AdminQuestionsResponse{}, err
		}
	}

	if includeCreators {
		creators, err := s.listQuestionCreators(ctx)
		if err != nil {
			return AdminQuestionsResponse{}, err
		}
		resp.Creators = creators
	}

	return resp, nil
}

func (s *MySQLStore) getQuestionQuotaSummary(ctx context.Context, userID string) ([]QuestionCategoryQuota, error) {
	cfg, err := s.GetSKDConfig(ctx, defaultConfigCode)
	if err != nil {
		return nil, err
	}

	targets := map[string]int{
		domain.CategoryTWK: 30,
		domain.CategoryTIU: 35,
		domain.CategoryTKP: 45,
	}
	for _, sub := range cfg.Subtests {
		targets[sub.Code] = sub.QuestionCount
	}

	activeCounts := map[string]int{}
	pendingCounts := map[string]int{}
	revisionCounts := map[string]int{}
	var rows *sql.Rows
	if userID != "" {
		rows, err = s.db.QueryContext(ctx, `
			SELECT category,
			       SUM(CASE WHEN is_active = 1 THEN 1 ELSE 0 END) AS active_count,
			       SUM(CASE WHEN is_active = 0 THEN 1 ELSE 0 END) AS pending_count,
			       SUM(CASE WHEN is_active = 2 THEN 1 ELSE 0 END) AS revision_count
			FROM questions
			WHERE user_id = ? AND deleted_at IS NULL
			GROUP BY category
		`, userID)
	} else {
		rows, err = s.db.QueryContext(ctx, `
			SELECT category,
			       SUM(CASE WHEN is_active = 1 THEN 1 ELSE 0 END) AS active_count,
			       SUM(CASE WHEN is_active = 0 THEN 1 ELSE 0 END) AS pending_count,
			       SUM(CASE WHEN is_active = 2 THEN 1 ELSE 0 END) AS revision_count
			FROM questions
			WHERE deleted_at IS NULL
			GROUP BY category
		`)
	}
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()

	for rows.Next() {
		var cat string
		var active, pending, revision int
		if err := rows.Scan(&cat, &active, &pending, &revision); err != nil {
			return nil, err
		}
		activeCounts[cat] = active
		pendingCounts[cat] = pending
		revisionCounts[cat] = revision
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}

	order := []string{domain.CategoryTWK, domain.CategoryTIU, domain.CategoryTKP}
	summary := make([]QuestionCategoryQuota, 0, len(order))
	for _, cat := range order {
		summary = append(summary, QuestionCategoryQuota{
			Category: cat,
			Active:   activeCounts[cat],
			Pending:  pendingCounts[cat],
			Revision: revisionCounts[cat],
			Inactive: pendingCounts[cat] + revisionCounts[cat],
			Target:   targets[cat],
		})
	}
	return summary, nil
}

func (s *MySQLStore) CreateAdminQuestion(ctx context.Context, q domain.QuestionInput, status int, reviewNote *string) (AdminQuestionEntry, error) {
	if err := domain.ValidateQuestion(q); err != nil {
		return AdminQuestionEntry{}, ErrInvalidInput
	}
	if !domain.IsValidQuestionStatus(status) {
		return AdminQuestionEntry{}, ErrInvalidInput
	}

	optsJSON, err := marshalSortedOptions(q.Options)
	if err != nil {
		return AdminQuestionEntry{}, err
	}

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
	noteVal := normalizeReviewNoteForStatus(status, reviewNote)

	_, err = s.db.ExecContext(ctx, `
		INSERT INTO questions (id, user_id, category, topic, difficulty, prompt, image_url, options, explanation, is_active, review_note)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
	`, q.ID, userID, q.Category, q.Topic, diff, q.Prompt, img, optsJSON, q.Explanation, status, noteVal)
	if err != nil {
		var mysqlErr *mysql.MySQLError
		if errors.As(err, &mysqlErr) && mysqlErr.Number == 1062 {
			return AdminQuestionEntry{}, ErrDuplicate
		}
		return AdminQuestionEntry{}, err
	}
	return s.getAdminQuestionByID(ctx, q.ID)
}

func (s *MySQLStore) UpdateAdminQuestion(ctx context.Context, q domain.QuestionInput, status *int, reviewNote *string, actorUserID string, isSuperAdmin bool) (AdminQuestionEntry, error) {
	if err := domain.ValidateQuestion(q); err != nil {
		return AdminQuestionEntry{}, ErrInvalidInput
	}
	if status != nil && !domain.IsValidQuestionStatus(*status) {
		return AdminQuestionEntry{}, ErrInvalidInput
	}

	optsJSON, err := marshalSortedOptions(q.Options)
	if err != nil {
		return AdminQuestionEntry{}, err
	}

	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return AdminQuestionEntry{}, err
	}
	defer func() { _ = tx.Rollback() }()

	var ownerID sql.NullString
	var currentStatus int
	var currentNote sql.NullString
	err = tx.QueryRowContext(ctx, `
		SELECT user_id, is_active, review_note
		FROM questions
		WHERE id = ? AND deleted_at IS NULL
		FOR UPDATE
	`, q.ID).Scan(&ownerID, &currentStatus, &currentNote)
	if errors.Is(err, sql.ErrNoRows) {
		return AdminQuestionEntry{}, ErrNotFound
	}
	if err != nil {
		return AdminQuestionEntry{}, err
	}
	if !isSuperAdmin && (!ownerID.Valid || ownerID.String != actorUserID) {
		return AdminQuestionEntry{}, ErrForbidden
	}

	diff := q.Difficulty
	if diff == "" {
		diff = "medium"
	}
	var img sql.NullString
	if q.ImageURL != nil && strings.TrimSpace(*q.ImageURL) != "" {
		img = sql.NullString{String: strings.TrimSpace(*q.ImageURL), Valid: true}
	}

	nextStatus := currentStatus
	var nextNote sql.NullString
	if !isSuperAdmin {
		// Regular admin edits always return the question to pending review and clear old feedback.
		nextStatus = domain.QuestionStatusPending
		nextNote = sql.NullString{Valid: false}
	} else {
		if status != nil {
			nextStatus = *status
		}
		if nextStatus == domain.QuestionStatusRevision {
			if reviewNote != nil {
				nextNote = normalizeReviewNoteForStatus(nextStatus, reviewNote)
			} else {
				nextNote = currentNote
			}
		} else {
			nextNote = sql.NullString{Valid: false}
		}
	}

	// Creator user_id is intentionally preserved on update.
	_, err = tx.ExecContext(ctx, `
		UPDATE questions
		SET category = ?, topic = ?, difficulty = ?, prompt = ?, image_url = ?, options = ?, explanation = ?, is_active = ?, review_note = ?
		WHERE id = ? AND deleted_at IS NULL
	`, q.Category, q.Topic, diff, q.Prompt, img, optsJSON, q.Explanation, nextStatus, nextNote, q.ID)
	if err != nil {
		return AdminQuestionEntry{}, err
	}

	if err := tx.Commit(); err != nil {
		return AdminQuestionEntry{}, err
	}
	return s.getAdminQuestionByID(ctx, q.ID)
}

func (s *MySQLStore) SetAdminQuestionStatus(ctx context.Context, id string, status int, reviewNote *string, actorUserID string, isSuperAdmin bool) (AdminQuestionEntry, error) {
	if _, err := s.BulkSetAdminQuestionsStatus(ctx, []string{id}, status, reviewNote, actorUserID, isSuperAdmin); err != nil {
		return AdminQuestionEntry{}, err
	}
	return s.getAdminQuestionByID(ctx, id)
}

func (s *MySQLStore) DeleteAdminQuestion(ctx context.Context, id, actorUserID string, isSuperAdmin bool) error {
	_, err := s.BulkSoftDeleteAdminQuestions(ctx, []string{id}, actorUserID, isSuperAdmin)
	return err
}

func (s *MySQLStore) BulkSetAdminQuestionsStatus(ctx context.Context, ids []string, status int, reviewNote *string, actorUserID string, isSuperAdmin bool) (int, error) {
	if len(ids) == 0 || !domain.IsValidQuestionStatus(status) {
		return 0, ErrInvalidInput
	}
	if !isSuperAdmin && status != domain.QuestionStatusPending {
		return 0, ErrForbidden
	}

	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return 0, err
	}
	defer func() { _ = tx.Rollback() }()

	if err := verifyQuestionOwnershipTx(ctx, tx, ids, actorUserID, isSuperAdmin); err != nil {
		return 0, err
	}

	placeholders, args := buildIDPlaceholders(ids)
	noteVal := normalizeReviewNoteForStatus(status, reviewNote)
	updateArgs := append([]any{status, noteVal}, args...)
	if _, err := tx.ExecContext(ctx, `
		UPDATE questions
		SET is_active = ?, review_note = ?
		WHERE id IN (`+placeholders+`) AND deleted_at IS NULL
	`, updateArgs...); err != nil {
		return 0, err
	}

	if err := tx.Commit(); err != nil {
		return 0, err
	}
	return len(ids), nil
}

func normalizeReviewNoteForStatus(status int, note *string) sql.NullString {
	if status != domain.QuestionStatusRevision || note == nil {
		return sql.NullString{Valid: false}
	}
	trimmed := strings.TrimSpace(*note)
	if trimmed == "" {
		return sql.NullString{Valid: false}
	}
	return sql.NullString{String: trimmed, Valid: true}
}

func (s *MySQLStore) BulkSoftDeleteAdminQuestions(ctx context.Context, ids []string, actorUserID string, isSuperAdmin bool) (int, error) {
	if len(ids) == 0 {
		return 0, ErrInvalidInput
	}

	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return 0, err
	}
	defer func() { _ = tx.Rollback() }()

	if err := verifyQuestionOwnershipTx(ctx, tx, ids, actorUserID, isSuperAdmin); err != nil {
		return 0, err
	}

	placeholders, args := buildIDPlaceholders(ids)
	now := config.Now()
	updateArgs := append([]any{now}, args...)
	if _, err := tx.ExecContext(ctx, `
		UPDATE questions
		SET deleted_at = ?, is_active = 0
		WHERE id IN (`+placeholders+`) AND deleted_at IS NULL
	`, updateArgs...); err != nil {
		return 0, err
	}

	if err := tx.Commit(); err != nil {
		return 0, err
	}
	return len(ids), nil
}

// verifyQuestionOwnershipTx locks all target non-deleted rows, verifies all exist,
// and ensures non-superadmin actors own every single row before any mutation runs.
func verifyQuestionOwnershipTx(ctx context.Context, tx *sql.Tx, ids []string, actorUserID string, isSuperAdmin bool) error {
	placeholders, args := buildIDPlaceholders(ids)
	rows, err := tx.QueryContext(ctx, `
		SELECT id, user_id
		FROM questions
		WHERE id IN (`+placeholders+`) AND deleted_at IS NULL
		FOR UPDATE
	`, args...)
	if err != nil {
		return err
	}
	defer func() { _ = rows.Close() }()

	foundCount := 0
	for rows.Next() {
		var id string
		var ownerID sql.NullString
		if err := rows.Scan(&id, &ownerID); err != nil {
			return err
		}
		foundCount++
		if !isSuperAdmin && (!ownerID.Valid || ownerID.String != actorUserID) {
			return ErrForbidden
		}
	}
	if err := rows.Err(); err != nil {
		return err
	}
	if foundCount != len(ids) {
		return ErrNotFound
	}
	return nil
}

func buildIDPlaceholders(ids []string) (string, []any) {
	placeholders := strings.Repeat("?,", len(ids))
	placeholders = placeholders[:len(placeholders)-1]
	args := make([]any, len(ids))
	for i, id := range ids {
		args[i] = id
	}
	return placeholders, args
}

func (s *MySQLStore) getAdminQuestionByID(ctx context.Context, id string) (AdminQuestionEntry, error) {
	row := s.db.QueryRowContext(ctx, `
		SELECT q.id, q.user_id, u.name, r.code, q.category, q.topic, q.difficulty,
		       q.prompt, q.image_url, q.options, q.explanation, q.is_active, q.review_note, q.created_at
		FROM questions q
		LEFT JOIN users u ON u.id = q.user_id
		LEFT JOIN roles r ON r.id = u.role_id
		WHERE q.id = ? AND q.deleted_at IS NULL
	`, id)
	entry, err := scanAdminQuestionRow(row)
	if errors.Is(err, sql.ErrNoRows) {
		return AdminQuestionEntry{}, ErrNotFound
	}
	return entry, err
}

func (s *MySQLStore) listQuestionCreators(ctx context.Context) ([]QuestionCreatorOption, error) {
	rows, err := s.db.QueryContext(ctx, `
		SELECT u.id, u.name, r.code
		FROM users u
		JOIN roles r ON r.id = u.role_id
		WHERE r.code = 'superadmin'
		   OR EXISTS (SELECT 1 FROM questions q WHERE q.user_id = u.id AND q.deleted_at IS NULL)
		ORDER BY r.id ASC, u.name ASC
	`)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()

	items := make([]QuestionCreatorOption, 0)
	for rows.Next() {
		var c QuestionCreatorOption
		if err := rows.Scan(&c.ID, &c.Name, &c.Role); err != nil {
			return nil, err
		}
		items = append(items, c)
	}
	return items, rows.Err()
}

type rowScanner interface {
	Scan(dest ...any) error
}

func scanAdminQuestionRow(s rowScanner) (AdminQuestionEntry, error) {
	var e AdminQuestionEntry
	var uid, cname, crole, img, note sql.NullString
	var rawOpts []byte
	var statusInt int
	if err := s.Scan(
		&e.ID,
		&uid,
		&cname,
		&crole,
		&e.Category,
		&e.Topic,
		&e.Difficulty,
		&e.Prompt,
		&img,
		&rawOpts,
		&e.Explanation,
		&statusInt,
		&note,
		&e.CreatedAt,
	); err != nil {
		return AdminQuestionEntry{}, err
	}
	e.IsActive = statusInt
	if note.Valid && strings.TrimSpace(note.String) != "" {
		v := strings.TrimSpace(note.String)
		e.ReviewNote = &v
	}
	if uid.Valid {
		v := uid.String
		e.UserID = &v
	}
	if cname.Valid {
		v := cname.String
		e.CreatorName = &v
	}
	if crole.Valid {
		v := crole.String
		e.CreatorRole = &v
	}
	if img.Valid {
		v := img.String
		e.ImageURL = &v
	}
	opts, err := unmarshalSortedOptions(rawOpts)
	if err != nil {
		return AdminQuestionEntry{}, err
	}
	e.Options = opts
	return e, nil
}

func escapeLike(s string) string {
	r := strings.NewReplacer(`\`, `\\`, `%`, `\%`, `_`, `\_`)
	return r.Replace(s)
}
