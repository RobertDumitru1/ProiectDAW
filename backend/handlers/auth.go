package handlers

import (
	"crypto/rand"
	"encoding/hex"
	"errors"
	"net/http"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"golang.org/x/crypto/bcrypt"

	"studyhub/models"
)

func (app *App) handleRegister(c *gin.Context) {
	var input models.AuthInput
	if err := c.ShouldBindJSON(&input); err != nil {
		writeError(c, http.StatusBadRequest, "date de înregistrare invalide")
		return
	}

	email := strings.ToLower(strings.TrimSpace(input.Email))
	if !isValidEmail(email) {
		writeError(c, http.StatusBadRequest, "email invalid")
		return
	}

	// bcrypt lucrează pe octeți (limita algoritmului este 72 de octeți).
	passwordBytes := len(input.Password)
	if passwordBytes < 8 || passwordBytes > 72 {
		writeError(c, http.StatusBadRequest, "parola trebuie să aibă între 8 și 72 de octeți")
		return
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(input.Password), bcrypt.DefaultCost)
	if err != nil {
		internalError(c, err)
		return
	}

	user, err := app.Store.CreateUser(email, string(hash))
	if errors.Is(err, models.ErrDuplicate) {
		writeError(c, http.StatusConflict, "există deja un cont cu acest email")
		return
	}
	if err != nil {
		internalError(c, err)
		return
	}

	me, err := app.Store.BuildMe(user)
	if err != nil {
		internalError(c, err)
		return
	}
	c.JSON(http.StatusCreated, me)
}

func (app *App) handleLogin(c *gin.Context) {
	var input models.AuthInput
	if err := c.ShouldBindJSON(&input); err != nil {
		writeError(c, http.StatusBadRequest, "date de autentificare invalide")
		return
	}

	email := strings.ToLower(strings.TrimSpace(input.Email))
	if email == "" || input.Password == "" {
		writeError(c, http.StatusBadRequest, "emailul și parola sunt obligatorii")
		return
	}

	user, err := app.Store.GetUserByEmail(email)
	if errors.Is(err, models.ErrNotFound) {
		writeError(c, http.StatusUnauthorized, "email sau parolă greșite")
		return
	}
	if err != nil {
		internalError(c, err)
		return
	}

	if err := bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(input.Password)); err != nil {
		writeError(c, http.StatusUnauthorized, "email sau parolă greșite")
		return
	}

	token, err := generateSessionToken()
	if err != nil {
		internalError(c, err)
		return
	}

	expiresAt := time.Now().Add(app.Config.SessionDuration).Unix()
	if err := app.Store.CreateSession(user.ID, token, expiresAt); err != nil {
		internalError(c, err)
		return
	}

	maxAge := int(app.Config.SessionDuration.Seconds())
	c.SetSameSite(http.SameSiteLaxMode)
	c.SetCookie(sessionCookieName, token, maxAge, "/", "", false, true)

	me, err := app.Store.BuildMe(user)
	if err != nil {
		internalError(c, err)
		return
	}
	c.JSON(http.StatusOK, me)
}

func (app *App) handleLogout(c *gin.Context) {
	if token, err := c.Cookie(sessionCookieName); err == nil && token != "" {
		_ = app.Store.DeleteSession(token)
	}
	c.SetSameSite(http.SameSiteLaxMode)
	c.SetCookie(sessionCookieName, "", -1, "/", "", false, true)
	c.Status(http.StatusNoContent)
}

func (app *App) handleGetMe(c *gin.Context) {
	user := currentUser(c)
	me, err := app.Store.BuildMe(user)
	if err != nil {
		internalError(c, err)
		return
	}
	c.JSON(http.StatusOK, me)
}

func generateSessionToken() (string, error) {
	buf := make([]byte, 32)
	if _, err := rand.Read(buf); err != nil {
		return "", err
	}
	return hex.EncodeToString(buf), nil
}

// isValidEmail verifică forma de bază ceva@domeniu.extensie, fără spații.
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
