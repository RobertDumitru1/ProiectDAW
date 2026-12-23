package services

import (
	"time"

	"studyhub/repository"
)

type Services struct {
	Repo            *repository.Repository
	UploadDir       string
	SessionDuration time.Duration
}

func New(repo *repository.Repository, uploadDir string, sessionDuration time.Duration) *Services {
	return &Services{
		Repo:            repo,
		UploadDir:       uploadDir,
		SessionDuration: sessionDuration,
	}
}
