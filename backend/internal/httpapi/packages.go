package httpapi

import (
	"errors"
	"net/http"
	"strings"

	"github.com/Siputtttt/cat/backend/internal/auth"
	"github.com/Siputtttt/cat/backend/internal/domain"
	"github.com/Siputtttt/cat/backend/internal/store"
)

type packagePayloadRequest struct {
	Title           string   `json:"title"`
	Description     string   `json:"description"`
	DurationMinutes int      `json:"duration_minutes"`
	QuestionIDs     []string `json:"question_ids"`
	IsActive        *int     `json:"is_active"`
	ReviewNote      *string  `json:"review_note"`
}

func (s *apiServer) handleListApprovedPackages(w http.ResponseWriter, r *http.Request) {
	items, err := s.store.ListApprovedPackages(r.Context())
	if err != nil {
		s.logger.Error("list approved packages failed", "error", err)
		writeError(w, http.StatusInternalServerError, ErrCodeInternal, "Gagal memuat daftar bank soal.")
		return
	}
	writeSuccess(w, http.StatusOK, "Daftar bank soal berhasil dimuat.", map[string]any{"packages": items})
}

func (s *apiServer) handleAdminListPackages(w http.ResponseWriter, r *http.Request) {
	actor, _ := auth.UserFromContext(r.Context())
	isSuper := actor.Role == auth.RoleSuperAdmin
	q := r.URL.Query()

	filter := store.QuestionPackageFilter{
		Search: strings.TrimSpace(q.Get("search")),
		Limit:  parseQuestionLimitParam(q.Get("limit")),
		Offset: parseOffsetParam(q.Get("offset")),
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
			writeError(w, http.StatusBadRequest, ErrCodeBadRequest, "Filter status paket tidak valid.")
			return
		}
	}

	if isSuper {
		filter.UserID = strings.TrimSpace(q.Get("user_id"))
	} else {
		// Regular users strictly see only packages they created.
		filter.UserID = actor.ID
	}

	resp, err := s.store.ListQuestionPackages(r.Context(), filter, actor.ID, isSuper)
	if err != nil {
		s.logger.Error("admin list packages failed", "error", err)
		writeError(w, http.StatusInternalServerError, ErrCodeInternal, "Gagal memuat daftar paket bank soal.")
		return
	}
	writeSuccess(w, http.StatusOK, "Daftar paket bank soal berhasil dimuat.", resp)
}

func (s *apiServer) handleAdminListPackagePool(w http.ResponseWriter, r *http.Request) {
	actor, _ := auth.UserFromContext(r.Context())
	resp, err := s.store.ListPackagePoolQuestions(r.Context(), actor.ID, actor.Role == auth.RoleSuperAdmin)
	if err != nil {
		s.logger.Error("admin list package pool failed", "error", err)
		writeError(w, http.StatusInternalServerError, ErrCodeInternal, "Gagal memuat daftar soal untuk paket.")
		return
	}
	writeSuccess(w, http.StatusOK, "Daftar soal tersedia berhasil dimuat.", resp)
}

func (s *apiServer) handleAdminCreatePackage(w http.ResponseWriter, r *http.Request) {
	actor, _ := auth.UserFromContext(r.Context())
	isSuper := actor.Role == auth.RoleSuperAdmin

	var req packagePayloadRequest
	if err := readJSON(w, r, &req); err != nil {
		writeError(w, http.StatusBadRequest, ErrCodeBadRequest, "Format data paket tidak valid.")
		return
	}

	input, errMsg := validatePackageRequest(req)
	if errMsg != "" {
		writeError(w, http.StatusBadRequest, ErrCodeBadRequest, errMsg)
		return
	}

	reviewNote, noteErr := validateReviewNote(req.ReviewNote)
	if noteErr != "" {
		writeError(w, http.StatusBadRequest, ErrCodeBadRequest, noteErr)
		return
	}

	if req.IsActive != nil && !domain.IsValidQuestionStatus(*req.IsActive) {
		writeError(w, http.StatusBadRequest, ErrCodeBadRequest, "Status paket harus 0 (Menunggu Cek), 1 (Aktif), atau 2 (Perlu Revisi).")
		return
	}
	if !isSuper {
		if req.IsActive != nil && *req.IsActive != domain.QuestionStatusPending {
			writeError(w, http.StatusForbidden, ErrCodeForbidden, "Paket baru dari pengguna harus menunggu pengecekan superadmin.")
			return
		}
		pending := domain.QuestionStatusPending
		input.IsActive = &pending
		input.ReviewNote = nil
	} else {
		input.ReviewNote = reviewNote
	}

	created, err := s.store.CreateQuestionPackage(r.Context(), input, actor.ID, isSuper)
	var valErr *store.PackageValidationError
	switch {
	case errors.As(err, &valErr):
		writeError(w, http.StatusBadRequest, ErrCodeBadRequest, valErr.Message)
	case errors.Is(err, store.ErrForbidden):
		writeError(w, http.StatusForbidden, ErrCodeForbidden, "Anda hanya dapat menambahkan soal aktif yang Anda buat sendiri ke dalam paket.")
	case errors.Is(err, store.ErrInvalidInput):
		writeError(w, http.StatusBadRequest, ErrCodeBadRequest, "Data paket tidak valid.")
	case err != nil:
		s.logger.Error("admin create package failed", "error", err)
		writeError(w, http.StatusInternalServerError, ErrCodeInternal, "Gagal membuat paket bank soal.")
	default:
		msg := "Paket bank soal berhasil diajukan dan menunggu pengecekan superadmin."
		if created.IsActive == domain.QuestionStatusActive {
			msg = "Paket bank soal berhasil dibuat dan langsung aktif."
		}
		writeSuccess(w, http.StatusCreated, msg, map[string]any{"package": created})
	}
}

func (s *apiServer) handleAdminUpdatePackage(w http.ResponseWriter, r *http.Request) {
	actor, _ := auth.UserFromContext(r.Context())
	isSuper := actor.Role == auth.RoleSuperAdmin
	id := strings.TrimSpace(r.PathValue("id"))
	if id == "" || len(id) > 64 {
		writeError(w, http.StatusBadRequest, ErrCodeBadRequest, "ID paket tidak valid.")
		return
	}

	var req packagePayloadRequest
	if err := readJSON(w, r, &req); err != nil {
		writeError(w, http.StatusBadRequest, ErrCodeBadRequest, "Format data paket tidak valid.")
		return
	}

	input, errMsg := validatePackageRequest(req)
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
			writeError(w, http.StatusBadRequest, ErrCodeBadRequest, "Status paket harus 0 (Menunggu Cek), 1 (Aktif), atau 2 (Perlu Revisi).")
			return
		}
		if !isSuper && *req.IsActive != domain.QuestionStatusPending {
			writeError(w, http.StatusForbidden, ErrCodeForbidden, "Hanya superadmin yang dapat mengaktifkan atau meminta revisi paket.")
			return
		}
	}
	if !isSuper {
		input.ReviewNote = nil
	} else {
		input.ReviewNote = reviewNote
	}

	updated, err := s.store.UpdateQuestionPackage(r.Context(), id, input, actor.ID, isSuper)
	var valErr *store.PackageValidationError
	switch {
	case errors.As(err, &valErr):
		writeError(w, http.StatusBadRequest, ErrCodeBadRequest, valErr.Message)
	case errors.Is(err, store.ErrPackageInUse):
		writeError(w, http.StatusConflict, ErrCodeConflict, "Paket ini sedang dipakai sebagai paket Tryout SKD aktif. Ganti paket aktif di Pengaturan SKD terlebih dahulu.")
	case errors.Is(err, store.ErrNotFound):
		writeError(w, http.StatusNotFound, ErrCodeNotFound, "Paket bank soal tidak ditemukan.")
	case errors.Is(err, store.ErrForbidden):
		writeError(w, http.StatusForbidden, ErrCodeForbidden, "Anda hanya dapat mengubah paket dan memakai soal yang Anda buat.")
	case errors.Is(err, store.ErrInvalidInput):
		writeError(w, http.StatusBadRequest, ErrCodeBadRequest, "Data paket tidak valid.")
	case err != nil:
		s.logger.Error("admin update package failed", "error", err)
		writeError(w, http.StatusInternalServerError, ErrCodeInternal, "Gagal memperbarui paket bank soal.")
	default:
		msg := "Paket bank soal berhasil diperbarui."
		if !isSuper {
			msg = "Paket diperbarui dan diajukan ulang untuk pengecekan superadmin."
		}
		writeSuccess(w, http.StatusOK, msg, map[string]any{"package": updated})
	}
}

func (s *apiServer) handleAdminSetPackageStatus(w http.ResponseWriter, r *http.Request) {
	actor, _ := auth.UserFromContext(r.Context())
	isSuper := actor.Role == auth.RoleSuperAdmin
	id := strings.TrimSpace(r.PathValue("id"))
	if id == "" || len(id) > 64 {
		writeError(w, http.StatusBadRequest, ErrCodeBadRequest, "ID paket tidak valid.")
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
		writeError(w, http.StatusBadRequest, ErrCodeBadRequest, "Status paket harus 0 (Menunggu Cek), 1 (Aktif), atau 2 (Perlu Revisi).")
		return
	}
	if !isSuper && *req.IsActive != domain.QuestionStatusPending {
		writeError(w, http.StatusForbidden, ErrCodeForbidden, "Hanya superadmin yang dapat mengaktifkan atau meminta revisi paket.")
		return
	}

	reviewNote, noteErr := validateReviewNote(req.ReviewNote)
	if noteErr != "" {
		writeError(w, http.StatusBadRequest, ErrCodeBadRequest, noteErr)
		return
	}

	updated, err := s.store.SetQuestionPackageStatus(r.Context(), id, *req.IsActive, reviewNote, actor.ID, isSuper)
	switch {
	case errors.Is(err, store.ErrPackageInUse):
		writeError(w, http.StatusConflict, ErrCodeConflict, "Paket ini sedang dipakai sebagai paket Tryout SKD aktif. Ganti paket aktif di Pengaturan SKD terlebih dahulu.")
	case errors.Is(err, store.ErrNotFound):
		writeError(w, http.StatusNotFound, ErrCodeNotFound, "Paket bank soal tidak ditemukan.")
	case errors.Is(err, store.ErrForbidden):
		writeError(w, http.StatusForbidden, ErrCodeForbidden, "Anda tidak memiliki izin mengubah status paket ini.")
	case err != nil:
		s.logger.Error("admin set package status failed", "error", err)
		writeError(w, http.StatusInternalServerError, ErrCodeInternal, "Gagal memperbarui status paket.")
	default:
		writeSuccess(w, http.StatusOK, packageStatusMessage(updated.IsActive, false), map[string]any{"package": updated})
	}
}

func (s *apiServer) handleAdminBulkSetPackageStatus(w http.ResponseWriter, r *http.Request) {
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
		writeError(w, http.StatusBadRequest, ErrCodeBadRequest, "Status paket harus 0 (Menunggu Cek), 1 (Aktif), atau 2 (Perlu Revisi).")
		return
	}
	if !isSuper && *req.IsActive != domain.QuestionStatusPending {
		writeError(w, http.StatusForbidden, ErrCodeForbidden, "Hanya superadmin yang dapat mengaktifkan atau meminta revisi paket.")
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

	affected, err := s.store.BulkSetQuestionPackagesStatus(r.Context(), ids, *req.IsActive, reviewNote, actor.ID, isSuper)
	switch {
	case errors.Is(err, store.ErrPackageInUse):
		writeError(w, http.StatusConflict, ErrCodeConflict, "Ada paket terpilih yang sedang dipakai sebagai paket Tryout SKD aktif. Ganti paket aktif di Pengaturan SKD terlebih dahulu.")
	case errors.Is(err, store.ErrNotFound):
		writeError(w, http.StatusNotFound, ErrCodeNotFound, "Sebagian atau seluruh paket tidak ditemukan.")
	case errors.Is(err, store.ErrForbidden):
		writeError(w, http.StatusForbidden, ErrCodeForbidden, "Anda tidak memiliki izin mengubah status paket ini.")
	case err != nil:
		s.logger.Error("admin bulk set package status failed", "error", err)
		writeError(w, http.StatusInternalServerError, ErrCodeInternal, "Gagal memperbarui status paket terpilih.")
	default:
		writeSuccess(w, http.StatusOK, packageStatusMessage(*req.IsActive, true), map[string]int{"affected": affected})
	}
}

func packageStatusMessage(status int, bulk bool) string {
	switch status {
	case domain.QuestionStatusActive:
		if bulk {
			return "Paket terpilih disetujui dan diaktifkan."
		}
		return "Paket disetujui dan diaktifkan."
	case domain.QuestionStatusRevision:
		if bulk {
			return "Paket terpilih ditandai perlu revisi."
		}
		return "Paket ditandai perlu revisi."
	default:
		if bulk {
			return "Paket terpilih dikembalikan ke status menunggu cek superadmin."
		}
		return "Paket dikembalikan ke status menunggu cek superadmin."
	}
}

func (s *apiServer) handleAdminBulkDeletePackages(w http.ResponseWriter, r *http.Request) {
	actor, _ := auth.UserFromContext(r.Context())
	var req struct {
		IDs []string `json:"ids"`
	}
	if err := readJSON(w, r, &req); err != nil {
		writeError(w, http.StatusBadRequest, ErrCodeBadRequest, "Format daftar ID paket tidak valid.")
		return
	}

	ids, errMsg := validateBulkQuestionIDs(req.IDs)
	if errMsg != "" {
		writeError(w, http.StatusBadRequest, ErrCodeBadRequest, errMsg)
		return
	}

	affected, err := s.store.BulkSoftDeleteQuestionPackages(r.Context(), ids, actor.ID, actor.Role == auth.RoleSuperAdmin)
	switch {
	case errors.Is(err, store.ErrPackageInUse):
		writeError(w, http.StatusConflict, ErrCodeConflict, "Ada paket terpilih yang sedang dipakai sebagai paket Tryout SKD aktif. Ganti paket aktif di Pengaturan SKD terlebih dahulu.")
	case errors.Is(err, store.ErrNotFound):
		writeError(w, http.StatusNotFound, ErrCodeNotFound, "Sebagian atau seluruh paket tidak ditemukan.")
	case errors.Is(err, store.ErrForbidden):
		writeError(w, http.StatusForbidden, ErrCodeForbidden, "Anda hanya dapat menghapus paket yang Anda buat.")
	case err != nil:
		s.logger.Error("admin bulk delete packages failed", "error", err)
		writeError(w, http.StatusInternalServerError, ErrCodeInternal, "Gagal menghapus paket terpilih.")
	default:
		writeSuccess(w, http.StatusOK, "Paket terpilih berhasil dihapus.", map[string]int{"affected": affected})
	}
}

func validatePackageRequest(req packagePayloadRequest) (store.QuestionPackageInput, string) {
	title := strings.TrimSpace(req.Title)
	if len(title) < 3 || len(title) > 160 {
		return store.QuestionPackageInput{}, "Nama paket wajib diisi (3–160 karakter)."
	}
	desc := strings.TrimSpace(req.Description)
	if len(desc) > 500 {
		return store.QuestionPackageInput{}, "Deskripsi maksimal 500 karakter."
	}
	duration := req.DurationMinutes
	if duration <= 0 {
		duration = 100
	}
	if duration < 10 || duration > 300 {
		return store.QuestionPackageInput{}, "Durasi paket harus antara 10–300 menit."
	}

	seen := make(map[string]struct{}, len(req.QuestionIDs))
	ids := make([]string, 0, len(req.QuestionIDs))
	for _, raw := range req.QuestionIDs {
		id := strings.TrimSpace(raw)
		if !questionIDPattern.MatchString(id) {
			return store.QuestionPackageInput{}, "Terdapat ID soal yang tidak valid di dalam paket."
		}
		if _, dup := seen[id]; dup {
			continue
		}
		seen[id] = struct{}{}
		ids = append(ids, id)
	}

	return store.QuestionPackageInput{
		Title:           title,
		Description:     desc,
		DurationMinutes: duration,
		QuestionIDs:     ids,
		IsActive:        req.IsActive,
	}, ""
}
