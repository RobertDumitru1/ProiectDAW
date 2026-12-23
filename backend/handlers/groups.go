package handlers

import (
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"

	"studyhub/models"
)

func (app *App) registerGroupRoutes(api *gin.RouterGroup) {
	auth := api.Group("")
	auth.Use(app.requireAuth())
	{
		auth.GET("/groups", app.handleListGroups)
		auth.GET("/groups/:id", app.handleGetGroup)
		auth.DELETE("/groups/:id", app.handleDeleteGroup)
	}

	member := api.Group("")
	member.Use(app.requireAuth(), app.requireCompleteProfile())
	{
		member.POST("/groups", app.handleCreateGroup)
		member.POST("/groups/:id/join", app.handleJoinGroup)
		member.DELETE("/groups/:id/join", app.handleLeaveGroup)
		member.GET("/groups/:id/requests", app.handleListGroupRequests)
		member.PUT("/groups/:id/requests/:userId", app.handleAcceptGroupRequest)
		member.DELETE("/groups/:id/requests/:userId", app.handleRejectGroupRequest)
		member.DELETE("/groups/:id/members/:userId", app.handleRemoveGroupMember)
	}
}

func (app *App) handleListGroups(c *gin.Context) {
	params, ok := parseListParams(c, nil)
	if !ok {
		return
	}

	items, total, err := app.Services.ListGroups(currentUser(c), c.Query("q"), params)
	if err != nil {
		internalError(c, err)
		return
	}

	c.JSON(http.StatusOK, models.PageResponse{
		Items: items,
		Page:  params.Page,
		Limit: params.Limit,
		Total: total,
	})
}

func (app *App) handleGetGroup(c *gin.Context) {
	groupID, ok := parseID(c, "id")
	if !ok {
		return
	}

	group, err := app.Services.GetGroup(currentUser(c), groupID)
	if err != nil {
		writeGroupError(c, err)
		return
	}

	c.JSON(http.StatusOK, group)
}

func (app *App) handleCreateGroup(c *gin.Context) {
	var input models.GroupInput
	if err := c.ShouldBindJSON(&input); err != nil {
		writeError(c, http.StatusBadRequest, "date de grup invalide")
		return
	}

	group, err := app.Services.CreateGroup(currentUser(c), input)
	if err != nil {
		writeGroupError(c, err)
		return
	}

	c.JSON(http.StatusCreated, group)
}

func (app *App) handleDeleteGroup(c *gin.Context) {
	groupID, ok := parseID(c, "id")
	if !ok {
		return
	}

	err := app.Services.DeleteGroup(currentUser(c), groupID)
	if errors.Is(err, models.ErrForbidden) {
		writeError(c, http.StatusForbidden, "doar moderatorul poate sterge grupul")
		return
	}
	if err != nil {
		writeGroupError(c, err)
		return
	}

	c.Status(http.StatusNoContent)
}

func (app *App) handleJoinGroup(c *gin.Context) {
	groupID, ok := parseID(c, "id")
	if !ok {
		return
	}

	if err := app.Services.JoinGroup(currentUser(c), groupID); err != nil {
		writeGroupError(c, err)
		return
	}

	c.JSON(http.StatusCreated, gin.H{"status": "pending"})
}

func (app *App) handleLeaveGroup(c *gin.Context) {
	groupID, ok := parseID(c, "id")
	if !ok {
		return
	}

	if err := app.Services.LeaveGroup(currentUser(c), groupID); err != nil {
		writeGroupError(c, err)
		return
	}

	c.Status(http.StatusNoContent)
}

func (app *App) handleListGroupRequests(c *gin.Context) {
	groupID, ok := parseID(c, "id")
	if !ok {
		return
	}

	items, err := app.Services.ListGroupRequests(currentUser(c), groupID)
	if err != nil {
		writeGroupError(c, err)
		return
	}

	c.JSON(http.StatusOK, gin.H{"items": items})
}

func (app *App) handleAcceptGroupRequest(c *gin.Context) {
	groupID, userID, ok := parseGroupAndUser(c)
	if !ok {
		return
	}

	if err := app.Services.AcceptGroupRequest(currentUser(c), groupID, userID); err != nil {
		writeGroupError(c, err)
		return
	}

	c.JSON(http.StatusOK, gin.H{"status": "accepted"})
}

func (app *App) handleRejectGroupRequest(c *gin.Context) {
	groupID, userID, ok := parseGroupAndUser(c)
	if !ok {
		return
	}

	if err := app.Services.RejectGroupRequest(currentUser(c), groupID, userID); err != nil {
		writeGroupError(c, err)
		return
	}

	c.Status(http.StatusNoContent)
}

func (app *App) handleRemoveGroupMember(c *gin.Context) {
	groupID, userID, ok := parseGroupAndUser(c)
	if !ok {
		return
	}

	if err := app.Services.RemoveGroupMember(currentUser(c), groupID, userID); err != nil {
		writeGroupError(c, err)
		return
	}

	c.Status(http.StatusNoContent)
}

func parseGroupAndUser(c *gin.Context) (int64, int64, bool) {
	groupID, ok := parseID(c, "id")
	if !ok {
		return 0, 0, false
	}
	userID, ok := parseID(c, "userId")
	return groupID, userID, ok
}

func writeGroupError(c *gin.Context, err error) {
	switch {
	case errors.Is(err, models.ErrInvalid):
		writeError(c, http.StatusBadRequest, err.Error())
	case errors.Is(err, models.ErrNotFound):
		writeError(c, http.StatusNotFound, "grupul nu exista")
	case errors.Is(err, models.ErrNotMember), errors.Is(err, models.ErrNotListed):
		writeError(c, http.StatusNotFound, err.Error())
	case errors.Is(err, models.ErrForbidden):
		writeError(c, http.StatusForbidden, "doar moderatorul poate face asta")
	case errors.Is(err, models.ErrDuplicate):
		writeError(c, http.StatusConflict, "esti deja in grup sau ai o cerere trimisa")
	case errors.Is(err, models.ErrModeratorLeave), errors.Is(err, models.ErrModeratorRemove):
		writeError(c, http.StatusConflict, err.Error())
	default:
		internalError(c, err)
	}
}
