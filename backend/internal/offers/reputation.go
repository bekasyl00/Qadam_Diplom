package offers

import (
	"crypto/sha256"
	"database/sql"
	"net/http"

	"vibe-moggers/backend/internal/httpapi"
)

func (h *Handler) reputation(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control","no-store")
	c,err:=r.Cookie("__Host-qadam")
	if err!=nil || len(c.Value)!=43 {
		httpapi.Fail(w,h.logger,httpapi.Problem(401,"session_required","Sign in again"))
		return
	}
	hash:=sha256.Sum256([]byte(c.Value))
	var completed,count int
	var average *float64
	err=h.store.db.QueryRowContext(r.Context(),`SELECT count(p.offer_id),count(v.rating),avg(v.rating)
		FROM qadam_sessions s JOIN qadam_accounts a ON a.id=s.account_id
		LEFT JOIN delivery_members m ON m.account_id=a.id AND m.revoked_at IS NULL AND m.project_role='participant'
		LEFT JOIN delivery_projects p ON m.offer_id=p.offer_id AND p.closed_at IS NOT NULL
		LEFT JOIN released_delivery_reviews v ON v.offer_id=p.offer_id AND v.side<>m.side
		WHERE s.token_hash=$1 AND s.revoked_at IS NULL AND s.expires_at>now() AND NOT a.disabled
		GROUP BY a.id`,hash[:]).Scan(&completed,&count,&average)
	if err==sql.ErrNoRows {
		err=httpapi.Problem(401,"session_required","Sign in again")
	}
	if err!=nil {
		httpapi.Fail(w,h.logger,err)
		return
	}
	httpapi.Data(w,200,map[string]any{"completed":completed,"count":count,"average":average})
}
