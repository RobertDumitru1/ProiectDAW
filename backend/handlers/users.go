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
	listParams, ok := parseListParams(c, []string{"name", "newest"})
	if !ok {
		return
	}

	searchInput := models.UserSearchInput{
		Query:      c.Query("q"),
		Faculty:    c.Query("faculty"),
		StudyYear:  c.Query("study_year"),
		ListParams: listParams,
	}

	items, total, err := app.Services.SearchUsers(currentUser(c), searchInput)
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
		Page:  listParams.Page,
		Limit: listParams.Limit,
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
