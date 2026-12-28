package store

import (
	"errors"
	"time"

	"github.com/Siputtttt/cat/backend/internal/domain"
)

var (
	ErrNotFound     = errors.New("not found")
	ErrDuplicate    = errors.New("duplicate record")
	ErrConflict     = errors.New("conflict")
	ErrForbidden    = errors.New("forbidden")
	ErrExpired      = errors.New("session expired")
	ErrNotActive    = errors.New("session is not active")
	ErrNoQuestions  = errors.New("no questions available")
	ErrInvalidInput = errors.New("invalid input")
	ErrPackageInUse = errors.New("package is active for tryout")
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
	Code               string          `json:"code"`
	Formation          string          `json:"formation"`
	DurationMinutes    int             `json:"duration_minutes"`
	TotalQuestions     int             `json:"total_questions"`
	TotalMaxScore      int             `json:"total_max_score"`
	Subtests           []SubtestConfig `json:"subtests"`
	ActivePackageID    *string         `json:"active_package_id"`
	ActivePackageTitle *string         `json:"active_package_title"`
	UpdatedAt          *time.Time      `json:"updated_at,omitempty"`
}

// SKDConfigUpdate contains validated fields allowed when updating an SKD configuration.
type SKDConfigUpdate struct {
	Formation       string  `json:"formation"`
	DurationMinutes int     `json:"duration_minutes"`
	TWKCount        int     `json:"twk_count"`
	TWKPG           int     `json:"twk_pg"`
	TIUCount        int     `json:"tiu_count"`
	TIUPG           int     `json:"tiu_pg"`
	TKPCount        int     `json:"tkp_count"`
	TKPPG           int     `json:"tkp_pg"`
	ActivePackageID *string `json:"active_package_id"`
}

// UserRow stores database user record including password hash (internal only).
type UserRow struct {
	ID                    string
	Name                  string
	Email                 string
	GoogleID              string
	AvatarURL             *string
	RoleID                uint8
	Role                  string
	PasswordHash          string
	OnboardingCompletedAt *time.Time
	CreatedAt             time.Time
}

// AnswerBatchItem represents one question answer update inside a batch sync request.
type AnswerBatchItem struct {
	QuestionID  string
	SelectedKey *string
	IsFlagged   bool
}

// AdminUserEntry represents a safe user record returned to superadmin management endpoints (never includes password_hash).
type AdminUserEntry struct {
	ID            string     `json:"id"`
	Name          string     `json:"name"`
	Email         string     `json:"email"`
	RoleID        uint8      `json:"role_id"`
	Role          string     `json:"role"`
	TotalSessions int        `json:"total_sessions"`
	CreatedAt     time.Time  `json:"created_at"`
	LastActiveAt  *time.Time `json:"last_active_at"`
}

// AdminCreateUserParams describes validated inputs to create a new user account from admin panel.
type AdminCreateUserParams struct {
	Name         string
	Email        string
	Role         string
	PasswordHash string
}

// AdminUpdateUserParams describes validated inputs to update an existing user account from admin panel.
type AdminUpdateUserParams struct {
	ID           string
	Name         string
	Email        string
	Role         string
	PasswordHash string
}

// AdminOverview summarizes high-level platform counts and traffic metrics for admin monitoring.
type AdminOverview struct {
	TotalUsers       int                 `json:"total_users"`
	SuperAdminCount  int                 `json:"superadmin_count"`
	RegularUserCount int                 `json:"regular_user_count"`
	TotalQuestions   int                 `json:"total_questions"`
	ActiveSessions   int                 `json:"active_sessions"`
	FinishedSessions int                 `json:"finished_sessions"`
	Range            string              `json:"range"`
	GeneratedAt      time.Time           `json:"generated_at"`
	TrafficSummary   TrafficSummary      `json:"traffic_summary"`
	TrafficSeries    []TrafficBucket     `json:"traffic_series"`
	TopUsers         []UserTrafficEntry  `json:"top_users"`
	TopIPs           []IPTrafficEntry    `json:"top_ips"`
	RecentAlerts     []TrafficAlertEntry `json:"recent_alerts"`
}

// TrafficLogInput represents a single sanitized HTTP request event to persist.
type TrafficLogInput struct {
	UserID        *string
	IPAddress     string
	Method        string
	Path          string
	StatusCode    int
	DurationMS    int
	IsRateLimited bool
	UserAgent     string
	CreatedAt     time.Time
}

// TrafficSummary holds aggregate traffic and security counters for a selected window.
type TrafficSummary struct {
	TotalRequests       int `json:"total_requests"`
	UniqueIPs           int `json:"unique_ips"`
	ActiveUsers         int `json:"active_users"`
	RateLimitedRequests int `json:"rate_limited_requests"`
	Error4xx            int `json:"error_4xx"`
	Error5xx            int `json:"error_5xx"`
	FailedLogins        int `json:"failed_logins"`
	ForbiddenProbes     int `json:"forbidden_probes"`
	AvgDurationMS       int `json:"avg_duration_ms"`
	SuspiciousIPCount   int `json:"suspicious_ip_count"`
}

// TrafficBucket represents one time bucket in the admin traffic chart.
type TrafficBucket struct {
	Bucket              string `json:"bucket"`
	Label               string `json:"label"`
	TotalRequests       int    `json:"total_requests"`
	RateLimitedRequests int    `json:"rate_limited_requests"`
	ErrorRequests       int    `json:"error_requests"`
}

// UserTrafficEntry summarizes request activity for a signed-in user.
type UserTrafficEntry struct {
	UserID       string    `json:"user_id"`
	UserName     string    `json:"user_name"`
	UserEmail    string    `json:"user_email"`
	UserRole     string    `json:"user_role"`
	RequestCount int       `json:"request_count"`
	UniqueIPs    int       `json:"unique_ips"`
	ErrorCount   int       `json:"error_count"`
	LastPath     string    `json:"last_path"`
	LastSeenAt   time.Time `json:"last_seen_at"`
}

// IPTrafficEntry summarizes request volume and spam/abuse signals per IP address.
type IPTrafficEntry struct {
	IPAddress        string    `json:"ip_address"`
	RequestCount     int       `json:"request_count"`
	RateLimitedCount int       `json:"rate_limited_count"`
	FailedLoginCount int       `json:"failed_login_count"`
	ForbiddenCount   int       `json:"forbidden_count"`
	ErrorCount       int       `json:"error_count"`
	UniqueUsers      int       `json:"unique_users"`
	TopPath          string    `json:"top_path"`
	LastSeenAt       time.Time `json:"last_seen_at"`
	RiskLevel        string    `json:"risk_level"`
}

// TrafficAlertEntry represents a recent rate-limited, unauthorized, forbidden, or 5xx event.
type TrafficAlertEntry struct {
	ID            int64     `json:"id"`
	IPAddress     string    `json:"ip_address"`
	UserID        *string   `json:"user_id"`
	UserName      *string   `json:"user_name"`
	Method        string    `json:"method"`
	Path          string    `json:"path"`
	StatusCode    int       `json:"status_code"`
	IsRateLimited bool      `json:"is_rate_limited"`
	DurationMS    int       `json:"duration_ms"`
	CreatedAt     time.Time `json:"created_at"`
}

// CreateSessionParams describes a new exam/practice session request.
type CreateSessionParams struct {
	UserID          string
	Mode            string
	PackageID       string
	CategoryFilter  string
	QuestionCount   int
	DurationMinutes int
}

// SessionSummary represents a lightweight session entry for lists and headers.
type SessionSummary struct {
	ID              string               `json:"id"`
	PackageID       *string              `json:"package_id"`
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

// LeaderboardPackageOption describes a package available for filtering Tryout SKD rankings.
type LeaderboardPackageOption struct {
	ID             string `json:"id"`
	Title          string `json:"title"`
	ParticipantCnt int    `json:"participant_count"`
	IsActiveTryout bool   `json:"is_active_tryout"`
}

// LeaderboardResponse wraps ranked entries plus optional current-user best result.
type LeaderboardResponse struct {
	Mode      string                     `json:"mode"`
	PackageID *string                    `json:"package_id"`
	Category  *string                    `json:"category"`
	Entries   []LeaderboardEntry         `json:"entries"`
	MyBest    *LeaderboardEntry          `json:"my_best"`
	Packages  []LeaderboardPackageOption `json:"packages"`
}

// AdminQuestionOption represents a single option with its score for admin management.
type AdminQuestionOption struct {
	Key   string `json:"key"`
	Text  string `json:"text"`
	Score int    `json:"score"`
}

// AdminQuestionEntry represents a full question record for admin management screens.
type AdminQuestionEntry struct {
	ID          string                `json:"id"`
	UserID      *string               `json:"user_id"`
	CreatorName *string               `json:"creator_name"`
	CreatorRole *string               `json:"creator_role"`
	Category    string                `json:"category"`
	Topic       string                `json:"topic"`
	Difficulty  string                `json:"difficulty"`
	Prompt      string                `json:"prompt"`
	ImageURL    *string               `json:"image_url"`
	Options     []AdminQuestionOption `json:"options"`
	Explanation string                `json:"explanation"`
	IsActive    int                   `json:"is_active"`
	ReviewNote  *string               `json:"review_note"`
	CreatedAt   time.Time             `json:"created_at"`
}

// QuestionCategoryQuota compares active question counts against the configured SKD target per subtest.
type QuestionCategoryQuota struct {
	Category string `json:"category"`
	Active   int    `json:"active"`
	Pending  int    `json:"pending"`
	Revision int    `json:"revision"`
	Inactive int    `json:"inactive"`
	Target   int    `json:"target"`
}

// QuestionCreatorOption represents an admin/creator account for superadmin filter dropdown.
type QuestionCreatorOption struct {
	ID   string `json:"id"`
	Name string `json:"name"`
	Role string `json:"role"`
}

// AdminQuestionFilter controls filtering and pagination for listing questions.
type AdminQuestionFilter struct {
	UserID     string
	Category   string
	Difficulty string
	IsActive   *int
	Search     string
	Limit      int
	Offset     int
}

// AdminQuestionsResponse wraps paginated questions, SKD quota summary, and optional creator filter options.
type AdminQuestionsResponse struct {
	Questions []AdminQuestionEntry    `json:"questions"`
	Total     int                     `json:"total"`
	Limit     int                     `json:"limit"`
	Offset    int                     `json:"offset"`
	Summary   []QuestionCategoryQuota `json:"summary"`
	Creators  []QuestionCreatorOption `json:"creators,omitempty"`
}

// PackageValidationError carries a safe, user-facing validation error for question packages.
type PackageValidationError struct {
	Message string
}

func (e *PackageValidationError) Error() string { return e.Message }

// QuestionPackageEntry represents one curated exam package in the Bank Soal menu.
type QuestionPackageEntry struct {
	ID              string    `json:"id"`
	UserID          *string   `json:"user_id"`
	CreatorName     *string   `json:"creator_name"`
	CreatorRole     *string   `json:"creator_role"`
	Title           string    `json:"title"`
	Description     string    `json:"description"`
	DurationMinutes int       `json:"duration_minutes"`
	QuestionIDs     []string  `json:"question_ids"`
	TWKCount        int       `json:"twk_count"`
	TIUCount        int       `json:"tiu_count"`
	TKPCount        int       `json:"tkp_count"`
	TotalQuestions  int       `json:"total_questions"`
	IsActive        int       `json:"is_active"`
	IsActiveTryout  bool      `json:"is_active_tryout"`
	ReviewNote      *string   `json:"review_note"`
	CreatedAt       time.Time `json:"created_at"`
}

// QuestionPackageInput carries validated fields to create or update a question package.
type QuestionPackageInput struct {
	Title           string
	Description     string
	DurationMinutes int
	QuestionIDs     []string
	IsActive        *int
	ReviewNote      *string
}

// QuestionPackageFilter controls filtering and pagination for listing packages.
type QuestionPackageFilter struct {
	UserID   string
	IsActive *int
	Search   string
	Limit    int
	Offset   int
}

// QuestionPackagesResponse wraps paginated packages, actor-scoped availability vs SKD target, and optional creators.
type QuestionPackagesResponse struct {
	Packages        []QuestionPackageEntry  `json:"packages"`
	Total           int                     `json:"total"`
	Limit           int                     `json:"limit"`
	Offset          int                     `json:"offset"`
	DefaultDuration int                     `json:"default_duration"`
	Availability    []QuestionCategoryQuota `json:"availability"`
	Creators        []QuestionCreatorOption `json:"creators,omitempty"`
}

// PublicQuestionPackageEntry exposes safe metadata for approved question packages shown in practice screens.
type PublicQuestionPackageEntry struct {
	ID              string    `json:"id"`
	Title           string    `json:"title"`
	Description     string    `json:"description"`
	DurationMinutes int       `json:"duration_minutes"`
	TWKCount        int       `json:"twk_count"`
	TIUCount        int       `json:"tiu_count"`
	TKPCount        int       `json:"tkp_count"`
	TotalQuestions  int       `json:"total_questions"`
	CreatorName     string    `json:"creator_name"`
	IsActiveTryout  bool      `json:"is_active_tryout"`
	CreatedAt       time.Time `json:"created_at"`
}

// PackagePoolQuestion is a lightweight question item shown inside the package builder modal.
type PackagePoolQuestion struct {
	ID          string  `json:"id"`
	Category    string  `json:"category"`
	Topic       string  `json:"topic"`
	Difficulty  string  `json:"difficulty"`
	Prompt      string  `json:"prompt"`
	CreatorName *string `json:"creator_name"`
}

// PackagePoolResponse returns selectable questions and SKD subtest targets for package creation/editing.
type PackagePoolResponse struct {
	Questions       []PackagePoolQuestion   `json:"questions"`
	Targets         []QuestionCategoryQuota `json:"targets"`
	DefaultDuration int                     `json:"default_duration"`
}
