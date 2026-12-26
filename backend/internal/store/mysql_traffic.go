package store

import (
	"context"
	"database/sql"
	"fmt"
	"strings"
	"time"

	"github.com/Siputtttt/cat/backend/internal/auth"
	"github.com/Siputtttt/cat/backend/internal/config"
)

const (
	TrafficRange1h  = "1h"
	TrafficRange24h = "24h"
	TrafficRange7d  = "7d"

	maxTrafficBatchLimit = 200
)

// NormalizeTrafficRange validates the requested traffic range and falls back to 24h.
func NormalizeTrafficRange(raw string) string {
	switch strings.ToLower(strings.TrimSpace(raw)) {
	case TrafficRange1h:
		return TrafficRange1h
	case TrafficRange7d:
		return TrafficRange7d
	default:
		return TrafficRange24h
	}
}

func trafficWindowDuration(rangeKey string) time.Duration {
	switch rangeKey {
	case TrafficRange1h:
		return time.Hour
	case TrafficRange7d:
		return 7 * 24 * time.Hour
	default:
		return 24 * time.Hour
	}
}

// InsertTrafficLogs writes a batch of sanitized HTTP request logs in a single statement.
func (s *MySQLStore) InsertTrafficLogs(ctx context.Context, logs []TrafficLogInput) error {
	if len(logs) == 0 {
		return nil
	}
	if len(logs) > maxTrafficBatchLimit {
		logs = logs[:maxTrafficBatchLimit]
	}

	var b strings.Builder
	b.WriteString(`INSERT INTO traffic_logs (user_id, ip_address, method, path, status_code, duration_ms, is_rate_limited, user_agent, created_at) VALUES `)
	args := make([]any, 0, len(logs)*9)

	for i, item := range logs {
		if i > 0 {
			b.WriteByte(',')
		}
		b.WriteString("(?, ?, ?, ?, ?, ?, ?, ?, ?)")

		var uid sql.NullString
		if item.UserID != nil && *item.UserID != "" {
			uid = sql.NullString{String: *item.UserID, Valid: true}
		}
		rl := 0
		if item.IsRateLimited {
			rl = 1
		}
		created := item.CreatedAt.In(config.JakartaLocation())
		if item.CreatedAt.IsZero() {
			created = config.Now()
		}
		duration := item.DurationMS
		if duration < 0 {
			duration = 0
		}

		args = append(args,
			uid,
			truncateUTF8(item.IPAddress, 45),
			truncateUTF8(item.Method, 10),
			truncateUTF8(item.Path, 255),
			item.StatusCode,
			duration,
			rl,
			truncateUTF8(item.UserAgent, 255),
			created,
		)
	}

	_, err := s.db.ExecContext(ctx, b.String(), args...)
	return err
}

// DeleteTrafficLogsBefore removes old traffic rows in bounded batches to keep table size healthy.
func (s *MySQLStore) DeleteTrafficLogsBefore(ctx context.Context, cutoff time.Time, limit int) (int64, error) {
	if limit <= 0 || limit > 10000 {
		limit = 5000
	}
	res, err := s.db.ExecContext(ctx, `
		DELETE FROM traffic_logs
		WHERE created_at < ?
		LIMIT ?
	`, cutoff.In(config.JakartaLocation()), limit)
	if err != nil {
		return 0, err
	}
	return res.RowsAffected()
}

// GetAdminOverview loads platform counts plus traffic and spam-IP metrics for the given window.
func (s *MySQLStore) GetAdminOverview(ctx context.Context, rangeKey string) (AdminOverview, error) {
	normRange := NormalizeTrafficRange(rangeKey)
	now := config.Now()
	since := now.Add(-trafficWindowDuration(normRange))

	ov := AdminOverview{
		Range:         normRange,
		GeneratedAt:   now,
		TrafficSeries: make([]TrafficBucket, 0),
		TopUsers:      make([]UserTrafficEntry, 0),
		TopIPs:        make([]IPTrafficEntry, 0),
		RecentAlerts:  make([]TrafficAlertEntry, 0),
	}

	if err := s.db.QueryRowContext(ctx, `
		SELECT
			(SELECT COUNT(*) FROM users) AS total_users,
			(SELECT COUNT(*) FROM users WHERE role_id = ?) AS superadmin_count,
			(SELECT COUNT(*) FROM users WHERE role_id = ?) AS admin_count,
			(SELECT COUNT(*) FROM users WHERE role_id = ?) AS regular_user_count,
			(SELECT COUNT(*) FROM questions WHERE deleted_at IS NULL) AS total_questions,
			(SELECT COUNT(*) FROM exam_sessions WHERE status = 'active') AS active_sessions,
			(SELECT COUNT(*) FROM exam_sessions WHERE status = 'finished') AS finished_sessions
	`, auth.RoleIDSuperAdmin, auth.RoleIDAdmin, auth.RoleIDUser).Scan(
		&ov.TotalUsers,
		&ov.SuperAdminCount,
		&ov.AdminCount,
		&ov.RegularUserCount,
		&ov.TotalQuestions,
		&ov.ActiveSessions,
		&ov.FinishedSessions,
	); err != nil {
		return AdminOverview{}, err
	}

	summary, err := s.loadTrafficSummary(ctx, since)
	if err != nil {
		return AdminOverview{}, fmt.Errorf("load traffic summary: %w", err)
	}
	series, err := s.loadTrafficSeries(ctx, normRange, since, now)
	if err != nil {
		return AdminOverview{}, fmt.Errorf("load traffic series: %w", err)
	}
	topUsers, err := s.loadTopUserTraffic(ctx, since, 10)
	if err != nil {
		return AdminOverview{}, fmt.Errorf("load top user traffic: %w", err)
	}
	topIPs, err := s.loadTopIPTraffic(ctx, since, 15)
	if err != nil {
		return AdminOverview{}, fmt.Errorf("load top ip traffic: %w", err)
	}
	recentAlerts, err := s.loadRecentTrafficAlerts(ctx, since, 20)
	if err != nil {
		return AdminOverview{}, fmt.Errorf("load recent traffic alerts: %w", err)
	}

	suspicious := 0
	for _, entry := range topIPs {
		if entry.RiskLevel != "low" {
			suspicious++
		}
	}
	summary.SuspiciousIPCount = suspicious

	ov.TrafficSummary = summary
	ov.TrafficSeries = series
	ov.TopUsers = topUsers
	ov.TopIPs = topIPs
	ov.RecentAlerts = recentAlerts
	return ov, nil
}

func (s *MySQLStore) loadTrafficSummary(ctx context.Context, since time.Time) (TrafficSummary, error) {
	var sum TrafficSummary
	var avgDuration sql.NullFloat64
	err := s.db.QueryRowContext(ctx, `
		SELECT
			COUNT(*) AS total_requests,
			COUNT(DISTINCT ip_address) AS unique_ips,
			COUNT(DISTINCT user_id) AS active_users,
			COALESCE(SUM(CASE WHEN is_rate_limited = 1 OR status_code = 429 THEN 1 ELSE 0 END), 0) AS rate_limited_requests,
			COALESCE(SUM(CASE WHEN status_code >= 400 AND status_code < 500 THEN 1 ELSE 0 END), 0) AS error_4xx,
			COALESCE(SUM(CASE WHEN status_code >= 500 THEN 1 ELSE 0 END), 0) AS error_5xx,
			COALESCE(SUM(CASE WHEN path = '/api/auth/login' AND status_code = 401 THEN 1 ELSE 0 END), 0) AS failed_logins,
			COALESCE(SUM(CASE WHEN status_code = 403 THEN 1 ELSE 0 END), 0) AS forbidden_probes,
			AVG(duration_ms) AS avg_duration_ms
		FROM traffic_logs
		WHERE created_at >= ?
	`, since).Scan(
		&sum.TotalRequests,
		&sum.UniqueIPs,
		&sum.ActiveUsers,
		&sum.RateLimitedRequests,
		&sum.Error4xx,
		&sum.Error5xx,
		&sum.FailedLogins,
		&sum.ForbiddenProbes,
		&avgDuration,
	)
	if avgDuration.Valid {
		sum.AvgDurationMS = int(avgDuration.Float64 + 0.5)
	}
	return sum, err
}

func (s *MySQLStore) loadTrafficSeries(ctx context.Context, rangeKey string, since, now time.Time) ([]TrafficBucket, error) {
	var bucketExpr string
	var step time.Duration
	var layout string

	switch rangeKey {
	case TrafficRange1h:
		// 5-minute Asia/Jakarta (WIB) buckets
		bucketExpr = "CONCAT(DATE_FORMAT(created_at, '%Y-%m-%d %H:'), LPAD(FLOOR(MINUTE(created_at) / 5) * 5, 2, '0'), ':00')"
		step = 5 * time.Minute
		layout = "2006-01-02 15:04:05"
	case TrafficRange7d:
		// Daily Asia/Jakarta (WIB) buckets
		bucketExpr = "DATE_FORMAT(created_at, '%Y-%m-%d 00:00:00')"
		step = 24 * time.Hour
		layout = "2006-01-02 15:04:05"
	default:
		// Hourly Asia/Jakarta (WIB) buckets
		bucketExpr = "DATE_FORMAT(created_at, '%Y-%m-%d %H:00:00')"
		step = time.Hour
		layout = "2006-01-02 15:04:05"
	}

	query := fmt.Sprintf(`
		SELECT
			%s AS bucket_key,
			COUNT(*) AS total_requests,
			COALESCE(SUM(CASE WHEN is_rate_limited = 1 OR status_code = 429 THEN 1 ELSE 0 END), 0) AS rate_limited_requests,
			COALESCE(SUM(CASE WHEN status_code >= 400 THEN 1 ELSE 0 END), 0) AS error_requests
		FROM traffic_logs
		WHERE created_at >= ?
		GROUP BY bucket_key
		ORDER BY bucket_key ASC
	`, bucketExpr)

	rows, err := s.db.QueryContext(ctx, query, since)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	type counts struct {
		total       int
		rateLimited int
		errors      int
	}
	byKey := make(map[string]counts)
	for rows.Next() {
		var key string
		var c counts
		if err := rows.Scan(&key, &c.total, &c.rateLimited, &c.errors); err != nil {
			return nil, err
		}
		byKey[key] = c
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}

	loc := config.JakartaLocation()
	start := truncateInLocation(since, step, loc)
	end := truncateInLocation(now, step, loc)
	series := make([]TrafficBucket, 0)
	for t := start; !t.After(end); t = t.Add(step) {
		key := t.Format(layout)
		c := byKey[key]
		label := formatBucketLabel(rangeKey, t)
		series = append(series, TrafficBucket{
			Bucket:              t.Format(time.RFC3339),
			Label:               label,
			TotalRequests:       c.total,
			RateLimitedRequests: c.rateLimited,
			ErrorRequests:       c.errors,
		})
	}
	return series, nil
}

func truncateInLocation(t time.Time, step time.Duration, loc *time.Location) time.Time {
	lt := t.In(loc)
	switch step {
	case 24 * time.Hour:
		return time.Date(lt.Year(), lt.Month(), lt.Day(), 0, 0, 0, 0, loc)
	case time.Hour:
		return time.Date(lt.Year(), lt.Month(), lt.Day(), lt.Hour(), 0, 0, 0, loc)
	default:
		mins := (lt.Minute() / 5) * 5
		return time.Date(lt.Year(), lt.Month(), lt.Day(), lt.Hour(), mins, 0, 0, loc)
	}
}

func formatBucketLabel(rangeKey string, t time.Time) string {
	switch rangeKey {
	case TrafficRange7d:
		return t.Format("02/01")
	default:
		return t.Format("15:04")
	}
}

func (s *MySQLStore) loadTopUserTraffic(ctx context.Context, since time.Time, limit int) ([]UserTrafficEntry, error) {
	rows, err := s.db.QueryContext(ctx, `
		SELECT
			t.user_id,
			COALESCE(u.name, 'Pengguna Dihapus') AS user_name,
			COALESCE(u.email, '-') AS user_email,
			COALESCE(r.code, 'user') AS user_role,
			COUNT(*) AS request_count,
			COUNT(DISTINCT t.ip_address) AS unique_ips,
			COALESCE(SUM(CASE WHEN t.status_code >= 400 THEN 1 ELSE 0 END), 0) AS error_count,
			MAX(t.created_at) AS last_seen_at,
			COALESCE((
				SELECT t2.path
				FROM traffic_logs t2
				WHERE t2.user_id = t.user_id AND t2.created_at >= ?
				ORDER BY t2.created_at DESC, t2.id DESC
				LIMIT 1
			), '-') AS last_path
		FROM traffic_logs t
		LEFT JOIN users u ON u.id = t.user_id
		LEFT JOIN roles r ON r.id = u.role_id
		WHERE t.created_at >= ? AND t.user_id IS NOT NULL
		GROUP BY t.user_id, u.name, u.email, r.code
		ORDER BY request_count DESC, last_seen_at DESC
		LIMIT ?
	`, since, since, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	entries := make([]UserTrafficEntry, 0)
	for rows.Next() {
		var e UserTrafficEntry
		if err := rows.Scan(
			&e.UserID, &e.UserName, &e.UserEmail, &e.UserRole,
			&e.RequestCount, &e.UniqueIPs, &e.ErrorCount,
			&e.LastSeenAt, &e.LastPath,
		); err != nil {
			return nil, err
		}
		entries = append(entries, e)
	}
	return entries, rows.Err()
}

func (s *MySQLStore) loadTopIPTraffic(ctx context.Context, since time.Time, limit int) ([]IPTrafficEntry, error) {
	rows, err := s.db.QueryContext(ctx, `
		SELECT
			t.ip_address,
			COUNT(*) AS request_count,
			COALESCE(SUM(CASE WHEN t.is_rate_limited = 1 OR t.status_code = 429 THEN 1 ELSE 0 END), 0) AS rate_limited_count,
			COALESCE(SUM(CASE WHEN t.path = '/api/auth/login' AND t.status_code = 401 THEN 1 ELSE 0 END), 0) AS failed_login_count,
			COALESCE(SUM(CASE WHEN t.status_code = 403 THEN 1 ELSE 0 END), 0) AS forbidden_count,
			COALESCE(SUM(CASE WHEN t.status_code >= 400 THEN 1 ELSE 0 END), 0) AS error_count,
			COUNT(DISTINCT t.user_id) AS unique_users,
			MAX(t.created_at) AS last_seen_at,
			COALESCE((
				SELECT t2.path
				FROM traffic_logs t2
				WHERE t2.ip_address = t.ip_address AND t2.created_at >= ?
				GROUP BY t2.path
				ORDER BY COUNT(*) DESC
				LIMIT 1
			), '-') AS top_path
		FROM traffic_logs t
		WHERE t.created_at >= ?
		GROUP BY t.ip_address
		ORDER BY
			(COALESCE(SUM(CASE WHEN t.is_rate_limited = 1 OR t.status_code = 429 THEN 1 ELSE 0 END), 0) * 10
			 + COALESCE(SUM(CASE WHEN t.status_code = 403 THEN 1 ELSE 0 END), 0) * 5
			 + COALESCE(SUM(CASE WHEN t.path = '/api/auth/login' AND t.status_code = 401 THEN 1 ELSE 0 END), 0) * 3) DESC,
			request_count DESC,
			last_seen_at DESC
		LIMIT ?
	`, since, since, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	entries := make([]IPTrafficEntry, 0)
	for rows.Next() {
		var e IPTrafficEntry
		if err := rows.Scan(
			&e.IPAddress,
			&e.RequestCount,
			&e.RateLimitedCount,
			&e.FailedLoginCount,
			&e.ForbiddenCount,
			&e.ErrorCount,
			&e.UniqueUsers,
			&e.LastSeenAt,
			&e.TopPath,
		); err != nil {
			return nil, err
		}
		e.RiskLevel = ClassifyIPRisk(e)
		entries = append(entries, e)
	}
	return entries, rows.Err()
}

// ClassifyIPRisk marks an IP as high/medium/low based on abuse and spam signals.
func ClassifyIPRisk(e IPTrafficEntry) string {
	if e.RateLimitedCount > 0 || e.FailedLoginCount >= 5 || e.ForbiddenCount >= 3 {
		return "high"
	}
	if e.FailedLoginCount >= 2 || e.ForbiddenCount >= 1 || e.ErrorCount >= 10 || e.RequestCount >= 300 {
		return "medium"
	}
	return "low"
}

func (s *MySQLStore) loadRecentTrafficAlerts(ctx context.Context, since time.Time, limit int) ([]TrafficAlertEntry, error) {
	rows, err := s.db.QueryContext(ctx, `
		SELECT
			t.id,
			t.ip_address,
			t.user_id,
			u.name AS user_name,
			t.method,
			t.path,
			t.status_code,
			t.is_rate_limited,
			t.duration_ms,
			t.created_at
		FROM traffic_logs t
		LEFT JOIN users u ON u.id = t.user_id
		WHERE t.created_at >= ?
		  AND (t.is_rate_limited = 1 OR t.status_code IN (401, 403, 429) OR t.status_code >= 500)
		ORDER BY t.created_at DESC, t.id DESC
		LIMIT ?
	`, since, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	entries := make([]TrafficAlertEntry, 0)
	for rows.Next() {
		var e TrafficAlertEntry
		var uid, uname sql.NullString
		var rl int
		if err := rows.Scan(
			&e.ID, &e.IPAddress, &uid, &uname,
			&e.Method, &e.Path, &e.StatusCode, &rl,
			&e.DurationMS, &e.CreatedAt,
		); err != nil {
			return nil, err
		}
		if uid.Valid {
			v := uid.String
			e.UserID = &v
		}
		if uname.Valid {
			v := uname.String
			e.UserName = &v
		}
		e.IsRateLimited = rl == 1
		entries = append(entries, e)
	}
	return entries, rows.Err()
}

func truncateUTF8(s string, maxBytes int) string {
	s = strings.TrimSpace(s)
	if len(s) <= maxBytes {
		return s
	}
	cut := 0
	for idx := range s {
		if idx > maxBytes {
			break
		}
		cut = idx
	}
	return s[:cut]
}
