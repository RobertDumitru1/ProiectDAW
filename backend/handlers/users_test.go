package handlers

import (
	"bytes"
	"encoding/json"
	"fmt"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"reflect"
	"sort"
	"strings"
	"testing"
	"time"

	"studyhub/models"
	"studyhub/services"
)

var validPNG = []byte{
	0x89, 0x50, 0x4E, 0x47, 0x0D, 0x0A, 0x1A, 0x0A,
	0x00, 0x00, 0x00, 0x0D, 0x49, 0x48, 0x44, 0x52,
	0x00, 0x00, 0x00, 0x01, 0x00, 0x00, 0x00, 0x01,
	0x08, 0x06, 0x00, 0x00, 0x00, 0x1F, 0x15, 0xC4,
	0x89,
}

func (e *testEnv) uploadAvatar(cookie *http.Cookie, fieldName, fileName string, content []byte) *httptest.ResponseRecorder {
	e.t.Helper()

	var body bytes.Buffer
	writer := multipart.NewWriter(&body)
	if fieldName != "" {
		part, err := writer.CreateFormFile(fieldName, fileName)
		if err != nil {
			e.t.Fatalf("creare multipart: %v", err)
		}
		if _, err := part.Write(content); err != nil {
			e.t.Fatalf("scriere multipart: %v", err)
		}
	}
	_ = writer.Close()

	req := httptest.NewRequest(http.MethodPut, "/api/me/avatar", &body)
	req.Header.Set("Content-Type", writer.FormDataContentType())
	if cookie != nil {
		req.AddCookie(cookie)
	}

	rec := httptest.NewRecorder()
	e.router.ServeHTTP(rec, req)
	return rec
}

func (e *testEnv) registerAndComplete(email, fullName, faculty string, year int, visibility string) (int64, *http.Cookie) {
	e.t.Helper()

	reg := e.requestJSON(http.MethodPost, "/api/register", map[string]string{
		"email":    email,
		"password": "parola123",
	}, nil)
	if reg.Code != http.StatusCreated {
		e.t.Fatalf("register %s: status %d (%s)", email, reg.Code, reg.Body.String())
	}

	login := e.requestJSON(http.MethodPost, "/api/login", map[string]string{
		"email":    email,
		"password": "parola123",
	}, nil)
	cookie := findSessionCookie(login)
	if cookie == nil {
		e.t.Fatalf("login %s: lipseste cookie", email)
	}

	av := e.uploadAvatar(cookie, "avatar", "poza.png", validPNG)
	if av.Code != http.StatusOK {
		e.t.Fatalf("avatar %s: status %d (%s)", email, av.Code, av.Body.String())
	}

	prof := e.requestJSON(http.MethodPut, "/api/me/profile", map[string]any{
		"full_name":  fullName,
		"bio":        "Descriere pentru " + fullName,
		"faculty":    faculty,
		"study_year": year,
		"visibility": visibility,
	}, cookie)
	if prof.Code != http.StatusOK {
		e.t.Fatalf("profile %s: status %d (%s)", email, prof.Code, prof.Body.String())
	}

	var me models.Me
	if err := json.Unmarshal(prof.Body.Bytes(), &me); err != nil {
		e.t.Fatalf("decodare Me: %v", err)
	}
	if !me.ProfileComplete {
		e.t.Fatalf("profilul lui %s ar trebui sa fie complet", email)
	}
	return me.ID, cookie
}

func TestProfileAndAvatarValidation(t *testing.T) {
	env := newTestEnv(t)

	env.requestJSON(http.MethodPost, "/api/register", map[string]string{
		"email":    "student@demo.ro",
		"password": "parola123",
	}, nil)
	login := env.requestJSON(http.MethodPost, "/api/login", map[string]string{
		"email":    "student@demo.ro",
		"password": "parola123",
	}, nil)
	cookie := findSessionCookie(login)

	for _, badYear := range []int{0, 7, -1} {
		res := env.requestJSON(http.MethodPut, "/api/me/profile", map[string]any{
			"full_name":  "Ana Popescu",
			"bio":        "Studenta la informatica",
			"faculty":    "Matematica si Informatica",
			"study_year": badYear,
			"visibility": "public",
		}, cookie)
		if res.Code != http.StatusBadRequest {
			t.Fatalf("anul %d trebuia respins cu 400, am primit %d", badYear, res.Code)
		}
	}

	spacesRes := env.requestJSON(http.MethodPut, "/api/me/profile", map[string]any{
		"full_name":  "     ",
		"bio":        "Salut",
		"faculty":    "FMI",
		"study_year": 2,
		"visibility": "public",
	}, cookie)
	if spacesRes.Code != http.StatusBadRequest {
		t.Fatalf("numele gol trebuia respins cu 400, am primit %d", spacesRes.Code)
	}

	textOnly := env.requestJSON(http.MethodPut, "/api/me/profile", map[string]any{
		"full_name":  "Ana Popescu",
		"bio":        "Salut",
		"faculty":    "FMI",
		"study_year": 2,
		"visibility": "public",
	}, cookie)
	if textOnly.Code != http.StatusOK {
		t.Fatalf("asteptam 200 la salvarea textului, am primit %d", textOnly.Code)
	}
	var meBeforeAvatar models.Me
	_ = json.Unmarshal(textOnly.Body.Bytes(), &meBeforeAvatar)
	if meBeforeAvatar.ProfileComplete {
		t.Fatalf("profilul nu trebuie marcat complet fara fotografie")
	}

	fakeImg := env.uploadAvatar(cookie, "avatar", "fals.png", []byte("acesta este un text, nu o imagine"))
	if fakeImg.Code != http.StatusUnsupportedMediaType {
		t.Fatalf("asteptam 415 pentru continut non-imagine, am primit %d", fakeImg.Code)
	}

	tooBig := make([]byte, services.MaxAvatarBytes+100)
	copy(tooBig, validPNG)
	bigRes := env.uploadAvatar(cookie, "avatar", "mare.png", tooBig)
	if bigRes.Code != http.StatusRequestEntityTooLarge {
		t.Fatalf("asteptam 413 pentru fisier > 2 MB, am primit %d", bigRes.Code)
	}

	okAvatar := env.uploadAvatar(cookie, "avatar", "../../nume-periculos.png", validPNG)
	if okAvatar.Code != http.StatusOK {
		t.Fatalf("asteptam 200 la avatar valid, am primit %d: %s", okAvatar.Code, okAvatar.Body.String())
	}
	var meAfter models.Me
	_ = json.Unmarshal(okAvatar.Body.Bytes(), &meAfter)
	if !meAfter.ProfileComplete {
		t.Fatalf("dupa incarcarea fotografiei profilul trebuia sa fie complet")
	}
	if !strings.HasPrefix(meAfter.AvatarURL, "/api/avatars/") || strings.Contains(meAfter.AvatarURL, "periculos") {
		t.Fatalf("numele fotografiei trebuia generat de server, am primit %q", meAfter.AvatarURL)
	}

	serveRes := env.requestJSON(http.MethodGet, meAfter.AvatarURL, nil, nil)
	if serveRes.Code != http.StatusOK {
		t.Fatalf("fotografia nu a putut fi citita de la %s: status %d", meAfter.AvatarURL, serveRes.Code)
	}
}

func TestProfileEmailEditing(t *testing.T) {
	env := newTestEnv(t)

	_, anaCookie := env.registerAndComplete("ana@demo.ro", "Ana Popescu", "FMI", 2, "public")
	env.registerAndComplete("mihai@demo.ro", "Mihai Ionescu", "FMI", 3, "private")

	dupRes := env.requestJSON(http.MethodPut, "/api/me/profile", map[string]any{
		"email":      "MIHAI@demo.ro",
		"full_name":  "Ana Popescu",
		"bio":        "Salut",
		"faculty":    "FMI",
		"study_year": 2,
		"visibility": "public",
	}, anaCookie)
	if dupRes.Code != http.StatusConflict {
		t.Fatalf("asteptam 409 la email deja folosit, am primit %d", dupRes.Code)
	}

	badEmailRes := env.requestJSON(http.MethodPut, "/api/me/profile", map[string]any{
		"email":      "fara-arond",
		"full_name":  "Ana Popescu",
		"bio":        "Salut",
		"faculty":    "FMI",
		"study_year": 2,
		"visibility": "public",
	}, anaCookie)
	if badEmailRes.Code != http.StatusBadRequest {
		t.Fatalf("asteptam 400 la email invalid, am primit %d", badEmailRes.Code)
	}

	okRes := env.requestJSON(http.MethodPut, "/api/me/profile", map[string]any{
		"email":      "ana.nou@demo.ro",
		"full_name":  "Ana Popescu",
		"bio":        "Salut",
		"faculty":    "FMI",
		"study_year": 2,
		"visibility": "public",
	}, anaCookie)
	if okRes.Code != http.StatusOK {
		t.Fatalf("asteptam 200 la schimbarea emailului, am primit %d: %s", okRes.Code, okRes.Body.String())
	}

	var updated models.Me
	if err := json.Unmarshal(okRes.Body.Bytes(), &updated); err != nil {
		t.Fatalf("decodare Me: %v", err)
	}
	if updated.Email != "ana.nou@demo.ro" {
		t.Fatalf("emailul nu s-a actualizat: %q", updated.Email)
	}

	oldLogin := env.requestJSON(http.MethodPost, "/api/login", map[string]string{
		"email":    "ana@demo.ro",
		"password": "parola123",
	}, nil)
	if oldLogin.Code != http.StatusUnauthorized {
		t.Fatalf("vechiul email nu mai trebuie sa functioneze la login, status %d", oldLogin.Code)
	}

	newLogin := env.requestJSON(http.MethodPost, "/api/login", map[string]string{
		"email":    "ana.nou@demo.ro",
		"password": "parola123",
	}, nil)
	if newLogin.Code != http.StatusOK {
		t.Fatalf("noul email trebuia sa functioneze la login, status %d", newLogin.Code)
	}
}

func TestSearchWithoutDiacriticsAndPagination(t *testing.T) {
	env := newTestEnv(t)

	env.registerAndComplete("stefan@demo.ro", "\u0218tefan Munteanu", "Automatic\u0103 \u0219i Calculatoare", 3, "public")
	env.registerAndComplete("stefania@demo.ro", "\u0218tefania Dobre", "Matematic\u0103 \u0219i Informatic\u0103", 1, "private")
	env.registerAndComplete("ana@demo.ro", "Ana Popescu", "Cibernetic\u0103", 2, "public")

	env.requestJSON(http.MethodPost, "/api/register", map[string]string{
		"email":    "stefan-incomplet@demo.ro",
		"password": "parola123",
	}, nil)

	res := env.requestJSON(http.MethodGet, "/api/users?q=stef", nil, nil)
	if res.Code != http.StatusOK {
		t.Fatalf("asteptam 200 la cautare, am primit %d: %s", res.Code, res.Body.String())
	}

	var payload struct {
		Items []map[string]any `json:"items"`
		Page  int              `json:"page"`
		Limit int              `json:"limit"`
		Total int              `json:"total"`
	}
	if err := json.Unmarshal(res.Body.Bytes(), &payload); err != nil {
		t.Fatalf("decodare cautare: %v", err)
	}
	if payload.Total != 2 || len(payload.Items) != 2 {
		t.Fatalf("asteptam 2 studenti gasiti, am primit total=%d len=%d", payload.Total, len(payload.Items))
	}

	for _, item := range payload.Items {
		if item["visibility"] == "private" {
			if _, exists := item["faculty"]; exists {
				t.Fatalf("profilul privat din cautare nu are voie sa trimita faculty in JSON: %+v", item)
			}
		}
		if _, exists := item["email"]; exists {
			t.Fatalf("emailul nu trebuie sa apara niciodata in profilul public/cautare")
		}
	}

	noQuery := env.requestJSON(http.MethodGet, "/api/users", nil, nil)
	if noQuery.Code != http.StatusBadRequest {
		t.Fatalf("asteptam 400 fara q, am primit %d", noQuery.Code)
	}
}

func TestUserSearchFiltersSortAndPrivacy(t *testing.T) {
	env := newTestEnv(t)

	anaID, _ := env.registerAndComplete("ana@demo.ro", "Ana Popescu", "Matematic\u0103 \u0219i Informatic\u0103", 3, "public")
	mihaiID, _ := env.registerAndComplete("mihai@demo.ro", "Mihai Ionescu", "Matematic\u0103 \u0219i Informatic\u0103", 3, "private")
	vladID, vladCookie := env.registerAndComplete("vlad@demo.ro", "Vlad \u021aurcanu", "Automatic\u0103 \u0219i Calculatoare", 1, "public")
	_, strangerCookie := env.registerAndComplete("radu@demo.ro", "Radu Stancu", "Litere", 2, "public")

	_, _ = anaID, vladID

	now := time.Now().Unix()
	err := env.app.Services.Repo.DB.Exec(
		`INSERT INTO follows (follower_id, followed_id, status, created_at) VALUES (?, ?, 'accepted', ?)`,
		vladID, mihaiID, now,
	).Error
	if err != nil {
		t.Fatalf("inserare follow: %v", err)
	}

	type searchResp struct {
		Items []map[string]any `json:"items"`
		Page  int              `json:"page"`
		Limit int              `json:"limit"`
		Total int              `json:"total"`
	}

	visitorFac := env.requestJSON(http.MethodGet, "/api/users?faculty=matematica", nil, nil)
	if visitorFac.Code != http.StatusOK {
		t.Fatalf("asteptam 200 la filtru facultate pentru vizitator, am primit %d", visitorFac.Code)
	}
	var visData searchResp
	_ = json.Unmarshal(visitorFac.Body.Bytes(), &visData)
	if visData.Total != 1 || len(visData.Items) != 1 || visData.Items[0]["full_name"] != "Ana Popescu" {
		t.Fatalf("filtrul pe facultate nu trebuie sa dea de gol profilul privat vizitatorului: %+v", visData)
	}

	strangerFac := env.requestJSON(http.MethodGet, "/api/users?faculty=matematica&study_year=3", nil, strangerCookie)
	var strData searchResp
	_ = json.Unmarshal(strangerFac.Body.Bytes(), &strData)
	if strData.Total != 1 || len(strData.Items) != 1 {
		t.Fatalf("filtrul pe facultate/an nu trebuie sa dea de gol profilul privat altui student: %+v", strData)
	}

	followerFac := env.requestJSON(http.MethodGet, "/api/users?faculty=matematica&study_year=3", nil, vladCookie)
	var folData searchResp
	_ = json.Unmarshal(followerFac.Body.Bytes(), &folData)
	if folData.Total != 2 || len(folData.Items) != 2 {
		t.Fatalf("urmaritorul acceptat trebuie sa vada si profilul privat la filtrare, am primit total=%d", folData.Total)
	}

	err = env.app.Services.Repo.DB.Exec(`UPDATE users SET created_at = ? WHERE id = ?`, now-500, anaID).Error
	if err != nil {
		t.Fatalf("update created_at ana: %v", err)
	}
	err = env.app.Services.Repo.DB.Exec(`UPDATE users SET created_at = ? WHERE id = ?`, now+500, vladID).Error
	if err != nil {
		t.Fatalf("update created_at vlad: %v", err)
	}

	newestRes := env.requestJSON(http.MethodGet, "/api/users?q=a&sort=newest&limit=2", nil, nil)
	if newestRes.Code != http.StatusOK {
		t.Fatalf("asteptam 200 la sort=newest, am primit %d", newestRes.Code)
	}
	var newestData searchResp
	_ = json.Unmarshal(newestRes.Body.Bytes(), &newestData)
	if newestData.Limit != 2 || len(newestData.Items) == 0 || newestData.Items[0]["full_name"] != "Vlad \u021aurcanu" {
		t.Fatalf("sort=newest nu a pus pe Vlad primul: %+v", newestData)
	}

	badSort := env.requestJSON(http.MethodGet, "/api/users?q=ana&sort=invalid", nil, nil)
	if badSort.Code != http.StatusBadRequest {
		t.Fatalf("asteptam 400 la sort invalid, am primit %d", badSort.Code)
	}

	badLimit := env.requestJSON(http.MethodGet, "/api/users?q=ana&limit=99", nil, nil)
	if badLimit.Code != http.StatusBadRequest {
		t.Fatalf("asteptam 400 la limit > 50, am primit %d", badLimit.Code)
	}

	badYear := env.requestJSON(http.MethodGet, "/api/users?study_year=9", nil, nil)
	if badYear.Code != http.StatusBadRequest {
		t.Fatalf("asteptam 400 la study_year=9, am primit %d", badYear.Code)
	}
}

func TestVisibilityTable(t *testing.T) {
	env := newTestEnv(t)

	pubID, pubOwnerCookie := env.registerAndComplete(
		"public@demo.ro", "Ana Publica", "Matematica si Informatica", 3, "public",
	)
	privID, privOwnerCookie := env.registerAndComplete(
		"privat@demo.ro", "Mihai Privat", "Automatica si Calculatoare", 4, "private",
	)

	_, strangerCookie := env.registerAndComplete(
		"strain@demo.ro", "Radu Strain", "Litere", 1, "public",
	)
	pendingID, pendingCookie := env.registerAndComplete(
		"pending@demo.ro", "Ioana In Asteptare", "Fizica", 2, "public",
	)
	acceptedID, acceptedCookie := env.registerAndComplete(
		"accepted@demo.ro", "Vlad Urmaritor", "Chimie", 5, "public",
	)

	if err := env.app.Services.EnsureAdmin("admin@demo.ro", "admin12345"); err != nil {
		t.Fatalf("EnsureAdmin: %v", err)
	}
	adminLogin := env.requestJSON(http.MethodPost, "/api/login", map[string]string{
		"email":    "admin@demo.ro",
		"password": "admin12345",
	}, nil)
	adminCookie := findSessionCookie(adminLogin)

	now := time.Now().Unix()
	err := env.app.Services.Repo.DB.Exec(
		`INSERT INTO follows (follower_id, followed_id, status, created_at) VALUES (?, ?, 'pending', ?), (?, ?, 'accepted', ?)`,
		pendingID, privID, now,
		acceptedID, privID, now,
	).Error
	if err != nil {
		t.Fatalf("inserare follows in test: %v", err)
	}

	privateBaseKeys := []string{"avatar_url", "bio", "full", "full_name", "id", "relation", "visibility"}
	fullKeys := []string{
		"avatar_url", "bio", "faculty", "followers_count", "following_count",
		"full", "full_name", "groups", "id", "posts_count", "relation", "study_year", "visibility",
	}

	cases := []struct {
		name         string
		targetID     int64
		viewerCookie *http.Cookie
		wantFull     bool
		wantRelation string
	}{
		{"Vizitator -> Profil public", pubID, nil, true, "none"},
		{"Vizitator -> Profil privat", privID, nil, false, "none"},
		{"Student fara relatie -> Profil public", pubID, strangerCookie, true, "none"},
		{"Student fara relatie -> Profil privat", privID, strangerCookie, false, "none"},
		{"Student cu cerere in asteptare -> Profil privat", privID, pendingCookie, false, "pending"},
		{"Urmaritor acceptat -> Profil privat", privID, acceptedCookie, true, "accepted"},
		{"Proprietarul -> Profil public", pubID, pubOwnerCookie, true, "self"},
		{"Proprietarul -> Profil privat", privID, privOwnerCookie, true, "self"},
		{"Administrator -> Profil public", pubID, adminCookie, true, "none"},
		{"Administrator -> Profil privat", privID, adminCookie, true, "none"},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			path := fmt.Sprintf("/api/users/%d", tc.targetID)
			res := env.requestJSON(http.MethodGet, path, nil, tc.viewerCookie)
			if res.Code != http.StatusOK {
				t.Fatalf("asteptam 200, am primit %d: %s", res.Code, res.Body.String())
			}

			var raw map[string]any
			if err := json.Unmarshal(res.Body.Bytes(), &raw); err != nil {
				t.Fatalf("decodare JSON: %v", err)
			}

			if raw["full"] != tc.wantFull {
				t.Fatalf("full = %v, asteptam %v", raw["full"], tc.wantFull)
			}
			if raw["relation"] != tc.wantRelation {
				t.Fatalf("relation = %v, asteptam %q", raw["relation"], tc.wantRelation)
			}
			if _, hasEmail := raw["email"]; hasEmail {
				t.Fatalf("emailul nu trebuie sa apara niciodata in GET /api/users/:id")
			}

			gotKeys := make([]string, 0, len(raw))
			for k := range raw {
				gotKeys = append(gotKeys, k)
			}
			sort.Strings(gotKeys)

			wantKeys := privateBaseKeys
			if tc.wantFull {
				wantKeys = fullKeys
			}
			if !reflect.DeepEqual(gotKeys, wantKeys) {
				t.Fatalf("chei JSON = %v, asteptam %v", gotKeys, wantKeys)
			}
		})
	}
}
