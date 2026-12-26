package offers_test

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"vibe-moggers/backend/internal/access"
	"vibe-moggers/backend/internal/portfolio"
)

func TestPortfolioAcceptanceAndConsent(t *testing.T) {
	f := setup(t)
	ctx := context.Background()
	exec := func(query string, args ...any) {
		t.Helper()
		if _, err := f.db.Exec(query, args...); err != nil {
			t.Fatal(err)
		}
	}
	task := f.task(t, true)
	exec(`UPDATE tasks SET confirmed_snapshot='{"title":"Coffee","fields":{"deliverable":{"value":"CSV"}}}' WHERE id=$1`, task)
	id := f.offer(t, task, f.team(t), false).ID
	f.decide(t, id, "accepted")
	mux := http.NewServeMux()
	portfolio.Register(f.db, slog.Default())(mux)
	type client struct {
		id, csrf string
		cookie *http.Cookie
	}
	member := func(side, subject string) client {
		t.Helper()
		var c client
		err := f.db.QueryRow(`INSERT INTO qadam_accounts(issuer,subject) VALUES('test',$1) RETURNING id`, subject).Scan(&c.id)
		if err != nil {
			t.Fatal(err)
		}
		exec(`INSERT INTO delivery_members(offer_id,account_id,side) VALUES($1,$2,$3)`, id, c.id, side)
		w := httptest.NewRecorder()
		if err := access.Issue(ctx, f.db, w, c.id, "test"); err != nil {
			t.Fatal(err)
		}
		c.cookie = w.Result().Cookies()[0]
		r := httptest.NewRequest("GET", "/", nil)
		r.AddCookie(c.cookie)
		tx, err := f.db.BeginTx(ctx, nil)
		if err != nil {
			t.Fatal(err)
		}
		_, c.csrf, err = access.Current(r, tx)
		tx.Rollback()
		if err != nil {
			t.Fatal(err)
		}
		return c
	}
	student := member("team", "student")
	lead := member("team", "lead")
	owner := member("business", "owner")
	exec(`INSERT INTO portfolio_leads VALUES($1,$2)`, id, lead.id)
	exec(`UPDATE delivery_projects SET state='{"Version":1}' WHERE offer_id=$1`, id)
	exec(`INSERT INTO delivery_criteria(offer_id,version,criterion_id,definition)
		VALUES($1,1,$1,'{"result":"Import"}')`, id)
	call := func(c client, path, body string, want int) []byte {
		t.Helper()
		method := "GET"
		if body != "" {
			method = "POST"
		}
		req := httptest.NewRequest(method, path, strings.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
		if c.cookie != nil {
			req.AddCookie(c.cookie)
			req.Header.Set("X-CSRF-Token", c.csrf)
		}
		w := httptest.NewRecorder()
		mux.ServeHTTP(w, req)
		if w.Code != want {
			t.Fatalf("%s: got %d want %d: %s", path, w.Code, want, w.Body.String())
		}
		return w.Body.Bytes()
	}
	private := "/api/portfolio/" + id
	if strings.Contains(string(call(student, private, "", 200)), "Coffee") {
		t.Fatal("unaccepted stage")
	}
	exec(`INSERT INTO delivery_attempts(offer_id,version,criterion_id,attempt,evidence,submitted_by,checked,verdict)
		VALUES($1,1,$1,1,'private evidence','student',now(),'Принято')`, id)
	var list struct{ Data []portfolio.Stage }
	if err := json.Unmarshal(call(student, "/api/portfolio/mine", "", 200), &list); err != nil || len(list.Data) != 1 {
		t.Fatal("missing accepted stage", err)
	}
	entry := list.Data[0].ID
	public := "/api/public/portfolio/" + entry
	cmd := func(action string, revision int) string {
		return fmt.Sprintf(`{"id":%q,"action":%q,"revision":%d,"work":"CSV"}`, entry, action, revision)
	}
	call(student, private, cmd("save", 0), 200)
	call(student, private, cmd("save", 0), 409)
	call(student, private, cmd("approve", 1), 403)
	call(lead, private, cmd("approve", 1), 200)
	call(client{}, public, "", 404)
	call(owner, private, cmd("publish", 2), 200)
	body := string(call(client{}, public, "", 200))
	if !strings.Contains(body, "CSV") || strings.Contains(body, "private evidence") || strings.Contains(body, student.id) {
		t.Fatal("invalid public projection")
	}
	call(owner, private, cmd("revoke", 3), 200)
	call(client{}, public, "", 404)
	if !strings.Contains(string(call(student, private, "", 200)), "CSV") {
		t.Fatal("lost contribution")
	}
	call(owner, private, cmd("publish", 4), 200)
	exec(`UPDATE delivery_members SET revoked_at=now() WHERE account_id=$1`, student.id)
	call(client{}, public, "", 404)
}
