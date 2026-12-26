package store

import (
	"errors"
	"time"

	"github.com/Siputtttt/cat/backend/internal/domain"
)

var (
	ErrNotFound     = errors.New("not found")
	ErrDuplicate    = errors.New("duplicate record")
	ErrForbidden    = errors.New("forbidden")
	ErrExpired      = errors.New("session expired")
	ErrNotActive    = errors.New("session is not active")
	ErrNoQuestions  = errors.New("no questions available")
	ErrInvalidInput = errors.New("invalid input")
)

// SubtestConfig defines configurable question counts and passing grades per SKD subtest.
type SubtestConfig struct {
	Code          string `json:"code"`
	Name          string `json:"name"`
	QuestionCount int    `json:"question_count"`
	MaxScore      int    `json:"max_score"`
	PassingGrade  int    `json:"passing_grade"`
	ScoringRule   string `json:"scoring_rule"`
}

// SKDConfig represents the active exam configuration stored in MySQL.
type SKDConfig struct {
	Code            string          `json:"code"`
	Formation       string          `json:"formation"`
	DurationMinutes int             `json:"duration_minutes"`
	TotalQuestions  int             `json:"total_questions"`
	TotalMaxScore   int             `json:"total_max_score"`
	Subtests        []SubtestConfig `json:"subtests"`
}

// UserRow stores database user record including password hash (internal only).
type UserRow struct {
	ID           string
	Name         string
	Email        string
	PasswordHash string
	CreatedAt    time.Time
}

// CreateSessionParams describes a new exam/practice session request.
type CreateSessionParams struct {
	UserID          string
	Mode            string
	CategoryFilter  string
	QuestionCount   int
	DurationMinutes int
}

// SessionSummary represents a lightweight session entry for lists and headers.
type SessionSummary struct {
	ID              string               `json:"id"`
	Mode            string               `json:"mode"`
	CategoryFilter  *string              `json:"category_filter"`
	Title           string               `json:"title"`
	Status          string               `json:"status"`
	TotalQuestions  int                  `json:"total_questions"`
	DurationMinutes int                  `json:"duration_minutes"`
	StartedAt       time.Time            `json:"started_at"`
	ExpiresAt       time.Time            `json:"expires_at"`
	FinishedAt      *time.Time           `json:"finished_at"`
	TWKScore        int                  `json:"twk_score"`
	TIUScore        int                  `json:"tiu_score"`
	TKPScore        int                  `json:"tkp_score"`
	TotalScore      int                  `json:"total_score"`
	Passed          bool                 `json:"passed"`
	PassingGrades   domain.PassingGrades `json:"passing_grades"`
}

// QuestionOptionDTO omits Score while session is active to prevent leaking answer keys.
type QuestionOptionDTO struct {
	Key   string `json:"key"`
	Text  string `json:"text"`
	Score *int   `json:"score,omitempty"`
}

// SessionQuestionDTO represents one question inside an active or finished session.
type SessionQuestionDTO struct {
	Position    int                 `json:"position"`
	ID          string              `json:"id"`
	Category    string              `json:"category"`
	Topic       string              `json:"topic"`
	Prompt      string              `json:"prompt"`
	ImageURL    *string             `json:"image_url"`
	Options     []QuestionOptionDTO `json:"options"`
	SelectedKey *string             `json:"selected_key"`
	IsFlagged   bool                `json:"is_flagged"`
	// Only populated when session status is "finished"
	CorrectKey  *string `json:"correct_key,omitempty"`
	EarnedScore *int    `json:"earned_score,omitempty"`
	Explanation *string `json:"explanation,omitempty"`
}

// SessionDetail is returned by GET /api/sessions/{id}.
type SessionDetail struct {
	Session          SessionSummary       `json:"session"`
	ServerNow        time.Time            `json:"server_now"`
	RemainingSeconds int                  `json:"remaining_seconds"`
	Questions        []SessionQuestionDTO `json:"questions"`
}

// LeaderboardEntry exposes only privacy-safe ranking fields (never email).
type LeaderboardEntry struct {
	Rank            int       `json:"rank"`
	UserID          string    `json:"user_id"`
	UserName        string    `json:"user_name"`
	TWKScore        int       `json:"twk_score"`
	TIUScore        int       `json:"tiu_score"`
	TKPScore        int       `json:"tkp_score"`
	TotalScore      int       `json:"total_score"`
	TotalQuestions  int       `json:"total_questions"`
	Passed          bool      `json:"passed"`
	DurationSeconds int       `json:"duration_seconds"`
	FinishedAt      time.Time `json:"finished_at"`
	IsMe            bool      `json:"is_me"`
}

// LeaderboardResponse wraps ranked entries plus optional current-user best result.
type LeaderboardResponse struct {
	Mode    string             `json:"mode"`
	Entries []LeaderboardEntry `json:"entries"`
	MyBest  *LeaderboardEntry  `json:"my_best"`
}
