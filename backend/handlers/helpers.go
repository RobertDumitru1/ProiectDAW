package handlers

import (
	"log"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

const pageSize = 10

// writeError trimite mereu eroarea în formatul {"error": "mesaj"}.
func writeError(c *gin.Context, status int, message string) {
	c.JSON(status, gin.H{"error": message})
}

// internalError scrie eroarea reală în consolă și trimite un mesaj generic clientului.
func internalError(c *gin.Context, err error) {
	log.Printf("eroare internă: %v", err)
	writeError(c, http.StatusInternalServerError, "eroare internă")
}

// parseID citește un ID numeric pozitiv din adresa rutei (de exemplu :id).
func parseID(c *gin.Context, param string) (int64, bool) {
	raw := c.Param(param)
	id, err := strconv.ParseInt(raw, 10, 64)
	if err != nil || id < 1 {
		writeError(c, http.StatusBadRequest, "identificator invalid")
		return 0, false
	}
	return id, true
}

// parsePage citește parametrul ?page= (implicit 1) și verifică să fie întreg pozitiv.
func parsePage(c *gin.Context) (int, bool) {
	raw := c.DefaultQuery("page", "1")
	page, err := strconv.Atoi(raw)
	if err != nil || page < 1 {
		writeError(c, http.StatusBadRequest, "pagină invalidă")
		return 0, false
	}
	return page, true
}
