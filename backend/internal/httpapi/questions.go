package httpapi

import (
	"errors"
	"net/http"
	"net/url"
	"regexp"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/Siputtttt/cat/backend/internal/auth"
	"github.com/Siputtttt/cat/backend/internal/domain"
	"github.com/Siputtttt/cat/backend/internal/store"
)

const maxReviewNoteRunes = 500

var questionIDPattern = regexp.MustCompile(`^[a-zA-Z0-9_-]{3,64}$`)

type questionPayloadRequest struct {
	ID          string               `json:"id"`
	Category    string               `json:"category"`
	Topic       string               `json:"topic"`
	Difficulty  string               `json:"difficulty"`
	Prompt      string               `json:"prompt"`
	ImageURL    *string              `json:"image_url"`
	Options     []domain.OptionInput `json:"options"`
	Explanation string               `json:"explanation"`
	IsActive    *int                 `json:"is_active"`
	ReviewNote  *string              `json:"review_note"`
}

func (s *apiServer) handleAdminListQuestions(w http.ResponseWriter, r *http.Request) {
	actor, _ := auth.UserFromContext(r.Context())
	isSuper := actor.Role == auth.RoleSuperAdmin
	q := r.URL.Query()

	filter := store.AdminQuestionFilter{
		Category:   strings.ToUpper(strings.TrimSpace(q.Get("category"))),
		Difficulty: strings.ToLower(strings.TrimSpace(q.Get("difficulty"))),
		Search:     strings.TrimSpace(q.Get("search")),
		Limit:      parseQuestionLimitParam(q.Get("limit")),
		Offset:     parseOffsetParam(q.Get("offset")),
	}

	if rawActive := strings.ToLower(strings.TrimSpace(q.Get("is_active"))); rawActive != "" {
		switch rawActive {
		case "0", "pending":
			v := domain.QuestionStatusPending
			filter.IsActive = &v
		case "1", "true", "active":
			v := domain.QuestionStatusActive
			filter.IsActive = &v
		case "2", "revision":
			v := domain.QuestionStatusRevision
			filter.IsActive = &v
		default:
			writeError(w, http.StatusBadRequest, ErrCodeBadRequest, "Filter status soal tidak valid.")
			return
		}
	}

	if isSuper {
		filter.UserID = strings.TrimSpace(q.Get("user_id"))
	} else {
		// Regular admin can strictly view only questions they created.
		filter.UserID = actor.ID
	}

	if filter.Category != "" && !domain.IsValidCategory(filter.Category) {
		writeError(w, http.StatusBadRequest, ErrCodeBadRequest, "Filter kategori tidak valid.")
		return
	}
	if filter.Difficulty != "" && filter.Difficulty != "easy" && filter.Difficulty != "medium" && filter.Difficulty != "hard" {
		writeError(w, http.StatusBadRequest, ErrCodeBadRequest, "Filter tingkat kesulitan tidak valid.")
		return
	}

	data, err := s.store.ListAdminQuestions(r.Context(), filter, isSuper)
	if err != nil {
		s.logger.Error("admin list questions failed", "error", err)
		writeError(w, http.StatusInternalServerError, ErrCodeInternal, "Gagal memuat daftar soal.")
		return
	}
	writeSuccess(w, http.StatusOK, "Daftar soal berhasil dimuat.", data)
}

func (s *apiServer) handleAdminCreateQuestion(w http.ResponseWriter, r *http.Request) {
	actor, _ := auth.UserFromContext(r.Context())
	isSuper := actor.Role == auth.RoleSuperAdmin

	var req questionPayloadRequest
	if err := readJSON(w, r, &req); err != nil {
		writeError(w, http.StatusBadRequest, ErrCodeBadRequest, "Format data soal tidak valid.")
		return
	}

	rawID := strings.TrimSpace(req.ID)
	if rawID == "" {
		generatedID, err := auth.NewID()
		if err != nil {
			s.logger.Error("failed generating question id", "error", err)
			writeError(w, http.StatusInternalServerError, ErrCodeInternal, "Gagal membuat ID soal.")
			return
		}
		rawID = generatedID
	}

	q, errMsg := validateAndNormalizeQuestionRequest(rawID, req)
	if errMsg != "" {
		writeError(w, http.StatusBadRequest, ErrCodeBadRequest, errMsg)
		return
	}

	reviewNote, noteErr := validateReviewNote(req.ReviewNote)
	if noteErr != "" {
		writeError(w, http.StatusBadRequest, ErrCodeBadRequest, noteErr)
		return
	}

	// Always derive creator user_id from the authenticated session, never from client input.
	uid := actor.ID
	q.UserID = &uid

	status := domain.QuestionStatusPending
	if isSuper {
		status = domain.QuestionStatusActive
		if req.IsActive != nil {
			if !domain.IsValidQuestionStatus(*req.IsActive) {
				writeError(w, http.StatusBadRequest, ErrCodeBadRequest, "Status soal harus 0 (Menunggu Cek), 1 (Aktif), atau 2 (Perlu Revisi).")
				return
			}
			status = *req.IsActive
		}
	} else if req.IsActive != nil && *req.IsActive != domain.QuestionStatusPending {
		writeError(w, http.StatusForbidden, ErrCodeForbidden, "Soal baru dari pengguna harus menunggu pengecekan superadmin.")
		return
	} else {
		reviewNote = nil
	}

	created, err := s.store.CreateAdminQuestion(r.Context(), q, status, reviewNote)
	switch {
	case errors.Is(err, store.ErrDuplicate):
		writeError(w, http.StatusConflict, ErrCodeConflict, "ID soal sudah digunakan. Gunakan ID lain.")
	case errors.Is(err, store.ErrInvalidInput):
		writeError(w, http.StatusBadRequest, ErrCodeBadRequest, "Data soal tidak memenuhi aturan validasi.")
	case err != nil:
		s.logger.Error("admin create question failed", "error", err)
		writeError(w, http.StatusInternalServerError, ErrCodeInternal, "Gagal menambahkan soal.")
	default:
		msg := "Soal berhasil ditambahkan dan menunggu pengecekan superadmin."
		if created.IsActive == domain.QuestionStatusActive {
			msg = "Soal berhasil ditambahkan dan langsung aktif."
		}
		writeSuccess(w, http.StatusCreated, msg, map[string]any{"question": created})
	}
}

func (s *apiServer) handleAdminUpdateQuestion(w http.ResponseWriter, r *http.Request) {
	actor, _ := auth.UserFromContext(r.Context())
	isSuper := actor.Role == auth.RoleSuperAdmin
	targetID := strings.TrimSpace(r.PathValue("id"))
	if !questionIDPattern.MatchString(targetID) {
		writeError(w, http.StatusBadRequest, ErrCodeBadRequest, "ID soal tidak valid.")
		return
	}

	var req questionPayloadRequest
	if err := readJSON(w, r, &req); err != nil {
		writeError(w, http.StatusBadRequest, ErrCodeBadRequest, "Format data soal tidak valid.")
		return
	}

	q, errMsg := validateAndNormalizeQuestionRequest(targetID, req)
	if errMsg != "" {
		writeError(w, http.StatusBadRequest, ErrCodeBadRequest, errMsg)
		return
	}

	reviewNote, noteErr := validateReviewNote(req.ReviewNote)
	if noteErr != "" {
		writeError(w, http.StatusBadRequest, ErrCodeBadRequest, noteErr)
		return
	}

	if req.IsActive != nil {
		if !domain.IsValidQuestionStatus(*req.IsActive) {
			writeError(w, http.StatusBadRequest, ErrCodeBadRequest, "Status soal harus 0 (Menunggu Cek), 1 (Aktif), atau 2 (Perlu Revisi).")
			return
		}
		if !isSuper && *req.IsActive != domain.QuestionStatusPending {
			writeError(w, http.StatusForbidden, ErrCodeForbidden, "Hanya superadmin yang dapat mengaktifkan atau meminta revisi soal.")
			return
		}
	}
	if !isSuper {
		reviewNote = nil
	}

	updated, err := s.store.UpdateAdminQuestion(r.Context(), q, req.IsActive, reviewNote, actor.ID, isSuper)
	switch {
	case errors.Is(err, store.ErrNotFound):
		writeError(w, http.StatusNotFound, ErrCodeNotFound, "Soal tidak ditemukan.")
	case errors.Is(err, store.ErrForbidden):
		writeError(w, http.StatusForbidden, ErrCodeForbidden, "Anda hanya dapat mengubah soal yang Anda buat.")
	case errors.Is(err, store.ErrInvalidInput):
		writeError(w, http.StatusBadRequest, ErrCodeBadRequest, "Data soal tidak memenuhi aturan validasi.")
	case err != nil:
		s.logger.Error("admin update question failed", "error", err)
		writeError(w, http.StatusInternalServerError, ErrCodeInternal, "Gagal memperbarui soal.")
	default:
		msg := "Soal berhasil diperbarui."
		if !isSuper {
			msg = "Soal diperbarui dan diajukan ulang untuk pengecekan superadmin."
		}
		writeSuccess(w, http.StatusOK, msg, map[string]any{"question": updated})
	}
}

func (s *apiServer) handleAdminSetQuestionStatus(w http.ResponseWriter, r *http.Request) {
	actor, _ := auth.UserFromContext(r.Context())
	isSuper := actor.Role == auth.RoleSuperAdmin
	targetID := strings.TrimSpace(r.PathValue("id"))
	if !questionIDPattern.MatchString(targetID) {
		writeError(w, http.StatusBadRequest, ErrCodeBadRequest, "ID soal tidak valid.")
		return
	}

	var req struct {
		IsActive   *int    `json:"is_active"`
		ReviewNote *string `json:"review_note"`
	}
	if err := readJSON(w, r, &req); err != nil || req.IsActive == nil {
		writeError(w, http.StatusBadRequest, ErrCodeBadRequest, "Status is_active wajib diisi (0, 1, atau 2).")
		return
	}
	if !domain.IsValidQuestionStatus(*req.IsActive) {
		writeError(w, http.StatusBadRequest, ErrCodeBadRequest, "Status soal harus 0 (Menunggu Cek), 1 (Aktif), atau 2 (Perlu Revisi).")
		return
	}
	if !isSuper && *req.IsActive != domain.QuestionStatusPending {
		writeError(w, http.StatusForbidden, ErrCodeForbidden, "Hanya superadmin yang dapat mengaktifkan atau meminta revisi soal.")
		return
	}

	reviewNote, noteErr := validateReviewNote(req.ReviewNote)
	if noteErr != "" {
		writeError(w, http.StatusBadRequest, ErrCodeBadRequest, noteErr)
		return
	}

	updated, err := s.store.SetAdminQuestionStatus(r.Context(), targetID, *req.IsActive, reviewNote, actor.ID, isSuper)
	switch {
	case errors.Is(err, store.ErrNotFound):
		writeError(w, http.StatusNotFound, ErrCodeNotFound, "Soal tidak ditemukan.")
	case errors.Is(err, store.ErrForbidden):
		writeError(w, http.StatusForbidden, ErrCodeForbidden, "Anda tidak memiliki izin mengubah status soal ini.")
	case err != nil:
		s.logger.Error("admin set question status failed", "error", err)
		writeError(w, http.StatusInternalServerError, ErrCodeInternal, "Gagal memperbarui status soal.")
	default:
		writeSuccess(w, http.StatusOK, questionStatusMessage(updated.IsActive, false), map[string]any{"question": updated})
	}
}

func (s *apiServer) handleAdminDeleteQuestion(w http.ResponseWriter, r *http.Request) {
	actor, _ := auth.UserFromContext(r.Context())
	targetID := strings.TrimSpace(r.PathValue("id"))
	if !questionIDPattern.MatchString(targetID) {
		writeError(w, http.StatusBadRequest, ErrCodeBadRequest, "ID soal tidak valid.")
		return
	}

	err := s.store.DeleteAdminQuestion(r.Context(), targetID, actor.ID, actor.Role == auth.RoleSuperAdmin)
	switch {
	case errors.Is(err, store.ErrNotFound):
		writeError(w, http.StatusNotFound, ErrCodeNotFound, "Soal tidak ditemukan.")
	case errors.Is(err, store.ErrForbidden):
		writeError(w, http.StatusForbidden, ErrCodeForbidden, "Anda hanya dapat menghapus soal yang Anda buat.")
	case err != nil:
		s.logger.Error("admin delete question failed", "error", err)
		writeError(w, http.StatusInternalServerError, ErrCodeInternal, "Gagal menghapus soal.")
	default:
		writeSuccess(w, http.StatusOK, "Soal berhasil dihapus.", map[string]string{"id": targetID})
	}
}

func (s *apiServer) handleAdminBulkSetQuestionStatus(w http.ResponseWriter, r *http.Request) {
	actor, _ := auth.UserFromContext(r.Context())
	isSuper := actor.Role == auth.RoleSuperAdmin
	var req struct {
		IDs        []string `json:"ids"`
		IsActive   *int     `json:"is_active"`
		ReviewNote *string  `json:"review_note"`
	}
	if err := readJSON(w, r, &req); err != nil || req.IsActive == nil {
		writeError(w, http.StatusBadRequest, ErrCodeBadRequest, "Format ids dan is_active wajib diisi (0, 1, atau 2).")
		return
	}
	if !domain.IsValidQuestionStatus(*req.IsActive) {
		writeError(w, http.StatusBadRequest, ErrCodeBadRequest, "Status soal harus 0 (Menunggu Cek), 1 (Aktif), atau 2 (Perlu Revisi).")
		return
	}
	if !isSuper && *req.IsActive != domain.QuestionStatusPending {
		writeError(w, http.StatusForbidden, ErrCodeForbidden, "Hanya superadmin yang dapat mengaktifkan atau meminta revisi soal.")
		return
	}

	reviewNote, noteErr := validateReviewNote(req.ReviewNote)
	if noteErr != "" {
		writeError(w, http.StatusBadRequest, ErrCodeBadRequest, noteErr)
		return
	}

	ids, errMsg := validateBulkQuestionIDs(req.IDs)
	if errMsg != "" {
		writeError(w, http.StatusBadRequest, ErrCodeBadRequest, errMsg)
		return
	}

	affected, err := s.store.BulkSetAdminQuestionsStatus(r.Context(), ids, *req.IsActive, reviewNote, actor.ID, isSuper)
	switch {
	case errors.Is(err, store.ErrNotFound):
		writeError(w, http.StatusNotFound, ErrCodeNotFound, "Sebagian atau seluruh soal tidak ditemukan.")
	case errors.Is(err, store.ErrForbidden):
		writeError(w, http.StatusForbidden, ErrCodeForbidden, "Anda tidak memiliki izin mengubah status soal ini.")
	case err != nil:
		s.logger.Error("admin bulk set question status failed", "error", err)
		writeError(w, http.StatusInternalServerError, ErrCodeInternal, "Gagal memperbarui status soal terpilih.")
	default:
		writeSuccess(w, http.StatusOK, questionStatusMessage(*req.IsActive, true), map[string]int{"affected": affected})
	}
}

func validateReviewNote(raw *string) (*string, string) {
	if raw == nil {
		return nil, ""
	}
	trimmed := strings.TrimSpace(*raw)
	if utf8.RuneCountInString(trimmed) > maxReviewNoteRunes {
		return nil, "Catatan revisi maksimal 500 karakter."
	}
	return &trimmed, ""
}

func questionStatusMessage(status int, bulk bool) string {
	switch status {
	case domain.QuestionStatusActive:
		if bulk {
			return "Soal terpilih disetujui dan diaktifkan."
		}
		return "Soal disetujui dan diaktifkan."
	case domain.QuestionStatusRevision:
		if bulk {
			return "Soal terpilih ditandai perlu revisi."
		}
		return "Soal ditandai perlu revisi."
	default:
		if bulk {
			return "Soal terpilih dikembalikan ke status menunggu cek superadmin."
		}
		return "Soal dikembalikan ke status menunggu cek superadmin."
	}
}

func (s *apiServer) handleAdminBulkDeleteQuestions(w http.ResponseWriter, r *http.Request) {
	actor, _ := auth.UserFromContext(r.Context())
	var req struct {
		IDs []string `json:"ids"`
	}
	if err := readJSON(w, r, &req); err != nil {
		writeError(w, http.StatusBadRequest, ErrCodeBadRequest, "Format daftar ID soal tidak valid.")
		return
	}

	ids, errMsg := validateBulkQuestionIDs(req.IDs)
	if errMsg != "" {
		writeError(w, http.StatusBadRequest, ErrCodeBadRequest, errMsg)
		return
	}

	affected, err := s.store.BulkSoftDeleteAdminQuestions(r.Context(), ids, actor.ID, actor.Role == auth.RoleSuperAdmin)
	switch {
	case errors.Is(err, store.ErrNotFound):
		writeError(w, http.StatusNotFound, ErrCodeNotFound, "Sebagian atau seluruh soal tidak ditemukan.")
	case errors.Is(err, store.ErrForbidden):
		writeError(w, http.StatusForbidden, ErrCodeForbidden, "Anda hanya dapat menghapus soal yang Anda buat.")
	case err != nil:
		s.logger.Error("admin bulk delete questions failed", "error", err)
		writeError(w, http.StatusInternalServerError, ErrCodeInternal, "Gagal menghapus soal terpilih.")
	default:
		writeSuccess(w, http.StatusOK, "Soal terpilih berhasil dihapus.", map[string]int{"affected": affected})
	}
}

func validateBulkQuestionIDs(rawIDs []string) ([]string, string) {
	if len(rawIDs) == 0 {
		return nil, "Pilih minimal satu soal."
	}
	if len(rawIDs) > 1000 {
		return nil, "Maksimal 1000 soal dalam satu aksi massal."
	}
	seen := make(map[string]struct{}, len(rawIDs))
	ids := make([]string, 0, len(rawIDs))
	for _, raw := range rawIDs {
		id := strings.TrimSpace(raw)
		if !questionIDPattern.MatchString(id) {
			return nil, "Terdapat ID soal yang tidak valid."
		}
		if _, dup := seen[id]; dup {
			continue
		}
		seen[id] = struct{}{}
		ids = append(ids, id)
	}
	if len(ids) == 0 {
		return nil, "Pilih minimal satu soal."
	}
	return ids, ""
}

func validateAndNormalizeQuestionRequest(rawID string, req questionPayloadRequest) (domain.QuestionInput, string) {
	id := strings.TrimSpace(rawID)
	if !questionIDPattern.MatchString(id) {
		return domain.QuestionInput{}, "ID soal hanya boleh berisi huruf, angka, tanda hubung (-), atau garis bawah (_) sebanyak 3–64 karakter."
	}

	category := strings.ToUpper(strings.TrimSpace(req.Category))
	if !domain.IsValidCategory(category) {
		return domain.QuestionInput{}, "Kategori harus TWK, TIU, atau TKP."
	}

	topic := strings.TrimSpace(req.Topic)
	if topic == "" || len(topic) > 120 {
		return domain.QuestionInput{}, "Topik wajib diisi (maksimal 120 karakter)."
	}

	difficulty := strings.ToLower(strings.TrimSpace(req.Difficulty))
	if difficulty == "" {
		difficulty = "medium"
	}
	if difficulty != "easy" && difficulty != "medium" && difficulty != "hard" {
		return domain.QuestionInput{}, "Tingkat kesulitan harus easy, medium, atau hard."
	}

	prompt := strings.TrimSpace(req.Prompt)
	if len(prompt) < 10 {
		return domain.QuestionInput{}, "Pertanyaan minimal 10 karakter."
	}

	explanation := strings.TrimSpace(req.Explanation)
	if len(explanation) < 10 {
		return domain.QuestionInput{}, "Pembahasan minimal 10 karakter."
	}

	var imageURL *string
	if req.ImageURL != nil {
		trimmed := strings.TrimSpace(*req.ImageURL)
		if trimmed != "" {
			if len(trimmed) > 512 {
				return domain.QuestionInput{}, "URL gambar maksimal 512 karakter."
			}
			if !strings.HasPrefix(trimmed, "/") {
				parsed, err := url.Parse(trimmed)
				if err != nil || (parsed.Scheme != "http" && parsed.Scheme != "https") || parsed.Host == "" {
					return domain.QuestionInput{}, "URL gambar harus diawali http://, https://, atau /."
				}
			}
			imageURL = &trimmed
		}
	}

	options := make([]domain.OptionInput, 0, len(req.Options))
	for _, opt := range req.Options {
		options = append(options, domain.OptionInput{
			Key:   strings.ToUpper(strings.TrimSpace(opt.Key)),
			Text:  strings.TrimSpace(opt.Text),
			Score: opt.Score,
		})
	}

	q := domain.QuestionInput{
		ID:          id,
		Category:    category,
		Topic:       topic,
		Difficulty:  difficulty,
		Prompt:      prompt,
		ImageURL:    imageURL,
		Options:     options,
		Explanation: explanation,
	}

	if err := domain.ValidateQuestion(q); err != nil {
		return domain.QuestionInput{}, "Pastikan 5 opsi (A–E) terisi lengkap dan bobot skor sesuai aturan (TWK/TIU: satu 5 dan empat 0; TKP: unik 1–5)."
	}
	return q, ""
}

func parseQuestionLimitParam(raw string) int {
	if strings.EqualFold(strings.TrimSpace(raw), "all") {
		return 1000
	}
	return parseLimitParam(raw, 20, 1000)
}

func parseOffsetParam(raw string) int {
	if raw == "" {
		return 0
	}
	val, err := strconv.Atoi(raw)
	if err != nil || val < 0 {
		return 0
	}
	return val
}
