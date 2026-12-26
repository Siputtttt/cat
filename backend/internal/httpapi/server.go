package httpapi

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"net/mail"
	"strconv"
	"strings"
	"time"

	"github.com/Siputtttt/cat/backend/internal/auth"
	"github.com/Siputtttt/cat/backend/internal/config"
	"github.com/Siputtttt/cat/backend/internal/domain"
	"github.com/Siputtttt/cat/backend/internal/store"
)

// Store defines the persistence operations used by HTTP handlers.
type Store interface {
	Ping(ctx context.Context) error
	GetSKDConfig(ctx context.Context, code string) (store.SKDConfig, error)
	CreateUser(ctx context.Context, name, email, passwordHash string) (auth.User, error)
	GetUserByEmail(ctx context.Context, email string) (store.UserRow, error)
	CreateAuthSession(ctx context.Context, tokenHash, userID string, expiresAt time.Time) error
	GetUserBySessionTokenHash(ctx context.Context, tokenHash string) (auth.User, error)
	DeleteAuthSession(ctx context.Context, tokenHash string) error
	CreateExamSession(ctx context.Context, params store.CreateSessionParams) (store.SessionSummary, error)
	ListUserSessions(ctx context.Context, userID string, limit int) ([]store.SessionSummary, error)
	GetSessionDetail(ctx context.Context, sessionID, userID string) (store.SessionDetail, error)
	SaveAnswer(ctx context.Context, sessionID, userID, questionID string, selectedKey *string, isFlagged bool) error
	SubmitSession(ctx context.Context, sessionID, userID string) (store.SessionSummary, error)
	GetLeaderboard(ctx context.Context, mode string, limit int, currentUserID string) (store.LeaderboardResponse, error)
}

type apiServer struct {
	cfg           config.Config
	logger        *slog.Logger
	store         Store
	authLimiter   *ipRateLimiter
	submitLimiter *ipRateLimiter
}

// NewHandler wires routes and middleware into a single http.Handler.
func NewHandler(cfg config.Config, logger *slog.Logger, st Store) http.Handler {
	s := &apiServer{
		cfg:           cfg,
		logger:        logger,
		store:         st,
		authLimiter:   newIPRateLimiter(20, time.Minute),
		submitLimiter: newIPRateLimiter(30, time.Minute),
	}

	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/health", s.handleHealth)
	mux.HandleFunc("GET /api/skd-config", s.handleSKDConfig)

	mux.HandleFunc("POST /api/auth/register", s.handleRegister)
	mux.HandleFunc("POST /api/auth/login", s.handleLogin)
	mux.HandleFunc("POST /api/auth/logout", s.handleLogout)
	mux.HandleFunc("GET /api/auth/me", s.requireAuth(s.handleMe))

	mux.HandleFunc("POST /api/sessions", s.requireAuth(s.handleCreateSession))
	mux.HandleFunc("GET /api/sessions", s.requireAuth(s.handleListSessions))
	mux.HandleFunc("GET /api/sessions/{id}", s.requireAuth(s.handleGetSession))
	mux.HandleFunc("PUT /api/sessions/{id}/answers/{questionId}", s.requireAuth(s.handleSaveAnswer))
	mux.HandleFunc("POST /api/sessions/{id}/submit", s.requireAuth(s.handleSubmitSession))

	mux.HandleFunc("GET /api/leaderboard", s.handleLeaderboard)

	var handler http.Handler = mux
	handler = withCORS(cfg.AllowedOrigins, handler)
	handler = withSecurityHeaders(handler)
	handler = withRequestLog(logger, handler)
	handler = withRecover(logger, handler)
	return handler
}

func (s *apiServer) handleHealth(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
	defer cancel()

	if err := s.store.Ping(ctx); err != nil {
		s.logger.Error("health db ping failed", "error", err)
		writeJSON(w, http.StatusServiceUnavailable, map[string]string{
			"status":   "degraded",
			"service":  "tes-casn-api",
			"database": "unreachable",
		})
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{
		"status":   "ok",
		"service":  "tes-casn-api",
		"database": "ok",
	})
}

func (s *apiServer) handleSKDConfig(w http.ResponseWriter, r *http.Request) {
	cfg, err := s.store.GetSKDConfig(r.Context(), "umum")
	if err != nil {
		s.logger.Error("failed loading skd config", "error", err)
		writeJSON(w, http.StatusInternalServerError, map[string]string{
			"error": "Gagal memuat konfigurasi SKD.",
		})
		return
	}
	writeJSON(w, http.StatusOK, cfg)
}

func (s *apiServer) resolveUser(r *http.Request) (auth.User, bool) {
	raw := auth.ReadSessionToken(r)
	if raw == "" {
		return auth.User{}, false
	}
	u, err := s.store.GetUserBySessionTokenHash(r.Context(), auth.HashToken(raw))
	if err != nil {
		return auth.User{}, false
	}
	return u, true
}

func (s *apiServer) requireAuth(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		u, ok := s.resolveUser(r)
		if !ok {
			writeJSON(w, http.StatusUnauthorized, map[string]string{
				"error": "Silakan masuk terlebih dahulu.",
			})
			return
		}
		next(w, r.WithContext(auth.WithUser(r.Context(), u)))
	}
}

func (s *apiServer) handleRegister(w http.ResponseWriter, r *http.Request) {
	if !s.authLimiter.allow("auth:" + clientIP(r)) {
		writeJSON(w, http.StatusTooManyRequests, map[string]string{
			"error": "Terlalu banyak percobaan. Coba lagi sebentar.",
		})
		return
	}

	var req struct {
		Name     string `json:"name"`
		Email    string `json:"email"`
		Password string `json:"password"`
	}
	if err := readJSON(w, r, &req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "Format data tidak valid."})
		return
	}

	name := strings.TrimSpace(req.Name)
	email := strings.ToLower(strings.TrimSpace(req.Email))
	if len(name) < 2 || len(name) > 100 {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "Nama harus terdiri dari 2–100 karakter."})
		return
	}
	if _, err := mail.ParseAddress(email); err != nil || len(email) > 191 {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "Format email tidak valid."})
		return
	}
	if len(req.Password) < 8 || len(req.Password) > 72 {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "Kata sandi harus terdiri dari 8–72 karakter."})
		return
	}

	hash, err := auth.HashPassword(req.Password)
	if err != nil {
		s.logger.Error("hash password failed", "error", err)
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "Gagal membuat akun."})
		return
	}

	user, err := s.store.CreateUser(r.Context(), name, email, hash)
	if errors.Is(err, store.ErrDuplicate) {
		writeJSON(w, http.StatusConflict, map[string]string{"error": "Email sudah terdaftar."})
		return
	}
	if err != nil {
		s.logger.Error("create user failed", "error", err)
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "Gagal membuat akun."})
		return
	}

	if err := s.issueSession(r.Context(), w, user.ID); err != nil {
		s.logger.Error("create auth session failed", "error", err)
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "Akun dibuat, silakan masuk."})
		return
	}
	writeJSON(w, http.StatusCreated, map[string]any{"user": user})
}

func (s *apiServer) handleLogin(w http.ResponseWriter, r *http.Request) {
	if !s.authLimiter.allow("auth:" + clientIP(r)) {
		writeJSON(w, http.StatusTooManyRequests, map[string]string{
			"error": "Terlalu banyak percobaan. Coba lagi sebentar.",
		})
		return
	}

	var req struct {
		Email    string `json:"email"`
		Password string `json:"password"`
	}
	if err := readJSON(w, r, &req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "Format data tidak valid."})
		return
	}

	email := strings.ToLower(strings.TrimSpace(req.Email))
	if email == "" || req.Password == "" {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "Email dan kata sandi wajib diisi."})
		return
	}

	row, err := s.store.GetUserByEmail(r.Context(), email)
	if err != nil || !auth.VerifyPassword(row.PasswordHash, req.Password) {
		writeJSON(w, http.StatusUnauthorized, map[string]string{"error": "Email atau kata sandi salah."})
		return
	}

	if err := s.issueSession(r.Context(), w, row.ID); err != nil {
		s.logger.Error("create auth session failed", "error", err)
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "Gagal memproses sesi login."})
		return
	}

	writeJSON(w, http.StatusOK, map[string]any{
		"user": auth.User{
			ID:        row.ID,
			Name:      row.Name,
			Email:     row.Email,
			CreatedAt: row.CreatedAt,
		},
	})
}

func (s *apiServer) issueSession(ctx context.Context, w http.ResponseWriter, userID string) error {
	raw, hash, err := auth.NewOpaqueToken()
	if err != nil {
		return err
	}
	expiresAt := time.Now().UTC().Add(time.Duration(s.cfg.SessionTTLHours) * time.Hour)
	if err := s.store.CreateAuthSession(ctx, hash, userID, expiresAt); err != nil {
		return err
	}
	auth.SetSessionCookie(w, raw, expiresAt, s.cfg.CookieSecure)
	return nil
}

func (s *apiServer) handleLogout(w http.ResponseWriter, r *http.Request) {
	if raw := auth.ReadSessionToken(r); raw != "" {
		_ = s.store.DeleteAuthSession(r.Context(), auth.HashToken(raw))
	}
	auth.ClearSessionCookie(w, s.cfg.CookieSecure)
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func (s *apiServer) handleMe(w http.ResponseWriter, r *http.Request) {
	user, _ := auth.UserFromContext(r.Context())
	writeJSON(w, http.StatusOK, map[string]any{"user": user})
}

func (s *apiServer) handleCreateSession(w http.ResponseWriter, r *http.Request) {
	user, _ := auth.UserFromContext(r.Context())

	var req struct {
		Mode            string `json:"mode"`
		Category        string `json:"category"`
		QuestionCount   int    `json:"question_count"`
		DurationMinutes int    `json:"duration_minutes"`
	}
	if err := readJSON(w, r, &req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "Format data tidak valid."})
		return
	}

	if req.Mode != domain.ModeTryoutSKD && req.Mode != domain.ModePractice {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "Mode ujian tidak valid."})
		return
	}

	summary, err := s.store.CreateExamSession(r.Context(), store.CreateSessionParams{
		UserID:          user.ID,
		Mode:            req.Mode,
		CategoryFilter:  strings.ToUpper(strings.TrimSpace(req.Category)),
		QuestionCount:   req.QuestionCount,
		DurationMinutes: req.DurationMinutes,
	})
	if errors.Is(err, store.ErrInvalidInput) {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "Parameter sesi tidak valid."})
		return
	}
	if errors.Is(err, store.ErrNoQuestions) {
		writeJSON(w, http.StatusConflict, map[string]string{"error": "Bank soal belum tersedia. Jalankan seed terlebih dahulu."})
		return
	}
	if err != nil {
		s.logger.Error("create exam session failed", "error", err)
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "Gagal membuat sesi ujian."})
		return
	}

	writeJSON(w, http.StatusCreated, summary)
}

func (s *apiServer) handleListSessions(w http.ResponseWriter, r *http.Request) {
	user, _ := auth.UserFromContext(r.Context())
	limit := parseLimitParam(r.URL.Query().Get("limit"), 20, 50)
	items, err := s.store.ListUserSessions(r.Context(), user.ID, limit)
	if err != nil {
		s.logger.Error("list sessions failed", "error", err)
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "Gagal memuat riwayat sesi."})
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"sessions": items})
}

func (s *apiServer) handleGetSession(w http.ResponseWriter, r *http.Request) {
	user, _ := auth.UserFromContext(r.Context())
	detail, err := s.store.GetSessionDetail(r.Context(), r.PathValue("id"), user.ID)
	if errors.Is(err, store.ErrNotFound) || errors.Is(err, store.ErrForbidden) {
		writeJSON(w, http.StatusNotFound, map[string]string{"error": "Sesi ujian tidak ditemukan."})
		return
	}
	if err != nil {
		s.logger.Error("get session detail failed", "error", err)
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "Gagal memuat sesi ujian."})
		return
	}
	writeJSON(w, http.StatusOK, detail)
}

func (s *apiServer) handleSaveAnswer(w http.ResponseWriter, r *http.Request) {
	user, _ := auth.UserFromContext(r.Context())

	var req struct {
		SelectedKey *string `json:"selected_key"`
		IsFlagged   bool    `json:"is_flagged"`
	}
	if err := readJSON(w, r, &req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "Format jawaban tidak valid."})
		return
	}

	var keyPtr *string
	if req.SelectedKey != nil {
		k := strings.ToUpper(strings.TrimSpace(*req.SelectedKey))
		if k != "" {
			if !domain.IsValidOptionKey(k) {
				writeJSON(w, http.StatusBadRequest, map[string]string{"error": "Pilihan jawaban harus A–E."})
				return
			}
			keyPtr = &k
		}
	}

	err := s.store.SaveAnswer(r.Context(), r.PathValue("id"), user.ID, r.PathValue("questionId"), keyPtr, req.IsFlagged)
	switch {
	case errors.Is(err, store.ErrNotFound), errors.Is(err, store.ErrForbidden):
		writeJSON(w, http.StatusNotFound, map[string]string{"error": "Sesi atau soal tidak ditemukan."})
	case errors.Is(err, store.ErrExpired):
		writeJSON(w, http.StatusConflict, map[string]string{"error": "Waktu ujian sudah habis."})
	case errors.Is(err, store.ErrNotActive):
		writeJSON(w, http.StatusConflict, map[string]string{"error": "Sesi ujian sudah selesai."})
	case errors.Is(err, store.ErrInvalidInput):
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "Pilihan jawaban tidak valid."})
	case err != nil:
		s.logger.Error("save answer failed", "error", err)
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "Gagal menyimpan jawaban."})
	default:
		writeJSON(w, http.StatusOK, map[string]string{"status": "saved"})
	}
}

func (s *apiServer) handleSubmitSession(w http.ResponseWriter, r *http.Request) {
	if !s.submitLimiter.allow("submit:" + clientIP(r)) {
		writeJSON(w, http.StatusTooManyRequests, map[string]string{
			"error": "Terlalu banyak permintaan submit. Coba lagi sebentar.",
		})
		return
	}

	user, _ := auth.UserFromContext(r.Context())
	summary, err := s.store.SubmitSession(r.Context(), r.PathValue("id"), user.ID)
	switch {
	case errors.Is(err, store.ErrNotFound), errors.Is(err, store.ErrForbidden):
		writeJSON(w, http.StatusNotFound, map[string]string{"error": "Sesi ujian tidak ditemukan."})
	case err != nil:
		s.logger.Error("submit session failed", "error", err)
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "Gagal menyelesaikan ujian."})
	default:
		writeJSON(w, http.StatusOK, summary)
	}
}

func (s *apiServer) handleLeaderboard(w http.ResponseWriter, r *http.Request) {
	mode := r.URL.Query().Get("mode")
	if mode == "" {
		mode = domain.ModeTryoutSKD
	}
	limit := parseLimitParam(r.URL.Query().Get("limit"), 20, 100)

	var currentUserID string
	if u, ok := s.resolveUser(r); ok {
		currentUserID = u.ID
	}

	data, err := s.store.GetLeaderboard(r.Context(), mode, limit, currentUserID)
	if err != nil {
		s.logger.Error("get leaderboard failed", "error", err)
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "Gagal memuat papan peringkat."})
		return
	}
	writeJSON(w, http.StatusOK, data)
}

func parseLimitParam(raw string, fallback, maxVal int) int {
	if raw == "" {
		return fallback
	}
	val, err := strconv.Atoi(raw)
	if err != nil || val <= 0 {
		return fallback
	}
	if val > maxVal {
		return maxVal
	}
	return val
}
