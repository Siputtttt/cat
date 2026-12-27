package httpapi

import (
	"errors"
	"fmt"
	"net/http"
	"strings"
	"unicode/utf8"

	"github.com/Siputtttt/cat/backend/internal/store"
)

const (
	minFormationLen   = 2
	maxFormationLen   = 64
	minDurationMins   = 10
	maxDurationMins   = 300
	minSubtestCount   = 1
	maxSubtestCount   = 200
	maxScorePerOption = 5
)

func (s *apiServer) handleAdminGetSKDConfig(w http.ResponseWriter, r *http.Request) {
	cfg, err := s.store.GetSKDConfig(r.Context(), "umum")
	if errors.Is(err, store.ErrNotFound) {
		writeError(w, http.StatusNotFound, ErrCodeNotFound, "Konfigurasi SKD tidak ditemukan.")
		return
	}
	if err != nil {
		s.logger.Error("admin load skd config failed", "error", err)
		writeError(w, http.StatusInternalServerError, ErrCodeInternal, "Gagal memuat konfigurasi SKD.")
		return
	}
	writeSuccess(w, http.StatusOK, "Konfigurasi SKD berhasil dimuat.", cfg)
}

func (s *apiServer) handleAdminUpdateSKDConfig(w http.ResponseWriter, r *http.Request) {
	var req store.SKDConfigUpdate
	if err := readJSON(w, r, &req); err != nil {
		writeError(w, http.StatusBadRequest, ErrCodeBadRequest, "Format data konfigurasi SKD tidak valid.")
		return
	}

	req.Formation = strings.TrimSpace(req.Formation)
	if req.ActivePackageID != nil {
		trimmed := strings.TrimSpace(*req.ActivePackageID)
		if trimmed == "" {
			req.ActivePackageID = nil
		} else if len(trimmed) > 36 {
			writeError(w, http.StatusBadRequest, ErrCodeBadRequest, "ID paket tryout aktif tidak valid.")
			return
		} else {
			req.ActivePackageID = &trimmed
		}
	}
	if msg := validateSKDConfigUpdate(req); msg != "" {
		writeError(w, http.StatusBadRequest, ErrCodeBadRequest, msg)
		return
	}

	updated, err := s.store.UpdateSKDConfig(r.Context(), "umum", req)
	switch {
	case errors.Is(err, store.ErrNotFound):
		writeError(w, http.StatusNotFound, ErrCodeNotFound, "Konfigurasi SKD tidak ditemukan.")
	case errors.Is(err, store.ErrInvalidInput):
		writeError(w, http.StatusBadRequest, ErrCodeBadRequest, "Paket bank soal tidak ditemukan atau belum berstatus Aktif.")
	case err != nil:
		s.logger.Error("admin update skd config failed", "error", err)
		writeError(w, http.StatusInternalServerError, ErrCodeInternal, "Gagal menyimpan konfigurasi SKD.")
	default:
		writeSuccess(w, http.StatusOK, "Konfigurasi SKD berhasil diperbarui.", updated)
	}
}

func validateSKDConfigUpdate(in store.SKDConfigUpdate) string {
	formationLen := utf8.RuneCountInString(in.Formation)
	if formationLen < minFormationLen || formationLen > maxFormationLen {
		return fmt.Sprintf("Nama formasi harus terdiri dari %d–%d karakter.", minFormationLen, maxFormationLen)
	}
	if in.DurationMinutes < minDurationMins || in.DurationMinutes > maxDurationMins {
		return fmt.Sprintf("Durasi ujian harus antara %d–%d menit.", minDurationMins, maxDurationMins)
	}

	checks := []struct {
		code  string
		count int
		pg    int
	}{
		{code: "TWK", count: in.TWKCount, pg: in.TWKPG},
		{code: "TIU", count: in.TIUCount, pg: in.TIUPG},
		{code: "TKP", count: in.TKPCount, pg: in.TKPPG},
	}
	for _, c := range checks {
		if c.count < minSubtestCount || c.count > maxSubtestCount {
			return fmt.Sprintf("Jumlah soal %s harus antara %d–%d.", c.code, minSubtestCount, maxSubtestCount)
		}
		maxScore := c.count * maxScorePerOption
		if c.pg < 0 || c.pg > maxScore {
			return fmt.Sprintf("Passing grade %s harus antara 0–%d.", c.code, maxScore)
		}
	}
	return ""
}
