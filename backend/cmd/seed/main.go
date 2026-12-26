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
	ownerRole := flag.String("owner-role", "", "Optional role code (e.g. superadmin, admin) to assign as user_id for imported questions")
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

	if *ownerRole != "" {
		var ownerID string
		err := conn.QueryRowContext(ctx, `
			SELECT u.id
			FROM users u
			JOIN roles r ON r.id = u.role_id
			WHERE r.code = ?
			ORDER BY u.created_at ASC
			LIMIT 1
		`, *ownerRole).Scan(&ownerID)
		if err != nil {
			logger.Error("failed resolving owner user by role", "role", *ownerRole, "error", err)
			os.Exit(1)
		}
		for i := range questions {
			if questions[i].UserID == nil || *questions[i].UserID == "" {
				uid := ownerID
				questions[i].UserID = &uid
			}
		}
		logger.Info("assigning imported questions to owner", "role", *ownerRole, "user_id", ownerID)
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
