package handlers

import (
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"

	"studyhub/models"
)

func (app *App) registerAdminRoutes(api *gin.RouterGroup) {
	admin := api.Group("/admin")
	admin.Use(app.requireAuth(), app.requireAdmin())
	{
		admin.GET("/users", app.handleListAccounts)
		admin.DELETE("/users/:id", app.handleDeleteAccount)
	}
}

func (app *App) handleListAccounts(c *gin.Context) {
	params, ok := parseListParams(c, nil)
	if !ok {
		return
	}

	items, total, err := app.Services.ListAccounts(params)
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

func (app *App) handleDeleteAccount(c *gin.Context) {
	userID, ok := parseID(c, "id")
	if !ok {
		return
	}

	err := app.Services.DeleteAccount(userID)
	if errors.Is(err, models.ErrNotFound) {
		writeError(c, http.StatusNotFound, "contul nu exista")
		return
	}
	if errors.Is(err, models.ErrForbidden) {
		writeError(c, http.StatusForbidden, "un cont de administrator nu poate fi sters")
		return
	}
	if err != nil {
		internalError(c, err)
		return
	}

	c.Status(http.StatusNoContent)
}
