package handlers

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

// Router construiește serverul Gin și înregistrează toate rutele API-ului.
func (app *App) Router() *gin.Engine {
	router := gin.New()
	router.Use(gin.Logger())
	router.Use(jsonRecovery())
	router.HandleMethodNotAllowed = true

	// Rutele sau metodele inexistente răspund tot în format JSON {"error": "..."}.
	router.NoRoute(func(c *gin.Context) {
		writeError(c, http.StatusNotFound, "rută inexistentă")
	})
	router.NoMethod(func(c *gin.Context) {
		writeError(c, http.StatusMethodNotAllowed, "metodă HTTP nepermisă")
	})

	api := router.Group("/api")
	api.GET("/health", app.handleHealth)
	api.GET("/avatars/:filename", app.handleServeAvatar)

	// Etapa 3: conturi și sesiuni
	api.POST("/register", app.handleRegister)
	api.POST("/login", app.handleLogin)

	// Etapa 5: căutare și profiluri (accesibile și vizitatorilor, cu autentificare opțională)
	public := api.Group("")
	public.Use(app.optionalAuth())
	{
		public.GET("/users", app.handleSearchUsers)
		public.GET("/users/:id", app.handleGetUser)
	}

	auth := api.Group("")
	auth.Use(app.requireAuth())
	{
		auth.POST("/logout", app.handleLogout)
		auth.GET("/me", app.handleGetMe)

		// Etapa 4: profil și fotografie
		auth.PUT("/me/profile", app.handleUpdateProfile)
		auth.PUT("/me/avatar", app.handleUploadAvatar)
	}

	return router
}

func (app *App) handleHealth(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"status": "ok"})
}

// jsonRecovery prinde eventualele panic-uri și răspunde cu JSON 500, nu text gol.
func jsonRecovery() gin.HandlerFunc {
	return gin.CustomRecovery(func(c *gin.Context, _ any) {
		writeError(c, http.StatusInternalServerError, "eroare internă")
	})
}
