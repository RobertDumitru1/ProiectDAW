package handlers

import (
	"encoding/json"
	"net/http"
	"strings"
	"testing"

	"golang.org/x/crypto/bcrypt"

	"studyhub/models"
)

func TestHealthAndUnknownRoute(t *testing.T) {
	env := newTestEnv(t)

	res := env.requestJSON(http.MethodGet, "/api/health", nil, nil)
	if res.Code != http.StatusOK {
		t.Fatalf("așteptam 200 la /api/health, am primit %d", res.Code)
	}

	notFound := env.requestJSON(http.MethodGet, "/api/nu-exista", nil, nil)
	if notFound.Code != http.StatusNotFound {
		t.Fatalf("așteptam 404, am primit %d", notFound.Code)
	}
	var errBody map[string]string
	if err := json.Unmarshal(notFound.Body.Bytes(), &errBody); err != nil || errBody["error"] == "" {
		t.Fatalf("eroarea 404 trebuie să fie JSON cu câmpul error, am primit: %s", notFound.Body.String())
	}
}

func TestRegisterLoginMeAndLogout(t *testing.T) {
	env := newTestEnv(t)

	// 1. Înregistrare validă
	regRes := env.requestJSON(http.MethodPost, "/api/register", map[string]string{
		"email":    "Ana@Student.ro",
		"password": "parola-sigura",
	}, nil)
	if regRes.Code != http.StatusCreated {
		t.Fatalf("așteptam 201 la înregistrare, am primit %d: %s", regRes.Code, regRes.Body.String())
	}

	var created models.Me
	if err := json.Unmarshal(regRes.Body.Bytes(), &created); err != nil {
		t.Fatalf("decodare răspuns register: %v", err)
	}
	if created.Email != "ana@student.ro" || created.Role != "student" || created.ProfileComplete {
		t.Fatalf("date neașteptate după înregistrare: %+v", created)
	}
	if created.StudyYear != nil {
		t.Fatalf("study_year trebuie să fie null la un cont nou")
	}

	// Verificăm că parola nu este salvată în clar în baza de date.
	stored, err := env.app.Store.GetUserByEmail("ana@student.ro")
	if err != nil {
		t.Fatalf("utilizatorul nu a fost găsit în DB: %v", err)
	}
	if stored.PasswordHash == "parola-sigura" || !strings.HasPrefix(stored.PasswordHash, "$2") {
		t.Fatalf("parola nu este păstrată ca hash bcrypt: %q", stored.PasswordHash)
	}

	// 2. Înregistrare duplicată -> 409
	dupRes := env.requestJSON(http.MethodPost, "/api/register", map[string]string{
		"email":    "ana@student.ro",
		"password": "parola-sigura",
	}, nil)
	if dupRes.Code != http.StatusConflict {
		t.Fatalf("așteptam 409 la email duplicat, am primit %d", dupRes.Code)
	}

	// 3. Parolă cu peste 72 de octeți (40 de caractere „ă” = 80 octeți) -> 400
	longPass := strings.Repeat("ă", 40)
	longRes := env.requestJSON(http.MethodPost, "/api/register", map[string]string{
		"email":    "altul@student.ro",
		"password": longPass,
	}, nil)
	if longRes.Code != http.StatusBadRequest {
		t.Fatalf("așteptam 400 pentru parolă > 72 octeți, am primit %d", longRes.Code)
	}

	// 4. GET /api/me fără sesiune -> 401
	unauthRes := env.requestJSON(http.MethodGet, "/api/me", nil, nil)
	if unauthRes.Code != http.StatusUnauthorized {
		t.Fatalf("așteptam 401 fără cookie, am primit %d", unauthRes.Code)
	}

	// 5. Login cu parolă greșită -> 401
	badLogin := env.requestJSON(http.MethodPost, "/api/login", map[string]string{
		"email":    "ana@student.ro",
		"password": "gresita123",
	}, nil)
	if badLogin.Code != http.StatusUnauthorized {
		t.Fatalf("așteptam 401 la parolă greșită, am primit %d", badLogin.Code)
	}

	// 6. Login corect -> 200 + cookie HttpOnly
	loginRes := env.requestJSON(http.MethodPost, "/api/login", map[string]string{
		"email":    "ana@student.ro",
		"password": "parola-sigura",
	}, nil)
	if loginRes.Code != http.StatusOK {
		t.Fatalf("așteptam 200 la login, am primit %d", loginRes.Code)
	}
	cookie := findSessionCookie(loginRes)
	if cookie == nil || !cookie.HttpOnly {
		t.Fatalf("lipsește cookie-ul de sesiune HttpOnly")
	}

	// 7. GET /api/me cu cookie -> 200
	meRes := env.requestJSON(http.MethodGet, "/api/me", nil, cookie)
	if meRes.Code != http.StatusOK {
		t.Fatalf("așteptam 200 la GET /api/me, am primit %d", meRes.Code)
	}

	// 8. Logout -> 204, apoi GET /api/me -> 401
	logoutRes := env.requestJSON(http.MethodPost, "/api/logout", nil, cookie)
	if logoutRes.Code != http.StatusNoContent {
		t.Fatalf("așteptam 204 la logout, am primit %d", logoutRes.Code)
	}
	afterLogout := env.requestJSON(http.MethodGet, "/api/me", nil, cookie)
	if afterLogout.Code != http.StatusUnauthorized {
		t.Fatalf("așteptam 401 după logout, am primit %d", afterLogout.Code)
	}
}

func TestEnsureAdmin(t *testing.T) {
	env := newTestEnv(t)

	hash, err := bcrypt.GenerateFromPassword([]byte("adminpass123"), bcrypt.DefaultCost)
	if err != nil {
		t.Fatalf("bcrypt: %v", err)
	}
	if err := env.app.Store.EnsureAdmin("admin@studyhub.ro", string(hash)); err != nil {
		t.Fatalf("EnsureAdmin: %v", err)
	}

	loginRes := env.requestJSON(http.MethodPost, "/api/login", map[string]string{
		"email":    "admin@studyhub.ro",
		"password": "adminpass123",
	}, nil)
	if loginRes.Code != http.StatusOK {
		t.Fatalf("așteptam 200 la login admin, am primit %d", loginRes.Code)
	}

	var me models.Me
	if err := json.Unmarshal(loginRes.Body.Bytes(), &me); err != nil {
		t.Fatalf("decodare Me admin: %v", err)
	}
	if me.Role != "admin" {
		t.Fatalf("așteptam rolul admin, am primit %q", me.Role)
	}
}
