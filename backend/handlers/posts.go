package handlers

import (
	"errors"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"

	"studyhub/models"
)

var allowedPostSorts = []string{"newest", "oldest", "updated", "popular", "title"}

func (app *App) registerPostRoutes(api *gin.RouterGroup) {
	public := api.Group("")
	public.Use(app.optionalAuth())
	{
		public.GET("/posts", app.handleListPublicPosts)
		public.GET("/posts/:id", app.handleGetPost)
		public.GET("/users/:id/posts", app.handleListUserPosts)
		public.GET("/subjects", app.handleListSubjects)
	}

	auth := api.Group("")
	auth.Use(app.requireAuth())
	{
		auth.PUT("/posts/:id", app.handleUpdatePost)
		auth.DELETE("/posts/:id", app.handleDeletePost)
	}

	member := api.Group("")
	member.Use(app.requireAuth(), app.requireCompleteProfile())
	{
		member.POST("/posts", app.handleCreatePost)
		member.PUT("/posts/:id/like", app.handleLikePost)
		member.DELETE("/posts/:id/like", app.handleUnlikePost)
		member.GET("/feed", app.handleGetFeed)
	}
}

func (app *App) handleCreatePost(c *gin.Context) {
	var input models.PostInput
	if err := c.ShouldBindJSON(&input); err != nil {
		writeError(c, http.StatusBadRequest, "date de postare invalide")
		return
	}

	post, err := app.Services.CreatePost(currentUser(c), input)
	if errors.Is(err, models.ErrInvalid) {
		writeError(c, http.StatusBadRequest, err.Error())
		return
	}
	if err != nil {
		internalError(c, err)
		return
	}

	c.JSON(http.StatusCreated, post)
}

func (app *App) handleGetPost(c *gin.Context) {
	postID, ok := parseID(c, "id")
	if !ok {
		return
	}

	post, err := app.Services.GetPost(currentUser(c), postID)
	if errors.Is(err, models.ErrNotFound) {
		writeError(c, http.StatusNotFound, "postarea nu exista")
		return
	}
	if errors.Is(err, models.ErrForbidden) {
		writeError(c, http.StatusForbidden, "postarea apartine unui profil privat")
		return
	}
	if err != nil {
		internalError(c, err)
		return
	}

	c.JSON(http.StatusOK, post)
}

func (app *App) handleUpdatePost(c *gin.Context) {
	postID, ok := parseID(c, "id")
	if !ok {
		return
	}

	var input models.PostInput
	if err := c.ShouldBindJSON(&input); err != nil {
		writeError(c, http.StatusBadRequest, "date de postare invalide")
		return
	}

	post, err := app.Services.UpdatePost(currentUser(c), postID, input)
	if errors.Is(err, models.ErrNotFound) {
		writeError(c, http.StatusNotFound, "postarea nu exista")
		return
	}
	if errors.Is(err, models.ErrForbidden) {
		writeError(c, http.StatusForbidden, "poti modifica doar postarile tale")
		return
	}
	if errors.Is(err, models.ErrInvalid) {
		writeError(c, http.StatusBadRequest, err.Error())
		return
	}
	if err != nil {
		internalError(c, err)
		return
	}

	c.JSON(http.StatusOK, post)
}

func (app *App) handleDeletePost(c *gin.Context) {
	postID, ok := parseID(c, "id")
	if !ok {
		return
	}

	err := app.Services.DeletePost(currentUser(c), postID)
	if errors.Is(err, models.ErrNotFound) {
		writeError(c, http.StatusNotFound, "postarea nu exista")
		return
	}
	if errors.Is(err, models.ErrForbidden) {
		writeError(c, http.StatusForbidden, "poti sterge doar postarile tale")
		return
	}
	if err != nil {
		internalError(c, err)
		return
	}

	c.Status(http.StatusNoContent)
}

func (app *App) handleLikePost(c *gin.Context) {
	postID, ok := parseID(c, "id")
	if !ok {
		return
	}

	err := app.Services.LikePost(currentUser(c), postID)
	if errors.Is(err, models.ErrNotFound) {
		writeError(c, http.StatusNotFound, "postarea nu exista")
		return
	}
	if errors.Is(err, models.ErrForbidden) {
		writeError(c, http.StatusForbidden, "postarea apartine unui profil privat")
		return
	}
	if err != nil {
		internalError(c, err)
		return
	}

	c.Status(http.StatusNoContent)
}

func (app *App) handleUnlikePost(c *gin.Context) {
	postID, ok := parseID(c, "id")
	if !ok {
		return
	}

	err := app.Services.UnlikePost(currentUser(c), postID)
	if errors.Is(err, models.ErrNotFound) {
		writeError(c, http.StatusNotFound, "postarea nu exista")
		return
	}
	if errors.Is(err, models.ErrForbidden) {
		writeError(c, http.StatusForbidden, "postarea apartine unui profil privat")
		return
	}
	if err != nil {
		internalError(c, err)
		return
	}

	c.Status(http.StatusNoContent)
}

func (app *App) handleListUserPosts(c *gin.Context) {
	userID, ok := parseID(c, "id")
	if !ok {
		return
	}

	filterInput, ok := readPostFilterParams(c)
	if !ok {
		return
	}

	items, total, err := app.Services.ListUserPosts(currentUser(c), userID, filterInput)
	if errors.Is(err, models.ErrNotFound) {
		writeError(c, http.StatusNotFound, "studentul nu exista")
		return
	}
	if errors.Is(err, models.ErrForbidden) {
		writeError(c, http.StatusForbidden, "profilul este privat")
		return
	}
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
		Page:  filterInput.Page,
		Limit: filterInput.Limit,
		Total: total,
	})
}

func (app *App) handleGetFeed(c *gin.Context) {
	filterInput, ok := readPostFilterParams(c)
	if !ok {
		return
	}

	items, total, err := app.Services.ListFeed(currentUser(c), filterInput)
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
		Page:  filterInput.Page,
		Limit: filterInput.Limit,
		Total: total,
	})
}

func (app *App) handleListPublicPosts(c *gin.Context) {
	filterInput, ok := readPostFilterParams(c)
	if !ok {
		return
	}

	items, total, err := app.Services.ListPublicPosts(currentUser(c), filterInput)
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
		Page:  filterInput.Page,
		Limit: filterInput.Limit,
		Total: total,
	})
}

func (app *App) handleListSubjects(c *gin.Context) {
	rawLimit := c.DefaultQuery("limit", "20")
	limit, err := strconv.Atoi(rawLimit)
	if err != nil || limit < 1 || limit > maxLimit {
		writeError(c, http.StatusBadRequest, "limita invalida")
		return
	}

	items, err := app.Services.ListPublicSubjects(limit)
	if errors.Is(err, models.ErrInvalid) {
		writeError(c, http.StatusBadRequest, err.Error())
		return
	}
	if err != nil {
		internalError(c, err)
		return
	}

	c.JSON(http.StatusOK, gin.H{"items": items})
}

func readPostFilterParams(c *gin.Context) (models.PostFilterInput, bool) {
	listParams, ok := parseListParams(c, allowedPostSorts)
	if !ok {
		return models.PostFilterInput{}, false
	}

	return models.PostFilterInput{
		Query:      c.Query("q"),
		Kind:       c.Query("kind"),
		Subject:    c.Query("subject"),
		ListParams: listParams,
	}, true
}
