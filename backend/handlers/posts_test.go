package handlers

import (
	"encoding/json"
	"fmt"
	"net/http"
	"testing"

	"studyhub/models"
)

func TestPostsCRUDPermissionsLikesFeedAndExplore(t *testing.T) {
	env := newTestEnv(t)

	anaID, anaCookie := env.registerAndComplete("ana@demo.ro", "Ana Popescu", "FMI", 3, "public")
	mihaiID, mihaiCookie := env.registerAndComplete("mihai@demo.ro", "Mihai Ionescu", "AC", 4, "private")
	_, stefanCookie := env.registerAndComplete("stefan@demo.ro", "\u0218tefan Munteanu", "AC", 2, "public")

	if err := env.app.Services.EnsureAdmin("admin@demo.ro", "admin12345"); err != nil {
		t.Fatalf("EnsureAdmin: %v", err)
	}
	adminLogin := env.requestJSON(http.MethodPost, "/api/login", map[string]string{
		"email":    "admin@demo.ro",
		"password": "admin12345",
	}, nil)
	adminCookie := findSessionCookie(adminLogin)

	noTitle := env.requestJSON(http.MethodPost, "/api/posts", map[string]string{
		"kind":    "rezumat",
		"title":   "",
		"subject": "Analiz\u0103",
		"content": "Continut",
	}, anaCookie)
	if noTitle.Code != http.StatusBadRequest {
		t.Fatalf("asteptam 400 la postare fara titlu, am primit %d", noTitle.Code)
	}

	noSubject := env.requestJSON(http.MethodPost, "/api/posts", map[string]string{
		"kind":    "rezumat",
		"title":   "Titlu bun",
		"subject": " ",
		"content": "Continut",
	}, anaCookie)
	if noSubject.Code != http.StatusBadRequest {
		t.Fatalf("asteptam 400 la postare fara materie, am primit %d", noSubject.Code)
	}

	createAna1 := env.requestJSON(http.MethodPost, "/api/posts", map[string]string{
		"kind":    "rezumat",
		"title":   "\u0218iruri \u0219i serii convergente",
		"subject": "Analiz\u0103",
		"content": "Criteriul raportului si radacinii.",
	}, anaCookie)
	if createAna1.Code != http.StatusCreated {
		t.Fatalf("asteptam 201 la creare postare, am primit %d: %s", createAna1.Code, createAna1.Body.String())
	}
	var post1 models.Post
	_ = json.Unmarshal(createAna1.Body.Bytes(), &post1)

	createAna2 := env.requestJSON(http.MethodPost, "/api/posts", map[string]string{
		"kind":    "exercitiu",
		"title":   "Zgomot si entropie",
		"subject": "analiza",
		"content": "Exercitiu rezolvat.",
	}, anaCookie)
	var post2 models.Post
	_ = json.Unmarshal(createAna2.Body.Bytes(), &post2)

	createMihai := env.requestJSON(http.MethodPost, "/api/posts", map[string]string{
		"kind":    "explicatie",
		"title":   "Notite private la algoritmi",
		"subject": "Algoritmi",
		"content": "Doar pentru urmaritori acceptati.",
	}, mihaiCookie)
	var privPost models.Post
	_ = json.Unmarshal(createMihai.Body.Bytes(), &privPost)

	forbiddenEdit := env.requestJSON(http.MethodPut, fmt.Sprintf("/api/posts/%d", post1.ID), map[string]string{
		"kind":    "rezumat",
		"title":   "Titlu furat",
		"subject": "Analiz\u0103",
		"content": "Text",
	}, stefanCookie)
	if forbiddenEdit.Code != http.StatusForbidden {
		t.Fatalf("asteptam 403 la modificarea postarii altcuiva, am primit %d", forbiddenEdit.Code)
	}

	_ = env.app.Services.Repo.DB.Exec(`UPDATE posts SET updated_at = 100 WHERE id = ?`, post1.ID).Error

	adminEdit := env.requestJSON(http.MethodPut, fmt.Sprintf("/api/posts/%d", post1.ID), map[string]string{
		"kind":    "rezumat",
		"title":   "\u0218iruri \u0219i serii convergente (revizuit)",
		"subject": "Analiz\u0103",
		"content": "Text verificat de administrator.",
	}, adminCookie)
	if adminEdit.Code != http.StatusOK {
		t.Fatalf("administratorul cu profil incomplet trebuia sa poata modifica postarea, status %d: %s", adminEdit.Code, adminEdit.Body.String())
	}
	var editedPost models.Post
	_ = json.Unmarshal(adminEdit.Body.Bytes(), &editedPost)
	if editedPost.UpdatedAt <= 100 {
		t.Fatalf("updated_at nu s-a schimbat la modificare: %d", editedPost.UpdatedAt)
	}

	privGet := env.requestJSON(http.MethodGet, fmt.Sprintf("/api/posts/%d", privPost.ID), nil, nil)
	if privGet.Code != http.StatusForbidden {
		t.Fatalf("asteptam 403 la citirea postarii unui profil privat, am primit %d", privGet.Code)
	}
	privList := env.requestJSON(http.MethodGet, fmt.Sprintf("/api/users/%d/posts", mihaiID), nil, stefanCookie)
	if privList.Code != http.StatusForbidden {
		t.Fatalf("asteptam 403 la lista postarilor unui profil privat, am primit %d", privList.Code)
	}

	like1 := env.requestJSON(http.MethodPut, fmt.Sprintf("/api/posts/%d/like", post2.ID), nil, stefanCookie)
	like2 := env.requestJSON(http.MethodPut, fmt.Sprintf("/api/posts/%d/like", post2.ID), nil, stefanCookie)
	if like1.Code != http.StatusNoContent || like2.Code != http.StatusNoContent {
		t.Fatalf("asteptam 204 la like repetat, am primit %d si %d", like1.Code, like2.Code)
	}
	getLiked := env.requestJSON(http.MethodGet, fmt.Sprintf("/api/posts/%d", post2.ID), nil, stefanCookie)
	var likedView models.Post
	_ = json.Unmarshal(getLiked.Body.Bytes(), &likedView)
	if likedView.LikesCount != 1 || !likedView.LikedByMe {
		t.Fatalf("like-ul repetat trebuia numarat o singura data: count=%d liked=%v", likedView.LikesCount, likedView.LikedByMe)
	}

	env.requestJSON(http.MethodPost, fmt.Sprintf("/api/users/%d/follow", anaID), nil, stefanCookie)
	env.requestJSON(http.MethodPost, fmt.Sprintf("/api/users/%d/follow", mihaiID), nil, stefanCookie)

	feedRes := env.requestJSON(http.MethodGet, "/api/feed", nil, stefanCookie)
	if feedRes.Code != http.StatusOK {
		t.Fatalf("asteptam 200 la GET /api/feed, am primit %d", feedRes.Code)
	}
	var feedPage struct {
		Items []models.Post `json:"items"`
		Total int           `json:"total"`
	}
	_ = json.Unmarshal(feedRes.Body.Bytes(), &feedPage)
	if feedPage.Total != 2 {
		t.Fatalf("fluxul nu trebuie sa contina postarile de la cereri pending, total=%d", feedPage.Total)
	}

	subjectsRes := env.requestJSON(http.MethodGet, "/api/subjects", nil, nil)
	if subjectsRes.Code != http.StatusOK {
		t.Fatalf("asteptam 200 la GET /api/subjects, am primit %d", subjectsRes.Code)
	}
	var subjectsPayload struct {
		Items []models.SubjectStat `json:"items"`
	}
	_ = json.Unmarshal(subjectsRes.Body.Bytes(), &subjectsPayload)
	if len(subjectsPayload.Items) != 1 || subjectsPayload.Items[0].PostsCount != 2 {
		t.Fatalf("'Analiza' si 'analiza' trebuiau grupate ca aceeasi materie (2 postari publice), am primit: %+v", subjectsPayload.Items)
	}

	popRes := env.requestJSON(http.MethodGet, "/api/posts?subject=Analiz\u0103&sort=popular", nil, nil)
	if popRes.Code != http.StatusOK {
		t.Fatalf("asteptam 200 la GET /api/posts?sort=popular, am primit %d", popRes.Code)
	}
	var popPage struct {
		Items []models.Post `json:"items"`
		Total int           `json:"total"`
	}
	_ = json.Unmarshal(popRes.Body.Bytes(), &popPage)
	if popPage.Total != 2 || popPage.Items[0].ID != post2.ID {
		t.Fatalf("postarea cu mai multe like-uri trebuia sa fie prima la sort=popular: %+v", popPage.Items)
	}

	titleRes := env.requestJSON(http.MethodGet, "/api/posts?sort=title", nil, nil)
	var titlePage struct {
		Items []models.Post `json:"items"`
	}
	_ = json.Unmarshal(titleRes.Body.Bytes(), &titlePage)
	if len(titlePage.Items) != 2 || titlePage.Items[0].ID != post1.ID {
		t.Fatalf("'Siruri...' nu trebuie sa ajunga dupa 'Zgomot...' la sort=title: %+v", titlePage.Items)
	}

	adminDel := env.requestJSON(http.MethodDelete, fmt.Sprintf("/api/posts/%d", post1.ID), nil, adminCookie)
	if adminDel.Code != http.StatusNoContent {
		t.Fatalf("administratorul trebuia sa poata sterge postarea, status %d", adminDel.Code)
	}
}
