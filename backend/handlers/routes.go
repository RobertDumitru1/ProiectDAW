package handlers

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

func (app *App) Router() *gin.Engine {
	router := gin.New()
	router.Use(gin.Logger())
	router.Use(jsonRecovery())
	router.HandleMethodNotAllowed = true

	router.NoRoute(func(c *gin.Context) {
		writeError(c, http.StatusNotFound, "rută inexistentă")
	})
	router.NoMethod(func(c *gin.Context) {
		writeError(c, http.StatusMethodNotAllowed, "metodă HTTP nepermisă")
	})

	api := router.Group("/api")
	api.GET("/health", app.handleHealth)
	api.GET("/avatars/:filename", app.handleServeAvatar)

	api.POST("/register", app.handleRegister)
	api.POST("/login", app.handleLogin)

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
		auth.PUT("/me/profile", app.handleUpdateProfile)
		auth.PUT("/me/avatar", app.handleUploadAvatar)
	}

	app.registerFollowRoutes(api)
	app.registerPostRoutes(api)

	return router
}

func (app *App) handleHealth(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"status": "ok"})
}

func jsonRecovery() gin.HandlerFunc {
	return gin.CustomRecovery(func(c *gin.Context, _ any) {
		writeError(c, http.StatusInternalServerError, "eroare internă")
	})
}
