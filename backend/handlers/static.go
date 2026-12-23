package handlers

import (
	"io/fs"
	"mime"
	"net/http"
	"os"
	"path"
	"strings"

	"github.com/gin-gonic/gin"
)

func (app *App) handleNoRoute(c *gin.Context) {
	urlPath := c.Request.URL.Path
	isRead := c.Request.Method == http.MethodGet || c.Request.Method == http.MethodHead
	isAPI := urlPath == "/api" || strings.HasPrefix(urlPath, "/api/")

	if !isRead || isAPI || !app.serveFrontend(c, urlPath) {
		writeError(c, http.StatusNotFound, "ruta inexistenta")
	}
}

func (app *App) serveFrontend(c *gin.Context, urlPath string) bool {
	if app.Config.StaticDir == "" {
		return false
	}

	files := os.DirFS(app.Config.StaticDir)
	name := strings.TrimPrefix(path.Clean("/"+urlPath), "/")
	if !isRegularFile(files, name) {
		if path.Ext(name) != "" || !isRegularFile(files, "index.html") {
			return false
		}
		name = "index.html"
	}

	if name == "index.html" {
		c.Header("Cache-Control", "no-cache")
	}
	if path.Ext(name) == ".js" {
		c.Header("Content-Type", "text/javascript; charset=utf-8")
	} else if contentType := mime.TypeByExtension(path.Ext(name)); contentType != "" {
		c.Header("Content-Type", contentType)
	}
	http.ServeFileFS(c.Writer, c.Request, files, name)
	return true
}

func isRegularFile(files fs.FS, name string) bool {
	info, err := fs.Stat(files, name)
	return err == nil && info.Mode().IsRegular()
}
