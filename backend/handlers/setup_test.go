package handlers

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gin-gonic/gin"

	"studyhub/config"
	"studyhub/database"
	"studyhub/repository"
	"studyhub/services"
)

type testEnv struct {
	t      *testing.T
	app    *App
	router *gin.Engine
}

func newTestEnv(t *testing.T) *testEnv {
	t.Helper()
	gin.SetMode(gin.TestMode)

	db, err := database.Open(":memory:")
	if err != nil {
		t.Fatalf("deschidere sqlite in memorie: %v", err)
	}
	t.Cleanup(func() {
		_ = database.Close(db)
	})

	cfg := config.Config{
		Port:            "8080",
		DBPath:          ":memory:",
		UploadDir:       t.TempDir(),
		SessionDuration: 2 * time.Hour,
	}

	repo := repository.New(db)
	svc := services.New(repo, cfg.UploadDir, cfg.SessionDuration)
	app := NewApp(cfg, svc)
	return &testEnv{
		t:      t,
		app:    app,
		router: app.Router(),
	}
}

func (e *testEnv) requestJSON(method, path string, body any, cookie *http.Cookie) *httptest.ResponseRecorder {
	e.t.Helper()

	var reader *bytes.Reader
	if body != nil {
		raw, err := json.Marshal(body)
		if err != nil {
			e.t.Fatalf("serializare json: %v", err)
		}
		reader = bytes.NewReader(raw)
	} else {
		reader = bytes.NewReader(nil)
	}

	req := httptest.NewRequest(method, path, reader)
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	if cookie != nil {
		req.AddCookie(cookie)
	}

	rec := httptest.NewRecorder()
	e.router.ServeHTTP(rec, req)
	return rec
}

func findSessionCookie(rec *httptest.ResponseRecorder) *http.Cookie {
	for _, c := range rec.Result().Cookies() {
		if c.Name == sessionCookieName {
			return c
		}
	}
	return nil
}
