package handlers

import (
	"errors"
	"io"
	"net/http"

	"github.com/gin-gonic/gin"

	"studyhub/models"
	"studyhub/services"
)

func (app *App) handleUploadAvatar(c *gin.Context) {
	user := currentUser(c)

	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, services.MaxAvatarBytes+256*1024)

	fileHeader, err := c.FormFile("avatar")
	if err != nil {
		var maxErr *http.MaxBytesError
		if errors.As(err, &maxErr) {
			writeError(c, http.StatusRequestEntityTooLarge, "fotografia poate avea cel mult 2 MB")
			return
		}
		writeError(c, http.StatusBadRequest, "lipsește fotografia")
		return
	}

	file, err := fileHeader.Open()
	if err != nil {
		internalError(c, err)
		return
	}
	defer file.Close()

	data, err := io.ReadAll(io.LimitReader(file, services.MaxAvatarBytes+1))
	if err != nil {
		var maxErr *http.MaxBytesError
		if errors.As(err, &maxErr) {
			writeError(c, http.StatusRequestEntityTooLarge, "fotografia poate avea cel mult 2 MB")
			return
		}
		internalError(c, err)
		return
	}

	me, err := app.Services.UploadAvatar(user, data)
	if errors.Is(err, models.ErrTooLarge) {
		writeError(c, http.StatusRequestEntityTooLarge, "fotografia poate avea cel mult 2 MB")
		return
	}
	if errors.Is(err, models.ErrMediaType) {
		writeError(c, http.StatusUnsupportedMediaType, "fotografia trebuie să fie JPEG, PNG sau WebP")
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

	c.JSON(http.StatusOK, me)
}

func (app *App) handleServeAvatar(c *gin.Context) {
	fullPath, err := app.Services.ResolveAvatarPath(c.Param("filename"))
	if errors.Is(err, models.ErrNotFound) {
		writeError(c, http.StatusNotFound, "fotografia nu există")
		return
	}
	if err != nil {
		internalError(c, err)
		return
	}

	c.File(fullPath)
}
