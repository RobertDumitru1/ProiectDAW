package handlers

import (
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"

	"studyhub/models"
)

func (app *App) handleUpdateProfile(c *gin.Context) {
	user := currentUser(c)

	var input models.ProfileInput
	if err := c.ShouldBindJSON(&input); err != nil {
		writeError(c, http.StatusBadRequest, "date de profil invalide")
		return
	}

	me, err := app.Services.UpdateProfile(user.ID, input)
	if errors.Is(err, models.ErrInvalid) {
		writeError(c, http.StatusBadRequest, err.Error())
		return
	}
	if errors.Is(err, models.ErrDuplicate) {
		writeError(c, http.StatusConflict, "există deja un cont cu acest email")
		return
	}
	if err != nil {
		internalError(c, err)
		return
	}

	c.JSON(http.StatusOK, me)
}

func (app *App) handleSearchUsers(c *gin.Context) {
	page, ok := parsePage(c)
	if !ok {
		return
	}

	items, total, err := app.Services.SearchUsers(currentUser(c), c.Query("q"), page, pageSize)
	if errors.Is(err, models.ErrInvalid) {
		writeError(c, http.StatusBadRequest, err.Error())
		return
	}
	if err != nil {
		internalError(c, err)
		return
	}

	c.JSON(http.StatusOK, models.PageResponse{
		Items: items,
		Page:  page,
		Limit: pageSize,
		Total: total,
	})
}

func (app *App) handleGetUser(c *gin.Context) {
	id, ok := parseID(c, "id")
	if !ok {
		return
	}

	profile, err := app.Services.GetVisibleUser(currentUser(c), id)
	if errors.Is(err, models.ErrNotFound) {
		writeError(c, http.StatusNotFound, "studentul nu există")
		return
	}
	if err != nil {
		internalError(c, err)
		return
	}

	c.JSON(http.StatusOK, profile)
}
