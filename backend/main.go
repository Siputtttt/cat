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

	"github.com/Siputtttt/cat/backend/internal/config"
	"github.com/Siputtttt/cat/backend/internal/db"
	"github.com/Siputtttt/cat/backend/internal/domain"
	"github.com/Siputtttt/cat/backend/internal/httpapi"
	"github.com/Siputtttt/cat/backend/internal/store"
)

func main() {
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

	myStore := store.NewMySQLStore(conn)
	if err := myStore.SeedDefaultSKDConfig(ctx); err != nil {
		logger.Error("failed seeding default skd config", "error", err)
		os.Exit(1)
	}
	seedSampleQuestionsIfEmpty(ctx, myStore, logger)

	srv := &http.Server{
		Addr:              ":" + cfg.Port,
		Handler:           httpapi.NewHandler(cfg, logger, myStore),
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
