package httpapi

import (
	"errors"
	"net/http"
	"strings"

	"github.com/Siputtttt/cat/backend/internal/auth"
	"github.com/Siputtttt/cat/backend/internal/store"
)

type packagePayloadRequest struct {
	Title           string   `json:"title"`
	Description     string   `json:"description"`
	DurationMinutes int      `json:"duration_minutes"`
	QuestionIDs     []string `json:"question_ids"`
	IsActive        *bool    `json:"is_active"`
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
		case "true", "1":
			v := true
			filter.IsActive = &v
		case "false", "0":
			v := false
			filter.IsActive = &v
		default:
			writeError(w, http.StatusBadRequest, ErrCodeBadRequest, "Filter status paket tidak valid.")
			return
		}
	}

	if isSuper {
		filter.UserID = strings.TrimSpace(q.Get("user_id"))
	} else {
		// Regular admin strictly sees only packages they created.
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

	created, err := s.store.CreateQuestionPackage(r.Context(), input, actor.ID, actor.Role == auth.RoleSuperAdmin)
	var valErr *store.PackageValidationError
	switch {
	case errors.As(err, &valErr):
		writeError(w, http.StatusBadRequest, ErrCodeBadRequest, valErr.Message)
	case errors.Is(err, store.ErrForbidden):
		writeError(w, http.StatusForbidden, ErrCodeForbidden, "Admin hanya dapat menambahkan soal yang dibuat sendiri ke dalam paket.")
	case err != nil:
		s.logger.Error("admin create package failed", "error", err)
		writeError(w, http.StatusInternalServerError, ErrCodeInternal, "Gagal membuat paket bank soal.")
	default:
		writeSuccess(w, http.StatusCreated, "Paket bank soal berhasil dibuat.", map[string]any{"package": created})
	}
}

func (s *apiServer) handleAdminUpdatePackage(w http.ResponseWriter, r *http.Request) {
	actor, _ := auth.UserFromContext(r.Context())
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

	updated, err := s.store.UpdateQuestionPackage(r.Context(), id, input, actor.ID, actor.Role == auth.RoleSuperAdmin)
	var valErr *store.PackageValidationError
	switch {
	case errors.As(err, &valErr):
		writeError(w, http.StatusBadRequest, ErrCodeBadRequest, valErr.Message)
	case errors.Is(err, store.ErrNotFound):
		writeError(w, http.StatusNotFound, ErrCodeNotFound, "Paket bank soal tidak ditemukan.")
	case errors.Is(err, store.ErrForbidden):
		writeError(w, http.StatusForbidden, ErrCodeForbidden, "Anda hanya dapat mengubah paket dan memakai soal yang Anda buat.")
	case err != nil:
		s.logger.Error("admin update package failed", "error", err)
		writeError(w, http.StatusInternalServerError, ErrCodeInternal, "Gagal memperbarui paket bank soal.")
	default:
		writeSuccess(w, http.StatusOK, "Paket bank soal berhasil diperbarui.", map[string]any{"package": updated})
	}
}

func (s *apiServer) handleAdminSetPackageStatus(w http.ResponseWriter, r *http.Request) {
	actor, _ := auth.UserFromContext(r.Context())
	id := strings.TrimSpace(r.PathValue("id"))
	if id == "" || len(id) > 64 {
		writeError(w, http.StatusBadRequest, ErrCodeBadRequest, "ID paket tidak valid.")
		return
	}

	var req struct {
		IsActive *bool `json:"is_active"`
	}
	if err := readJSON(w, r, &req); err != nil || req.IsActive == nil {
		writeError(w, http.StatusBadRequest, ErrCodeBadRequest, "Status is_active wajib diisi (true/false).")
		return
	}

	updated, err := s.store.SetQuestionPackageActive(r.Context(), id, *req.IsActive, actor.ID, actor.Role == auth.RoleSuperAdmin)
	switch {
	case errors.Is(err, store.ErrNotFound):
		writeError(w, http.StatusNotFound, ErrCodeNotFound, "Paket bank soal tidak ditemukan.")
	case errors.Is(err, store.ErrForbidden):
		writeError(w, http.StatusForbidden, ErrCodeForbidden, "Anda hanya dapat mengubah status paket yang Anda buat.")
	case err != nil:
		s.logger.Error("admin set package status failed", "error", err)
		writeError(w, http.StatusInternalServerError, ErrCodeInternal, "Gagal memperbarui status paket.")
	default:
		msg := "Paket dinonaktifkan."
		if updated.IsActive {
			msg = "Paket diaktifkan."
		}
		writeSuccess(w, http.StatusOK, msg, map[string]any{"package": updated})
	}
}

func (s *apiServer) handleAdminBulkSetPackageStatus(w http.ResponseWriter, r *http.Request) {
	actor, _ := auth.UserFromContext(r.Context())
	var req struct {
		IDs      []string `json:"ids"`
		IsActive *bool    `json:"is_active"`
	}
	if err := readJSON(w, r, &req); err != nil || req.IsActive == nil {
		writeError(w, http.StatusBadRequest, ErrCodeBadRequest, "Format ids dan is_active wajib diisi.")
		return
	}

	ids, errMsg := validateBulkQuestionIDs(req.IDs)
	if errMsg != "" {
		writeError(w, http.StatusBadRequest, ErrCodeBadRequest, errMsg)
		return
	}

	affected, err := s.store.BulkSetQuestionPackagesActive(r.Context(), ids, *req.IsActive, actor.ID, actor.Role == auth.RoleSuperAdmin)
	switch {
	case errors.Is(err, store.ErrNotFound):
		writeError(w, http.StatusNotFound, ErrCodeNotFound, "Sebagian atau seluruh paket tidak ditemukan.")
	case errors.Is(err, store.ErrForbidden):
		writeError(w, http.StatusForbidden, ErrCodeForbidden, "Anda hanya dapat mengubah status paket yang Anda buat.")
	case err != nil:
		s.logger.Error("admin bulk set package status failed", "error", err)
		writeError(w, http.StatusInternalServerError, ErrCodeInternal, "Gagal memperbarui status paket terpilih.")
	default:
		msg := "Paket terpilih dinonaktifkan."
		if *req.IsActive {
			msg = "Paket terpilih diaktifkan."
		}
		writeSuccess(w, http.StatusOK, msg, map[string]int{"affected": affected})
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
