package app_test

import (
	"context"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"vibe-moggers/backend/internal/access"
	"vibe-moggers/backend/internal/app"
	"vibe-moggers/backend/internal/config"
	"vibe-moggers/backend/internal/offers"
	"vibe-moggers/backend/internal/seed"
	"vibe-moggers/backend/internal/tasks"
	"vibe-moggers/backend/internal/testutil"
)

// TestVerifiedDelivery uses real session middleware with synthetic identities
// in the per-test PostgreSQL schema. No external identity provider is contacted.
func TestVerifiedDelivery(t *testing.T) {
	db, _ := testutil.Postgres(t)
	loadSeeds(t, db)
	const issuer = "https://test.invalid/realms/qadam"
	t.Setenv("KEYCLOAK_ISSUER", issuer)
	t.Setenv("KEYCLOAK_CLIENT_ID", "fixture")
	t.Setenv("KEYCLOAK_CLIENT_SECRET", "fixture-only")
	t.Setenv("KEYCLOAK_REDIRECT_URI", "https://test.invalid/api/auth/callback")
	if !access.Enabled() {
		t.Fatal("session middleware unavailable")
	}
	h := app.New(db, config.Config{AIMode: "fallback", DemoMode: false}, slog.Default())
	type obj = map[string]any
	must := func(err error) {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
	}
	login := func(actor string) http.Handler {
		t.Helper()
		role, id, _ := strings.Cut(actor, ":")
		var account string
		must(db.QueryRow("INSERT INTO qadam_accounts(issuer,subject) VALUES($1,$2) RETURNING id", issuer, actor).Scan(&account))
		_, err := db.Exec("INSERT INTO qadam_actor_bindings(account_id,role,actor_id,display_name) VALUES($1,$2,$3,'Fixture')", account, role, id)
		must(err)
		w := httptest.NewRecorder()
		must(access.Issue(context.Background(), db, w, account, "fixture"))
		cookie := w.Result().Cookies()[0]
		var session access.Session
		client := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			r.AddCookie(cookie)
			r.Header.Set("X-CSRF-Token", session.CSRF)
			h.ServeHTTP(w, r)
		})
		call(t, client, "GET", "/api/auth/session", "", nil, 200, &session)
		if session.Account != account || session.CSRF == "" {
			t.Fatal("test session unavailable")
		}
		return client
	}
	owner, member, other := login(business), login(team), login(team2)

	outsider := login(stranger)
	t.Run("QADAM-14 private draft", func(t *testing.T) {
		var draft, after tasks.Task
		call(t, owner, "POST", "/api/tasks", "", obj{"draft": "Our shop needs better stock planning", "title": "Stock planning", "industry": "retail"}, 201, &draft)
		url := "/api/tasks/" + draft.ID
		call(t, outsider, "GET", url, "", nil, 404, nil)
		call(t, outsider, "PUT", url+"/card", "", obj{"revision": draft.Revision}, 403, nil)
		call(t, owner, "GET", url, "", nil, 200, &after)
		if after.ID != draft.ID || after.Revision != draft.Revision || after.Draft != draft.Draft {
			t.Fatal("private draft changed")
		}
	})

	t.Run("QADAM-22 empty reputation", func(t *testing.T) {
		var rep obj
		call(t, other, "GET", "/api/reputation/me", "", nil, 200, &rep)
		if avg, ok := rep["average"]; !ok || avg != nil || rep["count"] != float64(0) || rep["completed"] != float64(0) {
			t.Fatalf("unexpected empty reputation: %v", rep)
		}
	})

	var offer offers.Proposal
	input := obj{"idea": "Build a prototype", "plan": []string{"Inspect data", "Build and verify"}, "durationDays": 7, "prototypeUrl": "https://example.org/demo"}
	call(t, member, "POST", "/api/tasks/"+seed.ID("task", 5)+"/proposals", "", input, 201, &offer)
	call(t, owner, "POST", "/api/proposals/"+offer.ID+"/decision", "", obj{"decision": "accepted"}, 200, nil)
	path := "/api/delivery/" + offer.ID
	var state struct {
		Revision int64
		Progress int
		Result   *int
		Closed   int64
	}
	call(t, owner, "GET", path, "", nil, 200, &state)
	call(t, other, "GET", path, "", nil, 403, nil)
	cmd := func(client http.Handler, action string, body obj, want int) {
		t.Helper()
		body["action"] = action
		body["revision"] = state.Revision
		call(t, client, "POST", path, "", body, want, &state)
	}
	a, b := "11111111-0000-4000-8000-000000000001", "11111111-0000-4000-8000-000000000002"
	criterion := func(id, name string) obj {
		return obj{"id": id, "condition": "CSV ready", "action": name, "result": "50 records", "required": true, "weight": 50}
	}
	cmd(owner, "criteria", obj{"criteria": []obj{criterion(a, "Import"), criterion(b, "Export")}}, 200)
	cmd(owner, "agree", obj{}, 200)
	cmd(member, "agree", obj{}, 200)
	accept := func(id string) {
		t.Helper()
		cmd(member, "submit", obj{"id": id, "evidence": "test CSV"}, 200)
		cmd(owner, "check", obj{"id": id, "verdict": "Принято", "reason": "verified"}, 200)
	}
	marks, notes := obj{}, obj{}
	for _, key := range []string{"requirements", "works", "implementation", "time", "docs", "feedback"} {
		marks[key], notes[key] = 1, "verified"
	}
	marks["time"] = 0.5
	closeBody := obj{"marks": marks, "notes": notes}
	accept(a)
	cmd(owner, "close", closeBody, 409)
	call(t, owner, "GET", path, "", nil, 200, &state)
	if state.Closed != 0 || state.Result != nil || state.Progress != 50 {
		t.Fatal("premature close")
	}
	t.Log("QADAM-19 incomplete required criterion blocked closure at 50%")
	accept(b)
	cmd(owner, "check", obj{"id": b, "verdict": "Принято", "reason": "repeat"}, 409)
	cmd(owner, "close", closeBody, 200)
	if state.Result == nil || *state.Result != 95 || state.Progress != 100 || state.Closed == 0 {
		t.Fatal("unexpected final result")
	}
	stamp := state.Closed
	// Replay the stale request, then retry with the latest revision and a different score.
	call(t, owner, "POST", path, "", closeBody, 409, nil)
	marks["time"] = 1
	cmd(owner, "close", closeBody, 403)
	call(t, owner, "GET", path, "", nil, 200, &state)
	var n, total int
	must(db.QueryRow("SELECT count(*), coalesce(sum(points),0) FROM delivery_rewards WHERE offer_id=$1", offer.ID).Scan(&n, &total))
	if state.Result == nil || *state.Result != 95 || state.Closed != stamp || n != 2 || total != 100 {
		t.Fatal("duplicate changed score, closure or points")
	}
	t.Log("QADAM-20 repeated decisions blocked, score 95, two rewards totaling 100")
	cmd(other, "review", obj{"rating": 5, "comment": "Test feedback"}, 403)
	cmd(owner, "review", obj{"rating": 5, "comment": "Test feedback"}, 200)
	cmd(owner, "review", obj{"rating": 1, "comment": "duplicate"}, 409)
	must(db.QueryRow("SELECT count(*), coalesce(sum(rating),0) FROM delivery_reviews WHERE offer_id=$1", offer.ID).Scan(&n, &total))
	if n != 1 || total != 5 {
		t.Fatal("unexpected reviews")
	}
	t.Log("QADAM-22 non-member rejected, duplicate blocked, one review 5/5")
}
