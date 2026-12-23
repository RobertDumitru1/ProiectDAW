package handlers

import (
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestServeFrontend(t *testing.T) {
	env := newTestEnv(t)
	root := t.TempDir()
	dist := filepath.Join(root, "dist")
	if err := os.MkdirAll(filepath.Join(dist, "assets"), 0o755); err != nil {
		t.Fatal(err)
	}
	for name, content := range map[string]string{
		"dist/index.html":    "<title>StudyHub</title>",
		"dist/assets/app.js": "export {}",
		"secret.txt":         "secret",
	} {
		if err := os.WriteFile(filepath.Join(root, name), []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}

	env.expect(http.StatusNotFound, http.MethodGet, "/grupuri/1", nil, nil, nil)
	env.app.Config.StaticDir = dist

	for _, path := range []string{"/", "/grupuri/1"} {
		res := env.requestJSON(http.MethodGet, path, nil, nil)
		if res.Code != http.StatusOK || !strings.Contains(res.Body.String(), "StudyHub") {
			t.Errorf("%s: asteptam pagina aplicatiei, am primit %d", path, res.Code)
		}
	}

	script := env.requestJSON(http.MethodGet, "/assets/app.js", nil, nil)
	if script.Code != http.StatusOK || !strings.HasPrefix(script.Header().Get("Content-Type"), "text/javascript") {
		t.Errorf("script servit gresit: %d %q", script.Code, script.Header().Get("Content-Type"))
	}

	for _, path := range []string{"/assets/lipsa.js", "/api/lipsa", "/../secret.txt", "/%2e%2e/secret.txt"} {
		env.expect(http.StatusNotFound, http.MethodGet, path, nil, nil, nil)
	}
	env.expect(http.StatusNotFound, http.MethodPost, "/grupuri", nil, nil, nil)
}
