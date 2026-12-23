package services

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"strings"
	"time"

	"golang.org/x/crypto/bcrypt"

	"studyhub/models"
)

func (svc *Services) Register(input models.AuthInput) (models.Me, error) {
	email := strings.ToLower(strings.TrimSpace(input.Email))
	if !isValidEmail(email) {
		return models.Me{}, models.Invalid("email invalid")
	}

	passwordBytes := len(input.Password)
	if passwordBytes < 8 || passwordBytes > 72 {
		return models.Me{}, models.Invalid("parola trebuie să aibă între 8 și 72 de octeți")
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(input.Password), bcrypt.DefaultCost)
	if err != nil {
		return models.Me{}, err
	}

	user, err := svc.Repo.CreateUser(email, string(hash))
	if err != nil {
		return models.Me{}, err
	}

	return svc.BuildMe(user)
}

func (svc *Services) Login(input models.AuthInput) (models.Me, string, error) {
	email := strings.ToLower(strings.TrimSpace(input.Email))
	if email == "" || input.Password == "" {
		return models.Me{}, "", models.Invalid("emailul și parola sunt obligatorii")
	}

	user, err := svc.Repo.GetUserByEmail(email)
	if errors.Is(err, models.ErrNotFound) {
		return models.Me{}, "", models.ErrForbidden
	}
	if err != nil {
		return models.Me{}, "", err
	}

	if err := bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(input.Password)); err != nil {
		return models.Me{}, "", models.ErrForbidden
	}

	rawToken, err := generateRandomHex(32)
	if err != nil {
		return models.Me{}, "", err
	}

	expiresAt := time.Now().Add(svc.SessionDuration).Unix()
	if err := svc.Repo.CreateSession(hashToken(rawToken), user.ID, expiresAt); err != nil {
		return models.Me{}, "", err
	}

	me, err := svc.BuildMe(user)
	if err != nil {
		return models.Me{}, "", err
	}

	return me, rawToken, nil
}

func (svc *Services) Logout(rawToken string) error {
	if rawToken == "" {
		return nil
	}
	return svc.Repo.DeleteSession(hashToken(rawToken))
}

func (svc *Services) GetUserBySession(rawToken string) (*models.User, error) {
	if rawToken == "" {
		return nil, models.ErrNotFound
	}

	tokenHash := hashToken(rawToken)
	session, err := svc.Repo.GetSession(tokenHash)
	if err != nil {
		return nil, err
	}

	if session.ExpiresAt <= time.Now().Unix() {
		_ = svc.Repo.DeleteSession(tokenHash)
		return nil, models.ErrNotFound
	}

	return svc.Repo.GetUserByID(session.UserID)
}

func (svc *Services) EnsureAdmin(email, password string) error {
	cleanEmail := strings.ToLower(strings.TrimSpace(email))
	if cleanEmail == "" || password == "" {
		return nil
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return err
	}

	return svc.Repo.EnsureAdmin(cleanEmail, string(hash))
}

func hashToken(rawToken string) string {
	sum := sha256.Sum256([]byte(rawToken))
	return hex.EncodeToString(sum[:])
}

func generateRandomHex(numBytes int) (string, error) {
	buf := make([]byte, numBytes)
	if _, err := rand.Read(buf); err != nil {
		return "", err
	}
	return hex.EncodeToString(buf), nil
}

func isValidEmail(email string) bool {
	if email == "" || strings.ContainsAny(email, " \t\r\n") {
		return false
	}
	at := strings.IndexByte(email, '@')
	if at <= 0 || at != strings.LastIndexByte(email, '@') {
		return false
	}
	domain := email[at+1:]
	dot := strings.LastIndexByte(domain, '.')
	return dot > 0 && dot < len(domain)-1
}
