package handlers

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"testing"

	"studyhub/models"
)

func (e *testEnv) expect(want int, method, path string, body any, cookie *http.Cookie, out any) {
	e.t.Helper()
	res := e.requestJSON(method, path, body, cookie)
	if res.Code != want {
		e.t.Fatalf("%s %s: asteptam %d, am primit %d: %s", method, path, want, res.Code, res.Body.String())
	}
	if out != nil {
		if err := json.Unmarshal(res.Body.Bytes(), out); err != nil {
			e.t.Fatalf("%s %s: decodare raspuns: %v", method, path, err)
		}
	}
}

type briefList struct {
	Items []models.UserBrief `json:"items"`
}

type groupPage struct {
	Items []models.Group `json:"items"`
	Total int            `json:"total"`
}

func TestGroupMembershipFlow(t *testing.T) {
	env := newTestEnv(t)
	anaID, ana := env.registerAndComplete("ana@demo.ro", "Ana Popescu", "FMI", 3, "public")
	mihaiID, mihai := env.registerAndComplete("mihai@demo.ro", "Mihai Ionescu", "AC", 4, "private")
	raduID, radu := env.registerAndComplete("radu@demo.ro", "Radu Stancu", "Litere", 2, "public")

	var group models.Group
	env.expect(http.StatusCreated, http.MethodPost, "/api/groups", map[string]string{
		"name": "  Retele, seria 34 ", "subject": "Retele", "description": "Pregatim laboratorul.",
	}, ana, &group)
	if group.Name != "Retele, seria 34" || group.MyStatus != "moderator" || group.MembersCount != 1 || group.Moderator.ID != anaID {
		t.Fatalf("grup creat gresit: %+v", group)
	}

	base := fmt.Sprintf("/api/groups/%d", group.ID)
	mihaiRequest := fmt.Sprintf("%s/requests/%d", base, mihaiID)
	raduRequest := fmt.Sprintf("%s/requests/%d", base, raduID)
	mihaiMember := fmt.Sprintf("%s/members/%d", base, mihaiID)

	env.expect(http.StatusConflict, http.MethodPost, base+"/join", nil, ana, nil)
	env.expect(http.StatusCreated, http.MethodPost, base+"/join", nil, mihai, nil)
	env.expect(http.StatusConflict, http.MethodPost, base+"/join", nil, mihai, nil)
	env.expect(http.StatusCreated, http.MethodPost, base+"/join", nil, radu, nil)

	var pendingView models.Group
	env.expect(http.StatusOK, http.MethodGet, base, nil, mihai, &pendingView)
	if pendingView.MyStatus != "pending" || pendingView.MembersCount != 1 || len(pendingView.Members) != 1 {
		t.Fatalf("cererea in asteptare nu trebuia numarata: %+v", pendingView)
	}

	var requests briefList
	env.expect(http.StatusForbidden, http.MethodGet, base+"/requests", nil, mihai, nil)
	env.expect(http.StatusOK, http.MethodGet, base+"/requests", nil, ana, &requests)
	if len(requests.Items) != 2 {
		t.Fatalf("asteptam 2 cereri, am primit %+v", requests.Items)
	}

	env.expect(http.StatusForbidden, http.MethodPut, mihaiRequest, nil, mihai, nil)
	env.expect(http.StatusForbidden, http.MethodDelete, raduRequest, nil, mihai, nil)
	env.expect(http.StatusNotFound, http.MethodDelete, mihaiMember, nil, ana, nil)
	env.expect(http.StatusOK, http.MethodPut, mihaiRequest, nil, ana, nil)
	env.expect(http.StatusNotFound, http.MethodPut, mihaiRequest, nil, ana, nil)
	env.expect(http.StatusNotFound, http.MethodDelete, mihaiRequest, nil, ana, nil)
	env.expect(http.StatusNoContent, http.MethodDelete, raduRequest, nil, ana, nil)

	var acceptedView models.Group
	env.expect(http.StatusOK, http.MethodGet, base, nil, mihai, &acceptedView)
	if acceptedView.MyStatus != "accepted" || len(acceptedView.Members) != 2 || acceptedView.Members[0].ID != anaID {
		t.Fatalf("moderatorul trebuia sa fie primul din doi membri: %+v", acceptedView)
	}

	var profile struct {
		Groups []models.GroupBrief `json:"groups"`
	}
	env.expect(http.StatusOK, http.MethodGet, fmt.Sprintf("/api/users/%d", mihaiID), nil, mihai, &profile)
	if len(profile.Groups) != 1 || profile.Groups[0].ID != group.ID {
		t.Fatalf("grupul trebuia sa apara in profil: %+v", profile.Groups)
	}

	env.expect(http.StatusConflict, http.MethodDelete, base+"/join", nil, ana, nil)
	env.expect(http.StatusConflict, http.MethodDelete, fmt.Sprintf("%s/members/%d", base, anaID), nil, ana, nil)
	env.expect(http.StatusForbidden, http.MethodDelete, mihaiMember, nil, radu, nil)
	env.expect(http.StatusNoContent, http.MethodDelete, mihaiMember, nil, ana, nil)

	env.expect(http.StatusNotFound, http.MethodDelete, base+"/join", nil, mihai, nil)
	env.expect(http.StatusCreated, http.MethodPost, base+"/join", nil, mihai, nil)
	env.expect(http.StatusNoContent, http.MethodDelete, base+"/join", nil, mihai, nil)

	env.expect(http.StatusForbidden, http.MethodDelete, base, nil, mihai, nil)
	env.expect(http.StatusNoContent, http.MethodDelete, base, nil, ana, nil)
	env.expect(http.StatusNotFound, http.MethodGet, base, nil, ana, nil)
	env.expect(http.StatusNotFound, http.MethodPost, base+"/join", nil, mihai, nil)
}

func TestGroupSearchValidationAndAccess(t *testing.T) {
	env := newTestEnv(t)
	_, ana := env.registerAndComplete("ana@demo.ro", "Ana Popescu", "FMI", 3, "public")

	var empty groupPage
	env.expect(http.StatusOK, http.MethodGet, "/api/groups", nil, ana, &empty)
	if empty.Items == nil || empty.Total != 0 {
		t.Fatalf("asteptam o lista goala, nu null: %+v", empty)
	}

	for _, body := range []map[string]string{
		{"name": "ab", "subject": "SO", "description": "Pregatim examenul."},
		{"name": "Sisteme", "subject": "S", "description": "Pregatim examenul."},
		{"name": "Sisteme", "subject": "SO", "description": "scurt"},
		{"name": strings.Repeat("\u0103", 101), "subject": "SO", "description": "Pregatim examenul."},
	} {
		env.expect(http.StatusBadRequest, http.MethodPost, "/api/groups", body, ana, nil)
	}

	for _, name := range []string{"\u00cenv\u0103\u021b\u0103m \u00eempreun\u0103", "Subiecte 100%", "Al treilea"} {
		env.expect(http.StatusCreated, http.MethodPost, "/api/groups", map[string]string{
			"name": name, "subject": "Analiz\u0103 matematic\u0103", "description": "Pregatim examenul.",
		}, ana, nil)
	}

	for query, want := range map[string]int{
		"": 3, "invatam": 1, "ANALIZA": 3, "100%25": 1, "chimie": 0,
	} {
		var page groupPage
		env.expect(http.StatusOK, http.MethodGet, "/api/groups?q="+query, nil, ana, &page)
		if page.Total != want || len(page.Items) != want {
			t.Errorf("cautare %q: asteptam %d, am primit %d", query, want, page.Total)
		}
	}

	var second groupPage
	env.expect(http.StatusOK, http.MethodGet, "/api/groups?page=2&limit=2", nil, ana, &second)
	if second.Total != 3 || len(second.Items) != 1 || second.Items[0].Name != "\u00cenv\u0103\u021b\u0103m \u00eempreun\u0103" {
		t.Fatalf("pagina a doua gresita: %+v", second)
	}

	env.expect(http.StatusUnauthorized, http.MethodGet, "/api/groups", nil, nil, nil)
	env.expect(http.StatusBadRequest, http.MethodGet, "/api/groups/abc", nil, ana, nil)
	env.expect(http.StatusNotFound, http.MethodGet, "/api/groups/999", nil, ana, nil)

	env.expect(http.StatusCreated, http.MethodPost, "/api/register", map[string]string{
		"email": "nou@demo.ro", "password": "parola123",
	}, nil, nil)
	login := env.requestJSON(http.MethodPost, "/api/login", map[string]string{
		"email": "nou@demo.ro", "password": "parola123",
	}, nil)
	newcomer := findSessionCookie(login)
	env.expect(http.StatusOK, http.MethodGet, "/api/groups", nil, newcomer, nil)
	env.expect(http.StatusForbidden, http.MethodPost, "/api/groups/1/join", nil, newcomer, nil)
}
