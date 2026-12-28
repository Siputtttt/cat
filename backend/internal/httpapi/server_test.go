package httpapi

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"log/slog"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/Siputtttt/cat/backend/internal/auth"
	"github.com/Siputtttt/cat/backend/internal/config"
	"github.com/Siputtttt/cat/backend/internal/domain"
	"github.com/Siputtttt/cat/backend/internal/store"
)

type fakeStore struct {
	pingErr       error
	usersByEmail  map[string]store.UserRow
	sessionsByTok map[string]auth.User
	activeDetail  store.SessionDetail
	saveErr       error
	lastBatch     []store.AnswerBatchItem
	leaderboard      store.LeaderboardResponse
	lastLBPkg        string
	lastLBCategory   string
	lastAdminRng     string
	lastCreateParams store.CreateSessionParams
	questions        map[string]store.AdminQuestionEntry
	packages      map[string]store.QuestionPackageEntry
	skdConfig     store.SKDConfig
}

func newFakeStore() *fakeStore {
	return &fakeStore{
		usersByEmail:  make(map[string]store.UserRow),
		sessionsByTok: make(map[string]auth.User),
		questions:     make(map[string]store.AdminQuestionEntry),
		packages:      make(map[string]store.QuestionPackageEntry),
		skdConfig: store.SKDConfig{
			Code:            "umum",
			Formation:       "Umum",
			DurationMinutes: 100,
			TotalQuestions:  110,
			TotalMaxScore:   550,
			Subtests: []store.SubtestConfig{
				{Code: "TWK", Name: "Tes Wawasan Kebangsaan", QuestionCount: 30, MaxScore: 150, PassingGrade: 65, ScoringRule: "Benar +5, Salah/Kosong 0"},
				{Code: "TIU", Name: "Tes Intelegensia Umum", QuestionCount: 35, MaxScore: 175, PassingGrade: 80, ScoringRule: "Benar +5, Salah/Kosong 0"},
				{Code: "TKP", Name: "Tes Karakteristik Pribadi", QuestionCount: 45, MaxScore: 225, PassingGrade: 166, ScoringRule: "Skala 1–5, Kosong 0"},
			},
		},
		activeDetail: store.SessionDetail{
			Session: store.SessionSummary{
				ID:             "sess-1",
				Mode:           domain.ModeTryoutSKD,
				Status:         domain.StatusActive,
				TotalQuestions: 1,
			},
			ServerNow:        time.Now().UTC(),
			RemainingSeconds: 600,
			Questions: []store.SessionQuestionDTO{
				{
					Position: 1,
					ID:       "twk-001",
					Category: "TWK",
					Prompt:   "Contoh soal?",
					Options: []store.QuestionOptionDTO{
						{Key: "A", Text: "Opsi A"},
						{Key: "B", Text: "Opsi B"},
					},
				},
			},
		},
		leaderboard: store.LeaderboardResponse{
			Mode: domain.ModeTryoutSKD,
			Entries: []store.LeaderboardEntry{
				{Rank: 1, UserID: "u-1", UserName: "Budi", TWKScore: 100, TIUScore: 120, TKPScore: 190, TotalScore: 410, Passed: true},
			},
		},
	}
}

func (f *fakeStore) Ping(context.Context) error { return f.pingErr }

func (f *fakeStore) GetSKDConfig(context.Context, string) (store.SKDConfig, error) {
	return f.skdConfig, nil
}

func (f *fakeStore) UpdateSKDConfig(_ context.Context, code string, in store.SKDConfigUpdate) (store.SKDConfig, error) {
	if code == "" {
		code = "umum"
	}
	var activeID, activeTitle *string
	if in.ActivePackageID != nil && *in.ActivePackageID != "" {
		pkg, ok := f.packages[*in.ActivePackageID]
		if !ok || pkg.IsActive != domain.QuestionStatusActive {
			return store.SKDConfig{}, store.ErrInvalidInput
		}
		id := pkg.ID
		title := pkg.Title
		activeID = &id
		activeTitle = &title
	}
	now := config.Now()
	f.skdConfig = store.SKDConfig{
		Code:               code,
		Formation:          in.Formation,
		DurationMinutes:    in.DurationMinutes,
		TotalQuestions:     in.TWKCount + in.TIUCount + in.TKPCount,
		TotalMaxScore:      (in.TWKCount + in.TIUCount + in.TKPCount) * 5,
		ActivePackageID:    activeID,
		ActivePackageTitle: activeTitle,
		UpdatedAt:          &now,
		Subtests: []store.SubtestConfig{
			{Code: "TWK", Name: "Tes Wawasan Kebangsaan", QuestionCount: in.TWKCount, MaxScore: in.TWKCount * 5, PassingGrade: in.TWKPG, ScoringRule: "Benar +5, Salah/Kosong 0"},
			{Code: "TIU", Name: "Tes Intelegensia Umum", QuestionCount: in.TIUCount, MaxScore: in.TIUCount * 5, PassingGrade: in.TIUPG, ScoringRule: "Benar +5, Salah/Kosong 0"},
			{Code: "TKP", Name: "Tes Karakteristik Pribadi", QuestionCount: in.TKPCount, MaxScore: in.TKPCount * 5, PassingGrade: in.TKPPG, ScoringRule: "Skala 1–5, Kosong 0"},
		},
	}
	return f.skdConfig, nil
}

func (f *fakeStore) CreateUser(_ context.Context, name, email, hash string) (auth.User, error) {
	if _, exists := f.usersByEmail[email]; exists {
		return auth.User{}, store.ErrDuplicate
	}
	u := store.UserRow{ID: "u-1", Name: name, Email: email, RoleID: auth.RoleIDUser, Role: auth.RoleUser, PasswordHash: hash, CreatedAt: config.Now()}
	f.usersByEmail[email] = u
	return auth.User{ID: u.ID, Name: u.Name, Email: u.Email, RoleID: u.RoleID, Role: u.Role, CreatedAt: u.CreatedAt}, nil
}

func (f *fakeStore) GetUserByEmail(_ context.Context, email string) (store.UserRow, error) {
	u, ok := f.usersByEmail[email]
	if !ok {
		return store.UserRow{}, store.ErrNotFound
	}
	return u, nil
}

func (f *fakeStore) FindOrCreateGoogleUser(_ context.Context, googleID, name, email, avatarURL string) (auth.User, bool, error) {
	var avatarPtr *string
	if strings.HasPrefix(strings.TrimSpace(avatarURL), "https://") {
		a := strings.TrimSpace(avatarURL)
		avatarPtr = &a
	}
	for _, u := range f.usersByEmail {
		if u.GoogleID != "" && u.GoogleID == googleID {
			if avatarPtr != nil {
				u.AvatarURL = avatarPtr
				f.usersByEmail[u.Email] = u
			}
			return auth.User{
				ID:                    u.ID,
				Name:                  u.Name,
				Email:                 u.Email,
				AvatarURL:             u.AvatarURL,
				RoleID:                u.RoleID,
				Role:                  u.Role,
				OnboardingCompletedAt: u.OnboardingCompletedAt,
				CreatedAt:             u.CreatedAt,
			}, false, nil
		}
	}
	if u, ok := f.usersByEmail[email]; ok {
		if u.GoogleID != "" && u.GoogleID != googleID {
			return auth.User{}, false, store.ErrConflict
		}
		u.GoogleID = googleID
		if avatarPtr != nil {
			u.AvatarURL = avatarPtr
		}
		f.usersByEmail[email] = u
		return auth.User{
			ID:                    u.ID,
			Name:                  u.Name,
			Email:                 u.Email,
			AvatarURL:             u.AvatarURL,
			RoleID:                u.RoleID,
			Role:                  u.Role,
			OnboardingCompletedAt: u.OnboardingCompletedAt,
			CreatedAt:             u.CreatedAt,
		}, false, nil
	}
	u := store.UserRow{
		ID:        "u-google-" + strconv.Itoa(len(f.usersByEmail)+1),
		Name:      name,
		Email:     email,
		GoogleID:  googleID,
		AvatarURL: avatarPtr,
		RoleID:    auth.RoleIDUser,
		Role:      auth.RoleUser,
		CreatedAt: config.Now(),
	}
	f.usersByEmail[email] = u
	return auth.User{
		ID:        u.ID,
		Name:      u.Name,
		Email:     u.Email,
		AvatarURL: u.AvatarURL,
		RoleID:    u.RoleID,
		Role:      u.Role,
		CreatedAt: u.CreatedAt,
	}, true, nil
}

func (f *fakeStore) CreateAuthSession(_ context.Context, tokenHash, userID string, _ time.Time) error {
	for _, u := range f.usersByEmail {
		if u.ID == userID {
			f.sessionsByTok[tokenHash] = auth.User{
				ID:                    u.ID,
				Name:                  u.Name,
				Email:                 u.Email,
				RoleID:                u.RoleID,
				Role:                  u.Role,
				OnboardingCompletedAt: u.OnboardingCompletedAt,
				CreatedAt:             u.CreatedAt,
			}
			return nil
		}
	}
	f.sessionsByTok[tokenHash] = auth.User{ID: userID, Name: "Test", RoleID: auth.RoleIDUser, Role: auth.RoleUser}
	return nil
}

func (f *fakeStore) GetUserBySessionTokenHash(_ context.Context, tokenHash string) (auth.User, error) {
	u, ok := f.sessionsByTok[tokenHash]
	if !ok {
		return auth.User{}, store.ErrNotFound
	}
	return u, nil
}

func (f *fakeStore) DeleteAuthSession(_ context.Context, tokenHash string) error {
	delete(f.sessionsByTok, tokenHash)
	return nil
}

func (f *fakeStore) CompleteUserOnboarding(_ context.Context, userID string) (time.Time, error) {
	now := config.Now()
	var completed time.Time
	found := false
	for email, u := range f.usersByEmail {
		if u.ID == userID {
			if u.OnboardingCompletedAt == nil {
				t := now
				u.OnboardingCompletedAt = &t
				f.usersByEmail[email] = u
			}
			completed = *u.OnboardingCompletedAt
			found = true
		}
	}
	for tok, u := range f.sessionsByTok {
		if u.ID == userID {
			if !found {
				if u.OnboardingCompletedAt == nil {
					t := now
					u.OnboardingCompletedAt = &t
				}
				completed = *u.OnboardingCompletedAt
				found = true
			} else {
				t := completed
				u.OnboardingCompletedAt = &t
			}
			f.sessionsByTok[tok] = u
		}
	}
	if !found {
		return time.Time{}, store.ErrNotFound
	}
	return completed, nil
}

func (f *fakeStore) CreateExamSession(_ context.Context, p store.CreateSessionParams) (store.SessionSummary, error) {
	f.lastCreateParams = p
	if p.Mode == domain.ModePractice && strings.TrimSpace(p.PackageID) != "" {
		return store.SessionSummary{}, store.ErrInvalidInput
	}
	if p.Mode == domain.ModeTryoutSKD && strings.TrimSpace(p.PackageID) != "" {
		pkg, ok := f.packages[p.PackageID]
		if !ok || pkg.IsActive != domain.QuestionStatusActive {
			return store.SessionSummary{}, store.ErrNotFound
		}
		s := f.activeDetail.Session
		id := pkg.ID
		s.PackageID = &id
		s.Title = "Tryout SKD: " + pkg.Title
		s.DurationMinutes = pkg.DurationMinutes
		return s, nil
	}
	return f.activeDetail.Session, nil
}

func (f *fakeStore) ListApprovedPackages(context.Context) ([]store.PublicQuestionPackageEntry, error) {
	out := make([]store.PublicQuestionPackageEntry, 0)
	for _, pkg := range f.packages {
		if pkg.IsActive != domain.QuestionStatusActive {
			continue
		}
		creator := "Sistem"
		if pkg.CreatorName != nil && strings.TrimSpace(*pkg.CreatorName) != "" {
			creator = strings.TrimSpace(*pkg.CreatorName)
		}
		out = append(out, store.PublicQuestionPackageEntry{
			ID:              pkg.ID,
			Title:           pkg.Title,
			Description:     pkg.Description,
			DurationMinutes: pkg.DurationMinutes,
			TWKCount:        pkg.TWKCount,
			TIUCount:        pkg.TIUCount,
			TKPCount:        pkg.TKPCount,
			TotalQuestions:  pkg.TotalQuestions,
			CreatorName:     creator,
			IsActiveTryout:  f.skdConfig.ActivePackageID != nil && *f.skdConfig.ActivePackageID == pkg.ID,
			CreatedAt:       pkg.CreatedAt,
		})
	}
	return out, nil
}

func (f *fakeStore) ListUserSessions(context.Context, string, int) ([]store.SessionSummary, error) {
	return []store.SessionSummary{f.activeDetail.Session}, nil
}

func (f *fakeStore) GetSessionDetail(context.Context, string, string) (store.SessionDetail, error) {
	return f.activeDetail, nil
}

func (f *fakeStore) SaveAnswer(context.Context, string, string, string, *string, bool) error {
	return f.saveErr
}

func (f *fakeStore) SaveAnswersBatch(_ context.Context, _ string, _ string, items []store.AnswerBatchItem) error {
	if f.saveErr != nil {
		return f.saveErr
	}
	f.lastBatch = append([]store.AnswerBatchItem(nil), items...)
	return nil
}

func (f *fakeStore) SubmitSession(context.Context, string, string) (store.SessionSummary, error) {
	s := f.activeDetail.Session
	s.Status = domain.StatusFinished
	s.TotalScore = 350
	return s, nil
}

func (f *fakeStore) GetLeaderboard(_ context.Context, _ string, packageFilter, categoryFilter string, _ int, _ string) (store.LeaderboardResponse, error) {
	f.lastLBPkg = packageFilter
	f.lastLBCategory = categoryFilter
	return f.leaderboard, nil
}

func (f *fakeStore) GetAdminOverview(_ context.Context, rangeKey string) (store.AdminOverview, error) {
	f.lastAdminRng = rangeKey
	return store.AdminOverview{
		TotalUsers:       10,
		SuperAdminCount:  1,
		RegularUserCount: 9,
		TotalQuestions:   110,
		ActiveSessions:   2,
		FinishedSessions: 14,
		Range:            rangeKey,
		GeneratedAt:      time.Now().UTC(),
		TrafficSummary: store.TrafficSummary{
			TotalRequests:       42,
			UniqueIPs:           3,
			ActiveUsers:         2,
			RateLimitedRequests: 4,
			SuspiciousIPCount:   1,
		},
		TrafficSeries: []store.TrafficBucket{},
		TopUsers:      []store.UserTrafficEntry{},
		TopIPs:        []store.IPTrafficEntry{},
		RecentAlerts:  []store.TrafficAlertEntry{},
	}, nil
}

func (f *fakeStore) ListAdminUsers(context.Context) ([]store.AdminUserEntry, error) {
	out := make([]store.AdminUserEntry, 0, len(f.usersByEmail))
	for _, u := range f.usersByEmail {
		out = append(out, store.AdminUserEntry{
			ID:        u.ID,
			Name:      u.Name,
			Email:     u.Email,
			RoleID:    u.RoleID,
			Role:      u.Role,
			CreatedAt: u.CreatedAt,
		})
	}
	return out, nil
}

func (f *fakeStore) CreateAdminUser(_ context.Context, p store.AdminCreateUserParams) (store.AdminUserEntry, error) {
	if _, exists := f.usersByEmail[p.Email]; exists {
		return store.AdminUserEntry{}, store.ErrDuplicate
	}
	roleID, _ := auth.RoleIDByCode(p.Role)
	row := store.UserRow{ID: "u-new", Name: p.Name, Email: p.Email, RoleID: roleID, Role: p.Role, PasswordHash: p.PasswordHash, CreatedAt: config.Now()}
	f.usersByEmail[p.Email] = row
	return store.AdminUserEntry{ID: row.ID, Name: row.Name, Email: row.Email, RoleID: row.RoleID, Role: row.Role, CreatedAt: row.CreatedAt}, nil
}

func (f *fakeStore) UpdateAdminUser(_ context.Context, p store.AdminUpdateUserParams) (store.AdminUserEntry, error) {
	for k, u := range f.usersByEmail {
		if u.ID == p.ID {
			if p.Email != u.Email {
				if _, dup := f.usersByEmail[p.Email]; dup {
					return store.AdminUserEntry{}, store.ErrDuplicate
				}
				delete(f.usersByEmail, k)
			}
			roleID, _ := auth.RoleIDByCode(p.Role)
			u.Name = p.Name
			u.Email = p.Email
			u.RoleID = roleID
			u.Role = p.Role
			if p.PasswordHash != "" {
				u.PasswordHash = p.PasswordHash
			}
			f.usersByEmail[p.Email] = u
			return store.AdminUserEntry{ID: u.ID, Name: u.Name, Email: u.Email, RoleID: u.RoleID, Role: u.Role, CreatedAt: u.CreatedAt}, nil
		}
	}
	return store.AdminUserEntry{}, store.ErrNotFound
}

func (f *fakeStore) DeleteAdminUser(_ context.Context, id string) error {
	for k, u := range f.usersByEmail {
		if u.ID == id {
			delete(f.usersByEmail, k)
			return nil
		}
	}
	return store.ErrNotFound
}

func (f *fakeStore) ListAdminQuestions(_ context.Context, filter store.AdminQuestionFilter, includeCreators bool) (store.AdminQuestionsResponse, error) {
	out := make([]store.AdminQuestionEntry, 0)
	for _, q := range f.questions {
		if filter.UserID != "" {
			if filter.UserID == store.QuestionUserUnassigned {
				if q.UserID != nil {
					continue
				}
			} else if q.UserID == nil || *q.UserID != filter.UserID {
				continue
			}
		}
		if filter.Category != "" && q.Category != filter.Category {
			continue
		}
		if filter.Difficulty != "" && q.Difficulty != filter.Difficulty {
			continue
		}
		if filter.IsActive != nil && q.IsActive != *filter.IsActive {
			continue
		}
		if filter.Search != "" {
			s := strings.ToLower(filter.Search)
			if !strings.Contains(strings.ToLower(q.ID), s) &&
				!strings.Contains(strings.ToLower(q.Topic), s) &&
				!strings.Contains(strings.ToLower(q.Prompt), s) {
				continue
			}
		}
		out = append(out, q)
	}
	active := map[string]int{}
	pending := map[string]int{}
	revision := map[string]int{}
	for _, q := range f.questions {
		switch q.IsActive {
		case domain.QuestionStatusActive:
			active[q.Category]++
		case domain.QuestionStatusRevision:
			revision[q.Category]++
		default:
			pending[q.Category]++
		}
	}
	resp := store.AdminQuestionsResponse{
		Questions: out,
		Total:     len(out),
		Limit:     filter.Limit,
		Offset:    filter.Offset,
		Summary: []store.QuestionCategoryQuota{
			{Category: "TWK", Active: active["TWK"], Pending: pending["TWK"], Revision: revision["TWK"], Inactive: pending["TWK"] + revision["TWK"], Target: 30},
			{Category: "TIU", Active: active["TIU"], Pending: pending["TIU"], Revision: revision["TIU"], Inactive: pending["TIU"] + revision["TIU"], Target: 35},
			{Category: "TKP", Active: active["TKP"], Pending: pending["TKP"], Revision: revision["TKP"], Inactive: pending["TKP"] + revision["TKP"], Target: 45},
		},
	}
	if includeCreators {
		resp.Creators = []store.QuestionCreatorOption{
			{ID: "sa-1", Name: "Super Admin", Role: auth.RoleSuperAdmin},
		}
	}
	return resp, nil
}

func (f *fakeStore) CreateAdminQuestion(_ context.Context, q domain.QuestionInput, status int, reviewNote *string) (store.AdminQuestionEntry, error) {
	if _, exists := f.questions[q.ID]; exists {
		return store.AdminQuestionEntry{}, store.ErrDuplicate
	}
	opts := make([]store.AdminQuestionOption, 0, len(q.Options))
	for _, o := range q.Options {
		opts = append(opts, store.AdminQuestionOption{Key: o.Key, Text: o.Text, Score: o.Score})
	}
	var note *string
	if status == domain.QuestionStatusRevision && reviewNote != nil && strings.TrimSpace(*reviewNote) != "" {
		v := strings.TrimSpace(*reviewNote)
		note = &v
	}
	entry := store.AdminQuestionEntry{
		ID:          q.ID,
		UserID:      q.UserID,
		Category:    q.Category,
		Topic:       q.Topic,
		Difficulty:  q.Difficulty,
		Prompt:      q.Prompt,
		ImageURL:    q.ImageURL,
		Options:     opts,
		Explanation: q.Explanation,
		IsActive:    status,
		ReviewNote:  note,
		CreatedAt:   config.Now(),
	}
	f.questions[q.ID] = entry
	return entry, nil
}

func (f *fakeStore) UpdateAdminQuestion(_ context.Context, q domain.QuestionInput, status *int, reviewNote *string, actorUserID string, isSuperAdmin bool) (store.AdminQuestionEntry, error) {
	existing, exists := f.questions[q.ID]
	if !exists {
		return store.AdminQuestionEntry{}, store.ErrNotFound
	}
	if !isSuperAdmin && (existing.UserID == nil || *existing.UserID != actorUserID) {
		return store.AdminQuestionEntry{}, store.ErrForbidden
	}
	opts := make([]store.AdminQuestionOption, 0, len(q.Options))
	for _, o := range q.Options {
		opts = append(opts, store.AdminQuestionOption{Key: o.Key, Text: o.Text, Score: o.Score})
	}
	existing.Category = q.Category
	existing.Topic = q.Topic
	existing.Difficulty = q.Difficulty
	existing.Prompt = q.Prompt
	existing.ImageURL = q.ImageURL
	existing.Options = opts
	existing.Explanation = q.Explanation
	if !isSuperAdmin {
		existing.IsActive = domain.QuestionStatusPending
		existing.ReviewNote = nil
	} else {
		if status != nil {
			existing.IsActive = *status
		}
		if existing.IsActive == domain.QuestionStatusRevision {
			if reviewNote != nil {
				trimmed := strings.TrimSpace(*reviewNote)
				if trimmed == "" {
					existing.ReviewNote = nil
				} else {
					existing.ReviewNote = &trimmed
				}
			}
		} else {
			existing.ReviewNote = nil
		}
	}
	f.questions[q.ID] = existing
	return existing, nil
}

func (f *fakeStore) SetAdminQuestionStatus(_ context.Context, id string, status int, reviewNote *string, actorUserID string, isSuperAdmin bool) (store.AdminQuestionEntry, error) {
	if _, err := f.BulkSetAdminQuestionsStatus(context.Background(), []string{id}, status, reviewNote, actorUserID, isSuperAdmin); err != nil {
		return store.AdminQuestionEntry{}, err
	}
	return f.questions[id], nil
}

func (f *fakeStore) DeleteAdminQuestion(_ context.Context, id, actorUserID string, isSuperAdmin bool) error {
	_, err := f.BulkSoftDeleteAdminQuestions(context.Background(), []string{id}, actorUserID, isSuperAdmin)
	return err
}

func (f *fakeStore) BulkSetAdminQuestionsStatus(_ context.Context, ids []string, status int, reviewNote *string, actorUserID string, isSuperAdmin bool) (int, error) {
	if !isSuperAdmin && status != domain.QuestionStatusPending {
		return 0, store.ErrForbidden
	}
	for _, id := range ids {
		existing, exists := f.questions[id]
		if !exists {
			return 0, store.ErrNotFound
		}
		if !isSuperAdmin && (existing.UserID == nil || *existing.UserID != actorUserID) {
			return 0, store.ErrForbidden
		}
	}
	var note *string
	if status == domain.QuestionStatusRevision && reviewNote != nil && strings.TrimSpace(*reviewNote) != "" {
		v := strings.TrimSpace(*reviewNote)
		note = &v
	}
	for _, id := range ids {
		q := f.questions[id]
		q.IsActive = status
		q.ReviewNote = note
		f.questions[id] = q
	}
	return len(ids), nil
}

func (f *fakeStore) BulkSoftDeleteAdminQuestions(_ context.Context, ids []string, actorUserID string, isSuperAdmin bool) (int, error) {
	for _, id := range ids {
		existing, exists := f.questions[id]
		if !exists {
			return 0, store.ErrNotFound
		}
		if !isSuperAdmin && (existing.UserID == nil || *existing.UserID != actorUserID) {
			return 0, store.ErrForbidden
		}
	}
	for _, id := range ids {
		delete(f.questions, id)
	}
	return len(ids), nil
}

func (f *fakeStore) ListQuestionPackages(_ context.Context, filter store.QuestionPackageFilter, _ string, isSuperAdmin bool) (store.QuestionPackagesResponse, error) {
	out := make([]store.QuestionPackageEntry, 0)
	for _, p := range f.packages {
		if filter.UserID != "" && (p.UserID == nil || *p.UserID != filter.UserID) {
			continue
		}
		if filter.IsActive != nil && p.IsActive != *filter.IsActive {
			continue
		}
		out = append(out, p)
	}
	resp := store.QuestionPackagesResponse{
		Packages:        out,
		Total:           len(out),
		Limit:           filter.Limit,
		Offset:          filter.Offset,
		DefaultDuration: 100,
		Availability: []store.QuestionCategoryQuota{
			{Category: "TWK", Target: 30},
			{Category: "TIU", Target: 35},
			{Category: "TKP", Target: 45},
		},
	}
	if isSuperAdmin {
		resp.Creators = []store.QuestionCreatorOption{{ID: "sa-1", Name: "Super Admin", Role: auth.RoleSuperAdmin}}
	}
	return resp, nil
}

func (f *fakeStore) ListPackagePoolQuestions(_ context.Context, actorUserID string, isSuperAdmin bool) (store.PackagePoolResponse, error) {
	out := make([]store.PackagePoolQuestion, 0)
	for _, q := range f.questions {
		if q.IsActive != domain.QuestionStatusActive {
			continue
		}
		if !isSuperAdmin && (q.UserID == nil || *q.UserID != actorUserID) {
			continue
		}
		out = append(out, store.PackagePoolQuestion{
			ID:         q.ID,
			Category:   q.Category,
			Topic:      q.Topic,
			Difficulty: q.Difficulty,
			Prompt:     q.Prompt,
		})
	}
	return store.PackagePoolResponse{
		Questions:       out,
		DefaultDuration: 100,
		Targets: []store.QuestionCategoryQuota{
			{Category: "TWK", Target: 30},
			{Category: "TIU", Target: 35},
			{Category: "TKP", Target: 45},
		},
	}, nil
}

func (f *fakeStore) CreateQuestionPackage(_ context.Context, input store.QuestionPackageInput, actorUserID string, isSuperAdmin bool) (store.QuestionPackageEntry, error) {
	counts := map[string]int{}
	for _, qid := range input.QuestionIDs {
		q, ok := f.questions[qid]
		if !ok || q.IsActive != domain.QuestionStatusActive {
			return store.QuestionPackageEntry{}, &store.PackageValidationError{Message: "soal tidak tersedia"}
		}
		if !isSuperAdmin && (q.UserID == nil || *q.UserID != actorUserID) {
			return store.QuestionPackageEntry{}, store.ErrForbidden
		}
		counts[q.Category]++
	}
	if counts["TWK"] != 30 || counts["TIU"] != 35 || counts["TKP"] != 45 {
		return store.QuestionPackageEntry{}, &store.PackageValidationError{Message: "Komposisi paket belum sesuai standar SKD."}
	}
	status := domain.QuestionStatusPending
	if isSuperAdmin {
		status = domain.QuestionStatusActive
		if input.IsActive != nil {
			status = *input.IsActive
		}
	} else if input.IsActive != nil && *input.IsActive != domain.QuestionStatusPending {
		return store.QuestionPackageEntry{}, store.ErrForbidden
	}
	var note *string
	if status == domain.QuestionStatusRevision && input.ReviewNote != nil && strings.TrimSpace(*input.ReviewNote) != "" {
		v := strings.TrimSpace(*input.ReviewNote)
		note = &v
	}
	uid := actorUserID
	entry := store.QuestionPackageEntry{
		ID:              "pkg-new",
		UserID:          &uid,
		Title:           input.Title,
		Description:     input.Description,
		DurationMinutes: input.DurationMinutes,
		QuestionIDs:     input.QuestionIDs,
		TWKCount:        counts["TWK"],
		TIUCount:        counts["TIU"],
		TKPCount:        counts["TKP"],
		TotalQuestions:  110,
		IsActive:        status,
		ReviewNote:      note,
		CreatedAt:       config.Now(),
	}
	f.packages[entry.ID] = entry
	return entry, nil
}

func (f *fakeStore) UpdateQuestionPackage(_ context.Context, id string, input store.QuestionPackageInput, actorUserID string, isSuperAdmin bool) (store.QuestionPackageEntry, error) {
	p, ok := f.packages[id]
	if !ok {
		return store.QuestionPackageEntry{}, store.ErrNotFound
	}
	if !isSuperAdmin && (p.UserID == nil || *p.UserID != actorUserID) {
		return store.QuestionPackageEntry{}, store.ErrForbidden
	}
	if !isSuperAdmin && input.IsActive != nil && *input.IsActive != domain.QuestionStatusPending {
		return store.QuestionPackageEntry{}, store.ErrForbidden
	}
	if f.skdConfig.ActivePackageID != nil && *f.skdConfig.ActivePackageID == id && input.IsActive != nil && *input.IsActive != domain.QuestionStatusActive {
		return store.QuestionPackageEntry{}, store.ErrPackageInUse
	}
	p.Title = input.Title
	p.Description = input.Description
	p.DurationMinutes = input.DurationMinutes
	if !isSuperAdmin {
		p.IsActive = domain.QuestionStatusPending
		p.ReviewNote = nil
	} else {
		if input.IsActive != nil {
			p.IsActive = *input.IsActive
		}
		if p.IsActive == domain.QuestionStatusRevision {
			if input.ReviewNote != nil {
				trimmed := strings.TrimSpace(*input.ReviewNote)
				if trimmed == "" {
					p.ReviewNote = nil
				} else {
					p.ReviewNote = &trimmed
				}
			}
		} else {
			p.ReviewNote = nil
		}
	}
	f.packages[id] = p
	return p, nil
}

func (f *fakeStore) SetQuestionPackageStatus(_ context.Context, id string, status int, reviewNote *string, actorUserID string, isSuperAdmin bool) (store.QuestionPackageEntry, error) {
	if _, err := f.BulkSetQuestionPackagesStatus(context.Background(), []string{id}, status, reviewNote, actorUserID, isSuperAdmin); err != nil {
		return store.QuestionPackageEntry{}, err
	}
	return f.packages[id], nil
}

func (f *fakeStore) BulkSetQuestionPackagesStatus(_ context.Context, ids []string, status int, reviewNote *string, actorUserID string, isSuperAdmin bool) (int, error) {
	if !isSuperAdmin && status != domain.QuestionStatusPending {
		return 0, store.ErrForbidden
	}
	for _, id := range ids {
		p, ok := f.packages[id]
		if !ok {
			return 0, store.ErrNotFound
		}
		if !isSuperAdmin && (p.UserID == nil || *p.UserID != actorUserID) {
			return 0, store.ErrForbidden
		}
		if status != domain.QuestionStatusActive && f.skdConfig.ActivePackageID != nil && *f.skdConfig.ActivePackageID == id {
			return 0, store.ErrPackageInUse
		}
	}
	var note *string
	if status == domain.QuestionStatusRevision && reviewNote != nil && strings.TrimSpace(*reviewNote) != "" {
		v := strings.TrimSpace(*reviewNote)
		note = &v
	}
	for _, id := range ids {
		p := f.packages[id]
		p.IsActive = status
		p.ReviewNote = note
		f.packages[id] = p
	}
	return len(ids), nil
}

func (f *fakeStore) BulkSoftDeleteQuestionPackages(_ context.Context, ids []string, actorUserID string, isSuperAdmin bool) (int, error) {
	for _, id := range ids {
		p, ok := f.packages[id]
		if !ok {
			return 0, store.ErrNotFound
		}
		if !isSuperAdmin && (p.UserID == nil || *p.UserID != actorUserID) {
			return 0, store.ErrForbidden
		}
		if f.skdConfig.ActivePackageID != nil && *f.skdConfig.ActivePackageID == id {
			return 0, store.ErrPackageInUse
		}
	}
	for _, id := range ids {
		delete(f.packages, id)
	}
	return len(ids), nil
}

func newTestHandler(fs *fakeStore) http.Handler {
	cfg := config.Config{
		Env:             "test",
		Port:            "8080",
		AllowedOrigins:  []string{"http://localhost:5173"},
		SessionTTLHours: 24,
	}
	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	return NewHandler(cfg, logger, fs)
}

func TestHealthEndpoint(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "/api/health", nil)
	rec := httptest.NewRecorder()
	newTestHandler(newFakeStore()).ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", rec.Code)
	}
	if rec.Header().Get("X-Content-Type-Options") != "nosniff" {
		t.Fatalf("expected nosniff header")
	}
}

func TestCORSAllowlist(t *testing.T) {
	handler := newTestHandler(newFakeStore())

	okReq := httptest.NewRequest(http.MethodOptions, "/api/health", nil)
	okReq.Header.Set("Origin", "http://localhost:5173")
	okRec := httptest.NewRecorder()
	handler.ServeHTTP(okRec, okReq)
	if okRec.Code != http.StatusNoContent {
		t.Fatalf("expected 204 for allowed origin, got %d", okRec.Code)
	}

	badReq := httptest.NewRequest(http.MethodOptions, "/api/health", nil)
	badReq.Header.Set("Origin", "https://evil.example")
	badRec := httptest.NewRecorder()
	handler.ServeHTTP(badRec, badReq)
	if badRec.Code != http.StatusForbidden {
		t.Fatalf("expected 403 for disallowed origin, got %d", badRec.Code)
	}
}

func TestProtectedEndpointRequiresAuth(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "/api/sessions", nil)
	rec := httptest.NewRecorder()
	newTestHandler(newFakeStore()).ServeHTTP(rec, req)
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401 when unauthenticated, got %d", rec.Code)
	}
	var env APIResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &env); err != nil {
		t.Fatalf("invalid json error envelope: %v", err)
	}
	if env.Success || env.Error == nil || env.Error.Code != ErrCodeUnauthorized || env.Error.Message == "" {
		t.Fatalf("unexpected error envelope: %+v", env)
	}
}

func TestRegisterAndActiveExamNoAnswerLeak(t *testing.T) {
	fs := newFakeStore()
	handler := newTestHandler(fs)

	body := []byte(`{"name":"Siti","email":"siti@example.com","password":"password123"}`)
	regReq := httptest.NewRequest(http.MethodPost, "/api/auth/register", bytes.NewReader(body))
	regReq.Header.Set("Content-Type", "application/json")
	regRec := httptest.NewRecorder()
	handler.ServeHTTP(regRec, regReq)

	if regRec.Code != http.StatusCreated {
		t.Fatalf("expected 201 on register, got %d: %s", regRec.Code, regRec.Body.String())
	}
	if strings.Contains(regRec.Body.String(), "password") {
		t.Fatalf("register response must not leak password field")
	}

	cookies := regRec.Result().Cookies()
	if len(cookies) == 0 {
		t.Fatalf("expected session cookie")
	}

	sessReq := httptest.NewRequest(http.MethodGet, "/api/sessions/sess-1", nil)
	sessReq.AddCookie(cookies[0])
	sessRec := httptest.NewRecorder()
	handler.ServeHTTP(sessRec, sessReq)

	if sessRec.Code != http.StatusOK {
		t.Fatalf("expected 200 on active session, got %d", sessRec.Code)
	}
	raw := sessRec.Body.String()
	for _, forbidden := range []string{`"explanation"`, `"correct_key"`, `"score"`} {
		if strings.Contains(raw, forbidden) {
			t.Fatalf("active exam payload leaked %s: %s", forbidden, raw)
		}
	}
}

func TestLeaderboardPublicAndNoEmailLeak(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "/api/leaderboard?mode=tryout_skd", nil)
	rec := httptest.NewRecorder()
	newTestHandler(newFakeStore()).ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", rec.Code)
	}
	if strings.Contains(rec.Body.String(), "email") {
		t.Fatalf("leaderboard response must not leak email addresses")
	}
	var env struct {
		Success bool                      `json:"success"`
		Message string                    `json:"message"`
		Data    store.LeaderboardResponse `json:"data"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &env); err != nil {
		t.Fatalf("invalid json: %v", err)
	}
	if !env.Success || env.Message == "" {
		t.Fatalf("expected success envelope with message, got: %+v", env)
	}
	if len(env.Data.Entries) != 1 || env.Data.Entries[0].TotalScore != 410 {
		t.Fatalf("unexpected leaderboard payload: %+v", env.Data)
	}
}

func TestLeaderboardPracticeCategoryFilter(t *testing.T) {
	fs := newFakeStore()
	handler := newTestHandler(fs)

	// Valid category filter forwarded (case-insensitive normalized to uppercase).
	req := httptest.NewRequest(http.MethodGet, "/api/leaderboard?mode=practice&category=twk", nil)
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200 for valid category, got %d: %s", rec.Code, rec.Body.String())
	}
	if fs.lastLBCategory != domain.CategoryTWK {
		t.Fatalf("expected category TWK, got %q", fs.lastLBCategory)
	}

	// Invalid category rejected with 400.
	badReq := httptest.NewRequest(http.MethodGet, "/api/leaderboard?mode=practice&category=INVALID", nil)
	badRec := httptest.NewRecorder()
	handler.ServeHTTP(badRec, badReq)
	if badRec.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 for invalid category, got %d: %s", badRec.Code, badRec.Body.String())
	}
}

func TestAdminOverviewRoleAuthorization(t *testing.T) {
	fs := newFakeStore()
	userTokHash := auth.HashToken("user-token")
	superAdminTokHash := auth.HashToken("superadmin-token")
	fs.sessionsByTok[userTokHash] = auth.User{ID: "u-1", Name: "Peserta", Email: "user@example.com", RoleID: auth.RoleIDUser, Role: auth.RoleUser}
	fs.sessionsByTok[superAdminTokHash] = auth.User{ID: "sa-1", Name: "Super Admin", Email: "superadmin@example.com", RoleID: auth.RoleIDSuperAdmin, Role: auth.RoleSuperAdmin}

	handler := newTestHandler(fs)

	// Unauthenticated -> 401
	unauthReq := httptest.NewRequest(http.MethodGet, "/api/admin/overview", nil)
	unauthRec := httptest.NewRecorder()
	handler.ServeHTTP(unauthRec, unauthReq)
	if unauthRec.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401 unauthenticated, got %d", unauthRec.Code)
	}

	// Regular user -> 403 on superadmin-only /api/admin paths (root, overview, users)
	for _, adminPath := range []string{"/api/admin", "/api/admin/overview", "/api/admin/users"} {
		userReq := httptest.NewRequest(http.MethodGet, adminPath, nil)
		userReq.AddCookie(&http.Cookie{Name: auth.SessionCookieName, Value: "user-token"})
		userRec := httptest.NewRecorder()
		handler.ServeHTTP(userRec, userReq)
		if userRec.Code != http.StatusForbidden {
			t.Fatalf("expected 403 for regular user on %s, got %d", adminPath, userRec.Code)
		}
	}

	// Superadmin passes admin root gate (404 not found).
	saRootReq := httptest.NewRequest(http.MethodGet, "/api/admin", nil)
	saRootReq.AddCookie(&http.Cookie{Name: auth.SessionCookieName, Value: "superadmin-token"})
	saRootRec := httptest.NewRecorder()
	handler.ServeHTTP(saRootRec, saRootReq)
	if saRootRec.Code != http.StatusNotFound {
		t.Fatalf("expected 404 for superadmin on /api/admin root, got %d", saRootRec.Code)
	}

	// Superadmin -> 200 with explicit range
	saReq := httptest.NewRequest(http.MethodGet, "/api/admin/overview?range=7d", nil)
	saReq.AddCookie(&http.Cookie{Name: auth.SessionCookieName, Value: "superadmin-token"})
	saRec := httptest.NewRecorder()
	handler.ServeHTTP(saRec, saReq)
	if saRec.Code != http.StatusOK {
		t.Fatalf("expected 200 for superadmin, got %d", saRec.Code)
	}
	var env struct {
		Success bool                `json:"success"`
		Message string              `json:"message"`
		Data    store.AdminOverview `json:"data"`
	}
	if err := json.Unmarshal(saRec.Body.Bytes(), &env); err != nil {
		t.Fatalf("invalid json: %v", err)
	}
	if !env.Success || env.Message == "" {
		t.Fatalf("expected success envelope with message, got: %+v", env)
	}
	ov := env.Data
	if ov.SuperAdminCount != 1 || ov.RegularUserCount != 9 {
		t.Fatalf("unexpected overview payload: %+v", ov)
	}
	if ov.Range != store.TrafficRange7d || fs.lastAdminRng != store.TrafficRange7d {
		t.Fatalf("expected range 7d, got %q (store %q)", ov.Range, fs.lastAdminRng)
	}

	// Invalid range falls back to 24h
	badRngReq := httptest.NewRequest(http.MethodGet, "/api/admin/overview?range=999y", nil)
	badRngReq.AddCookie(&http.Cookie{Name: auth.SessionCookieName, Value: "superadmin-token"})
	badRngRec := httptest.NewRecorder()
	handler.ServeHTTP(badRngRec, badRngReq)
	if badRngRec.Code != http.StatusOK || fs.lastAdminRng != store.TrafficRange24h {
		t.Fatalf("expected fallback range 24h, got status=%d range=%q", badRngRec.Code, fs.lastAdminRng)
	}
}

type fakeTrafficWriter struct {
	mu   sync.Mutex
	logs []store.TrafficLogInput
}

func (w *fakeTrafficWriter) InsertTrafficLogs(_ context.Context, logs []store.TrafficLogInput) error {
	w.mu.Lock()
	defer w.mu.Unlock()
	w.logs = append(w.logs, logs...)
	return nil
}

func (w *fakeTrafficWriter) DeleteTrafficLogsBefore(context.Context, time.Time, int) (int64, error) {
	return 0, nil
}

func TestTrafficCaptureRecordsUserAndRateLimitAndSkipsNoise(t *testing.T) {
	fs := newFakeStore()
	fs.sessionsByTok[auth.HashToken("u-tok")] = auth.User{ID: "user-42", Name: "Budi", Role: auth.RoleUser}
	fs.sessionsByTok[auth.HashToken("sa-tok")] = auth.User{ID: "superadmin-1", Name: "Super Admin", Role: auth.RoleSuperAdmin}

	writer := &fakeTrafficWriter{}
	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	recorder := NewTrafficRecorder(writer, logger)
	cfg := config.Config{
		Env:             "test",
		Port:            "8080",
		AllowedOrigins:  []string{"http://localhost:5173"},
		SessionTTLHours: 24,
	}
	handler := NewHandlerWithRecorder(cfg, logger, fs, recorder)

	// 1. Health check should be skipped.
	hReq := httptest.NewRequest(http.MethodGet, "/api/health", nil)
	hRec := httptest.NewRecorder()
	handler.ServeHTTP(hRec, hReq)

	// 2. Authenticated user request should capture user_id.
	mReq := httptest.NewRequest(http.MethodGet, "/api/auth/me", nil)
	mReq.RemoteAddr = "203.0.113.10:51234"
	mReq.AddCookie(&http.Cookie{Name: auth.SessionCookieName, Value: "u-tok"})
	mRec := httptest.NewRecorder()
	handler.ServeHTTP(mRec, mReq)

	// 3. Successful superadmin overview refresh should be skipped.
	aReq := httptest.NewRequest(http.MethodGet, "/api/admin/overview", nil)
	aReq.RemoteAddr = "203.0.113.99:51234"
	aReq.AddCookie(&http.Cookie{Name: auth.SessionCookieName, Value: "sa-tok"})
	aRec := httptest.NewRecorder()
	handler.ServeHTTP(aRec, aReq)

	// 4. Unauthorized admin probe MUST be recorded.
	pReq := httptest.NewRequest(http.MethodGet, "/api/admin/overview", nil)
	pReq.RemoteAddr = "198.51.100.7:44444"
	pRec := httptest.NewRecorder()
	handler.ServeHTTP(pRec, pReq)

	// 5. Spam login attempts (>20) must trigger 429 and set is_rate_limited=true.
	for i := 0; i < 21; i++ {
		lReq := httptest.NewRequest(http.MethodPost, "/api/auth/login", strings.NewReader(`{"email":"x@example.com","password":"wrongpassword"}`))
		lReq.Header.Set("Content-Type", "application/json")
		lReq.RemoteAddr = "198.51.100.25:55555"
		lRec := httptest.NewRecorder()
		handler.ServeHTTP(lRec, lReq)
	}

	recorder.Close()

	writer.mu.Lock()
	logs := append([]store.TrafficLogInput(nil), writer.logs...)
	writer.mu.Unlock()

	var sawUserMe, sawProbe401, sawRateLimited bool
	for _, entry := range logs {
		if entry.Path == "/api/health" {
			t.Fatalf("expected /api/health to be skipped")
		}
		if entry.Path == "/api/admin/overview" && entry.StatusCode == http.StatusOK {
			t.Fatalf("expected successful /api/admin/overview to be skipped")
		}
		if entry.Path == "/api/auth/me" && entry.UserID != nil && *entry.UserID == "user-42" && entry.IPAddress == "203.0.113.10" {
			sawUserMe = true
		}
		if entry.Path == "/api/admin/overview" && entry.StatusCode == http.StatusUnauthorized && entry.IPAddress == "198.51.100.7" {
			sawProbe401 = true
		}
		if entry.Path == "/api/auth/login" && entry.StatusCode == http.StatusTooManyRequests && entry.IsRateLimited && entry.IPAddress == "198.51.100.25" {
			sawRateLimited = true
		}
	}

	if !sawUserMe {
		t.Fatalf("expected authenticated /api/auth/me log with user_id=user-42")
	}
	if !sawProbe401 {
		t.Fatalf("expected unauthorized /api/admin/overview probe to be logged")
	}
	if !sawRateLimited {
		t.Fatalf("expected 429 rate-limited login spam log")
	}
}

func TestRegisterAssignsUserRoleAndRejectsClientRoleField(t *testing.T) {
	fs := newFakeStore()
	handler := newTestHandler(fs)

	// Client trying to inject role=superadmin must be rejected by DisallowUnknownFields.
	badBody := []byte(`{"name":"Evil","email":"evil@example.com","password":"password123","role":"superadmin"}`)
	badReq := httptest.NewRequest(http.MethodPost, "/api/auth/register", bytes.NewReader(badBody))
	badReq.Header.Set("Content-Type", "application/json")
	badRec := httptest.NewRecorder()
	handler.ServeHTTP(badRec, badReq)
	if badRec.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 when client sends role field, got %d", badRec.Code)
	}

	okBody := []byte(`{"name":"Andi","email":"andi@example.com","password":"password123"}`)
	okReq := httptest.NewRequest(http.MethodPost, "/api/auth/register", bytes.NewReader(okBody))
	okReq.Header.Set("Content-Type", "application/json")
	okRec := httptest.NewRecorder()
	handler.ServeHTTP(okRec, okReq)
	if okRec.Code != http.StatusCreated {
		t.Fatalf("expected 201, got %d", okRec.Code)
	}
	var env struct {
		Success bool   `json:"success"`
		Message string `json:"message"`
		Data    struct {
			User auth.User `json:"user"`
		} `json:"data"`
	}
	if err := json.Unmarshal(okRec.Body.Bytes(), &env); err != nil {
		t.Fatalf("invalid json: %v", err)
	}
	if !env.Success || env.Message == "" {
		t.Fatalf("expected success envelope with message, got: %+v", env)
	}
	payload := env.Data
	if payload.User.Role != auth.RoleUser || payload.User.RoleID != auth.RoleIDUser {
		t.Fatalf("expected default role %q (id=%d), got %q (id=%d)", auth.RoleUser, auth.RoleIDUser, payload.User.Role, payload.User.RoleID)
	}
}

func TestAdminUsersCRUDAndAuthorization(t *testing.T) {
	fs := newFakeStore()
	fs.sessionsByTok[auth.HashToken("user-tok")] = auth.User{ID: "u-1", Name: "User", Email: "u@example.com", RoleID: auth.RoleIDUser, Role: auth.RoleUser}
	fs.sessionsByTok[auth.HashToken("sa-tok")] = auth.User{ID: "sa-1", Name: "Super", Email: "sa@example.com", RoleID: auth.RoleIDSuperAdmin, Role: auth.RoleSuperAdmin}
	fs.usersByEmail["sa@example.com"] = store.UserRow{ID: "sa-1", Name: "Super", Email: "sa@example.com", RoleID: auth.RoleIDSuperAdmin, Role: auth.RoleSuperAdmin}

	handler := newTestHandler(fs)

	// Regular user is forbidden from listing users.
	req := httptest.NewRequest(http.MethodGet, "/api/admin/users", nil)
	req.AddCookie(&http.Cookie{Name: auth.SessionCookieName, Value: "user-tok"})
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	if rec.Code != http.StatusForbidden {
		t.Fatalf("expected 403 for user token, got %d", rec.Code)
	}

	// Removed 'admin' role must be rejected with 400.
	legacyBody := []byte(`{"name":"Legacy Admin","email":"legacy@example.com","role":"admin","password":"password123"}`)
	legacyReq := httptest.NewRequest(http.MethodPost, "/api/admin/users", bytes.NewReader(legacyBody))
	legacyReq.Header.Set("Content-Type", "application/json")
	legacyReq.AddCookie(&http.Cookie{Name: auth.SessionCookieName, Value: "sa-tok"})
	legacyRec := httptest.NewRecorder()
	handler.ServeHTTP(legacyRec, legacyReq)
	if legacyRec.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 for removed admin role, got %d: %s", legacyRec.Code, legacyRec.Body.String())
	}

	// Superadmin creates a new user account.
	createBody := []byte(`{"name":"Peserta Baru","email":"peserta@example.com","role":"user","password":"password123"}`)
	createReq := httptest.NewRequest(http.MethodPost, "/api/admin/users", bytes.NewReader(createBody))
	createReq.Header.Set("Content-Type", "application/json")
	createReq.AddCookie(&http.Cookie{Name: auth.SessionCookieName, Value: "sa-tok"})
	createRec := httptest.NewRecorder()
	handler.ServeHTTP(createRec, createReq)
	if createRec.Code != http.StatusCreated {
		t.Fatalf("expected 201 on create user, got %d: %s", createRec.Code, createRec.Body.String())
	}
	if strings.Contains(createRec.Body.String(), "password") {
		t.Fatalf("create user response must not leak password field")
	}

	// Superadmin lists users and sees no password field.
	listReq := httptest.NewRequest(http.MethodGet, "/api/admin/users", nil)
	listReq.AddCookie(&http.Cookie{Name: auth.SessionCookieName, Value: "sa-tok"})
	listRec := httptest.NewRecorder()
	handler.ServeHTTP(listRec, listReq)
	if listRec.Code != http.StatusOK {
		t.Fatalf("expected 200 on list users, got %d", listRec.Code)
	}
	if strings.Contains(listRec.Body.String(), "password") {
		t.Fatalf("list users response must not leak password field")
	}
	var listEnv struct {
		Success bool `json:"success"`
		Data    struct {
			Users []store.AdminUserEntry `json:"users"`
		} `json:"data"`
	}
	if err := json.Unmarshal(listRec.Body.Bytes(), &listEnv); err != nil {
		t.Fatalf("invalid json: %v", err)
	}
	if !listEnv.Success || len(listEnv.Data.Users) != 2 {
		t.Fatalf("expected 2 users, got %+v", listEnv)
	}

	// Superadmin cannot delete own account.
	delSelfReq := httptest.NewRequest(http.MethodDelete, "/api/admin/users/sa-1", nil)
	delSelfReq.AddCookie(&http.Cookie{Name: auth.SessionCookieName, Value: "sa-tok"})
	delSelfRec := httptest.NewRecorder()
	handler.ServeHTTP(delSelfRec, delSelfReq)
	if delSelfRec.Code != http.StatusConflict {
		t.Fatalf("expected 409 deleting self, got %d", delSelfRec.Code)
	}

	// Superadmin updates newly created user to superadmin.
	updBody := []byte(`{"name":"Pengelola Baru","email":"peserta@example.com","role":"superadmin"}`)
	updReq := httptest.NewRequest(http.MethodPatch, "/api/admin/users/u-new", bytes.NewReader(updBody))
	updReq.Header.Set("Content-Type", "application/json")
	updReq.AddCookie(&http.Cookie{Name: auth.SessionCookieName, Value: "sa-tok"})
	updRec := httptest.NewRecorder()
	handler.ServeHTTP(updRec, updReq)
	if updRec.Code != http.StatusOK {
		t.Fatalf("expected 200 updating user, got %d: %s", updRec.Code, updRec.Body.String())
	}

	// Superadmin deletes newly created user.
	delReq := httptest.NewRequest(http.MethodDelete, "/api/admin/users/u-new", nil)
	delReq.AddCookie(&http.Cookie{Name: auth.SessionCookieName, Value: "sa-tok"})
	delRec := httptest.NewRecorder()
	handler.ServeHTTP(delRec, delReq)
	if delRec.Code != http.StatusOK {
		t.Fatalf("expected 200 deleting user, got %d: %s", delRec.Code, delRec.Body.String())
	}
}

func TestAdminQuestionsCRUDAndRoleScoping(t *testing.T) {
	fs := newFakeStore()
	fs.sessionsByTok[auth.HashToken("u-tok")] = auth.User{ID: "u-1", Name: "User", RoleID: auth.RoleIDUser, Role: auth.RoleUser}
	fs.sessionsByTok[auth.HashToken("sa-tok")] = auth.User{ID: "sa-1", Name: "Super", RoleID: auth.RoleIDSuperAdmin, Role: auth.RoleSuperAdmin}

	// Pre-seed one question without owner (user_id == nil).
	fs.questions["seed-001"] = store.AdminQuestionEntry{
		ID:          "seed-001",
		UserID:      nil,
		Category:    "TWK",
		Topic:       "Pancasila",
		Difficulty:  "easy",
		Prompt:      "Dasar negara Indonesia adalah apa?",
		Explanation: "Pancasila merupakan dasar negara Republik Indonesia.",
		IsActive:    domain.QuestionStatusActive,
		CreatedAt:   config.Now(),
	}

	handler := newTestHandler(fs)

	// Unauthenticated -> 401.
	unauthRec := httptest.NewRecorder()
	handler.ServeHTTP(unauthRec, httptest.NewRequest(http.MethodGet, "/api/admin/questions", nil))
	if unauthRec.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401, got %d", unauthRec.Code)
	}

	// Regular user CANNOT self-activate a question (is_active=1 -> 403).
	userActBody := `{"id":"twk-u-bad","category":"TWK","topic":"NKRI","difficulty":"easy","prompt":"Bentuk negara Indonesia menurut UUD 1945 adalah?","explanation":"Pasal 1 ayat 1 UUD 1945 menyatakan Indonesia negara kesatuan.","is_active":1,"options":[{"key":"A","text":"Kesatuan","score":5},{"key":"B","text":"Serikat","score":0},{"key":"C","text":"Federasi","score":0},{"key":"D","text":"Monarki","score":0},{"key":"E","text":"Konfederasi","score":0}]}`
	userActReq := httptest.NewRequest(http.MethodPost, "/api/admin/questions", strings.NewReader(userActBody))
	userActReq.Header.Set("Content-Type", "application/json")
	userActReq.AddCookie(&http.Cookie{Name: auth.SessionCookieName, Value: "u-tok"})
	userActRec := httptest.NewRecorder()
	handler.ServeHTTP(userActRec, userActReq)
	if userActRec.Code != http.StatusForbidden {
		t.Fatalf("expected 403 when regular user sets is_active=1, got %d: %s", userActRec.Code, userActRec.Body.String())
	}

	// Regular user creates a valid TWK question -> forced to status 0 (Menunggu Cek Superadmin).
	userQBody := `{"id":"twk-u-001","category":"TWK","topic":"NKRI","difficulty":"easy","prompt":"Bentuk negara Indonesia menurut UUD 1945 adalah?","explanation":"Pasal 1 ayat 1 UUD 1945 menyatakan Indonesia negara kesatuan.","options":[{"key":"A","text":"Kesatuan","score":5},{"key":"B","text":"Serikat","score":0},{"key":"C","text":"Federasi","score":0},{"key":"D","text":"Monarki","score":0},{"key":"E","text":"Konfederasi","score":0}]}`
	userCreateReq := httptest.NewRequest(http.MethodPost, "/api/admin/questions", strings.NewReader(userQBody))
	userCreateReq.Header.Set("Content-Type", "application/json")
	userCreateReq.AddCookie(&http.Cookie{Name: auth.SessionCookieName, Value: "u-tok"})
	userCreateRec := httptest.NewRecorder()
	handler.ServeHTTP(userCreateRec, userCreateReq)
	if userCreateRec.Code != http.StatusCreated {
		t.Fatalf("expected 201 for regular user create, got %d: %s", userCreateRec.Code, userCreateRec.Body.String())
	}
	if fs.questions["twk-u-001"].UserID == nil || *fs.questions["twk-u-001"].UserID != "u-1" {
		t.Fatalf("expected creator user_id=u-1, got %v", fs.questions["twk-u-001"].UserID)
	}
	if fs.questions["twk-u-001"].IsActive != domain.QuestionStatusPending {
		t.Fatalf("expected user-created question to default to status 0 (pending), got %d", fs.questions["twk-u-001"].IsActive)
	}

	// Regular user sees ONLY their own question (even if passing user_id=unassigned) and no creators list.
	userListReq := httptest.NewRequest(http.MethodGet, "/api/admin/questions?user_id=unassigned", nil)
	userListReq.AddCookie(&http.Cookie{Name: auth.SessionCookieName, Value: "u-tok"})
	userListRec := httptest.NewRecorder()
	handler.ServeHTTP(userListRec, userListReq)
	if userListRec.Code != http.StatusOK {
		t.Fatalf("expected 200 for regular user list, got %d", userListRec.Code)
	}
	var userListEnv struct {
		Data store.AdminQuestionsResponse `json:"data"`
	}
	if err := json.Unmarshal(userListRec.Body.Bytes(), &userListEnv); err != nil {
		t.Fatalf("invalid json: %v", err)
	}
	if userListEnv.Data.Total != 1 || userListEnv.Data.Questions[0].ID != "twk-u-001" || len(userListEnv.Data.Creators) != 0 {
		t.Fatalf("regular user must see only own question without creators, got %+v", userListEnv.Data)
	}

	// Regular user CANNOT delete or approve someone else's question (seed-001).
	uDelOtherReq := httptest.NewRequest(http.MethodDelete, "/api/admin/questions/seed-001", nil)
	uDelOtherReq.AddCookie(&http.Cookie{Name: auth.SessionCookieName, Value: "u-tok"})
	uDelOtherRec := httptest.NewRecorder()
	handler.ServeHTTP(uDelOtherRec, uDelOtherReq)
	if uDelOtherRec.Code != http.StatusForbidden {
		t.Fatalf("expected 403 when user deletes another question, got %d", uDelOtherRec.Code)
	}
	uApproveReq := httptest.NewRequest(http.MethodPatch, "/api/admin/questions/twk-u-001/status", strings.NewReader(`{"is_active":1}`))
	uApproveReq.Header.Set("Content-Type", "application/json")
	uApproveReq.AddCookie(&http.Cookie{Name: auth.SessionCookieName, Value: "u-tok"})
	uApproveRec := httptest.NewRecorder()
	handler.ServeHTTP(uApproveRec, uApproveReq)
	if uApproveRec.Code != http.StatusForbidden {
		t.Fatalf("expected 403 when user approves own question, got %d", uApproveRec.Code)
	}

	// Client trying to spoof user_id must be rejected (DisallowUnknownFields).
	spoofBody := `{"id":"twk-spoof-1","user_id":"other","category":"TWK","topic":"NKRI","difficulty":"easy","prompt":"Pertanyaan cukup panjang sekali.","explanation":"Pembahasan cukup panjang sekali.","options":[{"key":"A","text":"A","score":5},{"key":"B","text":"B","score":0},{"key":"C","text":"C","score":0},{"key":"D","text":"D","score":0},{"key":"E","text":"E","score":0}]}`
	spoofReq := httptest.NewRequest(http.MethodPost, "/api/admin/questions", strings.NewReader(spoofBody))
	spoofReq.Header.Set("Content-Type", "application/json")
	spoofReq.AddCookie(&http.Cookie{Name: auth.SessionCookieName, Value: "sa-tok"})
	spoofRec := httptest.NewRecorder()
	handler.ServeHTTP(spoofRec, spoofReq)
	if spoofRec.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 when client sends user_id, got %d: %s", spoofRec.Code, spoofRec.Body.String())
	}

	// Superadmin creates a valid TWK question -> user_id derived from session ("sa-1") and status defaults to 1 (active).
	qBody := `{"id":"twk-sa-001","category":"TWK","topic":"NKRI","difficulty":"medium","prompt":"Bentuk negara Indonesia menurut UUD 1945 adalah?","explanation":"Pasal 1 ayat 1 UUD 1945 menyatakan Indonesia negara kesatuan berbentuk republik.","options":[{"key":"A","text":"Kesatuan","score":5},{"key":"B","text":"Serikat","score":0},{"key":"C","text":"Federasi","score":0},{"key":"D","text":"Monarki","score":0},{"key":"E","text":"Konfederasi","score":0}]}`
	createReq := httptest.NewRequest(http.MethodPost, "/api/admin/questions", strings.NewReader(qBody))
	createReq.Header.Set("Content-Type", "application/json")
	createReq.AddCookie(&http.Cookie{Name: auth.SessionCookieName, Value: "sa-tok"})
	createRec := httptest.NewRecorder()
	handler.ServeHTTP(createRec, createReq)
	if createRec.Code != http.StatusCreated {
		t.Fatalf("expected 201 for superadmin create, got %d: %s", createRec.Code, createRec.Body.String())
	}
	if fs.questions["twk-sa-001"].UserID == nil || *fs.questions["twk-sa-001"].UserID != "sa-1" {
		t.Fatalf("expected creator user_id=sa-1, got %v", fs.questions["twk-sa-001"].UserID)
	}
	if fs.questions["twk-sa-001"].IsActive != domain.QuestionStatusActive {
		t.Fatalf("expected superadmin-created question to default to status 1 (active), got %d", fs.questions["twk-sa-001"].IsActive)
	}

	// Superadmin sees ALL questions and receives creators list.
	saListReq := httptest.NewRequest(http.MethodGet, "/api/admin/questions", nil)
	saListReq.AddCookie(&http.Cookie{Name: auth.SessionCookieName, Value: "sa-tok"})
	saListRec := httptest.NewRecorder()
	handler.ServeHTTP(saListRec, saListReq)
	var saListEnv struct {
		Data store.AdminQuestionsResponse `json:"data"`
	}
	if err := json.Unmarshal(saListRec.Body.Bytes(), &saListEnv); err != nil {
		t.Fatalf("invalid json: %v", err)
	}
	if saListEnv.Data.Total != 3 || len(saListEnv.Data.Creators) == 0 {
		t.Fatalf("superadmin must see all 3 questions and creators, got total=%d creators=%d", saListEnv.Data.Total, len(saListEnv.Data.Creators))
	}

	// Superadmin filters unassigned -> seed-001.
	saSeedReq := httptest.NewRequest(http.MethodGet, "/api/admin/questions?user_id=unassigned", nil)
	saSeedReq.AddCookie(&http.Cookie{Name: auth.SessionCookieName, Value: "sa-tok"})
	saSeedRec := httptest.NewRecorder()
	handler.ServeHTTP(saSeedRec, saSeedReq)
	var saSeedEnv struct {
		Data store.AdminQuestionsResponse `json:"data"`
	}
	if err := json.Unmarshal(saSeedRec.Body.Bytes(), &saSeedEnv); err != nil {
		t.Fatalf("invalid json: %v", err)
	}
	if saSeedEnv.Data.Total != 1 || saSeedEnv.Data.Questions[0].ID != "seed-001" {
		t.Fatalf("expected filtered unassigned seed-001, got %+v", saSeedEnv.Data)
	}

	// Superadmin marks question as status=2 (Perlu Revisi) with note.
	revReq := httptest.NewRequest(http.MethodPatch, "/api/admin/questions/twk-sa-001/status", strings.NewReader(`{"is_active":2,"review_note":"Perbaiki redaksi opsi B."}`))
	revReq.Header.Set("Content-Type", "application/json")
	revReq.AddCookie(&http.Cookie{Name: auth.SessionCookieName, Value: "sa-tok"})
	revRec := httptest.NewRecorder()
	handler.ServeHTTP(revRec, revReq)
	if revRec.Code != http.StatusOK {
		t.Fatalf("expected 200 when superadmin requests revision, got %d: %s", revRec.Code, revRec.Body.String())
	}
	if fs.questions["twk-sa-001"].IsActive != domain.QuestionStatusRevision ||
		fs.questions["twk-sa-001"].ReviewNote == nil ||
		*fs.questions["twk-sa-001"].ReviewNote != "Perbaiki redaksi opsi B." {
		t.Fatalf("unexpected revision state: %+v", fs.questions["twk-sa-001"])
	}

	// Filter is_active=2 returns the revision question.
	revListReq := httptest.NewRequest(http.MethodGet, "/api/admin/questions?is_active=2", nil)
	revListReq.AddCookie(&http.Cookie{Name: auth.SessionCookieName, Value: "sa-tok"})
	revListRec := httptest.NewRecorder()
	handler.ServeHTTP(revListRec, revListReq)
	var revEnv struct {
		Data store.AdminQuestionsResponse `json:"data"`
	}
	if err := json.Unmarshal(revListRec.Body.Bytes(), &revEnv); err != nil {
		t.Fatalf("invalid json: %v", err)
	}
	if revEnv.Data.Total != 1 || revEnv.Data.Questions[0].ID != "twk-sa-001" || len(revEnv.Data.Summary) != 3 {
		t.Fatalf("expected 1 revision question and 3 summary rows, got %+v", revEnv.Data)
	}

	// Superadmin can bulk-status (approve -> 1) and bulk-delete.
	saBulkStatusReq := httptest.NewRequest(http.MethodPost, "/api/admin/questions/bulk-status", strings.NewReader(`{"ids":["twk-sa-001","seed-001"],"is_active":1}`))
	saBulkStatusReq.Header.Set("Content-Type", "application/json")
	saBulkStatusReq.AddCookie(&http.Cookie{Name: auth.SessionCookieName, Value: "sa-tok"})
	saBulkStatusRec := httptest.NewRecorder()
	handler.ServeHTTP(saBulkStatusRec, saBulkStatusReq)
	if saBulkStatusRec.Code != http.StatusOK {
		t.Fatalf("expected 200 on superadmin bulk-status, got %d: %s", saBulkStatusRec.Code, saBulkStatusRec.Body.String())
	}
	if fs.questions["twk-sa-001"].IsActive != domain.QuestionStatusActive {
		t.Fatalf("expected twk-sa-001 to be approved/active (1), got %d", fs.questions["twk-sa-001"].IsActive)
	}

	saBulkDelReq := httptest.NewRequest(http.MethodPost, "/api/admin/questions/bulk-delete", strings.NewReader(`{"ids":["twk-sa-001","seed-001"]}`))
	saBulkDelReq.Header.Set("Content-Type", "application/json")
	saBulkDelReq.AddCookie(&http.Cookie{Name: auth.SessionCookieName, Value: "sa-tok"})
	saBulkDelRec := httptest.NewRecorder()
	handler.ServeHTTP(saBulkDelRec, saBulkDelReq)
	if saBulkDelRec.Code != http.StatusOK {
		t.Fatalf("expected 200 on superadmin bulk-delete, got %d: %s", saBulkDelRec.Code, saBulkDelRec.Body.String())
	}
}

func TestAdminPackagesRoleScopingAndCompleteness(t *testing.T) {
	fs := newFakeStore()
	fs.sessionsByTok[auth.HashToken("u-tok")] = auth.User{ID: "u-1", Name: "User", RoleID: auth.RoleIDUser, Role: auth.RoleUser}
	fs.sessionsByTok[auth.HashToken("sa-tok")] = auth.User{ID: "sa-1", Name: "Super", RoleID: auth.RoleIDSuperAdmin, Role: auth.RoleSuperAdmin}

	sa1 := "sa-1"
	sa2 := "sa-2"
	u1 := "u-1"
	fs.questions["twk-1"] = store.AdminQuestionEntry{ID: "twk-1", UserID: &sa1, Category: "TWK", IsActive: domain.QuestionStatusActive}
	fs.questions["twk-2"] = store.AdminQuestionEntry{ID: "twk-2", UserID: &sa2, Category: "TWK", IsActive: domain.QuestionStatusActive}

	// Build a full 110-question active pool owned by u-1.
	fullIDs := make([]string, 0, 110)
	addPool := func(prefix, cat string, n int) {
		for i := 1; i <= n; i++ {
			id := prefix + "-" + strings.Repeat("0", 3-len(itoaSmall(i))) + itoaSmall(i)
			fs.questions[id] = store.AdminQuestionEntry{ID: id, UserID: &u1, Category: cat, IsActive: domain.QuestionStatusActive}
			fullIDs = append(fullIDs, id)
		}
	}
	addPool("utwk", "TWK", 30)
	addPool("utiu", "TIU", 35)
	addPool("utkp", "TKP", 45)
	fullIDsJSON, _ := json.Marshal(fullIDs)

	fs.packages["pkg-1"] = store.QuestionPackageEntry{ID: "pkg-1", UserID: &sa1, Title: "Paket 1", IsActive: domain.QuestionStatusActive}
	fs.packages["pkg-2"] = store.QuestionPackageEntry{ID: "pkg-2", UserID: &sa2, Title: "Paket 2", IsActive: domain.QuestionStatusActive}

	handler := newTestHandler(fs)

	// Unauthenticated -> 401.
	unauthRec := httptest.NewRecorder()
	handler.ServeHTTP(unauthRec, httptest.NewRequest(http.MethodGet, "/api/admin/packages", nil))
	if unauthRec.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401 for unauthenticated on packages, got %d", unauthRec.Code)
	}

	// Regular user CANNOT self-activate a new package (is_active=1 -> 403).
	uActBody := `{"title":"Paket Langsung Aktif","duration_minutes":100,"is_active":1,"question_ids":` + string(fullIDsJSON) + `}`
	uActReq := httptest.NewRequest(http.MethodPost, "/api/admin/packages", strings.NewReader(uActBody))
	uActReq.Header.Set("Content-Type", "application/json")
	uActReq.AddCookie(&http.Cookie{Name: auth.SessionCookieName, Value: "u-tok"})
	uActRec := httptest.NewRecorder()
	handler.ServeHTTP(uActRec, uActReq)
	if uActRec.Code != http.StatusForbidden {
		t.Fatalf("expected 403 when user tries to create active package, got %d: %s", uActRec.Code, uActRec.Body.String())
	}

	// Regular user creates a full SKD package from own active questions -> forced to status 0 (Menunggu Cek).
	uCreateBody := `{"title":"Paket Kontribusi User","description":"Siap dicek","duration_minutes":100,"question_ids":` + string(fullIDsJSON) + `}`
	uCreateReq := httptest.NewRequest(http.MethodPost, "/api/admin/packages", strings.NewReader(uCreateBody))
	uCreateReq.Header.Set("Content-Type", "application/json")
	uCreateReq.AddCookie(&http.Cookie{Name: auth.SessionCookieName, Value: "u-tok"})
	uCreateRec := httptest.NewRecorder()
	handler.ServeHTTP(uCreateRec, uCreateReq)
	if uCreateRec.Code != http.StatusCreated {
		t.Fatalf("expected 201 when user submits full package, got %d: %s", uCreateRec.Code, uCreateRec.Body.String())
	}
	if fs.packages["pkg-new"].IsActive != domain.QuestionStatusPending {
		t.Fatalf("expected user-created package to be pending (0), got %d", fs.packages["pkg-new"].IsActive)
	}

	// Regular user sees ONLY own packages (not pkg-1/pkg-2) and no creators list.
	uReq := httptest.NewRequest(http.MethodGet, "/api/admin/packages", nil)
	uReq.AddCookie(&http.Cookie{Name: auth.SessionCookieName, Value: "u-tok"})
	uRec := httptest.NewRecorder()
	handler.ServeHTTP(uRec, uReq)
	if uRec.Code != http.StatusOK {
		t.Fatalf("expected 200 for user on packages, got %d", uRec.Code)
	}
	var uListEnv struct {
		Data store.QuestionPackagesResponse `json:"data"`
	}
	if err := json.Unmarshal(uRec.Body.Bytes(), &uListEnv); err != nil {
		t.Fatalf("invalid json: %v", err)
	}
	if uListEnv.Data.Total != 1 || uListEnv.Data.Packages[0].ID != "pkg-new" || len(uListEnv.Data.Creators) != 0 {
		t.Fatalf("regular user must see only own package without creators, got %+v", uListEnv.Data)
	}

	// Regular user CANNOT approve own package or touch someone else's package.
	uApproveReq := httptest.NewRequest(http.MethodPatch, "/api/admin/packages/pkg-new/status", strings.NewReader(`{"is_active":1}`))
	uApproveReq.Header.Set("Content-Type", "application/json")
	uApproveReq.AddCookie(&http.Cookie{Name: auth.SessionCookieName, Value: "u-tok"})
	uApproveRec := httptest.NewRecorder()
	handler.ServeHTTP(uApproveRec, uApproveReq)
	if uApproveRec.Code != http.StatusForbidden {
		t.Fatalf("expected 403 when user approves own package, got %d", uApproveRec.Code)
	}
	uOtherDelReq := httptest.NewRequest(http.MethodPost, "/api/admin/packages/bulk-delete", strings.NewReader(`{"ids":["pkg-1"]}`))
	uOtherDelReq.Header.Set("Content-Type", "application/json")
	uOtherDelReq.AddCookie(&http.Cookie{Name: auth.SessionCookieName, Value: "u-tok"})
	uOtherDelRec := httptest.NewRecorder()
	handler.ServeHTTP(uOtherDelRec, uOtherDelReq)
	if uOtherDelRec.Code != http.StatusForbidden {
		t.Fatalf("expected 403 when user deletes another user's package, got %d", uOtherDelRec.Code)
	}

	// Superadmin marks user's package as Perlu Revisi (2) with review note.
	saRevReq := httptest.NewRequest(http.MethodPatch, "/api/admin/packages/pkg-new/status", strings.NewReader(`{"is_active":2,"review_note":"Perbaiki deskripsi paket."}`))
	saRevReq.Header.Set("Content-Type", "application/json")
	saRevReq.AddCookie(&http.Cookie{Name: auth.SessionCookieName, Value: "sa-tok"})
	saRevRec := httptest.NewRecorder()
	handler.ServeHTTP(saRevRec, saRevReq)
	if saRevRec.Code != http.StatusOK {
		t.Fatalf("expected 200 when superadmin requests package revision, got %d: %s", saRevRec.Code, saRevRec.Body.String())
	}
	if fs.packages["pkg-new"].IsActive != domain.QuestionStatusRevision ||
		fs.packages["pkg-new"].ReviewNote == nil ||
		*fs.packages["pkg-new"].ReviewNote != "Perbaiki deskripsi paket." {
		t.Fatalf("unexpected package revision state: %+v", fs.packages["pkg-new"])
	}

	// Regular user edits package -> automatically resets to Pending (0) and clears review_note.
	uEditBody := `{"title":"Paket Kontribusi Revisi","description":"Sudah diperbaiki","duration_minutes":100,"question_ids":` + string(fullIDsJSON) + `}`
	uEditReq := httptest.NewRequest(http.MethodPut, "/api/admin/packages/pkg-new", strings.NewReader(uEditBody))
	uEditReq.Header.Set("Content-Type", "application/json")
	uEditReq.AddCookie(&http.Cookie{Name: auth.SessionCookieName, Value: "u-tok"})
	uEditRec := httptest.NewRecorder()
	handler.ServeHTTP(uEditRec, uEditReq)
	if uEditRec.Code != http.StatusOK {
		t.Fatalf("expected 200 when user updates own package, got %d: %s", uEditRec.Code, uEditRec.Body.String())
	}
	if fs.packages["pkg-new"].IsActive != domain.QuestionStatusPending || fs.packages["pkg-new"].ReviewNote != nil {
		t.Fatalf("expected user edit to reset status=0 and clear note, got %+v", fs.packages["pkg-new"])
	}

	// Incomplete subtest composition rejected with 400.
	incReq := httptest.NewRequest(http.MethodPost, "/api/admin/packages", strings.NewReader(`{"title":"Paket Kurang","duration_minutes":100,"question_ids":["twk-1"]}`))
	incReq.Header.Set("Content-Type", "application/json")
	incReq.AddCookie(&http.Cookie{Name: auth.SessionCookieName, Value: "sa-tok"})
	incRec := httptest.NewRecorder()
	handler.ServeHTTP(incRec, incReq)
	if incRec.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 for incomplete package, got %d: %s", incRec.Code, incRec.Body.String())
	}

	// Superadmin pool sees all active questions (2 seeded + 110 user questions = 112).
	poolReq := httptest.NewRequest(http.MethodGet, "/api/admin/packages/pool", nil)
	poolReq.AddCookie(&http.Cookie{Name: auth.SessionCookieName, Value: "sa-tok"})
	poolRec := httptest.NewRecorder()
	handler.ServeHTTP(poolRec, poolReq)
	var poolEnv struct {
		Data store.PackagePoolResponse `json:"data"`
	}
	if err := json.Unmarshal(poolRec.Body.Bytes(), &poolEnv); err != nil {
		t.Fatalf("invalid json: %v", err)
	}
	if len(poolEnv.Data.Questions) != 112 {
		t.Fatalf("expected 112 questions in superadmin pool, got %d", len(poolEnv.Data.Questions))
	}

	// Superadmin sees all packages and can bulk-delete pkg-1 & pkg-2.
	saDelReq := httptest.NewRequest(http.MethodPost, "/api/admin/packages/bulk-delete", strings.NewReader(`{"ids":["pkg-1","pkg-2"]}`))
	saDelReq.Header.Set("Content-Type", "application/json")
	saDelReq.AddCookie(&http.Cookie{Name: auth.SessionCookieName, Value: "sa-tok"})
	saDelRec := httptest.NewRecorder()
	handler.ServeHTTP(saDelRec, saDelReq)
	if saDelRec.Code != http.StatusOK {
		t.Fatalf("expected 200 on superadmin bulk-delete packages, got %d", saDelRec.Code)
	}
}

func itoaSmall(n int) string {
	if n == 0 {
		return "0"
	}
	buf := [4]byte{}
	i := len(buf)
	for n > 0 {
		i--
		buf[i] = byte('0' + n%10)
		n /= 10
	}
	return string(buf[i:])
}

func TestAdminQuestionImageUploadAndServe(t *testing.T) {
	fs := newFakeStore()
	fs.sessionsByTok[auth.HashToken("u-tok")] = auth.User{ID: "u-1", Name: "User", RoleID: auth.RoleIDUser, Role: auth.RoleUser}
	fs.sessionsByTok[auth.HashToken("sa-tok")] = auth.User{ID: "sa-1", Name: "Super Admin", RoleID: auth.RoleIDSuperAdmin, Role: auth.RoleSuperAdmin}
	handler := newTestHandler(fs)

	makeUploadReq := func(filename string, data []byte, token string) *http.Request {
		var buf bytes.Buffer
		w := multipart.NewWriter(&buf)
		fw, err := w.CreateFormFile("image", filename)
		if err != nil {
			t.Fatalf("create form file: %v", err)
		}
		_, _ = fw.Write(data)
		_ = w.Close()

		req := httptest.NewRequest(http.MethodPost, "/api/admin/questions/upload-image", &buf)
		req.Header.Set("Content-Type", w.FormDataContentType())
		if token != "" {
			req.AddCookie(&http.Cookie{Name: auth.SessionCookieName, Value: token})
		}
		return req
	}

	// Minimal valid PNG header + IEND chunk.
	pngBytes := []byte{
		0x89, 0x50, 0x4e, 0x47, 0x0d, 0x0a, 0x1a, 0x0a,
		0x00, 0x00, 0x00, 0x0d, 0x49, 0x48, 0x44, 0x52,
		0x00, 0x00, 0x00, 0x01, 0x00, 0x00, 0x00, 0x01,
		0x08, 0x06, 0x00, 0x00, 0x00, 0x1f, 0x15, 0xc4, 0x89,
		0x00, 0x00, 0x00, 0x00, 0x49, 0x45, 0x4e, 0x44, 0xae, 0x42, 0x60, 0x82,
	}

	// Unauthenticated -> 401; authenticated regular user -> 201 (for submitting question images).
	unauthRec := httptest.NewRecorder()
	handler.ServeHTTP(unauthRec, makeUploadReq("ok.png", pngBytes, ""))
	if unauthRec.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401 unauthenticated upload, got %d", unauthRec.Code)
	}
	userRec := httptest.NewRecorder()
	handler.ServeHTTP(userRec, makeUploadReq("ok.png", pngBytes, "u-tok"))
	if userRec.Code != http.StatusCreated {
		t.Fatalf("expected 201 for authenticated user upload, got %d: %s", userRec.Code, userRec.Body.String())
	}
	var userEnv struct {
		Data struct {
			ImageURL string `json:"image_url"`
		} `json:"data"`
	}
	if err := json.Unmarshal(userRec.Body.Bytes(), &userEnv); err != nil {
		t.Fatalf("invalid json: %v", err)
	}
	userSavedFile := filepath.Join(questionUploadDir, filepath.Base(userEnv.Data.ImageURL))
	t.Cleanup(func() {
		_ = os.Remove(userSavedFile)
	})

	// SVG (XSS vector) disguised as .png rejected with 400.
	svgRec := httptest.NewRecorder()
	handler.ServeHTTP(svgRec, makeUploadReq("evil.png", []byte(`<svg onload="alert(1)"></svg>`), "sa-tok"))
	if svgRec.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 for disguised svg upload, got %d", svgRec.Code)
	}

	// Oversized file (>2 MiB) rejected with 400.
	big := append(append([]byte(nil), pngBytes...), make([]byte, maxQuestionImageBytes)...)
	bigRec := httptest.NewRecorder()
	handler.ServeHTTP(bigRec, makeUploadReq("big.png", big, "sa-tok"))
	if bigRec.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 for oversized upload, got %d", bigRec.Code)
	}

	// Valid PNG upload succeeds and serves back cleanly.
	okRec := httptest.NewRecorder()
	handler.ServeHTTP(okRec, makeUploadReq("figural.png", pngBytes, "sa-tok"))
	if okRec.Code != http.StatusCreated {
		t.Fatalf("expected 201 for valid png upload, got %d: %s", okRec.Code, okRec.Body.String())
	}
	var env struct {
		Data struct {
			ImageURL string `json:"image_url"`
		} `json:"data"`
	}
	if err := json.Unmarshal(okRec.Body.Bytes(), &env); err != nil {
		t.Fatalf("invalid json: %v", err)
	}
	if !strings.HasPrefix(env.Data.ImageURL, "/uploads/questions/") || !strings.HasSuffix(env.Data.ImageURL, ".png") {
		t.Fatalf("unexpected image_url: %q", env.Data.ImageURL)
	}
	savedFile := filepath.Join(questionUploadDir, filepath.Base(env.Data.ImageURL))
	t.Cleanup(func() {
		_ = os.Remove(savedFile)
		_ = os.Remove(questionUploadDir)
		_ = os.Remove("uploads")
	})

	serveRec := httptest.NewRecorder()
	handler.ServeHTTP(serveRec, httptest.NewRequest(http.MethodGet, env.Data.ImageURL, nil))
	if serveRec.Code != http.StatusOK {
		t.Fatalf("expected 200 serving uploaded image, got %d", serveRec.Code)
	}

	// Path traversal filename rejected cleanly.
	travRec := httptest.NewRecorder()
	handler.ServeHTTP(travRec, httptest.NewRequest(http.MethodGet, "/uploads/questions/..%2F..%2Fgo.mod", nil))
	if travRec.Code != http.StatusNotFound {
		t.Fatalf("expected 404 on traversal attempt, got %d", travRec.Code)
	}
}

func TestAdminSKDConfig(t *testing.T) {
	fs := newFakeStore()
	fs.sessionsByTok[auth.HashToken("sa-tok")] = auth.User{ID: "sa-1", RoleID: auth.RoleIDSuperAdmin, Role: auth.RoleSuperAdmin}
	fs.sessionsByTok[auth.HashToken("u-tok")] = auth.User{ID: "u-1", RoleID: auth.RoleIDUser, Role: auth.RoleUser}

	handler := NewHandler(config.Config{}, slog.New(slog.NewTextHandler(io.Discard, nil)), fs)

	sendReq := func(method, path, body, tok string) *httptest.ResponseRecorder {
		req := httptest.NewRequest(method, path, strings.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
		if tok != "" {
			req.AddCookie(&http.Cookie{Name: auth.SessionCookieName, Value: tok})
		}
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, req)
		return rec
	}

	validBody := `{"formation":"Cumlaude","duration_minutes":95,"twk_count":25,"twk_pg":60,"tiu_count":30,"tiu_pg":85,"tkp_count":45,"tkp_pg":170}`

	// Auth boundaries: unauthenticated -> 401, regular user -> 403.
	if rec := sendReq(http.MethodGet, "/api/admin/skd-config", "", ""); rec.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401 unauthenticated GET, got %d", rec.Code)
	}
	if rec := sendReq(http.MethodPut, "/api/admin/skd-config", validBody, ""); rec.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401 unauthenticated PUT, got %d", rec.Code)
	}
	if rec := sendReq(http.MethodGet, "/api/admin/skd-config", "", "u-tok"); rec.Code != http.StatusForbidden {
		t.Fatalf("expected 403 regular user GET, got %d", rec.Code)
	}
	if rec := sendReq(http.MethodPut, "/api/admin/skd-config", validBody, "u-tok"); rec.Code != http.StatusForbidden {
		t.Fatalf("expected 403 regular user PUT, got %d", rec.Code)
	}

	// Superadmin GET -> 200.
	if rec := sendReq(http.MethodGet, "/api/admin/skd-config", "", "sa-tok"); rec.Code != http.StatusOK {
		t.Fatalf("expected 200 superadmin GET, got %d: %s", rec.Code, rec.Body.String())
	}

	// Boundary validation errors -> 400.
	invalidPayloads := []struct {
		name string
		body string
	}{
		{"short formation", `{"formation":"A","duration_minutes":100,"twk_count":30,"twk_pg":65,"tiu_count":35,"tiu_pg":80,"tkp_count":45,"tkp_pg":166}`},
		{"duration too low", `{"formation":"Umum","duration_minutes":5,"twk_count":30,"twk_pg":65,"tiu_count":35,"tiu_pg":80,"tkp_count":45,"tkp_pg":166}`},
		{"zero question count", `{"formation":"Umum","duration_minutes":100,"twk_count":0,"twk_pg":0,"tiu_count":35,"tiu_pg":80,"tkp_count":45,"tkp_pg":166}`},
		{"twk pg exceeds max", `{"formation":"Umum","duration_minutes":100,"twk_count":30,"twk_pg":151,"tiu_count":35,"tiu_pg":80,"tkp_count":45,"tkp_pg":166}`},
		{"negative tkp pg", `{"formation":"Umum","duration_minutes":100,"twk_count":30,"twk_pg":65,"tiu_count":35,"tiu_pg":80,"tkp_count":45,"tkp_pg":-1}`},
	}
	for _, tc := range invalidPayloads {
		rec := sendReq(http.MethodPut, "/api/admin/skd-config", tc.body, "sa-tok")
		if rec.Code != http.StatusBadRequest {
			t.Fatalf("%s: expected 400, got %d: %s", tc.name, rec.Code, rec.Body.String())
		}
	}

	// Valid update -> 200 and reflected on public GET /api/skd-config.
	putRec := sendReq(http.MethodPut, "/api/admin/skd-config", validBody, "sa-tok")
	if putRec.Code != http.StatusOK {
		t.Fatalf("expected 200 valid PUT, got %d: %s", putRec.Code, putRec.Body.String())
	}

	pubRec := sendReq(http.MethodGet, "/api/skd-config", "", "")
	if pubRec.Code != http.StatusOK {
		t.Fatalf("expected 200 public GET, got %d", pubRec.Code)
	}
	var env struct {
		Data store.SKDConfig `json:"data"`
	}
	if err := json.Unmarshal(pubRec.Body.Bytes(), &env); err != nil {
		t.Fatalf("invalid json: %v", err)
	}
	if env.Data.Formation != "Cumlaude" || env.Data.DurationMinutes != 95 || env.Data.TotalQuestions != 100 || env.Data.TotalMaxScore != 500 {
		t.Fatalf("unexpected updated config: %+v", env.Data)
	}
	if env.Data.Subtests[0].PassingGrade != 60 || env.Data.Subtests[1].PassingGrade != 85 || env.Data.Subtests[2].PassingGrade != 170 {
		t.Fatalf("unexpected updated passing grades: %+v", env.Data.Subtests)
	}

	// Active package validation & in-use guard.
	fs.packages["pkg-active"] = store.QuestionPackageEntry{ID: "pkg-active", Title: "TO Sesi 1", IsActive: domain.QuestionStatusActive}
	fs.packages["pkg-pending"] = store.QuestionPackageEntry{ID: "pkg-pending", Title: "TO Draft", IsActive: domain.QuestionStatusPending}

	if rec := sendReq(http.MethodPut, "/api/admin/skd-config", `{"formation":"Umum","duration_minutes":100,"twk_count":30,"twk_pg":65,"tiu_count":35,"tiu_pg":80,"tkp_count":45,"tkp_pg":166,"active_package_id":"pkg-pending"}`, "sa-tok"); rec.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 for pending active_package_id, got %d: %s", rec.Code, rec.Body.String())
	}
	if rec := sendReq(http.MethodPut, "/api/admin/skd-config", `{"formation":"Umum","duration_minutes":100,"twk_count":30,"twk_pg":65,"tiu_count":35,"tiu_pg":80,"tkp_count":45,"tkp_pg":166,"active_package_id":"missing-pkg"}`, "sa-tok"); rec.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 for missing active_package_id, got %d: %s", rec.Code, rec.Body.String())
	}
	if rec := sendReq(http.MethodPut, "/api/admin/skd-config", `{"formation":"Umum","duration_minutes":100,"twk_count":30,"twk_pg":65,"tiu_count":35,"tiu_pg":80,"tkp_count":45,"tkp_pg":166,"active_package_id":"pkg-active"}`, "sa-tok"); rec.Code != http.StatusOK {
		t.Fatalf("expected 200 setting active package, got %d: %s", rec.Code, rec.Body.String())
	}

	// Guard: deactivating or deleting the active TO package returns 409 Conflict.
	if rec := sendReq(http.MethodPatch, "/api/admin/packages/pkg-active/status", `{"is_active":2,"review_note":"revisi"}`, "sa-tok"); rec.Code != http.StatusConflict {
		t.Fatalf("expected 409 when deactivating active TO package, got %d: %s", rec.Code, rec.Body.String())
	}
	if rec := sendReq(http.MethodPost, "/api/admin/packages/bulk-delete", `{"ids":["pkg-active"]}`, "sa-tok"); rec.Code != http.StatusConflict {
		t.Fatalf("expected 409 when deleting active TO package, got %d: %s", rec.Code, rec.Body.String())
	}

	// Leaderboard forwards package_id filter.
	if rec := sendReq(http.MethodGet, "/api/leaderboard?mode=tryout_skd&package_id=pkg-active", "", ""); rec.Code != http.StatusOK {
		t.Fatalf("expected 200 leaderboard with package_id, got %d", rec.Code)
	}
	if fs.lastLBPkg != "pkg-active" {
		t.Fatalf("expected leaderboard filter pkg-active, got %q", fs.lastLBPkg)
	}
}

func TestApprovedPackagesAndSessionPackageSelection(t *testing.T) {
	fs := newFakeStore()
	fs.sessionsByTok[auth.HashToken("u-tok")] = auth.User{
		ID: "u-1", Name: "Peserta", RoleID: auth.RoleIDUser, Role: auth.RoleUser,
	}
	creatorName := "Budi Santoso"
	fs.packages["pkg-ok"] = store.QuestionPackageEntry{
		ID:              "pkg-ok",
		Title:           "Paket Latihan 1",
		Description:     "Kumpulan soal SKD lengkap",
		DurationMinutes: 95,
		TWKCount:        30,
		TIUCount:        35,
		TKPCount:        45,
		TotalQuestions:  110,
		CreatorName:     &creatorName,
		IsActive:        domain.QuestionStatusActive,
		CreatedAt:       config.Now(),
	}
	fs.packages["pkg-pending"] = store.QuestionPackageEntry{
		ID:       "pkg-pending",
		Title:    "Paket Menunggu",
		IsActive: domain.QuestionStatusPending,
	}
	fs.packages["pkg-rev"] = store.QuestionPackageEntry{
		ID:       "pkg-rev",
		Title:    "Paket Revisi",
		IsActive: domain.QuestionStatusRevision,
	}

	h := NewHandler(config.Config{SessionTTLHours: 24}, slog.New(slog.NewTextHandler(io.Discard, nil)), fs)
	sendReq := func(method, target, body, tok string) *httptest.ResponseRecorder {
		var reader io.Reader
		if body != "" {
			reader = strings.NewReader(body)
		}
		req := httptest.NewRequest(method, target, reader)
		req.Header.Set("Content-Type", "application/json")
		if tok != "" {
			req.AddCookie(&http.Cookie{Name: auth.SessionCookieName, Value: tok})
		}
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		return rec
	}

	// Unauthenticated -> 401.
	if rec := sendReq(http.MethodGet, "/api/packages", "", ""); rec.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401 for unauthenticated GET /api/packages, got %d", rec.Code)
	}

	// Authenticated -> 200 with only approved packages and creator_name included.
	rec := sendReq(http.MethodGet, "/api/packages", "", "u-tok")
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200 GET /api/packages, got %d: %s", rec.Code, rec.Body.String())
	}
	var env struct {
		Data struct {
			Packages []store.PublicQuestionPackageEntry `json:"packages"`
		} `json:"data"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &env); err != nil {
		t.Fatalf("invalid json: %v", err)
	}
	if len(env.Data.Packages) != 1 {
		t.Fatalf("expected exactly 1 approved package, got %d: %+v", len(env.Data.Packages), env.Data.Packages)
	}
	if env.Data.Packages[0].ID != "pkg-ok" || env.Data.Packages[0].CreatorName != "Budi Santoso" {
		t.Fatalf("unexpected package payload: %+v", env.Data.Packages[0])
	}

	// Creating session with approved package_id -> 201.
	if rec := sendReq(http.MethodPost, "/api/sessions", `{"mode":"tryout_skd","package_id":"pkg-ok"}`, "u-tok"); rec.Code != http.StatusCreated {
		t.Fatalf("expected 201 creating session with approved package, got %d: %s", rec.Code, rec.Body.String())
	}
	if fs.lastCreateParams.PackageID != "pkg-ok" {
		t.Fatalf("expected package_id pkg-ok forwarded, got %q", fs.lastCreateParams.PackageID)
	}

	// Creating session with pending or unknown package_id -> 404.
	if rec := sendReq(http.MethodPost, "/api/sessions", `{"mode":"tryout_skd","package_id":"pkg-pending"}`, "u-tok"); rec.Code != http.StatusNotFound {
		t.Fatalf("expected 404 for pending package_id, got %d: %s", rec.Code, rec.Body.String())
	}
	// Practice mode cannot take package_id -> 400.
	if rec := sendReq(http.MethodPost, "/api/sessions", `{"mode":"practice","category":"TWK","package_id":"pkg-ok"}`, "u-tok"); rec.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 for practice mode with package_id, got %d: %s", rec.Code, rec.Body.String())
	}
	// Overly long package_id -> 400.
	if rec := sendReq(http.MethodPost, "/api/sessions", `{"mode":"tryout_skd","package_id":"`+strings.Repeat("a", 37)+`"}`, "u-tok"); rec.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 for overly long package_id, got %d: %s", rec.Code, rec.Body.String())
	}
}

func TestGlobalRateLimitAndRetryAfter(t *testing.T) {
	fs := newFakeStore()
	handler := newTestHandler(fs)

	// Hit the general endpoint up to globalRateLimitPerMinute; all should succeed.
	for i := 0; i < globalRateLimitPerMinute; i++ {
		req := httptest.NewRequest(http.MethodGet, "/api/skd-config", nil)
		req.RemoteAddr = "203.0.113.50:12345"
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, req)
		if rec.Code != http.StatusOK {
			t.Fatalf("request %d expected 200, got %d", i+1, rec.Code)
		}
	}

	// Next request from same IP must return 429 with Retry-After and CORS header.
	blockedReq := httptest.NewRequest(http.MethodGet, "/api/skd-config", nil)
	blockedReq.RemoteAddr = "203.0.113.50:12345"
	blockedReq.Header.Set("Origin", "http://localhost:5173")
	blockedRec := httptest.NewRecorder()
	handler.ServeHTTP(blockedRec, blockedReq)
	if blockedRec.Code != http.StatusTooManyRequests {
		t.Fatalf("expected 429 after exceeding global limit, got %d", blockedRec.Code)
	}
	retryAfter, err := strconv.Atoi(blockedRec.Header().Get("Retry-After"))
	if err != nil || retryAfter < 1 {
		t.Fatalf("expected positive integer Retry-After header, got %q", blockedRec.Header().Get("Retry-After"))
	}
	if blockedRec.Header().Get("Access-Control-Allow-Origin") != "http://localhost:5173" {
		t.Fatalf("expected CORS header on 429 response, got %q", blockedRec.Header().Get("Access-Control-Allow-Origin"))
	}

	// /api/health and OPTIONS preflight must bypass the global rate limit.
	healthReq := httptest.NewRequest(http.MethodGet, "/api/health", nil)
	healthReq.RemoteAddr = "203.0.113.50:12345"
	healthRec := httptest.NewRecorder()
	handler.ServeHTTP(healthRec, healthReq)
	if healthRec.Code != http.StatusOK {
		t.Fatalf("expected /api/health to bypass rate limit, got %d", healthRec.Code)
	}

	optReq := httptest.NewRequest(http.MethodOptions, "/api/skd-config", nil)
	optReq.RemoteAddr = "203.0.113.50:12345"
	optReq.Header.Set("Origin", "http://localhost:5173")
	optRec := httptest.NewRecorder()
	handler.ServeHTTP(optRec, optReq)
	if optRec.Code != http.StatusNoContent {
		t.Fatalf("expected OPTIONS preflight to bypass rate limit, got %d", optRec.Code)
	}

	// A different IP must remain unaffected.
	otherReq := httptest.NewRequest(http.MethodGet, "/api/skd-config", nil)
	otherReq.RemoteAddr = "203.0.113.51:12345"
	otherRec := httptest.NewRecorder()
	handler.ServeHTTP(otherRec, otherReq)
	if otherRec.Code != http.StatusOK {
		t.Fatalf("expected different IP to be allowed, got %d", otherRec.Code)
	}

	// Login limit must return Retry-After without blocking register from the same IP.
	for i := 0; i < authRateLimitPerMinute; i++ {
		lReq := httptest.NewRequest(http.MethodPost, "/api/auth/login", strings.NewReader(`{"email":"x@example.com","password":"wrongpassword"}`))
		lReq.Header.Set("Content-Type", "application/json")
		lReq.RemoteAddr = "203.0.113.60:22222"
		lRec := httptest.NewRecorder()
		handler.ServeHTTP(lRec, lReq)
	}
	loginBlockedReq := httptest.NewRequest(http.MethodPost, "/api/auth/login", strings.NewReader(`{"email":"x@example.com","password":"wrongpassword"}`))
	loginBlockedReq.Header.Set("Content-Type", "application/json")
	loginBlockedReq.RemoteAddr = "203.0.113.60:22222"
	loginBlockedRec := httptest.NewRecorder()
	handler.ServeHTTP(loginBlockedRec, loginBlockedReq)
	if loginBlockedRec.Code != http.StatusTooManyRequests {
		t.Fatalf("expected 429 on login limit, got %d", loginBlockedRec.Code)
	}
	if loginBlockedRec.Header().Get("Retry-After") == "" {
		t.Fatalf("expected Retry-After header on login 429 response")
	}

	regReq := httptest.NewRequest(http.MethodPost, "/api/auth/register", strings.NewReader(`{"name":"Baru","email":"baru-rl@example.com","password":"password123"}`))
	regReq.Header.Set("Content-Type", "application/json")
	regReq.RemoteAddr = "203.0.113.60:22222"
	regRec := httptest.NewRecorder()
	handler.ServeHTTP(regRec, regReq)
	if regRec.Code != http.StatusCreated {
		t.Fatalf("expected register to use separate bucket and return 201, got %d: %s", regRec.Code, regRec.Body.String())
	}
}

func TestAdminCreateQuestionAutoGeneratesUniqueID(t *testing.T) {
	fs := newFakeStore()
	fs.sessionsByTok[auth.HashToken("sa-tok")] = auth.User{ID: "sa-1", Name: "Super", Email: "sa@example.com", RoleID: auth.RoleIDSuperAdmin, Role: auth.RoleSuperAdmin}
	handler := newTestHandler(fs)

	body := `{"category":"TWK","topic":"Pancasila","difficulty":"easy","prompt":"Apa lambang negara Indonesia yang sah?","options":[{"key":"A","text":"Garuda Pancasila","score":5},{"key":"B","text":"Bintang","score":0},{"key":"C","text":"Rantai","score":0},{"key":"D","text":"Pohon Beringin","score":0},{"key":"E","text":"Padi dan Kapas","score":0}],"explanation":"Lambang negara Indonesia adalah Garuda Pancasila."}`

	createOne := func() string {
		t.Helper()
		req := httptest.NewRequest(http.MethodPost, "/api/admin/questions", strings.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
		req.AddCookie(&http.Cookie{Name: auth.SessionCookieName, Value: "sa-tok"})
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, req)
		if rec.Code != http.StatusCreated {
			t.Fatalf("expected 201 creating question without id, got %d: %s", rec.Code, rec.Body.String())
		}
		var env struct {
			Data struct {
				Question struct {
					ID string `json:"id"`
				} `json:"question"`
			} `json:"data"`
		}
		if err := json.Unmarshal(rec.Body.Bytes(), &env); err != nil {
			t.Fatalf("invalid json response: %v", err)
		}
		if !questionIDPattern.MatchString(env.Data.Question.ID) {
			t.Fatalf("generated id %q does not match questionIDPattern", env.Data.Question.ID)
		}
		return env.Data.Question.ID
	}

	id1 := createOne()
	id2 := createOne()
	if id1 == id2 {
		t.Fatalf("expected unique generated IDs, got %q twice", id1)
	}
}

func TestOnboardingCompleteFlow(t *testing.T) {
	fs := newFakeStore()
	handler := newTestHandler(fs)

	// Unauthenticated request must be rejected with 401.
	unauthReq := httptest.NewRequest(http.MethodPost, "/api/auth/onboarding/complete", nil)
	unauthRec := httptest.NewRecorder()
	handler.ServeHTTP(unauthRec, unauthReq)
	if unauthRec.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401 for unauthenticated onboarding complete, got %d", unauthRec.Code)
	}

	// Register a fresh user; onboarding_completed_at should start as nil.
	regReq := httptest.NewRequest(http.MethodPost, "/api/auth/register", strings.NewReader(`{"name":"Siti Baru","email":"siti@example.com","password":"password123"}`))
	regReq.Header.Set("Content-Type", "application/json")
	regRec := httptest.NewRecorder()
	handler.ServeHTTP(regRec, regReq)
	if regRec.Code != http.StatusCreated {
		t.Fatalf("expected 201 on register, got %d: %s", regRec.Code, regRec.Body.String())
	}

	var regEnv struct {
		Data struct {
			User auth.User `json:"user"`
		} `json:"data"`
	}
	if err := json.Unmarshal(regRec.Body.Bytes(), &regEnv); err != nil {
		t.Fatalf("invalid register json: %v", err)
	}
	if regEnv.Data.User.OnboardingCompletedAt != nil {
		t.Fatalf("expected nil onboarding_completed_at for new user, got %v", regEnv.Data.User.OnboardingCompletedAt)
	}

	cookies := regRec.Result().Cookies()
	if len(cookies) == 0 {
		t.Fatalf("expected session cookie on register")
	}

	// Complete onboarding once.
	completeReq := httptest.NewRequest(http.MethodPost, "/api/auth/onboarding/complete", nil)
	completeReq.AddCookie(cookies[0])
	completeRec := httptest.NewRecorder()
	handler.ServeHTTP(completeRec, completeReq)
	if completeRec.Code != http.StatusOK {
		t.Fatalf("expected 200 on complete onboarding, got %d: %s", completeRec.Code, completeRec.Body.String())
	}
	var completeEnv struct {
		Data struct {
			OnboardingCompletedAt *time.Time `json:"onboarding_completed_at"`
		} `json:"data"`
	}
	if err := json.Unmarshal(completeRec.Body.Bytes(), &completeEnv); err != nil {
		t.Fatalf("invalid complete json: %v", err)
	}
	if completeEnv.Data.OnboardingCompletedAt == nil {
		t.Fatalf("expected non-nil onboarding_completed_at after completion")
	}

	// Subsequent /api/auth/me must carry the completed timestamp.
	meReq := httptest.NewRequest(http.MethodGet, "/api/auth/me", nil)
	meReq.AddCookie(cookies[0])
	meRec := httptest.NewRecorder()
	handler.ServeHTTP(meRec, meReq)
	if meRec.Code != http.StatusOK {
		t.Fatalf("expected 200 on /api/auth/me, got %d", meRec.Code)
	}
	var meEnv struct {
		Data struct {
			User auth.User `json:"user"`
		} `json:"data"`
	}
	if err := json.Unmarshal(meRec.Body.Bytes(), &meEnv); err != nil {
		t.Fatalf("invalid /api/auth/me json: %v", err)
	}
	if meEnv.Data.User.OnboardingCompletedAt == nil {
		t.Fatalf("expected /api/auth/me to return onboarding_completed_at")
	}

	// Second call must be idempotent and return the same timestamp.
	repeatReq := httptest.NewRequest(http.MethodPost, "/api/auth/onboarding/complete", nil)
	repeatReq.AddCookie(cookies[0])
	repeatRec := httptest.NewRecorder()
	handler.ServeHTTP(repeatRec, repeatReq)
	if repeatRec.Code != http.StatusOK {
		t.Fatalf("expected 200 on repeat complete onboarding, got %d", repeatRec.Code)
	}
	var repeatEnv struct {
		Data struct {
			OnboardingCompletedAt *time.Time `json:"onboarding_completed_at"`
		} `json:"data"`
	}
	if err := json.Unmarshal(repeatRec.Body.Bytes(), &repeatEnv); err != nil {
		t.Fatalf("invalid repeat complete json: %v", err)
	}
	if repeatEnv.Data.OnboardingCompletedAt == nil || !repeatEnv.Data.OnboardingCompletedAt.Equal(*completeEnv.Data.OnboardingCompletedAt) {
		t.Fatalf("expected idempotent onboarding_completed_at %v, got %v", completeEnv.Data.OnboardingCompletedAt, repeatEnv.Data.OnboardingCompletedAt)
	}
}

func TestSaveAnswersBatch(t *testing.T) {
	st := newFakeStore()
	st.sessionsByTok[auth.HashToken("tok-batch")] = auth.User{ID: "u-batch", Name: "Peserta", Email: "p@example.com", Role: auth.RoleUser}
	handler := NewHandler(config.Config{AllowedOrigins: []string{"http://localhost:5173"}}, slog.New(slog.NewTextHandler(io.Discard, nil)), st)

	send := func(token, body string) *httptest.ResponseRecorder {
		req := httptest.NewRequest(http.MethodPut, "/api/sessions/sess-1/answers", strings.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
		if token != "" {
			req.AddCookie(&http.Cookie{Name: auth.SessionCookieName, Value: token})
		}
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, req)
		return rec
	}

	if rec := send("", `{"answers":[{"question_id":"twk-001","selected_key":"A","is_flagged":false}]}`); rec.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401 without auth, got %d", rec.Code)
	}
	if rec := send("tok-batch", `{"answers":[]}`); rec.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 for empty answers, got %d", rec.Code)
	}
	if rec := send("tok-batch", `{"answers":[{"question_id":"twk-001","selected_key":"Z","is_flagged":false}]}`); rec.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 for invalid option key, got %d", rec.Code)
	}

	// Deduplicates duplicate question_id, keeping the latest entry.
	rec := send("tok-batch", `{"answers":[
		{"question_id":"twk-001","selected_key":"a","is_flagged":false},
		{"question_id":"twk-002","selected_key":null,"is_flagged":true},
		{"question_id":"twk-001","selected_key":"c","is_flagged":true}
	]}`)
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200 for valid batch, got %d: %s", rec.Code, rec.Body.String())
	}
	if len(st.lastBatch) != 2 {
		t.Fatalf("expected 2 deduplicated batch items, got %d", len(st.lastBatch))
	}
	if st.lastBatch[0].QuestionID != "twk-001" || st.lastBatch[0].SelectedKey == nil || *st.lastBatch[0].SelectedKey != "C" || !st.lastBatch[0].IsFlagged {
		t.Fatalf("unexpected deduped item[0]: %+v", st.lastBatch[0])
	}
	if st.lastBatch[1].QuestionID != "twk-002" || st.lastBatch[1].SelectedKey != nil || !st.lastBatch[1].IsFlagged {
		t.Fatalf("unexpected item[1]: %+v", st.lastBatch[1])
	}

	st.saveErr = store.ErrExpired
	if expRec := send("tok-batch", `{"answers":[{"question_id":"twk-001","selected_key":"B","is_flagged":false}]}`); expRec.Code != http.StatusConflict {
		t.Fatalf("expected 409 when expired, got %d", expRec.Code)
	}
}
