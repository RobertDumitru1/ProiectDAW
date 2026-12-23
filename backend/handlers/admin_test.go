package handlers

import (
	"fmt"
	"net/http"
	"os"
	"testing"

	"studyhub/models"
)

func TestAdminListsAndDeletesAccounts(t *testing.T) {
	env := newTestEnv(t)
	if err := env.app.Services.EnsureAdmin("admin@demo.ro", "admin12345"); err != nil {
		t.Fatalf("EnsureAdmin: %v", err)
	}
	var adminMe models.Me
	env.expect(http.StatusOK, http.MethodPost, "/api/login", map[string]string{
		"email": "admin@demo.ro", "password": "admin12345",
	}, nil, &adminMe)
	admin := findSessionCookie(env.requestJSON(http.MethodPost, "/api/login", map[string]string{
		"email": "admin@demo.ro", "password": "admin12345",
	}, nil))

	anaID, ana := env.registerAndComplete("ana@demo.ro", "Ana Popescu", "FMI", 3, "public")
	mihaiID, mihai := env.registerAndComplete("mihai@demo.ro", "Mihai Ionescu", "AC", 4, "public")

	groupInput := map[string]string{"name": "Retele", "subject": "Retele", "description": "Pregatim laboratorul."}
	var anaGroup, mihaiGroup models.Group
	env.expect(http.StatusCreated, http.MethodPost, "/api/groups", groupInput, ana, &anaGroup)
	env.expect(http.StatusCreated, http.MethodPost, "/api/groups", groupInput, mihai, &mihaiGroup)
	env.expect(http.StatusCreated, http.MethodPost, fmt.Sprintf("/api/groups/%d/join", mihaiGroup.ID), nil, ana, nil)
	env.expect(http.StatusOK, http.MethodPut, fmt.Sprintf("/api/groups/%d/requests/%d", mihaiGroup.ID, anaID), nil, mihai, nil)

	var post models.Post
	env.expect(http.StatusCreated, http.MethodPost, "/api/posts", map[string]string{
		"kind": "rezumat", "title": "Titlu", "subject": "SO", "content": "text",
	}, ana, &post)
	env.expect(http.StatusCreated, http.MethodPost, fmt.Sprintf("/api/users/%d/follow", mihaiID), nil, ana, nil)

	env.expect(http.StatusUnauthorized, http.MethodGet, "/api/admin/users", nil, nil, nil)
	env.expect(http.StatusForbidden, http.MethodGet, "/api/admin/users", nil, ana, nil)
	env.expect(http.StatusForbidden, http.MethodDelete, fmt.Sprintf("/api/admin/users/%d", mihaiID), nil, ana, nil)

	var accounts struct {
		Items []models.AdminUser `json:"items"`
		Total int                `json:"total"`
	}
	env.expect(http.StatusOK, http.MethodGet, "/api/admin/users?limit=2", nil, admin, &accounts)
	if accounts.Total != 3 || len(accounts.Items) != 2 || accounts.Items[1].Email != "ana@demo.ro" || accounts.Items[1].CreatedAt == 0 {
		t.Fatalf("lista de conturi gresita: %+v", accounts)
	}

	countAvatars := func() int {
		files, err := os.ReadDir(env.app.Config.UploadDir)
		if err != nil {
			t.Fatalf("citire fotografii: %v", err)
		}
		return len(files)
	}
	before := countAvatars()

	anaAccount := fmt.Sprintf("/api/admin/users/%d", anaID)
	env.expect(http.StatusForbidden, http.MethodDelete, fmt.Sprintf("/api/admin/users/%d", adminMe.ID), nil, admin, nil)
	env.expect(http.StatusNoContent, http.MethodDelete, anaAccount, nil, admin, nil)
	env.expect(http.StatusNotFound, http.MethodDelete, anaAccount, nil, admin, nil)

	env.expect(http.StatusUnauthorized, http.MethodGet, "/api/me", nil, ana, nil)
	env.expect(http.StatusNotFound, http.MethodGet, fmt.Sprintf("/api/posts/%d", post.ID), nil, admin, nil)
	env.expect(http.StatusNotFound, http.MethodGet, fmt.Sprintf("/api/groups/%d", anaGroup.ID), nil, admin, nil)

	var remaining models.Group
	env.expect(http.StatusOK, http.MethodGet, fmt.Sprintf("/api/groups/%d", mihaiGroup.ID), nil, mihai, &remaining)
	if remaining.MembersCount != 1 {
		t.Fatalf("contul sters trebuia scos din grup: %+v", remaining)
	}
	if after := countAvatars(); after != before-1 {
		t.Fatalf("fotografia contului sters trebuia eliminata: inainte %d, dupa %d", before, after)
	}

	env.expect(http.StatusNoContent, http.MethodDelete, fmt.Sprintf("/api/groups/%d", mihaiGroup.ID), nil, admin, nil)
}
