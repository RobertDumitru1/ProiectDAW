package services

import (
	"net/http"
	"os"
	"path/filepath"
	"strings"

	"studyhub/models"
)

const (
	MaxAvatarBytes  = 2 * 1024 * 1024
	avatarURLPrefix = "/api/avatars/"
)

func (svc *Services) UploadAvatar(user *models.User, data []byte) (models.Me, error) {
	if len(data) == 0 {
		return models.Me{}, models.Invalid("fotografia este goală")
	}
	if len(data) > MaxAvatarBytes {
		return models.Me{}, models.ErrTooLarge
	}

	contentType := http.DetectContentType(data)
	ext, ok := avatarExtension(contentType)
	if !ok {
		return models.Me{}, models.ErrMediaType
	}

	randomName, err := generateRandomHex(16)
	if err != nil {
		return models.Me{}, err
	}
	filename := randomName + ext

	if err := os.MkdirAll(svc.UploadDir, 0o755); err != nil {
		return models.Me{}, err
	}

	destPath := filepath.Join(svc.UploadDir, filename)
	if err := os.WriteFile(destPath, data, 0o644); err != nil {
		return models.Me{}, err
	}

	oldAvatarURL := user.AvatarURL
	newAvatarURL := avatarURLPrefix + filename

	updatedUser, err := svc.Repo.UpdateAvatar(user.ID, newAvatarURL)
	if err != nil {
		_ = os.Remove(destPath)
		return models.Me{}, err
	}

	if strings.HasPrefix(oldAvatarURL, avatarURLPrefix) {
		oldName := filepath.Base(strings.TrimPrefix(oldAvatarURL, avatarURLPrefix))
		if oldName != "" && oldName != "." && oldName != filename {
			_ = os.Remove(filepath.Join(svc.UploadDir, oldName))
		}
	}

	return svc.BuildMe(updatedUser)
}

func (svc *Services) ResolveAvatarPath(name string) (string, error) {
	if name == "" || name != filepath.Base(name) || strings.Contains(name, "..") || strings.ContainsAny(name, `/\`) {
		return "", models.ErrNotFound
	}

	fullPath := filepath.Join(svc.UploadDir, name)
	info, err := os.Stat(fullPath)
	if err != nil || info.IsDir() {
		return "", models.ErrNotFound
	}

	return fullPath, nil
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
