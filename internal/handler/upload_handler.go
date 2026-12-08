package handler

import (
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"rasangar-skate-project/internal/utils"

	"strings"
	"time"

	"github.com/labstack/echo/v4"
)

type UploadHandler struct{}

func NewUploadHandler() *UploadHandler {
	return &UploadHandler{}
}

// UploadProductImage menerima file WebP yang sudah dikompresi di browser dan menyimpannya ke ./uploads/products/
func (h *UploadHandler) UploadProductImage(c echo.Context) error {
	file, err := c.FormFile("image")
	if err != nil {
		return utils.SendError(c, http.StatusBadRequest, "File gambar wajib diunggah (field: 'image')")
	}

	// Batasi ukuran maksimal 2 MB agar server tetap ringan
	if file.Size > 2*1024*1024 {
		return utils.SendError(c, http.StatusBadRequest, "Ukuran file maksimal 2MB setelah kompresi")
	}

	ext := strings.ToLower(filepath.Ext(file.Filename))
	if ext != ".webp" && ext != ".jpg" && ext != ".jpeg" && ext != ".png" {
		return utils.SendError(c, http.StatusBadRequest, "Format gambar hanya mendukung WebP, JPG, atau PNG")
	}

	uploadDir := filepath.Join("uploads", "products")
	if err := os.MkdirAll(uploadDir, os.ModePerm); err != nil {
		return utils.SendError(c, http.StatusInternalServerError, "Gagal membuat folder upload")
	}

	filename := fmt.Sprintf("skate_%d%s", time.Now().UnixNano(), ext)
	dstPath := filepath.Join(uploadDir, filename)

	src, err := file.Open()
	if err != nil {
		return utils.SendError(c, http.StatusInternalServerError, "Gagal membaca file upload")
	}
	defer src.Close()

	dst, err := os.Create(dstPath)
	if err != nil {
		return utils.SendError(c, http.StatusInternalServerError, "Gagal menyimpan file ke server")
	}
	defer dst.Close()

	if _, err := io.Copy(dst, src); err != nil {
		return utils.SendError(c, http.StatusInternalServerError, "Gagal menyalin data file")
	}

	baseURL := os.Getenv("APP_BASE_URL")
	if baseURL == "" {
		baseURL = "http://localhost:8080"
	}
	publicURL := fmt.Sprintf("%s/uploads/products/%s", strings.TrimRight(baseURL, "/"), filename)

	return utils.SendSuccess(c, http.StatusOK, "Foto produk berhasil diunggah", map[string]string{
		"image_url": publicURL,
	})
}
