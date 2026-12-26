package httpapi

import (
	"log/slog"
	"net/http"

	"github.com/Siputtttt/cat/backend/internal/config"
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

// SKDConfig represents the active exam configuration (kept configurable for policy updates).
type SKDConfig struct {
	Formation       string          `json:"formation"`
	DurationMinutes int             `json:"duration_minutes"`
	TotalQuestions  int             `json:"total_questions"`
	TotalMaxScore   int             `json:"total_max_score"`
	Subtests        []SubtestConfig `json:"subtests"`
}

func defaultSKDConfig() SKDConfig {
	return SKDConfig{
		Formation:       "Umum",
		DurationMinutes: 100,
		TotalQuestions:  110,
		TotalMaxScore:   550,
		Subtests: []SubtestConfig{
			{
				Code:          "TWK",
				Name:          "Tes Wawasan Kebangsaan",
				QuestionCount: 30,
				MaxScore:      150,
				PassingGrade:  65,
				ScoringRule:   "Benar +5, Salah/Kosong 0",
			},
			{
				Code:          "TIU",
				Name:          "Tes Intelegensia Umum",
				QuestionCount: 35,
				MaxScore:      175,
				PassingGrade:  80,
				ScoringRule:   "Benar +5, Salah/Kosong 0",
			},
			{
				Code:          "TKP",
				Name:          "Tes Karakteristik Pribadi",
				QuestionCount: 45,
				MaxScore:      225,
				PassingGrade:  166,
				ScoringRule:   "Skala 1–5, Kosong 0",
			},
		},
	}
}

// NewHandler wires routes and middleware into a single http.Handler.
func NewHandler(cfg config.Config, logger *slog.Logger) http.Handler {
	mux := http.NewServeMux()

	mux.HandleFunc("GET /api/health", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, http.StatusOK, map[string]string{
			"status":  "ok",
			"service": "tes-casn-api",
		})
	})

	mux.HandleFunc("GET /api/skd-config", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, http.StatusOK, defaultSKDConfig())
	})

	var handler http.Handler = mux
	handler = withCORS(cfg.AllowedOrigins, handler)
	handler = withSecurityHeaders(handler)
	handler = withRequestLog(logger, handler)
	handler = withRecover(logger, handler)
	return handler
}
