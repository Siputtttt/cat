package domain

import (
	"testing"
	"time"
)

func TestComputeScoreAndPassingGrade(t *testing.T) {
	pg := PassingGrades{TWK: 65, TIU: 80, TKP: 166}

	passing := ComputeScore([]AnsweredItem{
		{Category: CategoryTWK, SelectedScore: 65},
		{Category: CategoryTIU, SelectedScore: 80},
		{Category: CategoryTKP, SelectedScore: 166},
	}, pg, true)
	if passing.TotalScore != 311 || !passing.Passed {
		t.Fatalf("expected total 311 and Passed=true, got %+v", passing)
	}

	failOne := ComputeScore([]AnsweredItem{
		{Category: CategoryTWK, SelectedScore: 150},
		{Category: CategoryTIU, SelectedScore: 75},
		{Category: CategoryTKP, SelectedScore: 225},
	}, pg, true)
	if failOne.TotalScore != 450 || failOne.Passed {
		t.Fatalf("expected fail when TIU < PG even if total is high, got %+v", failOne)
	}

	practice := ComputeScore([]AnsweredItem{
		{Category: CategoryTIU, SelectedScore: 20},
	}, pg, false)
	if practice.Passed || practice.TotalScore != 20 {
		t.Fatalf("unexpected practice score: %+v", practice)
	}
}

func TestRemainingSeconds(t *testing.T) {
	now := time.Date(2026, 12, 26, 10, 0, 0, 0, time.UTC)
	if got := RemainingSeconds(now.Add(10*time.Second), now); got != 10 {
		t.Fatalf("expected 10, got %d", got)
	}
	if got := RemainingSeconds(now.Add(-5*time.Second), now); got != 0 {
		t.Fatalf("expected 0 when expired, got %d", got)
	}
}

func TestValidateQuestion(t *testing.T) {
	validTWK := QuestionInput{
		ID:          "twk-t1",
		Category:    CategoryTWK,
		Topic:       "Pancasila",
		Difficulty:  "easy",
		Prompt:      "Contoh?",
		Explanation: "Penjelasan",
		Options: []OptionInput{
			{Key: "A", Text: "a", Score: 5},
			{Key: "B", Text: "b", Score: 0},
			{Key: "C", Text: "c", Score: 0},
			{Key: "D", Text: "d", Score: 0},
			{Key: "E", Text: "e", Score: 0},
		},
	}
	if err := ValidateQuestion(validTWK); err != nil {
		t.Fatalf("expected valid TWK, got error: %v", err)
	}

	badTKP := validTWK
	badTKP.ID = "tkp-bad"
	badTKP.Category = CategoryTKP
	if err := ValidateQuestion(badTKP); err == nil {
		t.Fatalf("expected error for invalid TKP score distribution")
	}

	unsafeImg := "javascript:alert(1)"
	badImg := validTWK
	badImg.ID = "twk-img"
	badImg.ImageURL = &unsafeImg
	if err := ValidateQuestion(badImg); err == nil {
		t.Fatalf("expected error for unsafe image_url")
	}
}
