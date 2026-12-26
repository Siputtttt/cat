package store

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	"github.com/Siputtttt/cat/backend/internal/auth"
	"github.com/Siputtttt/cat/backend/internal/config"
	"github.com/Siputtttt/cat/backend/internal/domain"
)

func (s *MySQLStore) ListQuestionPackages(ctx context.Context, filter QuestionPackageFilter, actorUserID string, isSuperAdmin bool) (QuestionPackagesResponse, error) {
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

	conds := []string{"qp.deleted_at IS NULL"}
	args := make([]any, 0, 5)

	if uid := strings.TrimSpace(filter.UserID); uid != "" {
		if uid == QuestionUserUnassigned {
			conds = append(conds, "qp.user_id IS NULL")
		} else {
			conds = append(conds, "qp.user_id = ?")
			args = append(args, uid)
		}
	}
	if filter.IsActive != nil {
		if *filter.IsActive {
			conds = append(conds, "qp.is_active = 1")
		} else {
			conds = append(conds, "qp.is_active = 0")
		}
	}
	if q := strings.TrimSpace(filter.Search); q != "" {
		pattern := "%" + escapeLike(q) + "%"
		conds = append(conds, "(qp.title LIKE ? ESCAPE '\\\\' OR qp.description LIKE ? ESCAPE '\\\\')")
		args = append(args, pattern, pattern)
	}

	whereClause := "WHERE " + strings.Join(conds, " AND ")

	var total int
	if err := s.db.QueryRowContext(ctx, "SELECT COUNT(*) FROM question_packages qp "+whereClause, args...).Scan(&total); err != nil {
		return QuestionPackagesResponse{}, err
	}

	availability, defaultDuration, err := s.getPackageAvailability(ctx, actorUserID, isSuperAdmin)
	if err != nil {
		return QuestionPackagesResponse{}, err
	}

	resp := QuestionPackagesResponse{
		Packages:        make([]QuestionPackageEntry, 0),
		Total:           total,
		Limit:           limit,
		Offset:          offset,
		DefaultDuration: defaultDuration,
		Availability:    availability,
	}

	if total > 0 && offset < total {
		listQuery := `
			SELECT qp.id, qp.user_id, u.name, r.code, qp.title, qp.description,
			       qp.duration_minutes, qp.question_ids, qp.twk_count, qp.tiu_count, qp.tkp_count,
			       qp.is_active, qp.created_at
			FROM question_packages qp
			LEFT JOIN users u ON u.id = qp.user_id
			LEFT JOIN roles r ON r.id = u.role_id
			` + whereClause + `
			ORDER BY qp.created_at DESC, qp.id ASC
			LIMIT ? OFFSET ?
		`
		listArgs := append(append([]any(nil), args...), limit, offset)
		rows, err := s.db.QueryContext(ctx, listQuery, listArgs...)
		if err != nil {
			return QuestionPackagesResponse{}, err
		}
		defer func() { _ = rows.Close() }()

		for rows.Next() {
			entry, err := scanQuestionPackageRow(rows)
			if err != nil {
				return QuestionPackagesResponse{}, err
			}
			resp.Packages = append(resp.Packages, entry)
		}
		if err := rows.Err(); err != nil {
			return QuestionPackagesResponse{}, err
		}
	}

	if isSuperAdmin {
		creators, err := s.listPackageCreators(ctx)
		if err != nil {
			return QuestionPackagesResponse{}, err
		}
		resp.Creators = creators
	}

	return resp, nil
}

func (s *MySQLStore) ListPackagePoolQuestions(ctx context.Context, actorUserID string, isSuperAdmin bool) (PackagePoolResponse, error) {
	targets, defaultDuration, err := s.getPackageAvailability(ctx, actorUserID, isSuperAdmin)
	if err != nil {
		return PackagePoolResponse{}, err
	}

	var rows *sql.Rows
	if isSuperAdmin {
		rows, err = s.db.QueryContext(ctx, `
			SELECT q.id, q.category, q.topic, q.difficulty, q.prompt, u.name
			FROM questions q
			LEFT JOIN users u ON u.id = q.user_id
			WHERE q.is_active = 1 AND q.deleted_at IS NULL
			ORDER BY q.category ASC, q.created_at DESC
		`)
	} else {
		rows, err = s.db.QueryContext(ctx, `
			SELECT q.id, q.category, q.topic, q.difficulty, q.prompt, u.name
			FROM questions q
			LEFT JOIN users u ON u.id = q.user_id
			WHERE q.user_id = ? AND q.is_active = 1 AND q.deleted_at IS NULL
			ORDER BY q.category ASC, q.created_at DESC
		`, actorUserID)
	}
	if err != nil {
		return PackagePoolResponse{}, err
	}
	defer func() { _ = rows.Close() }()

	items := make([]PackagePoolQuestion, 0)
	for rows.Next() {
		var it PackagePoolQuestion
		var creator sql.NullString
		if err := rows.Scan(&it.ID, &it.Category, &it.Topic, &it.Difficulty, &it.Prompt, &creator); err != nil {
			return PackagePoolResponse{}, err
		}
		if creator.Valid {
			v := creator.String
			it.CreatorName = &v
		}
		items = append(items, it)
	}
	if err := rows.Err(); err != nil {
		return PackagePoolResponse{}, err
	}

	return PackagePoolResponse{
		Questions:       items,
		Targets:         targets,
		DefaultDuration: defaultDuration,
	}, nil
}

func (s *MySQLStore) CreateQuestionPackage(ctx context.Context, input QuestionPackageInput, actorUserID string, isSuperAdmin bool) (QuestionPackageEntry, error) {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return QuestionPackageEntry{}, err
	}
	defer func() { _ = tx.Rollback() }()

	counts, err := s.validatePackageQuestionsTx(ctx, tx, input.QuestionIDs, actorUserID, isSuperAdmin)
	if err != nil {
		return QuestionPackageEntry{}, err
	}

	id, err := auth.NewID()
	if err != nil {
		return QuestionPackageEntry{}, err
	}
	rawIDs, err := json.Marshal(input.QuestionIDs)
	if err != nil {
		return QuestionPackageEntry{}, err
	}

	activeInt := 1
	if input.IsActive != nil && !*input.IsActive {
		activeInt = 0
	}
	now := config.Now()

	_, err = tx.ExecContext(ctx, `
		INSERT INTO question_packages (
			id, user_id, title, description, duration_minutes,
			question_ids, twk_count, tiu_count, tkp_count, is_active, created_at
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
	`, id, actorUserID, input.Title, input.Description, input.DurationMinutes,
		string(rawIDs), counts[domain.CategoryTWK], counts[domain.CategoryTIU], counts[domain.CategoryTKP], activeInt, now)
	if err != nil {
		return QuestionPackageEntry{}, err
	}

	if err := tx.Commit(); err != nil {
		return QuestionPackageEntry{}, err
	}
	return s.getQuestionPackageByID(ctx, id)
}

func (s *MySQLStore) UpdateQuestionPackage(ctx context.Context, id string, input QuestionPackageInput, actorUserID string, isSuperAdmin bool) (QuestionPackageEntry, error) {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return QuestionPackageEntry{}, err
	}
	defer func() { _ = tx.Rollback() }()

	var ownerID sql.NullString
	var currentActive int
	err = tx.QueryRowContext(ctx, `
		SELECT user_id, is_active
		FROM question_packages
		WHERE id = ? AND deleted_at IS NULL
		FOR UPDATE
	`, id).Scan(&ownerID, &currentActive)
	if errors.Is(err, sql.ErrNoRows) {
		return QuestionPackageEntry{}, ErrNotFound
	}
	if err != nil {
		return QuestionPackageEntry{}, err
	}
	if !isSuperAdmin && (!ownerID.Valid || ownerID.String != actorUserID) {
		return QuestionPackageEntry{}, ErrForbidden
	}

	counts, err := s.validatePackageQuestionsTx(ctx, tx, input.QuestionIDs, actorUserID, isSuperAdmin)
	if err != nil {
		return QuestionPackageEntry{}, err
	}

	rawIDs, err := json.Marshal(input.QuestionIDs)
	if err != nil {
		return QuestionPackageEntry{}, err
	}

	activeInt := currentActive
	if input.IsActive != nil {
		if *input.IsActive {
			activeInt = 1
		} else {
			activeInt = 0
		}
	}

	// Creator user_id is intentionally preserved on update.
	_, err = tx.ExecContext(ctx, `
		UPDATE question_packages
		SET title = ?, description = ?, duration_minutes = ?,
		    question_ids = ?, twk_count = ?, tiu_count = ?, tkp_count = ?, is_active = ?
		WHERE id = ? AND deleted_at IS NULL
	`, input.Title, input.Description, input.DurationMinutes,
		string(rawIDs), counts[domain.CategoryTWK], counts[domain.CategoryTIU], counts[domain.CategoryTKP], activeInt, id)
	if err != nil {
		return QuestionPackageEntry{}, err
	}

	if err := tx.Commit(); err != nil {
		return QuestionPackageEntry{}, err
	}
	return s.getQuestionPackageByID(ctx, id)
}

func (s *MySQLStore) SetQuestionPackageActive(ctx context.Context, id string, isActive bool, actorUserID string, isSuperAdmin bool) (QuestionPackageEntry, error) {
	if _, err := s.BulkSetQuestionPackagesActive(ctx, []string{id}, isActive, actorUserID, isSuperAdmin); err != nil {
		return QuestionPackageEntry{}, err
	}
	return s.getQuestionPackageByID(ctx, id)
}

func (s *MySQLStore) BulkSetQuestionPackagesActive(ctx context.Context, ids []string, isActive bool, actorUserID string, isSuperAdmin bool) (int, error) {
	if len(ids) == 0 {
		return 0, ErrInvalidInput
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return 0, err
	}
	defer func() { _ = tx.Rollback() }()

	if err := verifyPackageOwnershipTx(ctx, tx, ids, actorUserID, isSuperAdmin); err != nil {
		return 0, err
	}

	placeholders, args := buildIDPlaceholders(ids)
	activeInt := 0
	if isActive {
		activeInt = 1
	}
	updateArgs := append([]any{activeInt}, args...)
	if _, err := tx.ExecContext(ctx, `
		UPDATE question_packages
		SET is_active = ?
		WHERE id IN (`+placeholders+`) AND deleted_at IS NULL
	`, updateArgs...); err != nil {
		return 0, err
	}

	if err := tx.Commit(); err != nil {
		return 0, err
	}
	return len(ids), nil
}

func (s *MySQLStore) BulkSoftDeleteQuestionPackages(ctx context.Context, ids []string, actorUserID string, isSuperAdmin bool) (int, error) {
	if len(ids) == 0 {
		return 0, ErrInvalidInput
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return 0, err
	}
	defer func() { _ = tx.Rollback() }()

	if err := verifyPackageOwnershipTx(ctx, tx, ids, actorUserID, isSuperAdmin); err != nil {
		return 0, err
	}

	placeholders, args := buildIDPlaceholders(ids)
	now := config.Now()
	updateArgs := append([]any{now}, args...)
	if _, err := tx.ExecContext(ctx, `
		UPDATE question_packages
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

func (s *MySQLStore) validatePackageQuestionsTx(ctx context.Context, tx *sql.Tx, ids []string, actorUserID string, isSuperAdmin bool) (map[string]int, error) {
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

	if len(ids) == 0 {
		return nil, &PackageValidationError{
			Message: formatPackageMismatch(map[string]int{}, targets),
		}
	}

	placeholders, args := buildIDPlaceholders(ids)
	rows, err := tx.QueryContext(ctx, `
		SELECT id, user_id, category, is_active
		FROM questions
		WHERE id IN (`+placeholders+`) AND deleted_at IS NULL
	`, args...)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()

	counts := map[string]int{}
	found := 0
	for rows.Next() {
		var qid, cat string
		var owner sql.NullString
		var activeInt int
		if err := rows.Scan(&qid, &owner, &cat, &activeInt); err != nil {
			return nil, err
		}
		found++
		if activeInt == domain.QuestionStatusPending {
			return nil, &PackageValidationError{
				Message: fmt.Sprintf("Soal %q masih menunggu verifikasi superadmin.", qid),
			}
		}
		if activeInt == domain.QuestionStatusRevision {
			return nil, &PackageValidationError{
				Message: fmt.Sprintf("Soal %q perlu revisi dan belum dapat dimasukkan ke paket.", qid),
			}
		}
		if activeInt != domain.QuestionStatusActive {
			return nil, &PackageValidationError{
				Message: fmt.Sprintf("Soal %q belum aktif.", qid),
			}
		}
		if !isSuperAdmin && (!owner.Valid || owner.String != actorUserID) {
			return nil, ErrForbidden
		}
		counts[cat]++
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	if found != len(ids) {
		return nil, &PackageValidationError{
			Message: "Sebagian soal yang dipilih tidak ditemukan atau sudah dihapus.",
		}
	}

	if counts[domain.CategoryTWK] != targets[domain.CategoryTWK] ||
		counts[domain.CategoryTIU] != targets[domain.CategoryTIU] ||
		counts[domain.CategoryTKP] != targets[domain.CategoryTKP] {
		return nil, &PackageValidationError{
			Message: formatPackageMismatch(counts, targets),
		}
	}

	return counts, nil
}

func formatPackageMismatch(counts, targets map[string]int) string {
	parts := make([]string, 0, 3)
	for _, cat := range []string{domain.CategoryTWK, domain.CategoryTIU, domain.CategoryTKP} {
		have := counts[cat]
		need := targets[cat]
		if have < need {
			parts = append(parts, fmt.Sprintf("%s kurang %d (%d/%d)", cat, need-have, have, need))
		} else if have > need {
			parts = append(parts, fmt.Sprintf("%s berlebih %d (%d/%d)", cat, have-need, have, need))
		}
	}
	return "Komposisi paket belum sesuai standar SKD: " + strings.Join(parts, ", ") + "."
}

func (s *MySQLStore) getPackageAvailability(ctx context.Context, actorUserID string, isSuperAdmin bool) ([]QuestionCategoryQuota, int, error) {
	cfg, err := s.GetSKDConfig(ctx, defaultConfigCode)
	if err != nil {
		return nil, 100, err
	}
	targets := map[string]int{
		domain.CategoryTWK: 30,
		domain.CategoryTIU: 35,
		domain.CategoryTKP: 45,
	}
	for _, sub := range cfg.Subtests {
		targets[sub.Code] = sub.QuestionCount
	}

	var rows *sql.Rows
	if isSuperAdmin {
		rows, err = s.db.QueryContext(ctx, `
			SELECT category,
			       SUM(CASE WHEN is_active = 1 THEN 1 ELSE 0 END) AS active_count,
			       SUM(CASE WHEN is_active = 0 THEN 1 ELSE 0 END) AS pending_count,
			       SUM(CASE WHEN is_active = 2 THEN 1 ELSE 0 END) AS revision_count
			FROM questions
			WHERE deleted_at IS NULL
			GROUP BY category
		`)
	} else {
		rows, err = s.db.QueryContext(ctx, `
			SELECT category,
			       SUM(CASE WHEN is_active = 1 THEN 1 ELSE 0 END) AS active_count,
			       SUM(CASE WHEN is_active = 0 THEN 1 ELSE 0 END) AS pending_count,
			       SUM(CASE WHEN is_active = 2 THEN 1 ELSE 0 END) AS revision_count
			FROM questions
			WHERE user_id = ? AND deleted_at IS NULL
			GROUP BY category
		`, actorUserID)
	}
	if err != nil {
		return nil, cfg.DurationMinutes, err
	}
	defer func() { _ = rows.Close() }()

	activeCounts := map[string]int{}
	pendingCounts := map[string]int{}
	revisionCounts := map[string]int{}
	for rows.Next() {
		var cat string
		var active, pending, revision int
		if err := rows.Scan(&cat, &active, &pending, &revision); err != nil {
			return nil, cfg.DurationMinutes, err
		}
		activeCounts[cat] = active
		pendingCounts[cat] = pending
		revisionCounts[cat] = revision
	}
	if err := rows.Err(); err != nil {
		return nil, cfg.DurationMinutes, err
	}

	order := []string{domain.CategoryTWK, domain.CategoryTIU, domain.CategoryTKP}
	out := make([]QuestionCategoryQuota, 0, len(order))
	for _, cat := range order {
		out = append(out, QuestionCategoryQuota{
			Category: cat,
			Active:   activeCounts[cat],
			Pending:  pendingCounts[cat],
			Revision: revisionCounts[cat],
			Inactive: pendingCounts[cat] + revisionCounts[cat],
			Target:   targets[cat],
		})
	}
	return out, cfg.DurationMinutes, nil
}

func verifyPackageOwnershipTx(ctx context.Context, tx *sql.Tx, ids []string, actorUserID string, isSuperAdmin bool) error {
	placeholders, args := buildIDPlaceholders(ids)
	rows, err := tx.QueryContext(ctx, `
		SELECT id, user_id
		FROM question_packages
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

func (s *MySQLStore) getQuestionPackageByID(ctx context.Context, id string) (QuestionPackageEntry, error) {
	row := s.db.QueryRowContext(ctx, `
		SELECT qp.id, qp.user_id, u.name, r.code, qp.title, qp.description,
		       qp.duration_minutes, qp.question_ids, qp.twk_count, qp.tiu_count, qp.tkp_count,
		       qp.is_active, qp.created_at
		FROM question_packages qp
		LEFT JOIN users u ON u.id = qp.user_id
		LEFT JOIN roles r ON r.id = u.role_id
		WHERE qp.id = ? AND qp.deleted_at IS NULL
	`, id)
	entry, err := scanQuestionPackageRow(row)
	if errors.Is(err, sql.ErrNoRows) {
		return QuestionPackageEntry{}, ErrNotFound
	}
	return entry, err
}

func (s *MySQLStore) listPackageCreators(ctx context.Context) ([]QuestionCreatorOption, error) {
	rows, err := s.db.QueryContext(ctx, `
		SELECT u.id, u.name, r.code
		FROM users u
		JOIN roles r ON r.id = u.role_id
		WHERE r.code IN ('superadmin', 'admin')
		   OR EXISTS (SELECT 1 FROM question_packages qp WHERE qp.user_id = u.id AND qp.deleted_at IS NULL)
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

func scanQuestionPackageRow(s rowScanner) (QuestionPackageEntry, error) {
	var e QuestionPackageEntry
	var uid, cname, crole sql.NullString
	var rawIDs []byte
	var activeInt int
	if err := s.Scan(
		&e.ID,
		&uid,
		&cname,
		&crole,
		&e.Title,
		&e.Description,
		&e.DurationMinutes,
		&rawIDs,
		&e.TWKCount,
		&e.TIUCount,
		&e.TKPCount,
		&activeInt,
		&e.CreatedAt,
	); err != nil {
		return QuestionPackageEntry{}, err
	}
	e.IsActive = activeInt == 1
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
	var qids []string
	if len(rawIDs) > 0 {
		if err := json.Unmarshal(rawIDs, &qids); err != nil {
			return QuestionPackageEntry{}, err
		}
	}
	if qids == nil {
		qids = make([]string, 0)
	}
	e.QuestionIDs = qids
	e.TotalQuestions = e.TWKCount + e.TIUCount + e.TKPCount
	return e, nil
}
