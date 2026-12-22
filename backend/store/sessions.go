package store

import (
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"errors"
	"time"

	"studyhub/models"
)

// hashToken calculează amprenta SHA-256 a tokenului, ca în baza de date să nu stea tokenul în clar.
func hashToken(rawToken string) string {
	sum := sha256.Sum256([]byte(rawToken))
	return hex.EncodeToString(sum[:])
}

// CreateSession salvează o sesiune nouă pentru utilizator.
func (s *Store) CreateSession(userID int64, rawToken string, expiresAt int64) error {
	tokenHash := hashToken(rawToken)
	now := time.Now().Unix()

	_, err := s.DB.Exec(
		`INSERT INTO sessions (token_hash, user_id, expires_at, created_at) VALUES (?, ?, ?, ?)`,
		tokenHash, userID, expiresAt, now,
	)
	return err
}

// GetUserBySession întoarce utilizatorul asociat tokenului dacă sesiunea există și nu a expirat.
func (s *Store) GetUserBySession(rawToken string, now int64) (*models.User, error) {
	tokenHash := hashToken(rawToken)

	var userID int64
	var expiresAt int64
	err := s.DB.QueryRow(
		`SELECT user_id, expires_at FROM sessions WHERE token_hash = ?`,
		tokenHash,
	).Scan(&userID, &expiresAt)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, models.ErrNotFound
	}
	if err != nil {
		return nil, err
	}

	if expiresAt <= now {
		_, _ = s.DB.Exec(`DELETE FROM sessions WHERE token_hash = ?`, tokenHash)
		return nil, models.ErrNotFound
	}

	return s.GetUserByID(userID)
}

// DeleteSession șterge sesiunea la delogare.
func (s *Store) DeleteSession(rawToken string) error {
	tokenHash := hashToken(rawToken)
	_, err := s.DB.Exec(`DELETE FROM sessions WHERE token_hash = ?`, tokenHash)
	return err
}
