package handlers

import (
	"net/http"
	"time"

	"github.com/gin-gonic/gin"

	"studyhub/models"
)

const (
	sessionCookieName = "studyhub_session"
	contextUserKey    = "currentUser"
)

// currentUser întoarce utilizatorul autentificat din contextul cererii (sau nil pentru vizitator).
func currentUser(c *gin.Context) *models.User {
	val, exists := c.Get(contextUserKey)
	if !exists {
		return nil
	}
	user, _ := val.(*models.User)
	return user
}

// optionalAuth verifică cookie-ul de sesiune dacă există, dar lasă cererea să treacă și fără cont.
func (app *App) optionalAuth() gin.HandlerFunc {
	return func(c *gin.Context) {
		token, err := c.Cookie(sessionCookieName)
		if err == nil && token != "" {
			user, err := app.Store.GetUserBySession(token, time.Now().Unix())
			if err == nil && user != nil {
				c.Set(contextUserKey, user)
			}
		}
		c.Next()
	}
}

// requireAuth respinge cu 401 orice cerere fără o sesiune validă.
func (app *App) requireAuth() gin.HandlerFunc {
	return func(c *gin.Context) {
		token, err := c.Cookie(sessionCookieName)
		if err != nil || token == "" {
			writeError(c, http.StatusUnauthorized, "autentificare necesară")
			c.Abort()
			return
		}

		user, err := app.Store.GetUserBySession(token, time.Now().Unix())
		if err != nil || user == nil {
			writeError(c, http.StatusUnauthorized, "autentificare necesară")
			c.Abort()
			return
		}

		c.Set(contextUserKey, user)
		c.Next()
	}
}

// requireCompleteProfile cere ca utilizatorul autentificat să își fi completat profilul.
func (app *App) requireCompleteProfile() gin.HandlerFunc {
	return func(c *gin.Context) {
		user := currentUser(c)
		if user == nil {
			writeError(c, http.StatusUnauthorized, "autentificare necesară")
			c.Abort()
			return
		}
		if !user.ProfileComplete {
			writeError(c, http.StatusForbidden, "completează-ți mai întâi profilul")
			c.Abort()
			return
		}
		c.Next()
	}
}

// requireAdmin permite accesul doar contului cu rolul admin.
func (app *App) requireAdmin() gin.HandlerFunc {
	return func(c *gin.Context) {
		user := currentUser(c)
		if user == nil {
			writeError(c, http.StatusUnauthorized, "autentificare necesară")
			c.Abort()
			return
		}
		if user.Role != "admin" {
			writeError(c, http.StatusForbidden, "acces interzis")
			c.Abort()
			return
		}
		c.Next()
	}
}
