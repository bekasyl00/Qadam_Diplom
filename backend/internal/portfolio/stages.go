package portfolio

import (
	"database/sql"
	"encoding/json"
	"net/http"
	"strings"

	"vibe-moggers/backend/internal/access"
	"vibe-moggers/backend/internal/httpapi"
)

func resolve(r *http.Request, tx *sql.Tx, project string) ([]Stage, error) {
	account, _, err := access.Current(r, tx)
	if err == access.ErrDenied {
		return nil, httpapi.Problem(401, "session_required", "Войдите в аккаунт.")
	}
	if err != nil {
		return nil, err
	}
	if project == "mine" && r.Method == http.MethodGet {
		project = ""
	} else if !httpapi.UUID(project) {
		return nil, httpapi.Problem(404, "not_found", "Project unavailable")
	}
	rows, err := tx.QueryContext(r.Context(), `SELECT a.offer_id, a.id, a.title, a.result,
		to_char(a.checked AT TIME ZONE 'UTC','YYYY-MM-DD'), a.technologies, a.public_links,
		CASE WHEN m.side='business' THEN 'customer'
		     WHEN a.account_id=m.account_id THEN 'student' ELSE 'lead' END,
		coalesce(b.display_name,'Участник')
		FROM portfolio_accepted a
		JOIN delivery_members m ON m.offer_id=a.offer_id AND m.account_id=$1
		LEFT JOIN qadam_actor_bindings b ON b.account_id=a.account_id AND b.revoked_at IS NULL
		WHERE m.revoked_at IS NULL AND m.project_role='participant'
		AND (($2='' AND a.account_id=$1) OR a.offer_id::text=$2)
		AND (m.side='business' OR a.account_id=$1 OR
		    (m.side='team' AND EXISTS (SELECT 1 FROM portfolio_leads l
		        WHERE l.offer_id=m.offer_id AND l.account_id=m.account_id)))
		ORDER BY a.checked DESC,a.id FOR SHARE OF m`, account, project)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	result := []Stage{}
	for rows.Next() {
		var s Stage
		var tech, links []byte
		var technologies []string
		if err := rows.Scan(&s.Project, &s.ID, &s.Material.Title, &s.Material.Stage, &s.Material.Date,
			&tech, &links, &s.Role, &s.Student); err != nil {
			return nil, err
		}
		if err := json.Unmarshal(tech, &technologies); err != nil {
			return nil, err
		}
		if err := json.Unmarshal(links, &s.PublicLinks); err != nil {
			return nil, err
		}
		s.Material.Tech = strings.Join(technologies, ", ")
		s.Material.Role = "Участник команды"
		result = append(result, s)
	}
	return result, rows.Err()
}
