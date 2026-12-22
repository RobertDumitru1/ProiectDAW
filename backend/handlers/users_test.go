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

	"golang.org/x/crypto/bcrypt"

	"studyhub/models"
)

// Un fișier PNG minimal valid (semnătura reală PNG + IHDR), verificat de http.DetectContentType.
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

// registerAndComplete creează un student, îl autentifică și îi completează profilul + fotografia.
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
		e.t.Fatalf("login %s: lipsește cookie", email)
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
		e.t.Fatalf("profilul lui %s ar trebui să fie complet", email)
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

	// 1. An de studiu în afara intervalului 1..6 -> 400
	for _, badYear := range []int{0, 7, -1} {
		res := env.requestJSON(http.MethodPut, "/api/me/profile", map[string]any{
			"full_name":  "Ana Popescu",
			"bio":        "Studentă la informatică",
			"faculty":    "Matematică și Informatică",
			"study_year": badYear,
			"visibility": "public",
		}, cookie)
		if res.Code != http.StatusBadRequest {
			t.Fatalf("anul %d trebuia respins cu 400, am primit %d", badYear, res.Code)
		}
	}

	// 2. Nume format doar din spații -> 400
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

	// 3. Salvarea câmpurilor fără fotografie păstrează profile_complete = false
	textOnly := env.requestJSON(http.MethodPut, "/api/me/profile", map[string]any{
		"full_name":  "Ana Popescu",
		"bio":        "Salut",
		"faculty":    "FMI",
		"study_year": 2,
		"visibility": "public",
	}, cookie)
	if textOnly.Code != http.StatusOK {
		t.Fatalf("așteptam 200 la salvarea textului, am primit %d", textOnly.Code)
	}
	var meBeforeAvatar models.Me
	_ = json.Unmarshal(textOnly.Body.Bytes(), &meBeforeAvatar)
	if meBeforeAvatar.ProfileComplete {
		t.Fatalf("profilul nu trebuie marcat complet fără fotografie")
	}

	// 4. Fișier text redenumit .png -> respins cu 415 din verificarea conținutului
	fakeImg := env.uploadAvatar(cookie, "avatar", "fals.png", []byte("acesta este un text, nu o imagine"))
	if fakeImg.Code != http.StatusUnsupportedMediaType {
		t.Fatalf("așteptam 415 pentru conținut non-imagine, am primit %d", fakeImg.Code)
	}

	// 5. Fișier peste 2 MB -> respins cu 413
	tooBig := make([]byte, maxAvatarBytes+100)
	copy(tooBig, validPNG)
	bigRes := env.uploadAvatar(cookie, "avatar", "mare.png", tooBig)
	if bigRes.Code != http.StatusRequestEntityTooLarge {
		t.Fatalf("așteptam 413 pentru fișier > 2 MB, am primit %d", bigRes.Code)
	}

	// 6. Fotografie validă -> 200, nume generat pe server, profile_complete devine true, servire la /api/avatars/
	okAvatar := env.uploadAvatar(cookie, "avatar", "../../nume-periculos.png", validPNG)
	if okAvatar.Code != http.StatusOK {
		t.Fatalf("așteptam 200 la avatar valid, am primit %d: %s", okAvatar.Code, okAvatar.Body.String())
	}
	var meAfter models.Me
	_ = json.Unmarshal(okAvatar.Body.Bytes(), &meAfter)
	if !meAfter.ProfileComplete {
		t.Fatalf("după încărcarea fotografiei profilul trebuia să fie complet")
	}
	if !strings.HasPrefix(meAfter.AvatarURL, "/api/avatars/") || strings.Contains(meAfter.AvatarURL, "periculos") {
		t.Fatalf("numele fotografiei trebuia generat de server, am primit %q", meAfter.AvatarURL)
	}

	serveRes := env.requestJSON(http.MethodGet, meAfter.AvatarURL, nil, nil)
	if serveRes.Code != http.StatusOK {
		t.Fatalf("fotografia nu a putut fi citită de la %s: status %d", meAfter.AvatarURL, serveRes.Code)
	}
}

func TestSearchWithoutDiacriticsAndPagination(t *testing.T) {
	env := newTestEnv(t)

	env.registerAndComplete("stefan@demo.ro", "Ștefan Munteanu", "Automatică și Calculatoare", 3, "public")
	env.registerAndComplete("stefania@demo.ro", "Ștefania Dobre", "Matematică și Informatică", 1, "private")
	env.registerAndComplete("ana@demo.ro", "Ana Popescu", "Cibernetică", 2, "public")

	// Cont necompletat: nu trebuie să apară în căutare
	env.requestJSON(http.MethodPost, "/api/register", map[string]string{
		"email":    "stefan-incomplet@demo.ro",
		"password": "parola123",
	}, nil)

	// Vizitator fără cont caută "stef" -> găsește Ștefan și Ștefania
	res := env.requestJSON(http.MethodGet, "/api/users?q=stef", nil, nil)
	if res.Code != http.StatusOK {
		t.Fatalf("așteptam 200 la căutare, am primit %d: %s", res.Code, res.Body.String())
	}

	var payload struct {
		Items []map[string]any `json:"items"`
		Page  int              `json:"page"`
		Limit int              `json:"limit"`
		Total int              `json:"total"`
	}
	if err := json.Unmarshal(res.Body.Bytes(), &payload); err != nil {
		t.Fatalf("decodare căutare: %v", err)
	}
	if payload.Total != 2 || len(payload.Items) != 2 {
		t.Fatalf("așteptam 2 studenți găsiți, am primit total=%d len=%d", payload.Total, len(payload.Items))
	}

	// În rezultatele căutării, profilul privat (Ștefania) NU trimite facultatea în JSON
	for _, item := range payload.Items {
		if item["visibility"] == "private" {
			if _, exists := item["faculty"]; exists {
				t.Fatalf("profilul privat din căutare nu are voie să trimită faculty în JSON: %+v", item)
			}
		}
		if _, exists := item["email"]; exists {
			t.Fatalf("emailul nu trebuie să apară niciodată în profilul public/căutare")
		}
	}

	// Fără q -> 400
	noQuery := env.requestJSON(http.MethodGet, "/api/users", nil, nil)
	if noQuery.Code != http.StatusBadRequest {
		t.Fatalf("așteptam 400 fără q, am primit %d", noQuery.Code)
	}
}

// TestVisibilityTable verifică fiecare rând din tabelul „Cine ce vede” (Etapa 5).
func TestVisibilityTable(t *testing.T) {
	env := newTestEnv(t)

	pubID, pubOwnerCookie := env.registerAndComplete(
		"public@demo.ro", "Ana Publică", "Matematică și Informatică", 3, "public",
	)
	privID, privOwnerCookie := env.registerAndComplete(
		"privat@demo.ro", "Mihai Privat", "Automatică și Calculatoare", 4, "private",
	)

	_, strangerCookie := env.registerAndComplete(
		"strain@demo.ro", "Radu Străin", "Litere", 1, "public",
	)
	pendingID, pendingCookie := env.registerAndComplete(
		"pending@demo.ro", "Ioana În Așteptare", "Fizică", 2, "public",
	)
	acceptedID, acceptedCookie := env.registerAndComplete(
		"accepted@demo.ro", "Vlad Urmăritor", "Chimie", 5, "public",
	)

	// Creăm contul de administrator
	adminHash, _ := bcrypt.GenerateFromPassword([]byte("admin12345"), bcrypt.DefaultCost)
	if err := env.app.Store.EnsureAdmin("admin@demo.ro", string(adminHash)); err != nil {
		t.Fatalf("EnsureAdmin: %v", err)
	}
	adminLogin := env.requestJSON(http.MethodPost, "/api/login", map[string]string{
		"email":    "admin@demo.ro",
		"password": "admin12345",
	}, nil)
	adminCookie := findSessionCookie(adminLogin)

	// Inserăm relațiile pending și accepted către profilul privat pentru testarea regulii de vizibilitate.
	now := time.Now().Unix()
	if _, err := env.app.Store.DB.Exec(
		`INSERT INTO follows (follower_id, followed_id, status, created_at) VALUES (?, ?, 'pending', ?), (?, ?, 'accepted', ?)`,
		pendingID, privID, now,
		acceptedID, privID, now,
	); err != nil {
		t.Fatalf("inserare follows în test: %v", err)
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
		// Rândul 1: Vizitator
		{"Vizitator -> Profil public", pubID, nil, true, "none"},
		{"Vizitator -> Profil privat", privID, nil, false, "none"},

		// Rândul 2a: Student fără relație
		{"Student fără relație -> Profil public", pubID, strangerCookie, true, "none"},
		{"Student fără relație -> Profil privat", privID, strangerCookie, false, "none"},

		// Rândul 2b: Student cu cerere în așteptare
		{"Student cu cerere în așteptare -> Profil privat", privID, pendingCookie, false, "pending"},

		// Rândul 3: Urmăritor acceptat
		{"Urmăritor acceptat -> Profil privat", privID, acceptedCookie, true, "accepted"},

		// Rândul 4: Proprietarul
		{"Proprietarul -> Profil public", pubID, pubOwnerCookie, true, "self"},
		{"Proprietarul -> Profil privat", privID, privOwnerCookie, true, "self"},

		// Rândul 5: Administrator
		{"Administrator -> Profil public", pubID, adminCookie, true, "none"},
		{"Administrator -> Profil privat", privID, adminCookie, true, "none"},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			path := fmt.Sprintf("/api/users/%d", tc.targetID)
			res := env.requestJSON(http.MethodGet, path, nil, tc.viewerCookie)
			if res.Code != http.StatusOK {
				t.Fatalf("așteptam 200, am primit %d: %s", res.Code, res.Body.String())
			}

			var raw map[string]any
			if err := json.Unmarshal(res.Body.Bytes(), &raw); err != nil {
				t.Fatalf("decodare JSON: %v", err)
			}

			if raw["full"] != tc.wantFull {
				t.Fatalf("full = %v, așteptam %v", raw["full"], tc.wantFull)
			}
			if raw["relation"] != tc.wantRelation {
				t.Fatalf("relation = %v, așteptam %q", raw["relation"], tc.wantRelation)
			}
			if _, hasEmail := raw["email"]; hasEmail {
				t.Fatalf("emailul nu trebuie să apară niciodată în GET /api/users/:id")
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
				t.Fatalf("chei JSON = %v, așteptam %v", gotKeys, wantKeys)
			}
		})
	}
}
