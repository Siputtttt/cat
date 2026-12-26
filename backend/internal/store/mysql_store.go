package store

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/go-sql-driver/mysql"

	"github.com/Siputtttt/cat/backend/internal/auth"
	"github.com/Siputtttt/cat/backend/internal/domain"
)

const defaultConfigCode = "umum"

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
	err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM questions`).Scan(&total)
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
	err := s.db.QueryRowContext(ctx, `
		SELECT code, formation, duration_minutes, twk_count, twk_pg, tiu_count, tiu_pg, tkp_count, tkp_pg
		FROM skd_configs WHERE code = ?
	`, code).Scan(&cfgCode, &formation, &duration, &twkCount, &twkPG, &tiuCount, &tiuPG, &tkpCount, &tkpPG)
	if errors.Is(err, sql.ErrNoRows) {
		return SKDConfig{}, ErrNotFound
	}
	if err != nil {
		return SKDConfig{}, err
	}

	return SKDConfig{
		Code:            cfgCode,
		Formation:       formation,
		DurationMinutes: duration,
		TotalQuestions:  twkCount + tiuCount + tkpCount,
		TotalMaxScore:   (twkCount * 5) + (tiuCount * 5) + (tkpCount * 5),
		Subtests: []SubtestConfig{
			{
				Code:          domain.CategoryTWK,
				Name:          "Tes Wawasan Kebangsaan",
				QuestionCount: twkCount,
				MaxScore:      twkCount * 5,
				PassingGrade:  twkPG,
				ScoringRule:   "Benar +5, Salah/Kosong 0",
			},
			{
				Code:          domain.CategoryTIU,
				Name:          "Tes Intelegensia Umum",
				QuestionCount: tiuCount,
				MaxScore:      tiuCount * 5,
				PassingGrade:  tiuPG,
				ScoringRule:   "Benar +5, Salah/Kosong 0",
			},
			{
				Code:          domain.CategoryTKP,
				Name:          "Tes Karakteristik Pribadi",
				QuestionCount: tkpCount,
				MaxScore:      tkpCount * 5,
				PassingGrade:  tkpPG,
				ScoringRule:   "Skala 1–5, Kosong 0",
			},
		},
	}, nil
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
		var img sql.NullString
		if q.ImageURL != nil && strings.TrimSpace(*q.ImageURL) != "" {
			img = sql.NullString{String: strings.TrimSpace(*q.ImageURL), Valid: true}
		}

		_, err := tx.ExecContext(ctx, `
			INSERT INTO questions (id, category, topic, difficulty, prompt, image_url, explanation)
			VALUES (?, ?, ?, ?, ?, ?, ?)
			ON DUPLICATE KEY UPDATE
				category = VALUES(category),
				topic = VALUES(topic),
				difficulty = VALUES(difficulty),
				prompt = VALUES(prompt),
				image_url = VALUES(image_url),
				explanation = VALUES(explanation)
		`, q.ID, q.Category, q.Topic, diff, q.Prompt, img, q.Explanation)
		if err != nil {
			return err
		}

		for _, opt := range q.Options {
			_, err := tx.ExecContext(ctx, `
				INSERT INTO question_options (question_id, option_key, option_text, score)
				VALUES (?, ?, ?, ?)
				ON DUPLICATE KEY UPDATE
					option_text = VALUES(option_text),
					score = VALUES(score)
			`, q.ID, opt.Key, opt.Text, opt.Score)
			if err != nil {
				return err
			}
		}
	}

	return tx.Commit()
}

func (s *MySQLStore) CreateUser(ctx context.Context, name, email, passwordHash string) (auth.User, error) {
	id, err := auth.NewID()
	if err != nil {
		return auth.User{}, err
	}
	now := time.Now().UTC()
	_, err = s.db.ExecContext(ctx, `
		INSERT INTO users (id, name, email, password_hash, created_at)
		VALUES (?, ?, ?, ?, ?)
	`, id, name, email, passwordHash, now)
	if err != nil {
		var mysqlErr *mysql.MySQLError
		if errors.As(err, &mysqlErr) && mysqlErr.Number == 1062 {
			return auth.User{}, ErrDuplicate
		}
		return auth.User{}, err
	}
	return auth.User{ID: id, Name: name, Email: email, CreatedAt: now}, nil
}

func (s *MySQLStore) GetUserByEmail(ctx context.Context, email string) (UserRow, error) {
	var u UserRow
	err := s.db.QueryRowContext(ctx, `
		SELECT id, name, email, password_hash, created_at
		FROM users WHERE email = ?
	`, email).Scan(&u.ID, &u.Name, &u.Email, &u.PasswordHash, &u.CreatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return UserRow{}, ErrNotFound
	}
	return u, err
}

func (s *MySQLStore) CreateAuthSession(ctx context.Context, tokenHash, userID string, expiresAt time.Time) error {
	_, err := s.db.ExecContext(ctx, `
		INSERT INTO auth_sessions (token_hash, user_id, expires_at)
		VALUES (?, ?, ?)
	`, tokenHash, userID, expiresAt.UTC())
	return err
}

func (s *MySQLStore) GetUserBySessionTokenHash(ctx context.Context, tokenHash string) (auth.User, error) {
	var u auth.User
	err := s.db.QueryRowContext(ctx, `
		SELECT u.id, u.name, u.email, u.created_at
		FROM auth_sessions s
		JOIN users u ON u.id = s.user_id
		WHERE s.token_hash = ? AND s.expires_at > UTC_TIMESTAMP(3)
	`, tokenHash).Scan(&u.ID, &u.Name, &u.Email, &u.CreatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return auth.User{}, ErrNotFound
	}
	return u, err
}

func (s *MySQLStore) DeleteAuthSession(ctx context.Context, tokenHash string) error {
	_, err := s.db.ExecContext(ctx, `DELETE FROM auth_sessions WHERE token_hash = ?`, tokenHash)
	return err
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
	pg := domain.PassingGrades{
		TWK: cfg.Subtests[0].PassingGrade,
		TIU: cfg.Subtests[1].PassingGrade,
		TKP: cfg.Subtests[2].PassingGrade,
	}

	switch params.Mode {
	case domain.ModeTryoutSKD:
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

	case domain.ModePractice:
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
	now := time.Now().UTC()
	expiresAt := now.Add(time.Duration(durationMinutes) * time.Minute)

	_, err = tx.ExecContext(ctx, `
		INSERT INTO exam_sessions (
			id, user_id, config_code, mode, category_filter, title, status,
			total_questions, duration_minutes, started_at, expires_at,
			twk_pg, tiu_pg, tkp_pg
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
	`, sessionID, params.UserID, defaultConfigCode, params.Mode, catFilter, title,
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
	return SessionSummary{
		ID:              sessionID,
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

func pickRandomQuestions(ctx context.Context, tx *sql.Tx, category string, limit int) ([]string, error) {
	rows, err := tx.QueryContext(ctx, `
		SELECT id FROM questions
		WHERE category = ?
		ORDER BY RAND()
		LIMIT ?
	`, category, limit)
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
	return ids, rows.Err()
}

func scalePassingGrades(ctx context.Context, tx *sql.Tx, qids []string, base domain.PassingGrades, cfg SKDConfig) domain.PassingGrades {
	counts := map[string]int{}
	for _, qid := range qids {
		var cat string
		if err := tx.QueryRowContext(ctx, `SELECT category FROM questions WHERE id = ?`, qid).Scan(&cat); err == nil {
			counts[cat]++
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
		SELECT id, mode, category_filter, title, status, total_questions, duration_minutes,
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

	now := time.Now().UTC()
	if summary.Status == domain.StatusActive && now.After(summary.ExpiresAt) {
		summary, err = s.SubmitSession(ctx, sessionID, userID)
		if err != nil {
			return SessionDetail{}, err
		}
	}

	isFinished := summary.Status == domain.StatusFinished
	rows, err := s.db.QueryContext(ctx, `
		SELECT esq.position, q.id, q.category, q.topic, q.prompt, q.image_url, q.explanation,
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
	explanations := make(map[string]string, summary.TotalQuestions)
	for rows.Next() {
		var q SessionQuestionDTO
		var img, sel sql.NullString
		var explanation string
		var flagged int
		if err := rows.Scan(&q.Position, &q.ID, &q.Category, &q.Topic, &q.Prompt, &img, &explanation, &sel, &flagged); err != nil {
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
		if isFinished {
			explanations[q.ID] = explanation
		}
		questions = append(questions, q)
	}
	if err := rows.Err(); err != nil {
		return SessionDetail{}, err
	}

	// Load options cleanly (strip score completely while session is active!).
	optRows, err := s.db.QueryContext(ctx, `
		SELECT qo.question_id, qo.option_key, qo.option_text, qo.score
		FROM exam_session_questions esq
		JOIN question_options qo ON qo.question_id = esq.question_id
		WHERE esq.session_id = ?
		ORDER BY esq.position ASC, qo.option_key ASC
	`, sessionID)
	if err != nil {
		return SessionDetail{}, err
	}
	defer optRows.Close()

	optMap := make(map[string][]QuestionOptionDTO, len(questions))
	bestKey := make(map[string]string, len(questions))
	bestScore := make(map[string]int, len(questions))
	scoreLookup := make(map[string]map[string]int, len(questions))
	for optRows.Next() {
		var qid, key, text string
		var score int
		if err := optRows.Scan(&qid, &key, &text, &score); err != nil {
			return SessionDetail{}, err
		}
		opt := QuestionOptionDTO{Key: key, Text: text}
		if isFinished {
			sVal := score
			opt.Score = &sVal
			if _, ok := bestKey[qid]; !ok || score > bestScore[qid] {
				bestKey[qid] = key
				bestScore[qid] = score
			}
			if scoreLookup[qid] == nil {
				scoreLookup[qid] = make(map[string]int, 5)
			}
			scoreLookup[qid][key] = score
		}
		optMap[qid] = append(optMap[qid], opt)
	}
	if err := optRows.Err(); err != nil {
		return SessionDetail{}, err
	}

	for i := range questions {
		qid := questions[i].ID
		questions[i].Options = optMap[qid]
		if isFinished {
			exp := explanations[qid]
			questions[i].Explanation = &exp
			if bk, ok := bestKey[qid]; ok {
				k := bk
				questions[i].CorrectKey = &k
			}
			earned := 0
			if questions[i].SelectedKey != nil {
				earned = scoreLookup[qid][*questions[i].SelectedKey]
			}
			questions[i].EarnedScore = &earned
		}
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
	if time.Now().UTC().After(expiresAt.Add(domain.SubmitGraceWindow)) {
		_, _ = s.SubmitSession(ctx, sessionID, userID)
		return ErrExpired
	}

	var keyVal sql.NullString
	var answeredAt sql.NullTime
	if selectedKey != nil && *selectedKey != "" {
		keyVal = sql.NullString{String: *selectedKey, Valid: true}
		answeredAt = sql.NullTime{Time: time.Now().UTC(), Valid: true}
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
			SELECT q.category, COALESCE(qo.score, 0)
			FROM exam_session_questions esq
			JOIN questions q ON q.id = esq.question_id
			LEFT JOIN question_options qo
			  ON qo.question_id = esq.question_id
			 AND qo.option_key = esq.selected_key
			WHERE esq.session_id = ?
		`, sessionID)
		if err != nil {
			return SessionSummary{}, err
		}

		items := make([]domain.AnsweredItem, 0)
		for rows.Next() {
			var it domain.AnsweredItem
			if err := rows.Scan(&it.Category, &it.SelectedScore); err != nil {
				_ = rows.Close()
				return SessionSummary{}, err
			}
			items = append(items, it)
		}
		if err := rows.Close(); err != nil {
			return SessionSummary{}, err
		}

		breakdown := domain.ComputeScore(items, pg, mode == domain.ModeTryoutSKD)
		finishedAt := time.Now().UTC()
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

func (s *MySQLStore) GetLeaderboard(ctx context.Context, mode string, limit int, currentUserID string) (LeaderboardResponse, error) {
	if mode != domain.ModeTryoutSKD && mode != domain.ModePractice {
		mode = domain.ModeTryoutSKD
	}
	if limit <= 0 || limit > 100 {
		limit = 20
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
			WHERE es.mode = ? AND es.status = 'finished' AND es.finished_at IS NOT NULL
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

	rows, err := s.db.QueryContext(ctx, query, mode, limit, currentUserID)
	if err != nil {
		return LeaderboardResponse{}, err
	}
	defer rows.Close()

	resp := LeaderboardResponse{
		Mode:    mode,
		Entries: make([]LeaderboardEntry, 0),
	}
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

func (s *MySQLStore) loadSessionSummary(ctx context.Context, sessionID string) (SessionSummary, string, error) {
	var item SessionSummary
	var ownerID string
	var catFilter sql.NullString
	var finishedAt sql.NullTime
	var passedInt int
	err := s.db.QueryRowContext(ctx, `
		SELECT user_id, id, mode, category_filter, title, status, total_questions, duration_minutes,
		       started_at, expires_at, finished_at,
		       twk_score, tiu_score, tkp_score, total_score, passed,
		       twk_pg, tiu_pg, tkp_pg
		FROM exam_sessions
		WHERE id = ?
	`, sessionID).Scan(
		&ownerID, &item.ID, &item.Mode, &catFilter, &item.Title, &item.Status,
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
	var catFilter sql.NullString
	var finishedAt sql.NullTime
	var passedInt int
	err := rows.Scan(
		&item.ID, &item.Mode, &catFilter, &item.Title, &item.Status,
		&item.TotalQuestions, &item.DurationMinutes,
		&item.StartedAt, &item.ExpiresAt, &finishedAt,
		&item.TWKScore, &item.TIUScore, &item.TKPScore, &item.TotalScore, &passedInt,
		&item.PassingGrades.TWK, &item.PassingGrades.TIU, &item.PassingGrades.TKP,
	)
	if err != nil {
		return SessionSummary{}, err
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
