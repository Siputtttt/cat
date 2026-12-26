package httpapi

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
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
}

func newFakeStore() *fakeStore {
	return &fakeStore{
		usersByEmail:  make(map[string]store.UserRow),
		sessionsByTok: make(map[string]auth.User),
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
	u := store.UserRow{ID: "u-1", Name: name, Email: email, PasswordHash: hash, CreatedAt: time.Now().UTC()}
	f.usersByEmail[email] = u
	return auth.User{ID: u.ID, Name: u.Name, Email: u.Email, CreatedAt: u.CreatedAt}, nil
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
			f.sessionsByTok[tokenHash] = auth.User{ID: u.ID, Name: u.Name, Email: u.Email, CreatedAt: u.CreatedAt}
			return nil
		}
	}
	f.sessionsByTok[tokenHash] = auth.User{ID: userID, Name: "Test"}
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
	var resp store.LeaderboardResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
		t.Fatalf("invalid json: %v", err)
	}
	if len(resp.Entries) != 1 || resp.Entries[0].TotalScore != 410 {
		t.Fatalf("unexpected leaderboard payload: %+v", resp)
	}
}
