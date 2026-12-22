package handlers

import (
	"errors"
	"fmt"
	"net/http"
	"strings"
	"unicode/utf8"

	"github.com/gin-gonic/gin"

	"studyhub/models"
	"studyhub/textutil"
)

func (app *App) handleUpdateProfile(c *gin.Context) {
	user := currentUser(c)

	var input models.ProfileInput
	if err := c.ShouldBindJSON(&input); err != nil {
		writeError(c, http.StatusBadRequest, "date de profil invalide")
		return
	}

	fullName, errMsg := validateTextField(input.FullName, "numele", 3, 100)
	if errMsg != "" {
		writeError(c, http.StatusBadRequest, errMsg)
		return
	}

	bio, errMsg := validateTextField(input.Bio, "descrierea", 1, 300)
	if errMsg != "" {
		writeError(c, http.StatusBadRequest, errMsg)
		return
	}

	faculty, errMsg := validateTextField(input.Faculty, "facultatea", 2, 100)
	if errMsg != "" {
		writeError(c, http.StatusBadRequest, errMsg)
		return
	}

	if input.StudyYear < 1 || input.StudyYear > 6 {
		writeError(c, http.StatusBadRequest, "anul de studiu trebuie să fie între 1 și 6")
		return
	}

	if input.Visibility != "public" && input.Visibility != "private" {
		writeError(c, http.StatusBadRequest, "vizibilitate invalidă")
		return
	}

	cleanInput := models.ProfileInput{
		FullName:   fullName,
		Bio:        bio,
		Faculty:    faculty,
		StudyYear:  input.StudyYear,
		Visibility: input.Visibility,
	}

	updated, err := app.Store.UpdateProfile(user.ID, cleanInput, textutil.Normalize(fullName))
	if err != nil {
		internalError(c, err)
		return
	}

	me, err := app.Store.BuildMe(updated)
	if err != nil {
		internalError(c, err)
		return
	}
	c.JSON(http.StatusOK, me)
}

func (app *App) handleSearchUsers(c *gin.Context) {
	q := textutil.Normalize(c.Query("q"))
	if q == "" {
		writeError(c, http.StatusBadRequest, "scrie un nume")
		return
	}

	page, ok := parsePage(c)
	if !ok {
		return
	}

	items, total, err := app.Store.SearchUsers(currentUser(c), q, page, pageSize)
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

	profile, err := app.Store.GetVisibleUser(currentUser(c), id)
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

// validateTextField elimină spațiile de la capete și verifică numărul de caractere (rune UTF-8).
func validateTextField(raw, label string, min, max int) (string, string) {
	trimmed := strings.TrimSpace(raw)
	length := utf8.RuneCountInString(trimmed)
	if length < min {
		return "", fmt.Sprintf("%s: minimum %d caractere", label, min)
	}
	if length > max {
		return "", fmt.Sprintf("%s: maximum %d de caractere", label, max)
	}
	return trimmed, ""
}
