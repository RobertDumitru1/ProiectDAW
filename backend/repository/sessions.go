package repository

import (
	"errors"
	"time"

	"gorm.io/gorm"

	"studyhub/models"
)

func (r *Repository) CreateSession(tokenHash string, userID int64, expiresAt int64) error {
	session := models.Session{
		TokenHash: tokenHash,
		UserID:    userID,
		ExpiresAt: expiresAt,
		CreatedAt: time.Now().Unix(),
	}
	return r.DB.Create(&session).Error
}

func (r *Repository) GetSession(tokenHash string) (*models.Session, error) {
	var session models.Session
	err := r.DB.Where("token_hash = ?", tokenHash).First(&session).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, models.ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	return &session, nil
}

func (r *Repository) DeleteSession(tokenHash string) error {
	return r.DB.Where("token_hash = ?", tokenHash).Delete(&models.Session{}).Error
}
