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
		return models.Me{}, models.Invalid("fotografia este goala")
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

	newAvatarURL := avatarURLPrefix + filename

	updatedUser, err := svc.Repo.UpdateAvatar(user.ID, newAvatarURL)
	if err != nil {
		_ = os.Remove(destPath)
		return models.Me{}, err
	}

	svc.removeAvatarFile(user.AvatarURL)

	return svc.BuildMe(updatedUser)
}

func (svc *Services) removeAvatarFile(avatarURL string) {
	name, found := strings.CutPrefix(avatarURL, avatarURLPrefix)
	if !found {
		return
	}
	if fullPath, err := svc.ResolveAvatarPath(name); err == nil {
		_ = os.Remove(fullPath)
	}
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
