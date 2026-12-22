package handlers

import (
	"crypto/rand"
	"encoding/hex"
	"errors"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"

	"github.com/gin-gonic/gin"
)

const (
	maxAvatarBytes = 2 * 1024 * 1024 // 2 MB
	avatarURLPrefix = "/api/avatars/"
)

func (app *App) handleUploadAvatar(c *gin.Context) {
	user := currentUser(c)

	// Limităm dimensiunea întregului corp multipart ca să nu încărcăm fișiere uriașe în memorie.
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, maxAvatarBytes+256*1024)

	fileHeader, err := c.FormFile("avatar")
	if err != nil {
		var maxErr *http.MaxBytesError
		if errors.As(err, &maxErr) {
			writeError(c, http.StatusRequestEntityTooLarge, "fotografia poate avea cel mult 2 MB")
			return
		}
		writeError(c, http.StatusBadRequest, "lipsește fotografia")
		return
	}

	file, err := fileHeader.Open()
	if err != nil {
		internalError(c, err)
		return
	}
	defer file.Close()

	data, err := io.ReadAll(io.LimitReader(file, maxAvatarBytes+1))
	if err != nil {
		var maxErr *http.MaxBytesError
		if errors.As(err, &maxErr) {
			writeError(c, http.StatusRequestEntityTooLarge, "fotografia poate avea cel mult 2 MB")
			return
		}
		internalError(c, err)
		return
	}
	if len(data) > maxAvatarBytes {
		writeError(c, http.StatusRequestEntityTooLarge, "fotografia poate avea cel mult 2 MB")
		return
	}
	if len(data) == 0 {
		writeError(c, http.StatusBadRequest, "fotografia este goală")
		return
	}

	// Verificăm tipul real din primii octeți ai conținutului, nu după numele trimis de browser.
	contentType := http.DetectContentType(data)
	ext, ok := avatarExtension(contentType)
	if !ok {
		writeError(c, http.StatusUnsupportedMediaType, "fotografia trebuie să fie JPEG, PNG sau WebP")
		return
	}

	filename, err := generateAvatarFilename(ext)
	if err != nil {
		internalError(c, err)
		return
	}

	if err := os.MkdirAll(app.Config.UploadDir, 0o755); err != nil {
		internalError(c, err)
		return
	}

	destPath := filepath.Join(app.Config.UploadDir, filename)
	if err := os.WriteFile(destPath, data, 0o644); err != nil {
		internalError(c, err)
		return
	}

	oldAvatarURL := user.AvatarURL
	newAvatarURL := avatarURLPrefix + filename

	updatedUser, err := app.Store.UpdateAvatar(user.ID, newAvatarURL)
	if err != nil {
		_ = os.Remove(destPath)
		internalError(c, err)
		return
	}

	// Ștergem vechea fotografie de pe disc dacă exista.
	if strings.HasPrefix(oldAvatarURL, avatarURLPrefix) {
		oldName := filepath.Base(strings.TrimPrefix(oldAvatarURL, avatarURLPrefix))
		if oldName != "" && oldName != "." && oldName != filename {
			_ = os.Remove(filepath.Join(app.Config.UploadDir, oldName))
		}
	}

	me, err := app.Store.BuildMe(updatedUser)
	if err != nil {
		internalError(c, err)
		return
	}
	c.JSON(http.StatusOK, me)
}

func (app *App) handleServeAvatar(c *gin.Context) {
	name := c.Param("filename")
	if name == "" || name != filepath.Base(name) || strings.Contains(name, "..") || strings.ContainsAny(name, `/\`) {
		writeError(c, http.StatusNotFound, "fotografia nu există")
		return
	}

	fullPath := filepath.Join(app.Config.UploadDir, name)
	info, err := os.Stat(fullPath)
	if err != nil || info.IsDir() {
		writeError(c, http.StatusNotFound, "fotografia nu există")
		return
	}

	c.File(fullPath)
}

func avatarExtension(contentType string) (string, bool) {
	switch contentType {
	case "image/jpeg":
		return ".jpg", true
	case "image/png":
		return ".png", true
	case "image/webp":
		return ".webp", true
	default:
		return "", false
	}
}

func generateAvatarFilename(ext string) (string, error) {
	buf := make([]byte, 16)
	if _, err := rand.Read(buf); err != nil {
		return "", err
	}
	return hex.EncodeToString(buf) + ext, nil
}
