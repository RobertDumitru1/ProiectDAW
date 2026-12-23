package handlers

import (
	"log"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"

	"studyhub/models"
)

const (
	pageSize = 10
	maxLimit = 50
)

func writeError(c *gin.Context, status int, message string) {
	c.JSON(status, gin.H{"error": message})
}

func internalError(c *gin.Context, err error) {
	log.Printf("eroare interna: %v", err)
	writeError(c, http.StatusInternalServerError, "eroare interna")
}

func parseID(c *gin.Context, param string) (int64, bool) {
	raw := c.Param(param)
	id, err := strconv.ParseInt(raw, 10, 64)
	if err != nil || id < 1 {
		writeError(c, http.StatusBadRequest, "identificator invalid")
		return 0, false
	}
	return id, true
}

func parsePage(c *gin.Context) (int, bool) {
	raw := c.DefaultQuery("page", "1")
	page, err := strconv.Atoi(raw)
	if err != nil || page < 1 {
		writeError(c, http.StatusBadRequest, "pagina invalida")
		return 0, false
	}
	return page, true
}

func parseListParams(c *gin.Context, allowedSorts []string) (models.ListParams, bool) {
	page, ok := parsePage(c)
	if !ok {
		return models.ListParams{}, false
	}

	rawLimit := c.DefaultQuery("limit", strconv.Itoa(pageSize))
	limit, err := strconv.Atoi(rawLimit)
	if err != nil || limit < 1 || limit > maxLimit {
		writeError(c, http.StatusBadRequest, "limita invalida")
		return models.ListParams{}, false
	}

	defaultSort := ""
	if len(allowedSorts) > 0 {
		defaultSort = allowedSorts[0]
	}

	sortBy := c.DefaultQuery("sort", defaultSort)
	if len(allowedSorts) > 0 {
		validSort := false
		for _, allowed := range allowedSorts {
			if sortBy == allowed {
				validSort = true
				break
			}
		}
		if !validSort {
			writeError(c, http.StatusBadRequest, "criteriu de sortare invalid")
			return models.ListParams{}, false
		}
	}

	return models.ListParams{
		Page:  page,
		Limit: limit,
		Sort:  sortBy,
	}, true
}
