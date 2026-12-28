package main

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/Siputtttt/cat/backend/internal/auth"
	"github.com/Siputtttt/cat/backend/internal/config"
	"github.com/Siputtttt/cat/backend/internal/db"
	"github.com/Siputtttt/cat/backend/internal/domain"
	"github.com/Siputtttt/cat/backend/internal/httpapi"
	"github.com/Siputtttt/cat/backend/internal/store"
)

func main() {
	time.Local = config.JakartaLocation()

	cfg := config.Load()
	logger := slog.New(slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{
		Level: slog.LevelInfo,
	}))

	ctx := context.Background()
	conn, err := db.OpenMySQL(ctx, cfg.DBDSN)
	if err != nil {
		logger.Error("failed connecting to mysql", "error", err)
		os.Exit(1)
	}
	defer func() { _ = conn.Close() }()

	if err := db.ApplySQLFile(ctx, conn, "migrations/001_init.sql"); err != nil {
		logger.Error("failed applying database migration", "error", err)
		os.Exit(1)
	}
	if err := db.ApplySQLFile(ctx, conn, "migrations/003_traffic_logs.sql"); err != nil {
		logger.Error("failed applying traffic logs migration", "error", err)
		os.Exit(1)
	}
	if err := db.EnsureRolesSchema(ctx, conn); err != nil {
		logger.Error("failed ensuring roles schema", "error", err)
		os.Exit(1)
	}
	if err := db.EnsureQuestionsUserIDSchema(ctx, conn); err != nil {
		logger.Error("failed ensuring questions.user_id schema", "error", err)
		os.Exit(1)
	}
	if err := db.EnsureQuestionsOptionsJSONSchema(ctx, conn); err != nil {
		logger.Error("failed ensuring questions.options json schema", "error", err)
		os.Exit(1)
	}
	if err := db.EnsureQuestionsIsActiveSchema(ctx, conn); err != nil {
		logger.Error("failed ensuring questions.is_active schema", "error", err)
		os.Exit(1)
	}
	if err := db.EnsureQuestionsSoftDeleteSchema(ctx, conn); err != nil {
		logger.Error("failed ensuring questions.deleted_at schema", "error", err)
		os.Exit(1)
	}
	if err := db.EnsureQuestionPackagesSchema(ctx, conn); err != nil {
		logger.Error("failed ensuring question_packages schema", "error", err)
		os.Exit(1)
	}
	if err := db.EnsureActiveTryoutPackageSchema(ctx, conn); err != nil {
		logger.Error("failed ensuring active tryout package schema", "error", err)
		os.Exit(1)
	}
	if err := db.EnsureUserOnboardingSchema(ctx, conn); err != nil {
		logger.Error("failed ensuring user onboarding schema", "error", err)
		os.Exit(1)
	}
	if err := db.EnsureUserGoogleAuthSchema(ctx, conn); err != nil {
		logger.Error("failed ensuring user google auth schema", "error", err)
		os.Exit(1)
	}
	if err := db.EnsurePerformanceIndexesSchema(ctx, conn); err != nil {
		logger.Error("failed ensuring performance indexes schema", "error", err)
		os.Exit(1)
	}

	myStore := store.NewMySQLStore(conn)
	if err := myStore.SeedDefaultSKDConfig(ctx); err != nil {
		logger.Error("failed seeding default skd config", "error", err)
		os.Exit(1)
	}
	seedSampleQuestionsIfEmpty(ctx, myStore, logger)
	ensureBootstrapAdminIfConfigured(ctx, myStore, cfg, logger)

	trafficRecorder := httpapi.NewTrafficRecorder(myStore, logger)
	defer trafficRecorder.Close()

	srv := &http.Server{
		Addr:              ":" + cfg.Port,
		Handler:           httpapi.NewHandlerWithRecorder(cfg, logger, myStore, trafficRecorder),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      15 * time.Second,
		IdleTimeout:       60 * time.Second,
	}

	errCh := make(chan error, 1)
	go func() {
		logger.Info("starting server", "addr", srv.Addr, "env", cfg.Env)
		errCh <- srv.ListenAndServe()
	}()

	stop := make(chan os.Signal, 1)
	signal.Notify(stop, syscall.SIGINT, syscall.SIGTERM)

	select {
	case err := <-errCh:
		if !errors.Is(err, http.ErrServerClosed) {
			logger.Error("server failed", "error", err)
			os.Exit(1)
		}
	case sig := <-stop:
		logger.Info("shutting down server", "signal", sig.String())
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		if err := srv.Shutdown(shutdownCtx); err != nil {
			logger.Error("graceful shutdown failed", "error", err)
			os.Exit(1)
		}
	}
}

func seedSampleQuestionsIfEmpty(ctx context.Context, myStore *store.MySQLStore, logger *slog.Logger) {
	count, err := myStore.CountQuestions(ctx)
	if err != nil {
		logger.Error("failed checking question count", "error", err)
		return
	}
	if count > 0 {
		return
	}

	const samplePath = "data/sample_questions.json"
	raw, err := os.ReadFile(samplePath)
	if err != nil {
		logger.Warn("sample question file not found, skipping auto-seed", "file", samplePath)
		return
	}
	var questions []domain.QuestionInput
	if err := json.Unmarshal(raw, &questions); err != nil {
		logger.Error("failed parsing sample questions", "error", err)
		return
	}
	if err := myStore.SeedQuestions(ctx, questions); err != nil {
		logger.Error("failed auto-seeding sample questions", "error", err)
		return
	}
	logger.Info("auto-seeded sample questions", "count", len(questions))
}

func ensureBootstrapAdminIfConfigured(ctx context.Context, myStore *store.MySQLStore, cfg config.Config, logger *slog.Logger) {
	if cfg.AdminEmail == "" || cfg.AdminPassword == "" {
		return
	}
	if len(cfg.AdminPassword) < 8 || len(cfg.AdminPassword) > 72 {
		logger.Warn("skipping admin bootstrap: ADMIN_PASSWORD must be 8-72 characters")
		return
	}
	hash, err := auth.HashPassword(cfg.AdminPassword)
	if err != nil {
		logger.Error("failed hashing bootstrap admin password", "error", err)
		return
	}
	role := cfg.AdminRole
	if role != auth.RoleSuperAdmin {
		if role != "" {
			logger.Warn("ADMIN_ROLE only supports superadmin; defaulting to superadmin", "configured", role)
		}
		role = auth.RoleSuperAdmin
	}
	if err := myStore.EnsurePrivilegedUser(ctx, cfg.AdminName, cfg.AdminEmail, hash, role); err != nil {
		logger.Error("failed ensuring bootstrap admin user", "error", err)
		return
	}
	logger.Info("bootstrap privileged user ready", "email", cfg.AdminEmail, "role", role)
}
