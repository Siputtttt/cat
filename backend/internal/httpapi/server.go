package httpapi

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"net/mail"
	"net/netip"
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
	UpdateSKDConfig(ctx context.Context, code string, input store.SKDConfigUpdate) (store.SKDConfig, error)
	CreateUser(ctx context.Context, name, email, passwordHash string) (auth.User, error)
	GetUserByEmail(ctx context.Context, email string) (store.UserRow, error)
	FindOrCreateGoogleUser(ctx context.Context, googleID, name, email, avatarURL string) (auth.User, bool, error)
	CreateAuthSession(ctx context.Context, tokenHash, userID string, expiresAt time.Time) error
	GetUserBySessionTokenHash(ctx context.Context, tokenHash string) (auth.User, error)
	DeleteAuthSession(ctx context.Context, tokenHash string) error
	CompleteUserOnboarding(ctx context.Context, userID string) (time.Time, error)
	CreateExamSession(ctx context.Context, params store.CreateSessionParams) (store.SessionSummary, error)
	ListUserSessions(ctx context.Context, userID string, limit int) ([]store.SessionSummary, error)
	GetSessionDetail(ctx context.Context, sessionID, userID string) (store.SessionDetail, error)
	SaveAnswer(ctx context.Context, sessionID, userID, questionID string, selectedKey *string, isFlagged bool) error
	SaveAnswersBatch(ctx context.Context, sessionID, userID string, items []store.AnswerBatchItem) error
	SubmitSession(ctx context.Context, sessionID, userID string) (store.SessionSummary, error)
	GetLeaderboard(ctx context.Context, mode, packageFilter, categoryFilter string, limit int, currentUserID string) (store.LeaderboardResponse, error)
	GetAdminOverview(ctx context.Context, rangeKey string) (store.AdminOverview, error)
	ListAdminUsers(ctx context.Context) ([]store.AdminUserEntry, error)
	CreateAdminUser(ctx context.Context, params store.AdminCreateUserParams) (store.AdminUserEntry, error)
	UpdateAdminUser(ctx context.Context, params store.AdminUpdateUserParams) (store.AdminUserEntry, error)
	DeleteAdminUser(ctx context.Context, id string) error
	ListAdminQuestions(ctx context.Context, filter store.AdminQuestionFilter, includeCreators bool) (store.AdminQuestionsResponse, error)
	CreateAdminQuestion(ctx context.Context, q domain.QuestionInput, status int, reviewNote *string) (store.AdminQuestionEntry, error)
	UpdateAdminQuestion(ctx context.Context, q domain.QuestionInput, status *int, reviewNote *string, actorUserID string, isSuperAdmin bool) (store.AdminQuestionEntry, error)
	SetAdminQuestionStatus(ctx context.Context, id string, status int, reviewNote *string, actorUserID string, isSuperAdmin bool) (store.AdminQuestionEntry, error)
	DeleteAdminQuestion(ctx context.Context, id, actorUserID string, isSuperAdmin bool) error
	BulkSetAdminQuestionsStatus(ctx context.Context, ids []string, status int, reviewNote *string, actorUserID string, isSuperAdmin bool) (int, error)
	BulkSoftDeleteAdminQuestions(ctx context.Context, ids []string, actorUserID string, isSuperAdmin bool) (int, error)
	ListQuestionPackages(ctx context.Context, filter store.QuestionPackageFilter, actorUserID string, isSuperAdmin bool) (store.QuestionPackagesResponse, error)
	ListApprovedPackages(ctx context.Context) ([]store.PublicQuestionPackageEntry, error)
	ListPackagePoolQuestions(ctx context.Context, actorUserID string, isSuperAdmin bool) (store.PackagePoolResponse, error)
	CreateQuestionPackage(ctx context.Context, input store.QuestionPackageInput, actorUserID string, isSuperAdmin bool) (store.QuestionPackageEntry, error)
	UpdateQuestionPackage(ctx context.Context, id string, input store.QuestionPackageInput, actorUserID string, isSuperAdmin bool) (store.QuestionPackageEntry, error)
	SetQuestionPackageStatus(ctx context.Context, id string, status int, reviewNote *string, actorUserID string, isSuperAdmin bool) (store.QuestionPackageEntry, error)
	BulkSetQuestionPackagesStatus(ctx context.Context, ids []string, status int, reviewNote *string, actorUserID string, isSuperAdmin bool) (int, error)
	BulkSoftDeleteQuestionPackages(ctx context.Context, ids []string, actorUserID string, isSuperAdmin bool) (int, error)
}

const (
	globalRateLimitPerMinute = 120
	authRateLimitPerMinute   = 20
	submitRateLimitPerMinute = 30
	uploadRateLimitPerMinute = 20
	maxBatchAnswers          = 200
)

type apiServer struct {
	cfg            config.Config
	logger         *slog.Logger
	store          Store
	trustedProxies []netip.Prefix
	globalLimiter  *ipRateLimiter
	authLimiter    *ipRateLimiter
	submitLimiter  *ipRateLimiter
	uploadLimiter  *ipRateLimiter
	googleOAuth    googleOAuthEndpoints
}

func (s *apiServer) clientIP(r *http.Request) string {
	return resolveClientIP(r, s.trustedProxies)
}

// NewHandler wires routes and middleware into a single http.Handler.
func NewHandler(cfg config.Config, logger *slog.Logger, st Store) http.Handler {
	return NewHandlerWithRecorder(cfg, logger, st, nil)
}

// NewHandlerWithRecorder wires routes and middleware with optional async traffic logging.
func NewHandlerWithRecorder(cfg config.Config, logger *slog.Logger, st Store, recorder *TrafficRecorder) http.Handler {
	s := &apiServer{
		cfg:            cfg,
		logger:         logger,
		store:          st,
		trustedProxies: parseTrustedProxies(cfg.TrustedProxies, logger),
		globalLimiter:  newIPRateLimiter(globalRateLimitPerMinute, time.Minute),
		authLimiter:    newIPRateLimiter(authRateLimitPerMinute, time.Minute),
		submitLimiter:  newIPRateLimiter(submitRateLimitPerMinute, time.Minute),
		uploadLimiter:  newIPRateLimiter(uploadRateLimitPerMinute, time.Minute),
		googleOAuth:    defaultGoogleOAuthEndpoints(),
	}

	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/health", s.handleHealth)
	mux.HandleFunc("GET /api/skd-config", s.handleSKDConfig)

	mux.HandleFunc("POST /api/auth/register", s.handleRegister)
	mux.HandleFunc("POST /api/auth/login", s.handleLogin)
	mux.HandleFunc("GET /api/auth/google", s.handleGoogleLogin)
	mux.HandleFunc("GET /api/auth/google/callback", s.handleGoogleCallback)
	mux.HandleFunc("POST /api/auth/logout", s.handleLogout)
	mux.HandleFunc("GET /api/auth/me", s.requireAuth(s.handleMe))
	mux.HandleFunc("POST /api/auth/onboarding/complete", s.requireAuth(s.handleCompleteOnboarding))

	mux.HandleFunc("GET /api/packages", s.requireAuth(s.handleListApprovedPackages))
	mux.HandleFunc("POST /api/sessions", s.requireAuth(s.handleCreateSession))
	mux.HandleFunc("GET /api/sessions", s.requireAuth(s.handleListSessions))
	mux.HandleFunc("GET /api/sessions/{id}", s.requireAuth(s.handleGetSession))
	mux.HandleFunc("PUT /api/sessions/{id}/answers", s.requireAuth(s.handleSaveAnswersBatch))
	mux.HandleFunc("PUT /api/sessions/{id}/answers/{questionId}", s.requireAuth(s.handleSaveAnswer))
	mux.HandleFunc("POST /api/sessions/{id}/submit", s.requireAuth(s.handleSubmitSession))

	mux.HandleFunc("GET /api/leaderboard", s.handleLeaderboard)
	mux.HandleFunc("GET /uploads/questions/{filename}", s.handleServeQuestionImage)

	adminMux := http.NewServeMux()
	// Superadmin-only platform management routes.
	adminMux.Handle("GET /overview", s.requireSuperAdminHandler(http.HandlerFunc(s.handleAdminOverview)))
	adminMux.Handle("GET /users", s.requireSuperAdminHandler(http.HandlerFunc(s.handleAdminListUsers)))
	adminMux.Handle("POST /users", s.requireSuperAdminHandler(http.HandlerFunc(s.handleAdminCreateUser)))
	adminMux.Handle("PATCH /users/{id}", s.requireSuperAdminHandler(http.HandlerFunc(s.handleAdminUpdateUser)))
	adminMux.Handle("DELETE /users/{id}", s.requireSuperAdminHandler(http.HandlerFunc(s.handleAdminDeleteUser)))
	adminMux.Handle("GET /skd-config", s.requireSuperAdminHandler(http.HandlerFunc(s.handleAdminGetSKDConfig)))
	adminMux.Handle("PUT /skd-config", s.requireSuperAdminHandler(http.HandlerFunc(s.handleAdminUpdateSKDConfig)))
	// Authenticated routes: handlers and store strictly scope regular users to their own
	// records and force submissions to Pending Review (0) until superadmin approves.
	adminMux.HandleFunc("GET /questions", s.handleAdminListQuestions)
	adminMux.HandleFunc("POST /questions/upload-image", s.handleAdminUploadQuestionImage)
	adminMux.HandleFunc("POST /questions", s.handleAdminCreateQuestion)
	adminMux.HandleFunc("PUT /questions/{id}", s.handleAdminUpdateQuestion)
	adminMux.HandleFunc("PATCH /questions/{id}/status", s.handleAdminSetQuestionStatus)
	adminMux.HandleFunc("POST /questions/bulk-status", s.handleAdminBulkSetQuestionStatus)
	adminMux.HandleFunc("POST /questions/bulk-delete", s.handleAdminBulkDeleteQuestions)
	adminMux.HandleFunc("DELETE /questions/{id}", s.handleAdminDeleteQuestion)
	adminMux.HandleFunc("GET /packages", s.handleAdminListPackages)
	adminMux.HandleFunc("GET /packages/pool", s.handleAdminListPackagePool)
	adminMux.HandleFunc("POST /packages", s.handleAdminCreatePackage)
	adminMux.HandleFunc("PUT /packages/{id}", s.handleAdminUpdatePackage)
	adminMux.HandleFunc("PATCH /packages/{id}/status", s.handleAdminSetPackageStatus)
	adminMux.HandleFunc("POST /packages/bulk-status", s.handleAdminBulkSetPackageStatus)
	adminMux.HandleFunc("POST /packages/bulk-delete", s.handleAdminBulkDeletePackages)
	adminHandler := s.requireAuthHandler(http.StripPrefix("/api/admin", adminMux))
	mux.Handle("/api/admin", s.requireSuperAdminHandler(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		writeError(w, http.StatusNotFound, ErrCodeNotFound, "Endpoint admin tidak ditemukan.")
	})))
	mux.Handle("/api/admin/", adminHandler)

	var handler http.Handler = mux
	handler = withRateLimit(s.globalLimiter, s.clientIP, handler)
	handler = withCORS(cfg.AllowedOrigins, handler)
	handler = withSecurityHeaders(handler)
	handler = withTrafficCapture(recorder, s.clientIP, handler)
	handler = withRequestLog(logger, handler)
	handler = withRecover(logger, handler)
	return handler
}

func (s *apiServer) handleHealth(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
	defer cancel()

	if err := s.store.Ping(ctx); err != nil {
		s.logger.Error("health db ping failed", "error", err)
		writeJSON(w, http.StatusServiceUnavailable, APIResponse{
			Success: false,
			Message: "Layanan tidak tersedia sementara.",
			Data: map[string]string{
				"status":   "degraded",
				"service":  "tes-casn-api",
				"database": "unreachable",
			},
			Error: &APIErrorDetail{
				Code:    ErrCodeServiceUnavailable,
				Message: "Koneksi database sedang bermasalah.",
			},
		})
		return
	}
	writeSuccess(w, http.StatusOK, "Layanan aktif.", map[string]string{
		"status":   "ok",
		"service":  "tes-casn-api",
		"database": "ok",
	})
}

func (s *apiServer) handleSKDConfig(w http.ResponseWriter, r *http.Request) {
	cfg, err := s.store.GetSKDConfig(r.Context(), "umum")
	if err != nil {
		s.logger.Error("failed loading skd config", "error", err)
		writeError(w, http.StatusInternalServerError, ErrCodeInternal, "Gagal memuat konfigurasi SKD.")
		return
	}
	writeSuccess(w, http.StatusOK, "Konfigurasi SKD berhasil dimuat.", cfg)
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
	markTrafficUser(r, u.ID)
	return u, true
}

func (s *apiServer) requireAuth(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		u, ok := s.resolveUser(r)
		if !ok {
			writeError(w, http.StatusUnauthorized, ErrCodeUnauthorized, "Silakan masuk terlebih dahulu.")
			return
		}
		next(w, r.WithContext(auth.WithUser(r.Context(), u)))
	}
}

func (s *apiServer) requireAuthHandler(next http.Handler) http.Handler {
	return http.HandlerFunc(s.requireAuth(func(w http.ResponseWriter, r *http.Request) {
		next.ServeHTTP(w, r)
	}))
}

func (s *apiServer) requireSuperAdminHandler(next http.Handler) http.Handler {
	return http.HandlerFunc(s.requireAuth(func(w http.ResponseWriter, r *http.Request) {
		u, ok := auth.UserFromContext(r.Context())
		if !ok || !auth.IsSuperAdminRole(u.Role) {
			writeError(w, http.StatusForbidden, ErrCodeForbidden, "Akses khusus superadmin.")
			return
		}
		next.ServeHTTP(w, r)
	}))
}

func (s *apiServer) handleRegister(w http.ResponseWriter, r *http.Request) {
	if ok, retryAfter := s.authLimiter.allow("register:" + s.clientIP(r)); !ok {
		rejectRateLimited(w, r, retryAfter, "Terlalu banyak percobaan. Coba lagi sebentar.")
		return
	}

	var req struct {
		Name     string `json:"name"`
		Email    string `json:"email"`
		Password string `json:"password"`
	}
	if err := readJSON(w, r, &req); err != nil {
		writeError(w, http.StatusBadRequest, ErrCodeBadRequest, "Format data tidak valid.")
		return
	}

	name := strings.TrimSpace(req.Name)
	email := strings.ToLower(strings.TrimSpace(req.Email))
	if len(name) < 2 || len(name) > 100 {
		writeError(w, http.StatusBadRequest, ErrCodeBadRequest, "Nama harus terdiri dari 2–100 karakter.")
		return
	}
	if _, err := mail.ParseAddress(email); err != nil || len(email) > 191 {
		writeError(w, http.StatusBadRequest, ErrCodeBadRequest, "Format email tidak valid.")
		return
	}
	if len(req.Password) < 8 || len(req.Password) > 72 {
		writeError(w, http.StatusBadRequest, ErrCodeBadRequest, "Kata sandi harus terdiri dari 8–72 karakter.")
		return
	}

	hash, err := auth.HashPassword(req.Password)
	if err != nil {
		s.logger.Error("hash password failed", "error", err)
		writeError(w, http.StatusInternalServerError, ErrCodeInternal, "Gagal membuat akun.")
		return
	}

	user, err := s.store.CreateUser(r.Context(), name, email, hash)
	if errors.Is(err, store.ErrDuplicate) {
		writeError(w, http.StatusConflict, ErrCodeConflict, "Email sudah terdaftar.")
		return
	}
	if err != nil {
		s.logger.Error("create user failed", "error", err)
		writeError(w, http.StatusInternalServerError, ErrCodeInternal, "Gagal membuat akun.")
		return
	}

	if err := s.issueSession(r.Context(), w, user.ID); err != nil {
		s.logger.Error("create auth session failed", "error", err)
		writeError(w, http.StatusInternalServerError, ErrCodeInternal, "Akun dibuat, silakan masuk.")
		return
	}
	markTrafficUser(r, user.ID)
	writeSuccess(w, http.StatusCreated, "Akun berhasil dibuat. Selamat datang!", map[string]any{"user": user})
}

func (s *apiServer) handleLogin(w http.ResponseWriter, r *http.Request) {
	if ok, retryAfter := s.authLimiter.allow("login:" + s.clientIP(r)); !ok {
		rejectRateLimited(w, r, retryAfter, "Terlalu banyak percobaan. Coba lagi sebentar.")
		return
	}

	var req struct {
		Email    string `json:"email"`
		Password string `json:"password"`
	}
	if err := readJSON(w, r, &req); err != nil {
		writeError(w, http.StatusBadRequest, ErrCodeBadRequest, "Format data tidak valid.")
		return
	}

	email := strings.ToLower(strings.TrimSpace(req.Email))
	if email == "" || req.Password == "" {
		writeError(w, http.StatusBadRequest, ErrCodeBadRequest, "Email dan kata sandi wajib diisi.")
		return
	}

	row, err := s.store.GetUserByEmail(r.Context(), email)
	if err != nil {
		writeError(w, http.StatusUnauthorized, ErrCodeUnauthorized, "Email atau kata sandi salah.")
		return
	}
	if row.PasswordHash == "" {
		writeError(w, http.StatusUnauthorized, ErrCodeUnauthorized, "Akun ini terhubung dengan Google. Silakan masuk dengan Google.")
		return
	}
	if !auth.VerifyPassword(row.PasswordHash, req.Password) {
		writeError(w, http.StatusUnauthorized, ErrCodeUnauthorized, "Email atau kata sandi salah.")
		return
	}

	if err := s.issueSession(r.Context(), w, row.ID); err != nil {
		s.logger.Error("create auth session failed", "error", err)
		writeError(w, http.StatusInternalServerError, ErrCodeInternal, "Gagal memproses sesi login.")
		return
	}

	markTrafficUser(r, row.ID)
	writeSuccess(w, http.StatusOK, "Berhasil masuk.", map[string]any{
		"user": auth.User{
			ID:                    row.ID,
			Name:                  row.Name,
			Email:                 row.Email,
			AvatarURL:             row.AvatarURL,
			RoleID:                row.RoleID,
			Role:                  row.Role,
			OnboardingCompletedAt: row.OnboardingCompletedAt,
			CreatedAt:             row.CreatedAt,
		},
	})
}

func (s *apiServer) issueSession(ctx context.Context, w http.ResponseWriter, userID string) error {
	raw, hash, err := auth.NewOpaqueToken()
	if err != nil {
		return err
	}
	expiresAt := config.Now().Add(time.Duration(s.cfg.SessionTTLHours) * time.Hour)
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
	writeSuccess(w, http.StatusOK, "Berhasil keluar.", map[string]string{"status": "ok"})
}

func (s *apiServer) handleMe(w http.ResponseWriter, r *http.Request) {
	user, _ := auth.UserFromContext(r.Context())
	writeSuccess(w, http.StatusOK, "Profil pengguna berhasil dimuat.", map[string]any{"user": user})
}

func (s *apiServer) handleCompleteOnboarding(w http.ResponseWriter, r *http.Request) {
	user, _ := auth.UserFromContext(r.Context())
	completedAt, err := s.store.CompleteUserOnboarding(r.Context(), user.ID)
	if errors.Is(err, store.ErrNotFound) {
		writeError(w, http.StatusNotFound, ErrCodeNotFound, "Pengguna tidak ditemukan.")
		return
	}
	if err != nil {
		s.logger.Error("complete onboarding failed", "user_id", user.ID, "error", err)
		writeError(w, http.StatusInternalServerError, ErrCodeInternal, "Gagal menyimpan status panduan.")
		return
	}
	writeSuccess(w, http.StatusOK, "Status panduan berhasil disimpan.", map[string]any{
		"onboarding_completed_at": completedAt,
	})
}

func (s *apiServer) handleCreateSession(w http.ResponseWriter, r *http.Request) {
	user, _ := auth.UserFromContext(r.Context())

	var req struct {
		Mode            string `json:"mode"`
		PackageID       string `json:"package_id"`
		Category        string `json:"category"`
		QuestionCount   int    `json:"question_count"`
		DurationMinutes int    `json:"duration_minutes"`
	}
	if err := readJSON(w, r, &req); err != nil {
		writeError(w, http.StatusBadRequest, ErrCodeBadRequest, "Format data tidak valid.")
		return
	}

	if req.Mode != domain.ModeTryoutSKD && req.Mode != domain.ModePractice {
		writeError(w, http.StatusBadRequest, ErrCodeBadRequest, "Mode ujian tidak valid.")
		return
	}

	packageID := strings.TrimSpace(req.PackageID)
	if len(packageID) > 36 {
		writeError(w, http.StatusBadRequest, ErrCodeBadRequest, "ID paket tidak valid.")
		return
	}
	if req.Mode == domain.ModePractice && packageID != "" {
		writeError(w, http.StatusBadRequest, ErrCodeBadRequest, "Mode latihan per subtes tidak menggunakan paket soal.")
		return
	}

	summary, err := s.store.CreateExamSession(r.Context(), store.CreateSessionParams{
		UserID:          user.ID,
		Mode:            req.Mode,
		PackageID:       packageID,
		CategoryFilter:  strings.ToUpper(strings.TrimSpace(req.Category)),
		QuestionCount:   req.QuestionCount,
		DurationMinutes: req.DurationMinutes,
	})
	if errors.Is(err, store.ErrInvalidInput) {
		writeError(w, http.StatusBadRequest, ErrCodeBadRequest, "Parameter sesi tidak valid.")
		return
	}
	if errors.Is(err, store.ErrNotFound) {
		writeError(w, http.StatusNotFound, ErrCodeNotFound, "Paket bank soal tidak ditemukan atau belum disetujui.")
		return
	}
	if errors.Is(err, store.ErrNoQuestions) {
		writeError(w, http.StatusConflict, ErrCodeConflict, "Bank soal belum tersedia. Jalankan seed terlebih dahulu.")
		return
	}
	if err != nil {
		s.logger.Error("create exam session failed", "error", err)
		writeError(w, http.StatusInternalServerError, ErrCodeInternal, "Gagal membuat sesi ujian.")
		return
	}

	writeSuccess(w, http.StatusCreated, "Sesi ujian berhasil dimulai.", summary)
}

func (s *apiServer) handleListSessions(w http.ResponseWriter, r *http.Request) {
	user, _ := auth.UserFromContext(r.Context())
	limit := parseLimitParam(r.URL.Query().Get("limit"), 20, 50)
	items, err := s.store.ListUserSessions(r.Context(), user.ID, limit)
	if err != nil {
		s.logger.Error("list sessions failed", "error", err)
		writeError(w, http.StatusInternalServerError, ErrCodeInternal, "Gagal memuat riwayat sesi.")
		return
	}
	writeSuccess(w, http.StatusOK, "Riwayat sesi berhasil dimuat.", map[string]any{"sessions": items})
}

func (s *apiServer) handleGetSession(w http.ResponseWriter, r *http.Request) {
	user, _ := auth.UserFromContext(r.Context())
	detail, err := s.store.GetSessionDetail(r.Context(), r.PathValue("id"), user.ID)
	if errors.Is(err, store.ErrNotFound) || errors.Is(err, store.ErrForbidden) {
		writeError(w, http.StatusNotFound, ErrCodeNotFound, "Sesi ujian tidak ditemukan.")
		return
	}
	if err != nil {
		s.logger.Error("get session detail failed", "error", err)
		writeError(w, http.StatusInternalServerError, ErrCodeInternal, "Gagal memuat sesi ujian.")
		return
	}
	writeSuccess(w, http.StatusOK, "Sesi ujian berhasil dimuat.", detail)
}

func (s *apiServer) handleSaveAnswer(w http.ResponseWriter, r *http.Request) {
	user, _ := auth.UserFromContext(r.Context())

	var req struct {
		SelectedKey *string `json:"selected_key"`
		IsFlagged   bool    `json:"is_flagged"`
	}
	if err := readJSON(w, r, &req); err != nil {
		writeError(w, http.StatusBadRequest, ErrCodeBadRequest, "Format jawaban tidak valid.")
		return
	}

	var keyPtr *string
	if req.SelectedKey != nil {
		k := strings.ToUpper(strings.TrimSpace(*req.SelectedKey))
		if k != "" {
			if !domain.IsValidOptionKey(k) {
				writeError(w, http.StatusBadRequest, ErrCodeBadRequest, "Pilihan jawaban harus A–E.")
				return
			}
			keyPtr = &k
		}
	}

	err := s.store.SaveAnswer(r.Context(), r.PathValue("id"), user.ID, r.PathValue("questionId"), keyPtr, req.IsFlagged)
	switch {
	case errors.Is(err, store.ErrNotFound), errors.Is(err, store.ErrForbidden):
		writeError(w, http.StatusNotFound, ErrCodeNotFound, "Sesi atau soal tidak ditemukan.")
	case errors.Is(err, store.ErrExpired):
		writeError(w, http.StatusConflict, ErrCodeConflict, "Waktu ujian sudah habis.")
	case errors.Is(err, store.ErrNotActive):
		writeError(w, http.StatusConflict, ErrCodeConflict, "Sesi ujian sudah selesai.")
	case errors.Is(err, store.ErrInvalidInput):
		writeError(w, http.StatusBadRequest, ErrCodeBadRequest, "Pilihan jawaban tidak valid.")
	case err != nil:
		s.logger.Error("save answer failed", "error", err)
		writeError(w, http.StatusInternalServerError, ErrCodeInternal, "Gagal menyimpan jawaban.")
	default:
		writeSuccess(w, http.StatusOK, "Jawaban berhasil disimpan.", map[string]string{"status": "saved"})
	}
}

func (s *apiServer) handleSaveAnswersBatch(w http.ResponseWriter, r *http.Request) {
	user, _ := auth.UserFromContext(r.Context())

	var req struct {
		Answers []struct {
			QuestionID  string  `json:"question_id"`
			SelectedKey *string `json:"selected_key"`
			IsFlagged   bool    `json:"is_flagged"`
		} `json:"answers"`
	}
	if err := readJSON(w, r, &req); err != nil {
		writeError(w, http.StatusBadRequest, ErrCodeBadRequest, "Format batch jawaban tidak valid.")
		return
	}
	if len(req.Answers) == 0 || len(req.Answers) > maxBatchAnswers {
		writeError(w, http.StatusBadRequest, ErrCodeBadRequest, "Jumlah jawaban harus 1–200 item per sinkronisasi.")
		return
	}

	// Deduplicate by question_id, keeping the latest update in the payload.
	indexByQuestion := make(map[string]int, len(req.Answers))
	items := make([]store.AnswerBatchItem, 0, len(req.Answers))
	for _, raw := range req.Answers {
		qid := strings.TrimSpace(raw.QuestionID)
		if qid == "" || len(qid) > 64 {
			writeError(w, http.StatusBadRequest, ErrCodeBadRequest, "ID soal tidak valid.")
			return
		}
		var keyPtr *string
		if raw.SelectedKey != nil {
			k := strings.ToUpper(strings.TrimSpace(*raw.SelectedKey))
			if k != "" {
				if !domain.IsValidOptionKey(k) {
					writeError(w, http.StatusBadRequest, ErrCodeBadRequest, "Pilihan jawaban harus A–E.")
					return
				}
				keyPtr = &k
			}
		}
		item := store.AnswerBatchItem{
			QuestionID:  qid,
			SelectedKey: keyPtr,
			IsFlagged:   raw.IsFlagged,
		}
		if idx, exists := indexByQuestion[qid]; exists {
			items[idx] = item
			continue
		}
		indexByQuestion[qid] = len(items)
		items = append(items, item)
	}

	err := s.store.SaveAnswersBatch(r.Context(), r.PathValue("id"), user.ID, items)
	switch {
	case errors.Is(err, store.ErrNotFound), errors.Is(err, store.ErrForbidden):
		writeError(w, http.StatusNotFound, ErrCodeNotFound, "Sesi atau soal tidak ditemukan.")
	case errors.Is(err, store.ErrExpired):
		writeError(w, http.StatusConflict, ErrCodeConflict, "Waktu ujian sudah habis.")
	case errors.Is(err, store.ErrNotActive):
		writeError(w, http.StatusConflict, ErrCodeConflict, "Sesi ujian sudah selesai.")
	case errors.Is(err, store.ErrInvalidInput):
		writeError(w, http.StatusBadRequest, ErrCodeBadRequest, "Pilihan jawaban tidak valid.")
	case err != nil:
		s.logger.Error("save answers batch failed", "error", err)
		writeError(w, http.StatusInternalServerError, ErrCodeInternal, "Gagal menyimpan jawaban.")
	default:
		writeSuccess(w, http.StatusOK, "Jawaban berhasil disinkronkan.", map[string]any{
			"status": "saved",
			"count":  len(items),
		})
	}
}

func (s *apiServer) handleSubmitSession(w http.ResponseWriter, r *http.Request) {
	if ok, retryAfter := s.submitLimiter.allow("submit:" + s.clientIP(r)); !ok {
		rejectRateLimited(w, r, retryAfter, "Terlalu banyak permintaan submit. Coba lagi sebentar.")
		return
	}

	user, _ := auth.UserFromContext(r.Context())
	summary, err := s.store.SubmitSession(r.Context(), r.PathValue("id"), user.ID)
	switch {
	case errors.Is(err, store.ErrNotFound), errors.Is(err, store.ErrForbidden):
		writeError(w, http.StatusNotFound, ErrCodeNotFound, "Sesi ujian tidak ditemukan.")
	case err != nil:
		s.logger.Error("submit session failed", "error", err)
		writeError(w, http.StatusInternalServerError, ErrCodeInternal, "Gagal menyelesaikan ujian.")
	default:
		writeSuccess(w, http.StatusOK, "Ujian berhasil diselesaikan.", summary)
	}
}

func (s *apiServer) handleLeaderboard(w http.ResponseWriter, r *http.Request) {
	mode := r.URL.Query().Get("mode")
	if mode == "" {
		mode = domain.ModeTryoutSKD
	}
	packageID := strings.TrimSpace(r.URL.Query().Get("package_id"))
	if len(packageID) > 36 {
		writeError(w, http.StatusBadRequest, ErrCodeBadRequest, "Parameter package_id tidak valid.")
		return
	}
	category := strings.ToUpper(strings.TrimSpace(r.URL.Query().Get("category")))
	if category != "" && !domain.IsValidCategory(category) {
		writeError(w, http.StatusBadRequest, ErrCodeBadRequest, "Parameter category tidak valid. Gunakan TWK, TIU, atau TKP.")
		return
	}
	limit := parseLimitParam(r.URL.Query().Get("limit"), 20, 100)

	var currentUserID string
	if u, ok := s.resolveUser(r); ok {
		currentUserID = u.ID
	}

	data, err := s.store.GetLeaderboard(r.Context(), mode, packageID, category, limit, currentUserID)
	if err != nil {
		s.logger.Error("get leaderboard failed", "error", err)
		writeError(w, http.StatusInternalServerError, ErrCodeInternal, "Gagal memuat papan peringkat.")
		return
	}
	writeSuccess(w, http.StatusOK, "Papan peringkat berhasil dimuat.", data)
}

func (s *apiServer) handleAdminOverview(w http.ResponseWriter, r *http.Request) {
	rangeKey := store.NormalizeTrafficRange(r.URL.Query().Get("range"))
	overview, err := s.store.GetAdminOverview(r.Context(), rangeKey)
	if err != nil {
		s.logger.Error("get admin overview failed", "error", err)
		writeError(w, http.StatusInternalServerError, ErrCodeInternal, "Gagal memuat ringkasan admin.")
		return
	}
	writeSuccess(w, http.StatusOK, "Ringkasan admin berhasil dimuat.", overview)
}

func (s *apiServer) handleAdminListUsers(w http.ResponseWriter, r *http.Request) {
	users, err := s.store.ListAdminUsers(r.Context())
	if err != nil {
		s.logger.Error("list admin users failed", "error", err)
		writeError(w, http.StatusInternalServerError, ErrCodeInternal, "Gagal memuat daftar pengguna.")
		return
	}
	writeSuccess(w, http.StatusOK, "Daftar pengguna berhasil dimuat.", map[string]any{"users": users})
}

func (s *apiServer) handleAdminCreateUser(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Name     string `json:"name"`
		Email    string `json:"email"`
		Role     string `json:"role"`
		Password string `json:"password"`
	}
	if err := readJSON(w, r, &req); err != nil {
		writeError(w, http.StatusBadRequest, ErrCodeBadRequest, "Format data pengguna tidak valid.")
		return
	}

	name := strings.TrimSpace(req.Name)
	email := strings.ToLower(strings.TrimSpace(req.Email))
	role := strings.ToLower(strings.TrimSpace(req.Role))
	if len(name) < 2 || len(name) > 100 {
		writeError(w, http.StatusBadRequest, ErrCodeBadRequest, "Nama harus terdiri dari 2–100 karakter.")
		return
	}
	if _, err := mail.ParseAddress(email); err != nil || len(email) > 191 {
		writeError(w, http.StatusBadRequest, ErrCodeBadRequest, "Format email tidak valid.")
		return
	}
	if !auth.IsValidRole(role) {
		writeError(w, http.StatusBadRequest, ErrCodeBadRequest, "Role tidak valid. Pilih superadmin atau user.")
		return
	}
	if len(req.Password) < 8 || len(req.Password) > 72 {
		writeError(w, http.StatusBadRequest, ErrCodeBadRequest, "Kata sandi harus terdiri dari 8–72 karakter.")
		return
	}

	hash, err := auth.HashPassword(req.Password)
	if err != nil {
		s.logger.Error("admin create user hash failed", "error", err)
		writeError(w, http.StatusInternalServerError, ErrCodeInternal, "Gagal memproses kata sandi.")
		return
	}

	created, err := s.store.CreateAdminUser(r.Context(), store.AdminCreateUserParams{
		Name:         name,
		Email:        email,
		Role:         role,
		PasswordHash: hash,
	})
	if errors.Is(err, store.ErrDuplicate) {
		writeError(w, http.StatusConflict, ErrCodeConflict, "Email sudah terdaftar.")
		return
	}
	if err != nil {
		s.logger.Error("admin create user failed", "error", err)
		writeError(w, http.StatusInternalServerError, ErrCodeInternal, "Gagal menambahkan pengguna.")
		return
	}
	writeSuccess(w, http.StatusCreated, "Pengguna berhasil ditambahkan.", map[string]any{"user": created})
}

func (s *apiServer) handleAdminUpdateUser(w http.ResponseWriter, r *http.Request) {
	actor, _ := auth.UserFromContext(r.Context())
	targetID := strings.TrimSpace(r.PathValue("id"))
	if targetID == "" {
		writeError(w, http.StatusBadRequest, ErrCodeBadRequest, "ID pengguna tidak valid.")
		return
	}

	var req struct {
		Name     string `json:"name"`
		Email    string `json:"email"`
		Role     string `json:"role"`
		Password string `json:"password"`
	}
	if err := readJSON(w, r, &req); err != nil {
		writeError(w, http.StatusBadRequest, ErrCodeBadRequest, "Format data pengguna tidak valid.")
		return
	}

	name := strings.TrimSpace(req.Name)
	email := strings.ToLower(strings.TrimSpace(req.Email))
	role := strings.ToLower(strings.TrimSpace(req.Role))
	if len(name) < 2 || len(name) > 100 {
		writeError(w, http.StatusBadRequest, ErrCodeBadRequest, "Nama harus terdiri dari 2–100 karakter.")
		return
	}
	if _, err := mail.ParseAddress(email); err != nil || len(email) > 191 {
		writeError(w, http.StatusBadRequest, ErrCodeBadRequest, "Format email tidak valid.")
		return
	}
	if !auth.IsValidRole(role) {
		writeError(w, http.StatusBadRequest, ErrCodeBadRequest, "Role tidak valid. Pilih superadmin atau user.")
		return
	}
	if actor.ID == targetID && role != actor.Role {
		writeError(w, http.StatusConflict, ErrCodeConflict, "Tidak dapat mengubah role akun sendiri.")
		return
	}

	var hash string
	if req.Password != "" {
		if len(req.Password) < 8 || len(req.Password) > 72 {
			writeError(w, http.StatusBadRequest, ErrCodeBadRequest, "Kata sandi baru harus terdiri dari 8–72 karakter.")
			return
		}
		var err error
		hash, err = auth.HashPassword(req.Password)
		if err != nil {
			s.logger.Error("admin update user hash failed", "error", err)
			writeError(w, http.StatusInternalServerError, ErrCodeInternal, "Gagal memproses kata sandi baru.")
			return
		}
	}

	updated, err := s.store.UpdateAdminUser(r.Context(), store.AdminUpdateUserParams{
		ID:           targetID,
		Name:         name,
		Email:        email,
		Role:         role,
		PasswordHash: hash,
	})
	switch {
	case errors.Is(err, store.ErrNotFound):
		writeError(w, http.StatusNotFound, ErrCodeNotFound, "Pengguna tidak ditemukan.")
	case errors.Is(err, store.ErrDuplicate):
		writeError(w, http.StatusConflict, ErrCodeConflict, "Email sudah digunakan pengguna lain.")
	case errors.Is(err, store.ErrInvalidInput):
		writeError(w, http.StatusBadRequest, ErrCodeBadRequest, "Data pengguna tidak valid.")
	case err != nil:
		s.logger.Error("admin update user failed", "error", err)
		writeError(w, http.StatusInternalServerError, ErrCodeInternal, "Gagal memperbarui pengguna.")
	default:
		writeSuccess(w, http.StatusOK, "Data pengguna berhasil diperbarui.", map[string]any{"user": updated})
	}
}

func (s *apiServer) handleAdminDeleteUser(w http.ResponseWriter, r *http.Request) {
	actor, _ := auth.UserFromContext(r.Context())
	targetID := strings.TrimSpace(r.PathValue("id"))
	if targetID == "" {
		writeError(w, http.StatusBadRequest, ErrCodeBadRequest, "ID pengguna tidak valid.")
		return
	}
	if actor.ID == targetID {
		writeError(w, http.StatusConflict, ErrCodeConflict, "Tidak dapat menghapus akun sendiri.")
		return
	}

	err := s.store.DeleteAdminUser(r.Context(), targetID)
	switch {
	case errors.Is(err, store.ErrNotFound):
		writeError(w, http.StatusNotFound, ErrCodeNotFound, "Pengguna tidak ditemukan.")
	case err != nil:
		s.logger.Error("admin delete user failed", "error", err)
		writeError(w, http.StatusInternalServerError, ErrCodeInternal, "Gagal menghapus pengguna.")
	default:
		writeSuccess(w, http.StatusOK, "Pengguna berhasil dihapus.", map[string]string{"id": targetID})
	}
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
