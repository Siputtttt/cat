package domain

import (
	"fmt"
	"sort"
	"strings"
	"time"
)

const (
	CategoryTWK = "TWK"
	CategoryTIU = "TIU"
	CategoryTKP = "TKP"

	ModeTryoutSKD = "tryout_skd"
	ModePractice  = "practice"

	StatusActive   = "active"
	StatusFinished = "finished"

	// Question moderation/review statuses stored in questions.is_active.
	QuestionStatusPending  = 0 // Menunggu Cek Superadmin
	QuestionStatusActive   = 1 // Aktif (sudah disetujui & tampil di ujian)
	QuestionStatusRevision = 2 // Perlu Revisi (ditolak / diminta edit kembali)

	SubmitGraceWindow = 5 * time.Second
)

// IsValidQuestionStatus checks whether status is one of the allowed question review states (0, 1, 2).
func IsValidQuestionStatus(status int) bool {
	return status == QuestionStatusPending || status == QuestionStatusActive || status == QuestionStatusRevision
}

// QuestionInput is used when validating and importing question bank JSON files.
type QuestionInput struct {
	ID          string        `json:"id"`
	UserID      *string       `json:"user_id,omitempty"`
	Category    string        `json:"category"`
	Topic       string        `json:"topic"`
	Difficulty  string        `json:"difficulty"`
	Prompt      string        `json:"prompt"`
	ImageURL    *string       `json:"image_url"`
	Options     []OptionInput `json:"options"`
	Explanation string        `json:"explanation"`
}

// OptionInput represents a single multiple-choice option in a question JSON file.
type OptionInput struct {
	Key   string `json:"key"`
	Text  string `json:"text"`
	Score int    `json:"score"`
}

// AnsweredItem pairs a question's category and the selected option's score.
type AnsweredItem struct {
	Category      string
	SelectedScore int
}

// ScoreBreakdown stores calculated SKD scores and pass/fail result.
type ScoreBreakdown struct {
	TWKScore   int  `json:"twk_score"`
	TIUScore   int  `json:"tiu_score"`
	TKPScore   int  `json:"tkp_score"`
	TotalScore int  `json:"total_score"`
	Passed     bool `json:"passed"`
}

// PassingGrades holds configurable passing thresholds for one session.
type PassingGrades struct {
	TWK int `json:"twk"`
	TIU int `json:"tiu"`
	TKP int `json:"tkp"`
}

// ComputeScore calculates TWK, TIU, TKP, total score, and passing status server-side.
func ComputeScore(items []AnsweredItem, pg PassingGrades, checkPass bool) ScoreBreakdown {
	var out ScoreBreakdown
	for _, item := range items {
		switch item.Category {
		case CategoryTWK:
			out.TWKScore += item.SelectedScore
		case CategoryTIU:
			out.TIUScore += item.SelectedScore
		case CategoryTKP:
			out.TKPScore += item.SelectedScore
		}
	}
	out.TotalScore = out.TWKScore + out.TIUScore + out.TKPScore
	if checkPass {
		out.Passed = out.TWKScore >= pg.TWK && out.TIUScore >= pg.TIU && out.TKPScore >= pg.TKP
	}
	return out
}

// RemainingSeconds computes remaining exam seconds from the server-owned deadline.
func RemainingSeconds(expiresAt, now time.Time) int {
	diff := expiresAt.Sub(now)
	if diff <= 0 {
		return 0
	}
	secs := int(diff.Seconds())
	if diff%time.Second != 0 {
		secs++
	}
	return secs
}

// IsValidOptionKey checks whether key is one of A-E.
func IsValidOptionKey(key string) bool {
	switch key {
	case "A", "B", "C", "D", "E":
		return true
	default:
		return false
	}
}

// IsValidCategory checks whether category is TWK, TIU, or TKP.
func IsValidCategory(category string) bool {
	switch category {
	case CategoryTWK, CategoryTIU, CategoryTKP:
		return true
	default:
		return false
	}
}

// ValidateQuestion checks schema and scoring invariants before seeding into MySQL.
func ValidateQuestion(q QuestionInput) error {
	if strings.TrimSpace(q.ID) == "" {
		return fmt.Errorf("id wajib diisi")
	}
	if !IsValidCategory(q.Category) {
		return fmt.Errorf("%s: kategori tidak valid %q", q.ID, q.Category)
	}
	if strings.TrimSpace(q.Topic) == "" || strings.TrimSpace(q.Prompt) == "" || strings.TrimSpace(q.Explanation) == "" {
		return fmt.Errorf("%s: topic, prompt, dan explanation wajib diisi", q.ID)
	}
	if q.Difficulty == "" {
		q.Difficulty = "medium"
	}
	switch q.Difficulty {
	case "easy", "medium", "hard":
	default:
		return fmt.Errorf("%s: difficulty tidak valid %q", q.ID, q.Difficulty)
	}
	if q.ImageURL != nil && *q.ImageURL != "" {
		url := *q.ImageURL
		if !strings.HasPrefix(url, "/") && !strings.HasPrefix(url, "https://") && !strings.HasPrefix(url, "http://") {
			return fmt.Errorf("%s: image_url tidak aman", q.ID)
		}
	}
	if len(q.Options) != 5 {
		return fmt.Errorf("%s: harus memiliki tepat 5 opsi", q.ID)
	}

	seen := make(map[string]bool, 5)
	scores := make([]int, 0, 5)
	for _, opt := range q.Options {
		if !IsValidOptionKey(opt.Key) || seen[opt.Key] {
			return fmt.Errorf("%s: kunci opsi harus unik A-E", q.ID)
		}
		if strings.TrimSpace(opt.Text) == "" {
			return fmt.Errorf("%s: teks opsi %s tidak boleh kosong", q.ID, opt.Key)
		}
		seen[opt.Key] = true
		scores = append(scores, opt.Score)
	}

	sort.Ints(scores)
	if q.Category == CategoryTKP {
		expected := []int{1, 2, 3, 4, 5}
		for i := range expected {
			if scores[i] != expected[i] {
				return fmt.Errorf("%s: skor TKP harus [1,2,3,4,5], dapat %v", q.ID, scores)
			}
		}
	} else {
		expected := []int{0, 0, 0, 0, 5}
		for i := range expected {
			if scores[i] != expected[i] {
				return fmt.Errorf("%s: skor %s harus [0,0,0,0,5], dapat %v", q.ID, q.Category, scores)
			}
		}
	}
	return nil
}
