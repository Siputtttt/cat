package main

import (
	"context"
	"encoding/json"
	"flag"
	"log/slog"
	"os"

	"github.com/Siputtttt/cat/backend/internal/config"
	"github.com/Siputtttt/cat/backend/internal/db"
	"github.com/Siputtttt/cat/backend/internal/domain"
	"github.com/Siputtttt/cat/backend/internal/store"
)

func main() {
	filePath := flag.String("file", "data/sample_questions.json", "Path to validated CPNS question bank JSON")
	flag.Parse()

	logger := slog.New(slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelInfo}))
	cfg := config.Load()

	raw, err := os.ReadFile(*filePath)
	if err != nil {
		logger.Error("failed reading question file", "file", *filePath, "error", err)
		os.Exit(1)
	}

	var questions []domain.QuestionInput
	if err := json.Unmarshal(raw, &questions); err != nil {
		logger.Error("invalid json format", "error", err)
		os.Exit(1)
	}

	ctx := context.Background()
	conn, err := db.OpenMySQL(ctx, cfg.DBDSN)
	if err != nil {
		logger.Error("failed connecting to mysql", "error", err)
		os.Exit(1)
	}
	defer func() { _ = conn.Close() }()

	if err := db.ApplySQLFile(ctx, conn, "migrations/001_init.sql"); err != nil {
		logger.Error("failed applying migration", "error", err)
		os.Exit(1)
	}

	myStore := store.NewMySQLStore(conn)
	if err := myStore.SeedDefaultSKDConfig(ctx); err != nil {
		logger.Error("failed seeding skd config", "error", err)
		os.Exit(1)
	}
	if err := myStore.SeedQuestions(ctx, questions); err != nil {
		logger.Error("failed seeding questions", "error", err)
		os.Exit(1)
	}

	logger.Info("seed complete", "questions_seeded", len(questions), "file", *filePath)
}
