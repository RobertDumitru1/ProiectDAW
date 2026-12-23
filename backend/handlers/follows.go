package handlers

import (
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"

	"studyhub/models"
)

func (app *App) registerFollowRoutes(api *gin.RouterGroup) {
	member := api.Group("")
	member.Use(app.requireAuth(), app.requireCompleteProfile())
	{
		member.POST("/users/:id/follow", app.handleFollowUser)
		member.DELETE("/users/:id/follow", app.handleUnfollowUser)
		member.GET("/me/follow-requests", app.handleListFollowRequests)
		member.PUT("/me/follow-requests/:id", app.handleAcceptFollowRequest)
		member.DELETE("/me/follow-requests/:id", app.handleRejectFollowRequest)
	}
}

func (app *App) handleFollowUser(c *gin.Context) {
	targetID, ok := parseID(c, "id")
	if !ok {
		return
	}

	status, err := app.Services.FollowUser(currentUser(c), targetID)
	if errors.Is(err, models.ErrNotFound) {
		writeError(c, http.StatusNotFound, "studentul nu există")
		return
	}
	if errors.Is(err, models.ErrInvalid) {
		writeError(c, http.StatusBadRequest, err.Error())
		return
	}
	if errors.Is(err, models.ErrDuplicate) {
		writeError(c, http.StatusConflict, "urmărești deja acest student sau ai o cerere trimisă")
		return
	}
	if err != nil {
		internalError(c, err)
		return
	}

	c.JSON(http.StatusCreated, gin.H{"status": status})
}

func (app *App) handleUnfollowUser(c *gin.Context) {
	targetID, ok := parseID(c, "id")
	if !ok {
		return
	}

	err := app.Services.UnfollowUser(currentUser(c), targetID)
	if errors.Is(err, models.ErrNotFound) {
		writeError(c, http.StatusNotFound, "nu urmărești acest student")
		return
	}
	if err != nil {
		internalError(c, err)
		return
	}

	c.Status(http.StatusNoContent)
}

func (app *App) handleListFollowRequests(c *gin.Context) {
	items, err := app.Services.ListFollowRequests(currentUser(c))
	if err != nil {
		internalError(c, err)
		return
	}

	c.JSON(http.StatusOK, gin.H{"items": items})
}

func (app *App) handleAcceptFollowRequest(c *gin.Context) {
	followerID, ok := parseID(c, "id")
	if !ok {
		return
	}

	err := app.Services.AcceptFollowRequest(currentUser(c), followerID)
	if errors.Is(err, models.ErrNotFound) {
		writeError(c, http.StatusNotFound, "cererea nu mai există")
		return
	}
	if err != nil {
		internalError(c, err)
		return
	}

	c.JSON(http.StatusOK, gin.H{"status": "accepted"})
}

func (app *App) handleRejectFollowRequest(c *gin.Context) {
	followerID, ok := parseID(c, "id")
	if !ok {
		return
	}

	err := app.Services.RejectFollowRequest(currentUser(c), followerID)
	if errors.Is(err, models.ErrNotFound) {
		writeError(c, http.StatusNotFound, "cererea nu mai există")
		return
	}
	if err != nil {
		internalError(c, err)
		return
	}

	c.Status(http.StatusNoContent)
}
