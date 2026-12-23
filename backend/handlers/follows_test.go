package handlers

import (
	"encoding/json"
	"fmt"
	"net/http"
	"testing"

	"studyhub/models"
)

func TestFollowPublicPrivateAcceptRejectAndAutoAccept(t *testing.T) {
	env := newTestEnv(t)

	anaID, anaCookie := env.registerAndComplete("ana@demo.ro", "Ana Popescu", "FMI", 3, "public")
	mihaiID, mihaiCookie := env.registerAndComplete("mihai@demo.ro", "Mihai Ionescu", "AC", 4, "private")
	raduID, raduCookie := env.registerAndComplete("radu@demo.ro", "Radu Stancu", "Litere", 2, "public")

	selfFollow := env.requestJSON(http.MethodPost, fmt.Sprintf("/api/users/%d/follow", anaID), nil, anaCookie)
	if selfFollow.Code != http.StatusBadRequest {
		t.Fatalf("asteptam 400 la auto-urmarire, am primit %d", selfFollow.Code)
	}

	pubFollow := env.requestJSON(http.MethodPost, fmt.Sprintf("/api/users/%d/follow", anaID), nil, mihaiCookie)
	if pubFollow.Code != http.StatusCreated {
		t.Fatalf("asteptam 201 la follow public, am primit %d: %s", pubFollow.Code, pubFollow.Body.String())
	}
	var pubStatus map[string]string
	_ = json.Unmarshal(pubFollow.Body.Bytes(), &pubStatus)
	if pubStatus["status"] != "accepted" {
		t.Fatalf("asteptam status accepted, am primit %q", pubStatus["status"])
	}

	dupFollow := env.requestJSON(http.MethodPost, fmt.Sprintf("/api/users/%d/follow", anaID), nil, mihaiCookie)
	if dupFollow.Code != http.StatusConflict {
		t.Fatalf("asteptam 409 la follow duplicat, am primit %d", dupFollow.Code)
	}

	privFollow := env.requestJSON(http.MethodPost, fmt.Sprintf("/api/users/%d/follow", mihaiID), nil, anaCookie)
	if privFollow.Code != http.StatusCreated {
		t.Fatalf("asteptam 201 la cerere follow privat, am primit %d", privFollow.Code)
	}
	var privStatus map[string]string
	_ = json.Unmarshal(privFollow.Body.Bytes(), &privStatus)
	if privStatus["status"] != "pending" {
		t.Fatalf("asteptam status pending, am primit %q", privStatus["status"])
	}

	beforeAccept := env.requestJSON(http.MethodGet, fmt.Sprintf("/api/users/%d", mihaiID), nil, anaCookie)
	var beforeProfile map[string]any
	_ = json.Unmarshal(beforeAccept.Body.Bytes(), &beforeProfile)
	if beforeProfile["full"] != false || beforeProfile["relation"] != "pending" {
		t.Fatalf("inainte de acceptare profilul privat nu trebuia sa fie full: %+v", beforeProfile)
	}

	reqList := env.requestJSON(http.MethodGet, "/api/me/follow-requests", nil, mihaiCookie)
	if reqList.Code != http.StatusOK {
		t.Fatalf("asteptam 200 la lista cereri, am primit %d", reqList.Code)
	}
	var reqPayload struct {
		Items []models.UserBrief `json:"items"`
	}
	_ = json.Unmarshal(reqList.Body.Bytes(), &reqPayload)
	if len(reqPayload.Items) != 1 || reqPayload.Items[0].ID != anaID {
		t.Fatalf("asteptam cererea Anei in lista, am primit %+v", reqPayload.Items)
	}

	acceptRes := env.requestJSON(http.MethodPut, fmt.Sprintf("/api/me/follow-requests/%d", anaID), nil, mihaiCookie)
	if acceptRes.Code != http.StatusOK {
		t.Fatalf("asteptam 200 la acceptare cerere, am primit %d", acceptRes.Code)
	}

	afterAccept := env.requestJSON(http.MethodGet, fmt.Sprintf("/api/users/%d", mihaiID), nil, anaCookie)
	var afterProfile map[string]any
	_ = json.Unmarshal(afterAccept.Body.Bytes(), &afterProfile)
	if afterProfile["full"] != true || afterProfile["relation"] != "accepted" {
		t.Fatalf("dupa acceptare profilul privat trebuia sa fie full: %+v", afterProfile)
	}

	unfollowRes := env.requestJSON(http.MethodDelete, fmt.Sprintf("/api/users/%d/follow", mihaiID), nil, anaCookie)
	if unfollowRes.Code != http.StatusNoContent {
		t.Fatalf("asteptam 204 la unfollow, am primit %d", unfollowRes.Code)
	}

	env.requestJSON(http.MethodPost, fmt.Sprintf("/api/users/%d/follow", mihaiID), nil, raduCookie)
	rejectRes := env.requestJSON(http.MethodDelete, fmt.Sprintf("/api/me/follow-requests/%d", raduID), nil, mihaiCookie)
	if rejectRes.Code != http.StatusNoContent {
		t.Fatalf("asteptam 204 la respingere cerere, am primit %d", rejectRes.Code)
	}

	env.requestJSON(http.MethodPost, fmt.Sprintf("/api/users/%d/follow", mihaiID), nil, raduCookie)
	switchPub := env.requestJSON(http.MethodPut, "/api/me/profile", map[string]any{
		"full_name":  "Mihai Ionescu",
		"bio":        "Descriere noua",
		"faculty":    "AC",
		"study_year": 4,
		"visibility": "public",
	}, mihaiCookie)
	if switchPub.Code != http.StatusOK {
		t.Fatalf("asteptam 200 la trecerea la public, am primit %d", switchPub.Code)
	}
	var mihaiMe models.Me
	_ = json.Unmarshal(switchPub.Body.Bytes(), &mihaiMe)
	if mihaiMe.PendingRequests != 0 {
		t.Fatalf("cererile ramase trebuiau acceptate automat la trecerea in public, pending=%d", mihaiMe.PendingRequests)
	}
}
