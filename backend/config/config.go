package config

import (
	"os"
	"strconv"
	"strings"
	"time"
)

// Config păstrează toate setările aplicației citite din variabilele de mediu.
type Config struct {
	Port            string
	DBPath          string
	UploadDir       string
	SessionDuration time.Duration
	AdminEmail      string
	AdminPassword   string
}

// Load citește variabilele de mediu și pune valori implicite acolo unde lipsesc.
func Load() Config {
	hours := 2
	if raw := strings.TrimSpace(os.Getenv("SESSION_HOURS")); raw != "" {
		if parsed, err := strconv.Atoi(raw); err == nil && parsed > 0 {
			hours = parsed
		}
	}

	return Config{
		Port:            getEnv("PORT", "8080"),
		DBPath:          getEnv("DB_PATH", "studyhub.db"),
		UploadDir:       getEnv("UPLOAD_DIR", "uploads/avatars"),
		SessionDuration: time.Duration(hours) * time.Hour,
		AdminEmail:      strings.ToLower(strings.TrimSpace(os.Getenv("ADMIN_EMAIL"))),
		AdminPassword:   os.Getenv("ADMIN_PASSWORD"),
	}
}

func getEnv(key, fallback string) string {
	value := strings.TrimSpace(os.Getenv(key))
	if value == "" {
		return fallback
	}
	return value
}
