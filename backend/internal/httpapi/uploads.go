package httpapi

import (
	"io"
	"net/http"
	"os"
	"path/filepath"
	"regexp"

	"github.com/Siputtttt/cat/backend/internal/auth"
)

const (
	questionUploadDir     = "uploads/questions"
	maxQuestionImageBytes = 2 << 20 // 2 MiB
)

var (
	uploadedImageFilenamePattern = regexp.MustCompile(`^[a-f0-9-]{36}\.(jpg|png|webp)$`)
	allowedUploadImageTypes      = map[string]string{
		"image/jpeg": ".jpg",
		"image/png":  ".png",
		"image/webp": ".webp",
	}
)

func (s *apiServer) handleAdminUploadQuestionImage(w http.ResponseWriter, r *http.Request) {
	if s.uploadLimiter != nil {
		if ok, retryAfter := s.uploadLimiter.allow("upload:" + s.clientIP(r)); !ok {
			rejectRateLimited(w, r, retryAfter, "Terlalu banyak unggahan gambar. Coba lagi sebentar.")
			return
		}
	}

	r.Body = http.MaxBytesReader(w, r.Body, maxQuestionImageBytes+(128<<10))
	if err := r.ParseMultipartForm(maxQuestionImageBytes + (128 << 10)); err != nil {
		writeError(w, http.StatusBadRequest, ErrCodeBadRequest, "Ukuran file maksimal 2 MB.")
		return
	}

	file, _, err := r.FormFile("image")
	if err != nil {
		writeError(w, http.StatusBadRequest, ErrCodeBadRequest, "Pilih file gambar (field 'image').")
		return
	}
	defer func() { _ = file.Close() }()

	data, err := io.ReadAll(io.LimitReader(file, maxQuestionImageBytes+1))
	if err != nil {
		writeError(w, http.StatusBadRequest, ErrCodeBadRequest, "Gagal membaca file gambar.")
		return
	}
	if len(data) == 0 {
		writeError(w, http.StatusBadRequest, ErrCodeBadRequest, "File gambar kosong.")
		return
	}
	if len(data) > maxQuestionImageBytes {
		writeError(w, http.StatusBadRequest, ErrCodeBadRequest, "Ukuran gambar maksimal 2 MB.")
		return
	}

	// Sniff actual file magic bytes instead of trusting client filename or Content-Type header.
	mimeType := http.DetectContentType(data)
	ext, ok := allowedUploadImageTypes[mimeType]
	if !ok {
		writeError(w, http.StatusBadRequest, ErrCodeBadRequest, "Format gambar tidak didukung. Gunakan JPG, PNG, atau WebP.")
		return
	}

	if err := os.MkdirAll(questionUploadDir, 0o755); err != nil {
		s.logger.Error("create upload dir failed", "error", err)
		writeError(w, http.StatusInternalServerError, ErrCodeInternal, "Gagal menyiapkan folder penyimpanan.")
		return
	}

	id, err := auth.NewID()
	if err != nil {
		s.logger.Error("generate upload filename failed", "error", err)
		writeError(w, http.StatusInternalServerError, ErrCodeInternal, "Gagal menyimpan gambar.")
		return
	}

	filename := id + ext
	targetPath := filepath.Join(questionUploadDir, filename)
	if err := os.WriteFile(targetPath, data, 0o644); err != nil {
		s.logger.Error("write upload file failed", "error", err)
		writeError(w, http.StatusInternalServerError, ErrCodeInternal, "Gagal menyimpan gambar.")
		return
	}

	writeSuccess(w, http.StatusCreated, "Gambar berhasil diunggah.", map[string]string{
		"image_url": "/uploads/questions/" + filename,
	})
}

func (s *apiServer) handleServeQuestionImage(w http.ResponseWriter, r *http.Request) {
	filename := r.PathValue("filename")
	if !uploadedImageFilenamePattern.MatchString(filename) {
		writeError(w, http.StatusNotFound, ErrCodeNotFound, "Gambar tidak ditemukan.")
		return
	}

	targetPath := filepath.Join(questionUploadDir, filename)
	if _, err := os.Stat(targetPath); err != nil {
		writeError(w, http.StatusNotFound, ErrCodeNotFound, "Gambar tidak ditemukan.")
		return
	}

	w.Header().Set("Cache-Control", "public, max-age=31536000, immutable")
	http.ServeFile(w, r, targetPath)
}
