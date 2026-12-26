package httpapi

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"log/slog"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/Siputtttt/cat/backend/internal/auth"
	"github.com/Siputtttt/cat/backend/internal/config"
	"github.com/Siputtttt/cat/backend/internal/domain"
	"github.com/Siputtttt/cat/backend/internal/store"
)

type fakeStore struct {
	pingErr       error
	usersByEmail  map[string]store.UserRow
	sessionsByTok map[string]auth.User
	activeDetail  store.SessionDetail
	saveErr       error
	leaderboard   store.LeaderboardResponse
	lastAdminRng  string
	questions     map[string]store.AdminQuestionEntry
	packages      map[string]store.QuestionPackageEntry
}

func newFakeStore() *fakeStore {
	return &fakeStore{
		usersByEmail:  make(map[string]store.UserRow),
		sessionsByTok: make(map[string]auth.User),
		questions:     make(map[string]store.AdminQuestionEntry),
		packages:      make(map[string]store.QuestionPackageEntry),
		activeDetail: store.SessionDetail{
			Session: store.SessionSummary{
				ID:             "sess-1",
				Mode:           domain.ModeTryoutSKD,
				Status:         domain.StatusActive,
				TotalQuestions: 1,
			},
			ServerNow:        time.Now().UTC(),
			RemainingSeconds: 600,
			Questions: []store.SessionQuestionDTO{
				{
					Position: 1,
					ID:       "twk-001",
					Category: "TWK",
					Prompt:   "Contoh soal?",
					Options: []store.QuestionOptionDTO{
						{Key: "A", Text: "Opsi A"},
						{Key: "B", Text: "Opsi B"},
					},
				},
			},
		},
		leaderboard: store.LeaderboardResponse{
			Mode: domain.ModeTryoutSKD,
			Entries: []store.LeaderboardEntry{
				{Rank: 1, UserID: "u-1", UserName: "Budi", TWKScore: 100, TIUScore: 120, TKPScore: 190, TotalScore: 410, Passed: true},
			},
		},
	}
}

func (f *fakeStore) Ping(context.Context) error { return f.pingErr }

func (f *fakeStore) GetSKDConfig(context.Context, string) (store.SKDConfig, error) {
	return store.SKDConfig{
		Code:            "umum",
		Formation:       "Umum",
		DurationMinutes: 100,
		TotalQuestions:  110,
		TotalMaxScore:   550,
		Subtests: []store.SubtestConfig{
			{Code: "TWK", QuestionCount: 30, MaxScore: 150, PassingGrade: 65},
			{Code: "TIU", QuestionCount: 35, MaxScore: 175, PassingGrade: 80},
			{Code: "TKP", QuestionCount: 45, MaxScore: 225, PassingGrade: 166},
		},
	}, nil
}

func (f *fakeStore) CreateUser(_ context.Context, name, email, hash string) (auth.User, error) {
	if _, exists := f.usersByEmail[email]; exists {
		return auth.User{}, store.ErrDuplicate
	}
	u := store.UserRow{ID: "u-1", Name: name, Email: email, RoleID: auth.RoleIDUser, Role: auth.RoleUser, PasswordHash: hash, CreatedAt: config.Now()}
	f.usersByEmail[email] = u
	return auth.User{ID: u.ID, Name: u.Name, Email: u.Email, RoleID: u.RoleID, Role: u.Role, CreatedAt: u.CreatedAt}, nil
}

func (f *fakeStore) GetUserByEmail(_ context.Context, email string) (store.UserRow, error) {
	u, ok := f.usersByEmail[email]
	if !ok {
		return store.UserRow{}, store.ErrNotFound
	}
	return u, nil
}

func (f *fakeStore) CreateAuthSession(_ context.Context, tokenHash, userID string, _ time.Time) error {
	for _, u := range f.usersByEmail {
		if u.ID == userID {
			f.sessionsByTok[tokenHash] = auth.User{ID: u.ID, Name: u.Name, Email: u.Email, RoleID: u.RoleID, Role: u.Role, CreatedAt: u.CreatedAt}
			return nil
		}
	}
	f.sessionsByTok[tokenHash] = auth.User{ID: userID, Name: "Test", RoleID: auth.RoleIDUser, Role: auth.RoleUser}
	return nil
}

func (f *fakeStore) GetUserBySessionTokenHash(_ context.Context, tokenHash string) (auth.User, error) {
	u, ok := f.sessionsByTok[tokenHash]
	if !ok {
		return auth.User{}, store.ErrNotFound
	}
	return u, nil
}

func (f *fakeStore) DeleteAuthSession(_ context.Context, tokenHash string) error {
	delete(f.sessionsByTok, tokenHash)
	return nil
}

func (f *fakeStore) CreateExamSession(context.Context, store.CreateSessionParams) (store.SessionSummary, error) {
	return f.activeDetail.Session, nil
}

func (f *fakeStore) ListUserSessions(context.Context, string, int) ([]store.SessionSummary, error) {
	return []store.SessionSummary{f.activeDetail.Session}, nil
}

func (f *fakeStore) GetSessionDetail(context.Context, string, string) (store.SessionDetail, error) {
	return f.activeDetail, nil
}

func (f *fakeStore) SaveAnswer(context.Context, string, string, string, *string, bool) error {
	return f.saveErr
}

func (f *fakeStore) SubmitSession(context.Context, string, string) (store.SessionSummary, error) {
	s := f.activeDetail.Session
	s.Status = domain.StatusFinished
	s.TotalScore = 350
	return s, nil
}

func (f *fakeStore) GetLeaderboard(context.Context, string, int, string) (store.LeaderboardResponse, error) {
	return f.leaderboard, nil
}

func (f *fakeStore) GetAdminOverview(_ context.Context, rangeKey string) (store.AdminOverview, error) {
	f.lastAdminRng = rangeKey
	return store.AdminOverview{
		TotalUsers:       11,
		SuperAdminCount:  1,
		AdminCount:       1,
		RegularUserCount: 9,
		TotalQuestions:   110,
		ActiveSessions:   2,
		FinishedSessions: 14,
		Range:            rangeKey,
		GeneratedAt:      time.Now().UTC(),
		TrafficSummary: store.TrafficSummary{
			TotalRequests:       42,
			UniqueIPs:           3,
			ActiveUsers:         2,
			RateLimitedRequests: 4,
			SuspiciousIPCount:   1,
		},
		TrafficSeries: []store.TrafficBucket{},
		TopUsers:      []store.UserTrafficEntry{},
		TopIPs:        []store.IPTrafficEntry{},
		RecentAlerts:  []store.TrafficAlertEntry{},
	}, nil
}

func (f *fakeStore) ListAdminUsers(context.Context) ([]store.AdminUserEntry, error) {
	out := make([]store.AdminUserEntry, 0, len(f.usersByEmail))
	for _, u := range f.usersByEmail {
		out = append(out, store.AdminUserEntry{
			ID:        u.ID,
			Name:      u.Name,
			Email:     u.Email,
			RoleID:    u.RoleID,
			Role:      u.Role,
			CreatedAt: u.CreatedAt,
		})
	}
	return out, nil
}

func (f *fakeStore) CreateAdminUser(_ context.Context, p store.AdminCreateUserParams) (store.AdminUserEntry, error) {
	if _, exists := f.usersByEmail[p.Email]; exists {
		return store.AdminUserEntry{}, store.ErrDuplicate
	}
	roleID, _ := auth.RoleIDByCode(p.Role)
	row := store.UserRow{ID: "u-new", Name: p.Name, Email: p.Email, RoleID: roleID, Role: p.Role, PasswordHash: p.PasswordHash, CreatedAt: config.Now()}
	f.usersByEmail[p.Email] = row
	return store.AdminUserEntry{ID: row.ID, Name: row.Name, Email: row.Email, RoleID: row.RoleID, Role: row.Role, CreatedAt: row.CreatedAt}, nil
}

func (f *fakeStore) UpdateAdminUser(_ context.Context, p store.AdminUpdateUserParams) (store.AdminUserEntry, error) {
	for k, u := range f.usersByEmail {
		if u.ID == p.ID {
			if p.Email != u.Email {
				if _, dup := f.usersByEmail[p.Email]; dup {
					return store.AdminUserEntry{}, store.ErrDuplicate
				}
				delete(f.usersByEmail, k)
			}
			roleID, _ := auth.RoleIDByCode(p.Role)
			u.Name = p.Name
			u.Email = p.Email
			u.RoleID = roleID
			u.Role = p.Role
			if p.PasswordHash != "" {
				u.PasswordHash = p.PasswordHash
			}
			f.usersByEmail[p.Email] = u
			return store.AdminUserEntry{ID: u.ID, Name: u.Name, Email: u.Email, RoleID: u.RoleID, Role: u.Role, CreatedAt: u.CreatedAt}, nil
		}
	}
	return store.AdminUserEntry{}, store.ErrNotFound
}

func (f *fakeStore) DeleteAdminUser(_ context.Context, id string) error {
	for k, u := range f.usersByEmail {
		if u.ID == id {
			delete(f.usersByEmail, k)
			return nil
		}
	}
	return store.ErrNotFound
}

func (f *fakeStore) ListAdminQuestions(_ context.Context, filter store.AdminQuestionFilter, includeCreators bool) (store.AdminQuestionsResponse, error) {
	out := make([]store.AdminQuestionEntry, 0)
	for _, q := range f.questions {
		if filter.UserID != "" {
			if filter.UserID == store.QuestionUserUnassigned {
				if q.UserID != nil {
					continue
				}
			} else if q.UserID == nil || *q.UserID != filter.UserID {
				continue
			}
		}
		if filter.Category != "" && q.Category != filter.Category {
			continue
		}
		if filter.Difficulty != "" && q.Difficulty != filter.Difficulty {
			continue
		}
		if filter.IsActive != nil && q.IsActive != *filter.IsActive {
			continue
		}
		if filter.Search != "" {
			s := strings.ToLower(filter.Search)
			if !strings.Contains(strings.ToLower(q.ID), s) &&
				!strings.Contains(strings.ToLower(q.Topic), s) &&
				!strings.Contains(strings.ToLower(q.Prompt), s) {
				continue
			}
		}
		out = append(out, q)
	}
	active := map[string]int{}
	pending := map[string]int{}
	revision := map[string]int{}
	for _, q := range f.questions {
		switch q.IsActive {
		case domain.QuestionStatusActive:
			active[q.Category]++
		case domain.QuestionStatusRevision:
			revision[q.Category]++
		default:
			pending[q.Category]++
		}
	}
	resp := store.AdminQuestionsResponse{
		Questions: out,
		Total:     len(out),
		Limit:     filter.Limit,
		Offset:    filter.Offset,
		Summary: []store.QuestionCategoryQuota{
			{Category: "TWK", Active: active["TWK"], Pending: pending["TWK"], Revision: revision["TWK"], Inactive: pending["TWK"] + revision["TWK"], Target: 30},
			{Category: "TIU", Active: active["TIU"], Pending: pending["TIU"], Revision: revision["TIU"], Inactive: pending["TIU"] + revision["TIU"], Target: 35},
			{Category: "TKP", Active: active["TKP"], Pending: pending["TKP"], Revision: revision["TKP"], Inactive: pending["TKP"] + revision["TKP"], Target: 45},
		},
	}
	if includeCreators {
		resp.Creators = []store.QuestionCreatorOption{
			{ID: "a-1", Name: "Admin Satu", Role: auth.RoleAdmin},
			{ID: "a-2", Name: "Admin Dua", Role: auth.RoleAdmin},
		}
	}
	return resp, nil
}

func (f *fakeStore) CreateAdminQuestion(_ context.Context, q domain.QuestionInput, status int, reviewNote *string) (store.AdminQuestionEntry, error) {
	if _, exists := f.questions[q.ID]; exists {
		return store.AdminQuestionEntry{}, store.ErrDuplicate
	}
	opts := make([]store.AdminQuestionOption, 0, len(q.Options))
	for _, o := range q.Options {
		opts = append(opts, store.AdminQuestionOption{Key: o.Key, Text: o.Text, Score: o.Score})
	}
	var note *string
	if status == domain.QuestionStatusRevision && reviewNote != nil && strings.TrimSpace(*reviewNote) != "" {
		v := strings.TrimSpace(*reviewNote)
		note = &v
	}
	entry := store.AdminQuestionEntry{
		ID:          q.ID,
		UserID:      q.UserID,
		Category:    q.Category,
		Topic:       q.Topic,
		Difficulty:  q.Difficulty,
		Prompt:      q.Prompt,
		ImageURL:    q.ImageURL,
		Options:     opts,
		Explanation: q.Explanation,
		IsActive:    status,
		ReviewNote:  note,
		CreatedAt:   config.Now(),
	}
	f.questions[q.ID] = entry
	return entry, nil
}

func (f *fakeStore) UpdateAdminQuestion(_ context.Context, q domain.QuestionInput, status *int, reviewNote *string, actorUserID string, isSuperAdmin bool) (store.AdminQuestionEntry, error) {
	existing, exists := f.questions[q.ID]
	if !exists {
		return store.AdminQuestionEntry{}, store.ErrNotFound
	}
	if !isSuperAdmin && (existing.UserID == nil || *existing.UserID != actorUserID) {
		return store.AdminQuestionEntry{}, store.ErrForbidden
	}
	opts := make([]store.AdminQuestionOption, 0, len(q.Options))
	for _, o := range q.Options {
		opts = append(opts, store.AdminQuestionOption{Key: o.Key, Text: o.Text, Score: o.Score})
	}
	existing.Category = q.Category
	existing.Topic = q.Topic
	existing.Difficulty = q.Difficulty
	existing.Prompt = q.Prompt
	existing.ImageURL = q.ImageURL
	existing.Options = opts
	existing.Explanation = q.Explanation
	if !isSuperAdmin {
		existing.IsActive = domain.QuestionStatusPending
		existing.ReviewNote = nil
	} else {
		if status != nil {
			existing.IsActive = *status
		}
		if existing.IsActive == domain.QuestionStatusRevision {
			if reviewNote != nil {
				trimmed := strings.TrimSpace(*reviewNote)
				if trimmed == "" {
					existing.ReviewNote = nil
				} else {
					existing.ReviewNote = &trimmed
				}
			}
		} else {
			existing.ReviewNote = nil
		}
	}
	f.questions[q.ID] = existing
	return existing, nil
}

func (f *fakeStore) SetAdminQuestionStatus(_ context.Context, id string, status int, reviewNote *string, actorUserID string, isSuperAdmin bool) (store.AdminQuestionEntry, error) {
	if _, err := f.BulkSetAdminQuestionsStatus(context.Background(), []string{id}, status, reviewNote, actorUserID, isSuperAdmin); err != nil {
		return store.AdminQuestionEntry{}, err
	}
	return f.questions[id], nil
}

func (f *fakeStore) DeleteAdminQuestion(_ context.Context, id, actorUserID string, isSuperAdmin bool) error {
	_, err := f.BulkSoftDeleteAdminQuestions(context.Background(), []string{id}, actorUserID, isSuperAdmin)
	return err
}

func (f *fakeStore) BulkSetAdminQuestionsStatus(_ context.Context, ids []string, status int, reviewNote *string, actorUserID string, isSuperAdmin bool) (int, error) {
	if !isSuperAdmin && status != domain.QuestionStatusPending {
		return 0, store.ErrForbidden
	}
	for _, id := range ids {
		existing, exists := f.questions[id]
		if !exists {
			return 0, store.ErrNotFound
		}
		if !isSuperAdmin && (existing.UserID == nil || *existing.UserID != actorUserID) {
			return 0, store.ErrForbidden
		}
	}
	var note *string
	if status == domain.QuestionStatusRevision && reviewNote != nil && strings.TrimSpace(*reviewNote) != "" {
		v := strings.TrimSpace(*reviewNote)
		note = &v
	}
	for _, id := range ids {
		q := f.questions[id]
		q.IsActive = status
		q.ReviewNote = note
		f.questions[id] = q
	}
	return len(ids), nil
}

func (f *fakeStore) BulkSoftDeleteAdminQuestions(_ context.Context, ids []string, actorUserID string, isSuperAdmin bool) (int, error) {
	for _, id := range ids {
		existing, exists := f.questions[id]
		if !exists {
			return 0, store.ErrNotFound
		}
		if !isSuperAdmin && (existing.UserID == nil || *existing.UserID != actorUserID) {
			return 0, store.ErrForbidden
		}
	}
	for _, id := range ids {
		delete(f.questions, id)
	}
	return len(ids), nil
}

func (f *fakeStore) ListQuestionPackages(_ context.Context, filter store.QuestionPackageFilter, _ string, isSuperAdmin bool) (store.QuestionPackagesResponse, error) {
	out := make([]store.QuestionPackageEntry, 0)
	for _, p := range f.packages {
		if filter.UserID != "" && (p.UserID == nil || *p.UserID != filter.UserID) {
			continue
		}
		if filter.IsActive != nil && p.IsActive != *filter.IsActive {
			continue
		}
		out = append(out, p)
	}
	resp := store.QuestionPackagesResponse{
		Packages:        out,
		Total:           len(out),
		Limit:           filter.Limit,
		Offset:          filter.Offset,
		DefaultDuration: 100,
		Availability: []store.QuestionCategoryQuota{
			{Category: "TWK", Target: 30},
			{Category: "TIU", Target: 35},
			{Category: "TKP", Target: 45},
		},
	}
	if isSuperAdmin {
		resp.Creators = []store.QuestionCreatorOption{{ID: "a-1", Name: "Admin Satu", Role: auth.RoleAdmin}}
	}
	return resp, nil
}

func (f *fakeStore) ListPackagePoolQuestions(_ context.Context, actorUserID string, isSuperAdmin bool) (store.PackagePoolResponse, error) {
	out := make([]store.PackagePoolQuestion, 0)
	for _, q := range f.questions {
		if q.IsActive != domain.QuestionStatusActive {
			continue
		}
		if !isSuperAdmin && (q.UserID == nil || *q.UserID != actorUserID) {
			continue
		}
		out = append(out, store.PackagePoolQuestion{
			ID:         q.ID,
			Category:   q.Category,
			Topic:      q.Topic,
			Difficulty: q.Difficulty,
			Prompt:     q.Prompt,
		})
	}
	return store.PackagePoolResponse{
		Questions:       out,
		DefaultDuration: 100,
		Targets: []store.QuestionCategoryQuota{
			{Category: "TWK", Target: 30},
			{Category: "TIU", Target: 35},
			{Category: "TKP", Target: 45},
		},
	}, nil
}

func (f *fakeStore) CreateQuestionPackage(_ context.Context, input store.QuestionPackageInput, actorUserID string, isSuperAdmin bool) (store.QuestionPackageEntry, error) {
	counts := map[string]int{}
	for _, qid := range input.QuestionIDs {
		q, ok := f.questions[qid]
		if !ok || q.IsActive != domain.QuestionStatusActive {
			return store.QuestionPackageEntry{}, &store.PackageValidationError{Message: "soal tidak tersedia"}
		}
		if !isSuperAdmin && (q.UserID == nil || *q.UserID != actorUserID) {
			return store.QuestionPackageEntry{}, store.ErrForbidden
		}
		counts[q.Category]++
	}
	if counts["TWK"] != 30 || counts["TIU"] != 35 || counts["TKP"] != 45 {
		return store.QuestionPackageEntry{}, &store.PackageValidationError{Message: "Komposisi paket belum sesuai standar SKD."}
	}
	uid := actorUserID
	entry := store.QuestionPackageEntry{
		ID:              "pkg-1",
		UserID:          &uid,
		Title:           input.Title,
		Description:     input.Description,
		DurationMinutes: input.DurationMinutes,
		QuestionIDs:     input.QuestionIDs,
		TWKCount:        counts["TWK"],
		TIUCount:        counts["TIU"],
		TKPCount:        counts["TKP"],
		TotalQuestions:  110,
		IsActive:        input.IsActive == nil || *input.IsActive,
		CreatedAt:       config.Now(),
	}
	f.packages[entry.ID] = entry
	return entry, nil
}

func (f *fakeStore) UpdateQuestionPackage(_ context.Context, id string, input store.QuestionPackageInput, actorUserID string, isSuperAdmin bool) (store.QuestionPackageEntry, error) {
	p, ok := f.packages[id]
	if !ok {
		return store.QuestionPackageEntry{}, store.ErrNotFound
	}
	if !isSuperAdmin && (p.UserID == nil || *p.UserID != actorUserID) {
		return store.QuestionPackageEntry{}, store.ErrForbidden
	}
	p.Title = input.Title
	f.packages[id] = p
	return p, nil
}

func (f *fakeStore) SetQuestionPackageActive(_ context.Context, id string, isActive bool, actorUserID string, isSuperAdmin bool) (store.QuestionPackageEntry, error) {
	if _, err := f.BulkSetQuestionPackagesActive(context.Background(), []string{id}, isActive, actorUserID, isSuperAdmin); err != nil {
		return store.QuestionPackageEntry{}, err
	}
	return f.packages[id], nil
}

func (f *fakeStore) BulkSetQuestionPackagesActive(_ context.Context, ids []string, isActive bool, actorUserID string, isSuperAdmin bool) (int, error) {
	for _, id := range ids {
		p, ok := f.packages[id]
		if !ok {
			return 0, store.ErrNotFound
		}
		if !isSuperAdmin && (p.UserID == nil || *p.UserID != actorUserID) {
			return 0, store.ErrForbidden
		}
	}
	for _, id := range ids {
		p := f.packages[id]
		p.IsActive = isActive
		f.packages[id] = p
	}
	return len(ids), nil
}

func (f *fakeStore) BulkSoftDeleteQuestionPackages(_ context.Context, ids []string, actorUserID string, isSuperAdmin bool) (int, error) {
	for _, id := range ids {
		p, ok := f.packages[id]
		if !ok {
			return 0, store.ErrNotFound
		}
		if !isSuperAdmin && (p.UserID == nil || *p.UserID != actorUserID) {
			return 0, store.ErrForbidden
		}
	}
	for _, id := range ids {
		delete(f.packages, id)
	}
	return len(ids), nil
}

func newTestHandler(fs *fakeStore) http.Handler {
	cfg := config.Config{
		Env:             "test",
		Port:            "8080",
		AllowedOrigins:  []string{"http://localhost:5173"},
		SessionTTLHours: 24,
	}
	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	return NewHandler(cfg, logger, fs)
}

func TestHealthEndpoint(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "/api/health", nil)
	rec := httptest.NewRecorder()
	newTestHandler(newFakeStore()).ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", rec.Code)
	}
	if rec.Header().Get("X-Content-Type-Options") != "nosniff" {
		t.Fatalf("expected nosniff header")
	}
}

func TestCORSAllowlist(t *testing.T) {
	handler := newTestHandler(newFakeStore())

	okReq := httptest.NewRequest(http.MethodOptions, "/api/health", nil)
	okReq.Header.Set("Origin", "http://localhost:5173")
	okRec := httptest.NewRecorder()
	handler.ServeHTTP(okRec, okReq)
	if okRec.Code != http.StatusNoContent {
		t.Fatalf("expected 204 for allowed origin, got %d", okRec.Code)
	}

	badReq := httptest.NewRequest(http.MethodOptions, "/api/health", nil)
	badReq.Header.Set("Origin", "https://evil.example")
	badRec := httptest.NewRecorder()
	handler.ServeHTTP(badRec, badReq)
	if badRec.Code != http.StatusForbidden {
		t.Fatalf("expected 403 for disallowed origin, got %d", badRec.Code)
	}
}

func TestProtectedEndpointRequiresAuth(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "/api/sessions", nil)
	rec := httptest.NewRecorder()
	newTestHandler(newFakeStore()).ServeHTTP(rec, req)
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401 when unauthenticated, got %d", rec.Code)
	}
	var env APIResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &env); err != nil {
		t.Fatalf("invalid json error envelope: %v", err)
	}
	if env.Success || env.Error == nil || env.Error.Code != ErrCodeUnauthorized || env.Error.Message == "" {
		t.Fatalf("unexpected error envelope: %+v", env)
	}
}

func TestRegisterAndActiveExamNoAnswerLeak(t *testing.T) {
	fs := newFakeStore()
	handler := newTestHandler(fs)

	body := []byte(`{"name":"Siti","email":"siti@example.com","password":"password123"}`)
	regReq := httptest.NewRequest(http.MethodPost, "/api/auth/register", bytes.NewReader(body))
	regReq.Header.Set("Content-Type", "application/json")
	regRec := httptest.NewRecorder()
	handler.ServeHTTP(regRec, regReq)

	if regRec.Code != http.StatusCreated {
		t.Fatalf("expected 201 on register, got %d: %s", regRec.Code, regRec.Body.String())
	}
	if strings.Contains(regRec.Body.String(), "password") {
		t.Fatalf("register response must not leak password field")
	}

	cookies := regRec.Result().Cookies()
	if len(cookies) == 0 {
		t.Fatalf("expected session cookie")
	}

	sessReq := httptest.NewRequest(http.MethodGet, "/api/sessions/sess-1", nil)
	sessReq.AddCookie(cookies[0])
	sessRec := httptest.NewRecorder()
	handler.ServeHTTP(sessRec, sessReq)

	if sessRec.Code != http.StatusOK {
		t.Fatalf("expected 200 on active session, got %d", sessRec.Code)
	}
	raw := sessRec.Body.String()
	for _, forbidden := range []string{`"explanation"`, `"correct_key"`, `"score"`} {
		if strings.Contains(raw, forbidden) {
			t.Fatalf("active exam payload leaked %s: %s", forbidden, raw)
		}
	}
}

func TestLeaderboardPublicAndNoEmailLeak(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "/api/leaderboard?mode=tryout_skd", nil)
	rec := httptest.NewRecorder()
	newTestHandler(newFakeStore()).ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", rec.Code)
	}
	if strings.Contains(rec.Body.String(), "email") {
		t.Fatalf("leaderboard response must not leak email addresses")
	}
	var env struct {
		Success bool                      `json:"success"`
		Message string                    `json:"message"`
		Data    store.LeaderboardResponse `json:"data"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &env); err != nil {
		t.Fatalf("invalid json: %v", err)
	}
	if !env.Success || env.Message == "" {
		t.Fatalf("expected success envelope with message, got: %+v", env)
	}
	if len(env.Data.Entries) != 1 || env.Data.Entries[0].TotalScore != 410 {
		t.Fatalf("unexpected leaderboard payload: %+v", env.Data)
	}
}

func TestAdminOverviewRoleAuthorization(t *testing.T) {
	fs := newFakeStore()
	userTokHash := auth.HashToken("user-token")
	adminTokHash := auth.HashToken("admin-token")
	superAdminTokHash := auth.HashToken("superadmin-token")
	fs.sessionsByTok[userTokHash] = auth.User{ID: "u-1", Name: "Peserta", Email: "user@example.com", Role: auth.RoleUser}
	fs.sessionsByTok[adminTokHash] = auth.User{ID: "a-1", Name: "Admin", Email: "admin@example.com", Role: auth.RoleAdmin}
	fs.sessionsByTok[superAdminTokHash] = auth.User{ID: "sa-1", Name: "Super Admin", Email: "superadmin@example.com", Role: auth.RoleSuperAdmin}

	handler := newTestHandler(fs)

	// Unauthenticated -> 401
	unauthReq := httptest.NewRequest(http.MethodGet, "/api/admin/overview", nil)
	unauthRec := httptest.NewRecorder()
	handler.ServeHTTP(unauthRec, unauthReq)
	if unauthRec.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401 unauthenticated, got %d", unauthRec.Code)
	}

	// Regular user -> 403 on all /api/admin paths (including root and unknown subpaths)
	for _, adminPath := range []string{"/api/admin", "/api/admin/overview", "/api/admin/users"} {
		userReq := httptest.NewRequest(http.MethodGet, adminPath, nil)
		userReq.AddCookie(&http.Cookie{Name: auth.SessionCookieName, Value: "user-token"})
		userRec := httptest.NewRecorder()
		handler.ServeHTTP(userRec, userReq)
		if userRec.Code != http.StatusForbidden {
			t.Fatalf("expected 403 for regular user on %s, got %d", adminPath, userRec.Code)
		}
	}

	// Admin -> 403 on superadmin-only monitoring overview, but passes admin root gate (404 not found).
	adminReq := httptest.NewRequest(http.MethodGet, "/api/admin/overview", nil)
	adminReq.AddCookie(&http.Cookie{Name: auth.SessionCookieName, Value: "admin-token"})
	adminRec := httptest.NewRecorder()
	handler.ServeHTTP(adminRec, adminReq)
	if adminRec.Code != http.StatusForbidden {
		t.Fatalf("expected 403 for admin on /api/admin/overview, got %d", adminRec.Code)
	}
	adminRootReq := httptest.NewRequest(http.MethodGet, "/api/admin", nil)
	adminRootReq.AddCookie(&http.Cookie{Name: auth.SessionCookieName, Value: "admin-token"})
	adminRootRec := httptest.NewRecorder()
	handler.ServeHTTP(adminRootRec, adminRootReq)
	if adminRootRec.Code != http.StatusNotFound {
		t.Fatalf("expected 404 for admin on /api/admin root, got %d", adminRootRec.Code)
	}

	// Superadmin -> 200 with explicit range
	saReq := httptest.NewRequest(http.MethodGet, "/api/admin/overview?range=7d", nil)
	saReq.AddCookie(&http.Cookie{Name: auth.SessionCookieName, Value: "superadmin-token"})
	saRec := httptest.NewRecorder()
	handler.ServeHTTP(saRec, saReq)
	if saRec.Code != http.StatusOK {
		t.Fatalf("expected 200 for superadmin, got %d", saRec.Code)
	}
	var env struct {
		Success bool                `json:"success"`
		Message string              `json:"message"`
		Data    store.AdminOverview `json:"data"`
	}
	if err := json.Unmarshal(saRec.Body.Bytes(), &env); err != nil {
		t.Fatalf("invalid json: %v", err)
	}
	if !env.Success || env.Message == "" {
		t.Fatalf("expected success envelope with message, got: %+v", env)
	}
	ov := env.Data
	if ov.SuperAdminCount != 1 || ov.AdminCount != 1 || ov.RegularUserCount != 9 {
		t.Fatalf("unexpected overview payload: %+v", ov)
	}
	if ov.Range != store.TrafficRange7d || fs.lastAdminRng != store.TrafficRange7d {
		t.Fatalf("expected range 7d, got %q (store %q)", ov.Range, fs.lastAdminRng)
	}

	// Invalid range falls back to 24h
	badRngReq := httptest.NewRequest(http.MethodGet, "/api/admin/overview?range=999y", nil)
	badRngReq.AddCookie(&http.Cookie{Name: auth.SessionCookieName, Value: "superadmin-token"})
	badRngRec := httptest.NewRecorder()
	handler.ServeHTTP(badRngRec, badRngReq)
	if badRngRec.Code != http.StatusOK || fs.lastAdminRng != store.TrafficRange24h {
		t.Fatalf("expected fallback range 24h, got status=%d range=%q", badRngRec.Code, fs.lastAdminRng)
	}
}

type fakeTrafficWriter struct {
	mu   sync.Mutex
	logs []store.TrafficLogInput
}

func (w *fakeTrafficWriter) InsertTrafficLogs(_ context.Context, logs []store.TrafficLogInput) error {
	w.mu.Lock()
	defer w.mu.Unlock()
	w.logs = append(w.logs, logs...)
	return nil
}

func (w *fakeTrafficWriter) DeleteTrafficLogsBefore(context.Context, time.Time, int) (int64, error) {
	return 0, nil
}

func TestTrafficCaptureRecordsUserAndRateLimitAndSkipsNoise(t *testing.T) {
	fs := newFakeStore()
	fs.sessionsByTok[auth.HashToken("u-tok")] = auth.User{ID: "user-42", Name: "Budi", Role: auth.RoleUser}
	fs.sessionsByTok[auth.HashToken("sa-tok")] = auth.User{ID: "superadmin-1", Name: "Super Admin", Role: auth.RoleSuperAdmin}

	writer := &fakeTrafficWriter{}
	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	recorder := NewTrafficRecorder(writer, logger)
	cfg := config.Config{
		Env:             "test",
		Port:            "8080",
		AllowedOrigins:  []string{"http://localhost:5173"},
		SessionTTLHours: 24,
	}
	handler := NewHandlerWithRecorder(cfg, logger, fs, recorder)

	// 1. Health check should be skipped.
	hReq := httptest.NewRequest(http.MethodGet, "/api/health", nil)
	hRec := httptest.NewRecorder()
	handler.ServeHTTP(hRec, hReq)

	// 2. Authenticated user request should capture user_id.
	mReq := httptest.NewRequest(http.MethodGet, "/api/auth/me", nil)
	mReq.RemoteAddr = "203.0.113.10:51234"
	mReq.AddCookie(&http.Cookie{Name: auth.SessionCookieName, Value: "u-tok"})
	mRec := httptest.NewRecorder()
	handler.ServeHTTP(mRec, mReq)

	// 3. Successful superadmin overview refresh should be skipped.
	aReq := httptest.NewRequest(http.MethodGet, "/api/admin/overview", nil)
	aReq.RemoteAddr = "203.0.113.99:51234"
	aReq.AddCookie(&http.Cookie{Name: auth.SessionCookieName, Value: "sa-tok"})
	aRec := httptest.NewRecorder()
	handler.ServeHTTP(aRec, aReq)

	// 4. Unauthorized admin probe MUST be recorded.
	pReq := httptest.NewRequest(http.MethodGet, "/api/admin/overview", nil)
	pReq.RemoteAddr = "198.51.100.7:44444"
	pRec := httptest.NewRecorder()
	handler.ServeHTTP(pRec, pReq)

	// 5. Spam login attempts (>20) must trigger 429 and set is_rate_limited=true.
	for i := 0; i < 21; i++ {
		lReq := httptest.NewRequest(http.MethodPost, "/api/auth/login", strings.NewReader(`{"email":"x@example.com","password":"wrongpassword"}`))
		lReq.Header.Set("Content-Type", "application/json")
		lReq.RemoteAddr = "198.51.100.25:55555"
		lRec := httptest.NewRecorder()
		handler.ServeHTTP(lRec, lReq)
	}

	recorder.Close()

	writer.mu.Lock()
	logs := append([]store.TrafficLogInput(nil), writer.logs...)
	writer.mu.Unlock()

	var sawUserMe, sawProbe401, sawRateLimited bool
	for _, entry := range logs {
		if entry.Path == "/api/health" {
			t.Fatalf("expected /api/health to be skipped")
		}
		if entry.Path == "/api/admin/overview" && entry.StatusCode == http.StatusOK {
			t.Fatalf("expected successful /api/admin/overview to be skipped")
		}
		if entry.Path == "/api/auth/me" && entry.UserID != nil && *entry.UserID == "user-42" && entry.IPAddress == "203.0.113.10" {
			sawUserMe = true
		}
		if entry.Path == "/api/admin/overview" && entry.StatusCode == http.StatusUnauthorized && entry.IPAddress == "198.51.100.7" {
			sawProbe401 = true
		}
		if entry.Path == "/api/auth/login" && entry.StatusCode == http.StatusTooManyRequests && entry.IsRateLimited && entry.IPAddress == "198.51.100.25" {
			sawRateLimited = true
		}
	}

	if !sawUserMe {
		t.Fatalf("expected authenticated /api/auth/me log with user_id=user-42")
	}
	if !sawProbe401 {
		t.Fatalf("expected unauthorized /api/admin/overview probe to be logged")
	}
	if !sawRateLimited {
		t.Fatalf("expected 429 rate-limited login spam log")
	}
}

func TestRegisterAssignsUserRoleAndRejectsClientRoleField(t *testing.T) {
	fs := newFakeStore()
	handler := newTestHandler(fs)

	// Client trying to inject role=superadmin must be rejected by DisallowUnknownFields.
	badBody := []byte(`{"name":"Evil","email":"evil@example.com","password":"password123","role":"superadmin"}`)
	badReq := httptest.NewRequest(http.MethodPost, "/api/auth/register", bytes.NewReader(badBody))
	badReq.Header.Set("Content-Type", "application/json")
	badRec := httptest.NewRecorder()
	handler.ServeHTTP(badRec, badReq)
	if badRec.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 when client sends role field, got %d", badRec.Code)
	}

	okBody := []byte(`{"name":"Andi","email":"andi@example.com","password":"password123"}`)
	okReq := httptest.NewRequest(http.MethodPost, "/api/auth/register", bytes.NewReader(okBody))
	okReq.Header.Set("Content-Type", "application/json")
	okRec := httptest.NewRecorder()
	handler.ServeHTTP(okRec, okReq)
	if okRec.Code != http.StatusCreated {
		t.Fatalf("expected 201, got %d", okRec.Code)
	}
	var env struct {
		Success bool   `json:"success"`
		Message string `json:"message"`
		Data    struct {
			User auth.User `json:"user"`
		} `json:"data"`
	}
	if err := json.Unmarshal(okRec.Body.Bytes(), &env); err != nil {
		t.Fatalf("invalid json: %v", err)
	}
	if !env.Success || env.Message == "" {
		t.Fatalf("expected success envelope with message, got: %+v", env)
	}
	payload := env.Data
	if payload.User.Role != auth.RoleUser || payload.User.RoleID != auth.RoleIDUser {
		t.Fatalf("expected default role %q (id=%d), got %q (id=%d)", auth.RoleUser, auth.RoleIDUser, payload.User.Role, payload.User.RoleID)
	}
}

func TestAdminUsersCRUDAndAuthorization(t *testing.T) {
	fs := newFakeStore()
	fs.sessionsByTok[auth.HashToken("user-tok")] = auth.User{ID: "u-1", Name: "User", Email: "u@example.com", RoleID: auth.RoleIDUser, Role: auth.RoleUser}
	fs.sessionsByTok[auth.HashToken("admin-tok")] = auth.User{ID: "a-1", Name: "Admin", Email: "a@example.com", RoleID: auth.RoleIDAdmin, Role: auth.RoleAdmin}
	fs.sessionsByTok[auth.HashToken("sa-tok")] = auth.User{ID: "sa-1", Name: "Super", Email: "sa@example.com", RoleID: auth.RoleIDSuperAdmin, Role: auth.RoleSuperAdmin}
	fs.usersByEmail["sa@example.com"] = store.UserRow{ID: "sa-1", Name: "Super", Email: "sa@example.com", RoleID: auth.RoleIDSuperAdmin, Role: auth.RoleSuperAdmin}

	handler := newTestHandler(fs)

	// Regular user and admin are forbidden from listing users.
	for _, tok := range []string{"user-tok", "admin-tok"} {
		req := httptest.NewRequest(http.MethodGet, "/api/admin/users", nil)
		req.AddCookie(&http.Cookie{Name: auth.SessionCookieName, Value: tok})
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, req)
		if rec.Code != http.StatusForbidden {
			t.Fatalf("expected 403 for token %s, got %d", tok, rec.Code)
		}
	}

	// Superadmin creates a new admin user.
	createBody := []byte(`{"name":"Editor Soal","email":"editor@example.com","role":"admin","password":"password123"}`)
	createReq := httptest.NewRequest(http.MethodPost, "/api/admin/users", bytes.NewReader(createBody))
	createReq.Header.Set("Content-Type", "application/json")
	createReq.AddCookie(&http.Cookie{Name: auth.SessionCookieName, Value: "sa-tok"})
	createRec := httptest.NewRecorder()
	handler.ServeHTTP(createRec, createReq)
	if createRec.Code != http.StatusCreated {
		t.Fatalf("expected 201 on create user, got %d: %s", createRec.Code, createRec.Body.String())
	}
	if strings.Contains(createRec.Body.String(), "password") {
		t.Fatalf("create user response must not leak password field")
	}

	// Superadmin lists users and sees no password field.
	listReq := httptest.NewRequest(http.MethodGet, "/api/admin/users", nil)
	listReq.AddCookie(&http.Cookie{Name: auth.SessionCookieName, Value: "sa-tok"})
	listRec := httptest.NewRecorder()
	handler.ServeHTTP(listRec, listReq)
	if listRec.Code != http.StatusOK {
		t.Fatalf("expected 200 on list users, got %d", listRec.Code)
	}
	if strings.Contains(listRec.Body.String(), "password") {
		t.Fatalf("list users response must not leak password field")
	}
	var listEnv struct {
		Success bool `json:"success"`
		Data    struct {
			Users []store.AdminUserEntry `json:"users"`
		} `json:"data"`
	}
	if err := json.Unmarshal(listRec.Body.Bytes(), &listEnv); err != nil {
		t.Fatalf("invalid json: %v", err)
	}
	if !listEnv.Success || len(listEnv.Data.Users) != 2 {
		t.Fatalf("expected 2 users, got %+v", listEnv)
	}

	// Superadmin cannot delete own account.
	delSelfReq := httptest.NewRequest(http.MethodDelete, "/api/admin/users/sa-1", nil)
	delSelfReq.AddCookie(&http.Cookie{Name: auth.SessionCookieName, Value: "sa-tok"})
	delSelfRec := httptest.NewRecorder()
	handler.ServeHTTP(delSelfRec, delSelfReq)
	if delSelfRec.Code != http.StatusConflict {
		t.Fatalf("expected 409 deleting self, got %d", delSelfRec.Code)
	}

	// Superadmin updates newly created user.
	updBody := []byte(`{"name":"Editor Baru","email":"editor@example.com","role":"user"}`)
	updReq := httptest.NewRequest(http.MethodPatch, "/api/admin/users/u-new", bytes.NewReader(updBody))
	updReq.Header.Set("Content-Type", "application/json")
	updReq.AddCookie(&http.Cookie{Name: auth.SessionCookieName, Value: "sa-tok"})
	updRec := httptest.NewRecorder()
	handler.ServeHTTP(updRec, updReq)
	if updRec.Code != http.StatusOK {
		t.Fatalf("expected 200 updating user, got %d: %s", updRec.Code, updRec.Body.String())
	}

	// Superadmin deletes newly created user.
	delReq := httptest.NewRequest(http.MethodDelete, "/api/admin/users/u-new", nil)
	delReq.AddCookie(&http.Cookie{Name: auth.SessionCookieName, Value: "sa-tok"})
	delRec := httptest.NewRecorder()
	handler.ServeHTTP(delRec, delReq)
	if delRec.Code != http.StatusOK {
		t.Fatalf("expected 200 deleting user, got %d: %s", delRec.Code, delRec.Body.String())
	}
}

func TestAdminQuestionsCRUDAndRoleScoping(t *testing.T) {
	fs := newFakeStore()
	fs.sessionsByTok[auth.HashToken("u-tok")] = auth.User{ID: "u-1", Name: "User", RoleID: auth.RoleIDUser, Role: auth.RoleUser}
	fs.sessionsByTok[auth.HashToken("a1-tok")] = auth.User{ID: "a-1", Name: "Admin Satu", RoleID: auth.RoleIDAdmin, Role: auth.RoleAdmin}
	fs.sessionsByTok[auth.HashToken("a2-tok")] = auth.User{ID: "a-2", Name: "Admin Dua", RoleID: auth.RoleIDAdmin, Role: auth.RoleAdmin}
	fs.sessionsByTok[auth.HashToken("sa-tok")] = auth.User{ID: "sa-1", Name: "Super", RoleID: auth.RoleIDSuperAdmin, Role: auth.RoleSuperAdmin}

	// Pre-seed one question without owner (user_id == nil).
	fs.questions["seed-001"] = store.AdminQuestionEntry{
		ID:          "seed-001",
		UserID:      nil,
		Category:    "TWK",
		Topic:       "Pancasila",
		Difficulty:  "easy",
		Prompt:      "Dasar negara Indonesia adalah apa?",
		Explanation: "Pancasila merupakan dasar negara Republik Indonesia.",
		IsActive:    domain.QuestionStatusActive,
		CreatedAt:   config.Now(),
	}

	handler := newTestHandler(fs)

	// Unauthenticated -> 401; regular user -> 403.
	unauthRec := httptest.NewRecorder()
	handler.ServeHTTP(unauthRec, httptest.NewRequest(http.MethodGet, "/api/admin/questions", nil))
	if unauthRec.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401, got %d", unauthRec.Code)
	}
	userReq := httptest.NewRequest(http.MethodGet, "/api/admin/questions", nil)
	userReq.AddCookie(&http.Cookie{Name: auth.SessionCookieName, Value: "u-tok"})
	userRec := httptest.NewRecorder()
	handler.ServeHTTP(userRec, userReq)
	if userRec.Code != http.StatusForbidden {
		t.Fatalf("expected 403 for regular user, got %d", userRec.Code)
	}

	// Client trying to spoof user_id must be rejected (DisallowUnknownFields).
	spoofBody := `{"id":"twk-spoof-1","user_id":"sa-1","category":"TWK","topic":"NKRI","difficulty":"easy","prompt":"Pertanyaan cukup panjang sekali.","explanation":"Pembahasan cukup panjang sekali.","options":[{"key":"A","text":"A","score":5},{"key":"B","text":"B","score":0},{"key":"C","text":"C","score":0},{"key":"D","text":"D","score":0},{"key":"E","text":"E","score":0}]}`
	spoofReq := httptest.NewRequest(http.MethodPost, "/api/admin/questions", strings.NewReader(spoofBody))
	spoofReq.Header.Set("Content-Type", "application/json")
	spoofReq.AddCookie(&http.Cookie{Name: auth.SessionCookieName, Value: "a1-tok"})
	spoofRec := httptest.NewRecorder()
	handler.ServeHTTP(spoofRec, spoofReq)
	if spoofRec.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 when client sends user_id, got %d: %s", spoofRec.Code, spoofRec.Body.String())
	}

	// Admin 1 creates a valid TWK question -> user_id automatically set to "a-1" and status defaults to 0 (pending review).
	a1Body := `{"id":"twk-a1-001","category":"TWK","topic":"NKRI","difficulty":"medium","prompt":"Bentuk negara Indonesia menurut UUD 1945 adalah?","explanation":"Pasal 1 ayat 1 UUD 1945 menyatakan Indonesia negara kesatuan berbentuk republik.","options":[{"key":"A","text":"Kesatuan","score":5},{"key":"B","text":"Serikat","score":0},{"key":"C","text":"Federasi","score":0},{"key":"D","text":"Monarki","score":0},{"key":"E","text":"Konfederasi","score":0}]}`
	a1Req := httptest.NewRequest(http.MethodPost, "/api/admin/questions", strings.NewReader(a1Body))
	a1Req.Header.Set("Content-Type", "application/json")
	a1Req.AddCookie(&http.Cookie{Name: auth.SessionCookieName, Value: "a1-tok"})
	a1Rec := httptest.NewRecorder()
	handler.ServeHTTP(a1Rec, a1Req)
	if a1Rec.Code != http.StatusCreated {
		t.Fatalf("expected 201 for admin 1 create, got %d: %s", a1Rec.Code, a1Rec.Body.String())
	}
	if fs.questions["twk-a1-001"].UserID == nil || *fs.questions["twk-a1-001"].UserID != "a-1" {
		t.Fatalf("expected creator user_id=a-1, got %v", fs.questions["twk-a1-001"].UserID)
	}
	if fs.questions["twk-a1-001"].IsActive != domain.QuestionStatusPending {
		t.Fatalf("expected admin-created question to default to status 0 (pending), got %d", fs.questions["twk-a1-001"].IsActive)
	}

	// Admin 1 cannot create a question directly with status=1 (active) -> 403.
	bypassBody := `{"id":"twk-bypass-1","is_active":1,"category":"TWK","topic":"NKRI","difficulty":"easy","prompt":"Pertanyaan cukup panjang sekali.","explanation":"Pembahasan cukup panjang sekali.","options":[{"key":"A","text":"A","score":5},{"key":"B","text":"B","score":0},{"key":"C","text":"C","score":0},{"key":"D","text":"D","score":0},{"key":"E","text":"E","score":0}]}`
	bypassReq := httptest.NewRequest(http.MethodPost, "/api/admin/questions", strings.NewReader(bypassBody))
	bypassReq.Header.Set("Content-Type", "application/json")
	bypassReq.AddCookie(&http.Cookie{Name: auth.SessionCookieName, Value: "a1-tok"})
	bypassRec := httptest.NewRecorder()
	handler.ServeHTTP(bypassRec, bypassReq)
	if bypassRec.Code != http.StatusForbidden {
		t.Fatalf("expected 403 when admin tries to create active question directly, got %d", bypassRec.Code)
	}

	// Admin 2 creates a valid TKP question -> user_id automatically set to "a-2".
	a2Body := `{"id":"tkp-a2-001","category":"TKP","topic":"Pelayanan Publik","difficulty":"easy","prompt":"Saat ada warga yang kebingungan mencari ruang layanan, apa sikap Anda?","explanation":"Membantu secara ramah dan cepat mencerminkan pelayanan publik terbaik.","options":[{"key":"A","text":"Mengantar dengan ramah","score":5},{"key":"B","text":"Menunjukkan arah jelas","score":4},{"key":"C","text":"Menyuruh bertanya satpam","score":3},{"key":"D","text":"Meminta menunggu lama","score":2},{"key":"E","text":"Mengabaikannya","score":1}]}`
	a2Req := httptest.NewRequest(http.MethodPost, "/api/admin/questions", strings.NewReader(a2Body))
	a2Req.Header.Set("Content-Type", "application/json")
	a2Req.AddCookie(&http.Cookie{Name: auth.SessionCookieName, Value: "a2-tok"})
	a2Rec := httptest.NewRecorder()
	handler.ServeHTTP(a2Rec, a2Req)
	if a2Rec.Code != http.StatusCreated {
		t.Fatalf("expected 201 for admin 2 create, got %d: %s", a2Rec.Code, a2Rec.Body.String())
	}

	// Admin 1 listing ignores ?user_id=a-2 and returns strictly only Admin 1's question, with no creators list.
	a1ListReq := httptest.NewRequest(http.MethodGet, "/api/admin/questions?user_id=a-2", nil)
	a1ListReq.AddCookie(&http.Cookie{Name: auth.SessionCookieName, Value: "a1-tok"})
	a1ListRec := httptest.NewRecorder()
	handler.ServeHTTP(a1ListRec, a1ListReq)
	if a1ListRec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", a1ListRec.Code)
	}
	var a1ListEnv struct {
		Data store.AdminQuestionsResponse `json:"data"`
	}
	if err := json.Unmarshal(a1ListRec.Body.Bytes(), &a1ListEnv); err != nil {
		t.Fatalf("invalid json: %v", err)
	}
	if a1ListEnv.Data.Total != 1 || a1ListEnv.Data.Questions[0].ID != "twk-a1-001" {
		t.Fatalf("admin 1 must only see own question, got %+v", a1ListEnv.Data)
	}
	if len(a1ListEnv.Data.Creators) != 0 {
		t.Fatalf("admin 1 must not receive creators list")
	}

	// Admin 1 cannot edit or delete Admin 2's question -> 403.
	editOtherReq := httptest.NewRequest(http.MethodPut, "/api/admin/questions/tkp-a2-001", strings.NewReader(a2Body))
	editOtherReq.Header.Set("Content-Type", "application/json")
	editOtherReq.AddCookie(&http.Cookie{Name: auth.SessionCookieName, Value: "a1-tok"})
	editOtherRec := httptest.NewRecorder()
	handler.ServeHTTP(editOtherRec, editOtherReq)
	if editOtherRec.Code != http.StatusForbidden {
		t.Fatalf("expected 403 when admin 1 edits admin 2 question, got %d", editOtherRec.Code)
	}

	delOtherReq := httptest.NewRequest(http.MethodDelete, "/api/admin/questions/tkp-a2-001", nil)
	delOtherReq.AddCookie(&http.Cookie{Name: auth.SessionCookieName, Value: "a1-tok"})
	delOtherRec := httptest.NewRecorder()
	handler.ServeHTTP(delOtherRec, delOtherReq)
	if delOtherRec.Code != http.StatusForbidden {
		t.Fatalf("expected 403 when admin 1 deletes admin 2 question, got %d", delOtherRec.Code)
	}

	// Superadmin sees ALL 3 questions and receives creators list.
	saListReq := httptest.NewRequest(http.MethodGet, "/api/admin/questions", nil)
	saListReq.AddCookie(&http.Cookie{Name: auth.SessionCookieName, Value: "sa-tok"})
	saListRec := httptest.NewRecorder()
	handler.ServeHTTP(saListRec, saListReq)
	var saListEnv struct {
		Data store.AdminQuestionsResponse `json:"data"`
	}
	if err := json.Unmarshal(saListRec.Body.Bytes(), &saListEnv); err != nil {
		t.Fatalf("invalid json: %v", err)
	}
	if saListEnv.Data.Total != 3 || len(saListEnv.Data.Creators) == 0 {
		t.Fatalf("superadmin must see all 3 questions and creators, got total=%d creators=%d", saListEnv.Data.Total, len(saListEnv.Data.Creators))
	}

	// Superadmin filters by specific admin user_id=a-2 -> 1 question.
	saFilterReq := httptest.NewRequest(http.MethodGet, "/api/admin/questions?user_id=a-2", nil)
	saFilterReq.AddCookie(&http.Cookie{Name: auth.SessionCookieName, Value: "sa-tok"})
	saFilterRec := httptest.NewRecorder()
	handler.ServeHTTP(saFilterRec, saFilterReq)
	var saFilterEnv struct {
		Data store.AdminQuestionsResponse `json:"data"`
	}
	if err := json.Unmarshal(saFilterRec.Body.Bytes(), &saFilterEnv); err != nil {
		t.Fatalf("invalid json: %v", err)
	}
	if saFilterEnv.Data.Total != 1 || saFilterEnv.Data.Questions[0].ID != "tkp-a2-001" {
		t.Fatalf("expected filtered question tkp-a2-001, got %+v", saFilterEnv.Data)
	}

	// Superadmin filters unassigned -> seed-001.
	saSeedReq := httptest.NewRequest(http.MethodGet, "/api/admin/questions?user_id=unassigned", nil)
	saSeedReq.AddCookie(&http.Cookie{Name: auth.SessionCookieName, Value: "sa-tok"})
	saSeedRec := httptest.NewRecorder()
	handler.ServeHTTP(saSeedRec, saSeedReq)
	var saSeedEnv struct {
		Data store.AdminQuestionsResponse `json:"data"`
	}
	if err := json.Unmarshal(saSeedRec.Body.Bytes(), &saSeedEnv); err != nil {
		t.Fatalf("invalid json: %v", err)
	}
	if saSeedEnv.Data.Total != 1 || saSeedEnv.Data.Questions[0].ID != "seed-001" {
		t.Fatalf("expected filtered unassigned seed-001, got %+v", saSeedEnv.Data)
	}

	// Admin 1 cannot approve own question (status=1) or mark revision (status=2) -> 403.
	for _, body := range []string{`{"is_active":1}`, `{"is_active":2,"review_note":"Tes"}`} {
		req := httptest.NewRequest(http.MethodPatch, "/api/admin/questions/twk-a1-001/status", strings.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
		req.AddCookie(&http.Cookie{Name: auth.SessionCookieName, Value: "a1-tok"})
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, req)
		if rec.Code != http.StatusForbidden {
			t.Fatalf("expected 403 when admin sets status %s, got %d", body, rec.Code)
		}
	}

	// Superadmin marks Admin 1's question as status=2 (Perlu Revisi) with note.
	revReq := httptest.NewRequest(http.MethodPatch, "/api/admin/questions/twk-a1-001/status", strings.NewReader(`{"is_active":2,"review_note":"Perbaiki redaksi opsi B."}`))
	revReq.Header.Set("Content-Type", "application/json")
	revReq.AddCookie(&http.Cookie{Name: auth.SessionCookieName, Value: "sa-tok"})
	revRec := httptest.NewRecorder()
	handler.ServeHTTP(revRec, revReq)
	if revRec.Code != http.StatusOK {
		t.Fatalf("expected 200 when superadmin requests revision, got %d: %s", revRec.Code, revRec.Body.String())
	}
	if fs.questions["twk-a1-001"].IsActive != domain.QuestionStatusRevision ||
		fs.questions["twk-a1-001"].ReviewNote == nil ||
		*fs.questions["twk-a1-001"].ReviewNote != "Perbaiki redaksi opsi B." {
		t.Fatalf("unexpected revision state: %+v", fs.questions["twk-a1-001"])
	}

	// Filter is_active=2 returns the revision question.
	revListReq := httptest.NewRequest(http.MethodGet, "/api/admin/questions?is_active=2", nil)
	revListReq.AddCookie(&http.Cookie{Name: auth.SessionCookieName, Value: "a1-tok"})
	revListRec := httptest.NewRecorder()
	handler.ServeHTTP(revListRec, revListReq)
	var revEnv struct {
		Data store.AdminQuestionsResponse `json:"data"`
	}
	if err := json.Unmarshal(revListRec.Body.Bytes(), &revEnv); err != nil {
		t.Fatalf("invalid json: %v", err)
	}
	if revEnv.Data.Total != 1 || revEnv.Data.Questions[0].ID != "twk-a1-001" || len(revEnv.Data.Summary) != 3 {
		t.Fatalf("expected 1 revision question and 3 summary rows, got %+v", revEnv.Data)
	}

	// Admin 1 edits own revision question -> automatically returns to status 0 (Menunggu Cek) and clears review_note.
	a1EditReq := httptest.NewRequest(http.MethodPut, "/api/admin/questions/twk-a1-001", strings.NewReader(a1Body))
	a1EditReq.Header.Set("Content-Type", "application/json")
	a1EditReq.AddCookie(&http.Cookie{Name: auth.SessionCookieName, Value: "a1-tok"})
	a1EditRec := httptest.NewRecorder()
	handler.ServeHTTP(a1EditRec, a1EditReq)
	if a1EditRec.Code != http.StatusOK {
		t.Fatalf("expected 200 when admin 1 edits revision question, got %d: %s", a1EditRec.Code, a1EditRec.Body.String())
	}
	if fs.questions["twk-a1-001"].IsActive != domain.QuestionStatusPending || fs.questions["twk-a1-001"].ReviewNote != nil {
		t.Fatalf("expected auto-reset to pending & cleared note, got status=%d note=%v", fs.questions["twk-a1-001"].IsActive, fs.questions["twk-a1-001"].ReviewNote)
	}

	// Admin 1 bulk-status mixing own + another admin's question or attempting status=1 -> 403, atomic (no mutation!).
	bulkMixStatusReq := httptest.NewRequest(http.MethodPost, "/api/admin/questions/bulk-status", strings.NewReader(`{"ids":["twk-a1-001","tkp-a2-001"],"is_active":0}`))
	bulkMixStatusReq.Header.Set("Content-Type", "application/json")
	bulkMixStatusReq.AddCookie(&http.Cookie{Name: auth.SessionCookieName, Value: "a1-tok"})
	bulkMixStatusRec := httptest.NewRecorder()
	handler.ServeHTTP(bulkMixStatusRec, bulkMixStatusReq)
	if bulkMixStatusRec.Code != http.StatusForbidden {
		t.Fatalf("expected 403 on mixed bulk-status for admin 1, got %d", bulkMixStatusRec.Code)
	}

	bulkMixDelReq := httptest.NewRequest(http.MethodPost, "/api/admin/questions/bulk-delete", strings.NewReader(`{"ids":["twk-a1-001","seed-001"]}`))
	bulkMixDelReq.Header.Set("Content-Type", "application/json")
	bulkMixDelReq.AddCookie(&http.Cookie{Name: auth.SessionCookieName, Value: "a1-tok"})
	bulkMixDelRec := httptest.NewRecorder()
	handler.ServeHTTP(bulkMixDelRec, bulkMixDelReq)
	if bulkMixDelRec.Code != http.StatusForbidden {
		t.Fatalf("expected 403 on mixed bulk-delete for admin 1, got %d", bulkMixDelRec.Code)
	}

	// Superadmin can bulk-status (approve -> 1, pending -> 0, revision -> 2) and bulk-delete across any creators.
	saBulkStatusReq := httptest.NewRequest(http.MethodPost, "/api/admin/questions/bulk-status", strings.NewReader(`{"ids":["twk-a1-001","seed-001"],"is_active":1}`))
	saBulkStatusReq.Header.Set("Content-Type", "application/json")
	saBulkStatusReq.AddCookie(&http.Cookie{Name: auth.SessionCookieName, Value: "sa-tok"})
	saBulkStatusRec := httptest.NewRecorder()
	handler.ServeHTTP(saBulkStatusRec, saBulkStatusReq)
	if saBulkStatusRec.Code != http.StatusOK {
		t.Fatalf("expected 200 on superadmin bulk-status, got %d: %s", saBulkStatusRec.Code, saBulkStatusRec.Body.String())
	}
	if fs.questions["twk-a1-001"].IsActive != domain.QuestionStatusActive {
		t.Fatalf("expected twk-a1-001 to be approved/active (1), got %d", fs.questions["twk-a1-001"].IsActive)
	}

	saBulkDelReq := httptest.NewRequest(http.MethodPost, "/api/admin/questions/bulk-delete", strings.NewReader(`{"ids":["twk-a1-001","seed-001"]}`))
	saBulkDelReq.Header.Set("Content-Type", "application/json")
	saBulkDelReq.AddCookie(&http.Cookie{Name: auth.SessionCookieName, Value: "sa-tok"})
	saBulkDelRec := httptest.NewRecorder()
	handler.ServeHTTP(saBulkDelRec, saBulkDelReq)
	if saBulkDelRec.Code != http.StatusOK {
		t.Fatalf("expected 200 on superadmin bulk-delete, got %d: %s", saBulkDelRec.Code, saBulkDelRec.Body.String())
	}

	// Superadmin can delete any remaining question.
	saDelReq := httptest.NewRequest(http.MethodDelete, "/api/admin/questions/tkp-a2-001", nil)
	saDelReq.AddCookie(&http.Cookie{Name: auth.SessionCookieName, Value: "sa-tok"})
	saDelRec := httptest.NewRecorder()
	handler.ServeHTTP(saDelRec, saDelReq)
	if saDelRec.Code != http.StatusOK {
		t.Fatalf("expected 200 when superadmin deletes question, got %d", saDelRec.Code)
	}
}

func TestAdminPackagesRoleScopingAndCompleteness(t *testing.T) {
	fs := newFakeStore()
	fs.sessionsByTok[auth.HashToken("a1-tok")] = auth.User{ID: "a-1", Name: "Admin Satu", RoleID: auth.RoleIDAdmin, Role: auth.RoleAdmin}
	fs.sessionsByTok[auth.HashToken("sa-tok")] = auth.User{ID: "sa-1", Name: "Super", RoleID: auth.RoleIDSuperAdmin, Role: auth.RoleSuperAdmin}

	a1 := "a-1"
	a2 := "a-2"
	fs.questions["twk-a1"] = store.AdminQuestionEntry{ID: "twk-a1", UserID: &a1, Category: "TWK", IsActive: domain.QuestionStatusActive}
	fs.questions["twk-a2"] = store.AdminQuestionEntry{ID: "twk-a2", UserID: &a2, Category: "TWK", IsActive: domain.QuestionStatusActive}
	fs.packages["pkg-a1"] = store.QuestionPackageEntry{ID: "pkg-a1", UserID: &a1, Title: "Paket A1", IsActive: true}
	fs.packages["pkg-a2"] = store.QuestionPackageEntry{ID: "pkg-a2", UserID: &a2, Title: "Paket A2", IsActive: true}

	handler := newTestHandler(fs)

	// Incomplete subtest composition rejected with 400.
	incReq := httptest.NewRequest(http.MethodPost, "/api/admin/packages", strings.NewReader(`{"title":"Paket Kurang","duration_minutes":100,"question_ids":["twk-a1"]}`))
	incReq.Header.Set("Content-Type", "application/json")
	incReq.AddCookie(&http.Cookie{Name: auth.SessionCookieName, Value: "a1-tok"})
	incRec := httptest.NewRecorder()
	handler.ServeHTTP(incRec, incReq)
	if incRec.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 for incomplete package, got %d: %s", incRec.Code, incRec.Body.String())
	}

	// Admin 1 trying to include Admin 2's question rejected with 403.
	forbReq := httptest.NewRequest(http.MethodPost, "/api/admin/packages", strings.NewReader(`{"title":"Paket Curang","duration_minutes":100,"question_ids":["twk-a2"]}`))
	forbReq.Header.Set("Content-Type", "application/json")
	forbReq.AddCookie(&http.Cookie{Name: auth.SessionCookieName, Value: "a1-tok"})
	forbRec := httptest.NewRecorder()
	handler.ServeHTTP(forbRec, forbReq)
	if forbRec.Code != http.StatusForbidden {
		t.Fatalf("expected 403 when admin includes another admin's question, got %d", forbRec.Code)
	}

	// Admin 1 pool only contains own question; Superadmin pool sees both.
	a1PoolReq := httptest.NewRequest(http.MethodGet, "/api/admin/packages/pool", nil)
	a1PoolReq.AddCookie(&http.Cookie{Name: auth.SessionCookieName, Value: "a1-tok"})
	a1PoolRec := httptest.NewRecorder()
	handler.ServeHTTP(a1PoolRec, a1PoolReq)
	var a1PoolEnv struct {
		Data store.PackagePoolResponse `json:"data"`
	}
	if err := json.Unmarshal(a1PoolRec.Body.Bytes(), &a1PoolEnv); err != nil {
		t.Fatalf("invalid json: %v", err)
	}
	if len(a1PoolEnv.Data.Questions) != 1 || a1PoolEnv.Data.Questions[0].ID != "twk-a1" {
		t.Fatalf("expected only twk-a1 for admin 1 pool, got %+v", a1PoolEnv.Data.Questions)
	}

	// Admin 1 list ignores ?user_id=a-2 and returns only pkg-a1.
	a1ListReq := httptest.NewRequest(http.MethodGet, "/api/admin/packages?user_id=a-2", nil)
	a1ListReq.AddCookie(&http.Cookie{Name: auth.SessionCookieName, Value: "a1-tok"})
	a1ListRec := httptest.NewRecorder()
	handler.ServeHTTP(a1ListRec, a1ListReq)
	var a1ListEnv struct {
		Data store.QuestionPackagesResponse `json:"data"`
	}
	if err := json.Unmarshal(a1ListRec.Body.Bytes(), &a1ListEnv); err != nil {
		t.Fatalf("invalid json: %v", err)
	}
	if a1ListEnv.Data.Total != 1 || a1ListEnv.Data.Packages[0].ID != "pkg-a1" {
		t.Fatalf("expected only pkg-a1 for admin 1, got %+v", a1ListEnv.Data)
	}

	// Admin 1 cannot bulk-delete mixed packages -> 403.
	mixDelReq := httptest.NewRequest(http.MethodPost, "/api/admin/packages/bulk-delete", strings.NewReader(`{"ids":["pkg-a1","pkg-a2"]}`))
	mixDelReq.Header.Set("Content-Type", "application/json")
	mixDelReq.AddCookie(&http.Cookie{Name: auth.SessionCookieName, Value: "a1-tok"})
	mixDelRec := httptest.NewRecorder()
	handler.ServeHTTP(mixDelRec, mixDelReq)
	if mixDelRec.Code != http.StatusForbidden {
		t.Fatalf("expected 403 on mixed package bulk-delete, got %d", mixDelRec.Code)
	}

	// Superadmin sees both packages and can bulk-delete both.
	saDelReq := httptest.NewRequest(http.MethodPost, "/api/admin/packages/bulk-delete", strings.NewReader(`{"ids":["pkg-a1","pkg-a2"]}`))
	saDelReq.Header.Set("Content-Type", "application/json")
	saDelReq.AddCookie(&http.Cookie{Name: auth.SessionCookieName, Value: "sa-tok"})
	saDelRec := httptest.NewRecorder()
	handler.ServeHTTP(saDelRec, saDelReq)
	if saDelRec.Code != http.StatusOK {
		t.Fatalf("expected 200 on superadmin bulk-delete packages, got %d", saDelRec.Code)
	}
}

func TestAdminQuestionImageUploadAndServe(t *testing.T) {
	fs := newFakeStore()
	fs.sessionsByTok[auth.HashToken("u-tok")] = auth.User{ID: "u-1", Name: "User", RoleID: auth.RoleIDUser, Role: auth.RoleUser}
	fs.sessionsByTok[auth.HashToken("a-tok")] = auth.User{ID: "a-1", Name: "Admin", RoleID: auth.RoleIDAdmin, Role: auth.RoleAdmin}
	handler := newTestHandler(fs)

	makeUploadReq := func(filename string, data []byte, token string) *http.Request {
		var buf bytes.Buffer
		w := multipart.NewWriter(&buf)
		fw, err := w.CreateFormFile("image", filename)
		if err != nil {
			t.Fatalf("create form file: %v", err)
		}
		_, _ = fw.Write(data)
		_ = w.Close()

		req := httptest.NewRequest(http.MethodPost, "/api/admin/questions/upload-image", &buf)
		req.Header.Set("Content-Type", w.FormDataContentType())
		if token != "" {
			req.AddCookie(&http.Cookie{Name: auth.SessionCookieName, Value: token})
		}
		return req
	}

	// Minimal valid PNG header + IEND chunk.
	pngBytes := []byte{
		0x89, 0x50, 0x4e, 0x47, 0x0d, 0x0a, 0x1a, 0x0a,
		0x00, 0x00, 0x00, 0x0d, 0x49, 0x48, 0x44, 0x52,
		0x00, 0x00, 0x00, 0x01, 0x00, 0x00, 0x00, 0x01,
		0x08, 0x06, 0x00, 0x00, 0x00, 0x1f, 0x15, 0xc4, 0x89,
		0x00, 0x00, 0x00, 0x00, 0x49, 0x45, 0x4e, 0x44, 0xae, 0x42, 0x60, 0x82,
	}

	// Unauthenticated -> 401; regular user -> 403.
	unauthRec := httptest.NewRecorder()
	handler.ServeHTTP(unauthRec, makeUploadReq("ok.png", pngBytes, ""))
	if unauthRec.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401 unauthenticated upload, got %d", unauthRec.Code)
	}
	userRec := httptest.NewRecorder()
	handler.ServeHTTP(userRec, makeUploadReq("ok.png", pngBytes, "u-tok"))
	if userRec.Code != http.StatusForbidden {
		t.Fatalf("expected 403 user upload, got %d", userRec.Code)
	}

	// SVG (XSS vector) disguised as .png rejected with 400.
	svgRec := httptest.NewRecorder()
	handler.ServeHTTP(svgRec, makeUploadReq("evil.png", []byte(`<svg onload="alert(1)"></svg>`), "a-tok"))
	if svgRec.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 for disguised svg upload, got %d", svgRec.Code)
	}

	// Oversized file (>2 MiB) rejected with 400.
	big := append(append([]byte(nil), pngBytes...), make([]byte, maxQuestionImageBytes)...)
	bigRec := httptest.NewRecorder()
	handler.ServeHTTP(bigRec, makeUploadReq("big.png", big, "a-tok"))
	if bigRec.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 for oversized upload, got %d", bigRec.Code)
	}

	// Valid PNG upload succeeds and serves back cleanly.
	okRec := httptest.NewRecorder()
	handler.ServeHTTP(okRec, makeUploadReq("figural.png", pngBytes, "a-tok"))
	if okRec.Code != http.StatusCreated {
		t.Fatalf("expected 201 for valid png upload, got %d: %s", okRec.Code, okRec.Body.String())
	}
	var env struct {
		Data struct {
			ImageURL string `json:"image_url"`
		} `json:"data"`
	}
	if err := json.Unmarshal(okRec.Body.Bytes(), &env); err != nil {
		t.Fatalf("invalid json: %v", err)
	}
	if !strings.HasPrefix(env.Data.ImageURL, "/uploads/questions/") || !strings.HasSuffix(env.Data.ImageURL, ".png") {
		t.Fatalf("unexpected image_url: %q", env.Data.ImageURL)
	}
	savedFile := filepath.Join(questionUploadDir, filepath.Base(env.Data.ImageURL))
	t.Cleanup(func() {
		_ = os.Remove(savedFile)
		_ = os.Remove(questionUploadDir)
		_ = os.Remove("uploads")
	})

	serveRec := httptest.NewRecorder()
	handler.ServeHTTP(serveRec, httptest.NewRequest(http.MethodGet, env.Data.ImageURL, nil))
	if serveRec.Code != http.StatusOK {
		t.Fatalf("expected 200 serving uploaded image, got %d", serveRec.Code)
	}

	// Path traversal filename rejected cleanly.
	travRec := httptest.NewRecorder()
	handler.ServeHTTP(travRec, httptest.NewRequest(http.MethodGet, "/uploads/questions/..%2F..%2Fgo.mod", nil))
	if travRec.Code != http.StatusNotFound {
		t.Fatalf("expected 404 on traversal attempt, got %d", travRec.Code)
	}
}
