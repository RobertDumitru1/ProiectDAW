package handlers

import (
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"

	"studyhub/models"
)

func (app *App) handleRegister(c *gin.Context) {
	var input models.AuthInput
	if err := c.ShouldBindJSON(&input); err != nil {
		writeError(c, http.StatusBadRequest, "date de inregistrare invalide")
		return
	}

	me, err := app.Services.Register(input)
	if errors.Is(err, models.ErrInvalid) {
		writeError(c, http.StatusBadRequest, err.Error())
		return
	}
	if errors.Is(err, models.ErrDuplicate) {
		writeError(c, http.StatusConflict, "exista deja un cont cu acest email")
		return
	}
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

	me, token, err := app.Services.Login(input)
	if errors.Is(err, models.ErrInvalid) {
		writeError(c, http.StatusBadRequest, err.Error())
		return
	}
	if errors.Is(err, models.ErrForbidden) {
		writeError(c, http.StatusUnauthorized, "email sau parola gresite")
		return
	}
	if err != nil {
		internalError(c, err)
		return
	}

	maxAge := int(app.Config.SessionDuration.Seconds())
	c.SetSameSite(http.SameSiteLaxMode)
	c.SetCookie(sessionCookieName, token, maxAge, "/", "", app.Config.CookieSecure, true)

	c.JSON(http.StatusOK, me)
}

func (app *App) handleLogout(c *gin.Context) {
	if token, err := c.Cookie(sessionCookieName); err == nil && token != "" {
		_ = app.Services.Logout(token)
	}
	c.SetSameSite(http.SameSiteLaxMode)
	c.SetCookie(sessionCookieName, "", -1, "/", "", app.Config.CookieSecure, true)
	c.Status(http.StatusNoContent)
}

func (app *App) handleGetMe(c *gin.Context) {
	user := currentUser(c)
	me, err := app.Services.BuildMe(user)
	if err != nil {
		internalError(c, err)
		return
	}
	c.JSON(http.StatusOK, me)
}
