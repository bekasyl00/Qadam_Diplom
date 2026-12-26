package portfolio

import (
	"database/sql"
	"encoding/json"
	"log/slog"
	"net/http"
	"net/url"
	"strings"
	"unicode/utf8"

	"vibe-moggers/backend/internal/httpapi"
)

type Material struct {
	Title string `json:"title"`
	Role string `json:"role"`
	Tech string `json:"tech"`
	Stage string `json:"stage"`
	Date string `json:"date"`
	Work string `json:"work"`
	URL string `json:"url"`
}

type Stage struct {
	Project string `json:"project"`
	Student string `json:"student"`
	ID string `json:"id"`
	Role string `json:"role"`
	Material Material `json:"material"`
	PublicLinks []string `json:"publicLinks"`
	Revision int `json:"revision"`
	Approved bool `json:"approved"`
	Published bool `json:"published"`
}

type command struct {
	ID string `json:"id"`
	Action string `json:"action"`
	Revision int `json:"revision"`
	Work string `json:"work"`
	URL string `json:"url"`
}

func allowedLink(links []string, raw string) bool {
	if raw == "" {
		return true
	}
	u, err := url.Parse(raw)
	if err != nil || u.Scheme != "https" || u.Hostname() == "" || u.User != nil || u.RawQuery != "" || u.Fragment != "" {
		return false
	}
	for _, link := range links {
		if link == raw {
			return true
		}
	}
	return false
}

func (s *Stage) change(c command) bool {
	switch c.Action {
	case "save":
		if s.Role != "student" || s.Published || strings.TrimSpace(c.Work) == "" ||
			utf8.RuneCountInString(c.Work) > 2000 || !allowedLink(s.PublicLinks, c.URL) {
			return false
		}
		s.Material.Work, s.Material.URL = c.Work, c.URL
		s.Approved = false
	case "approve":
		if s.Role != "lead" || s.Material.Work == "" || s.Published {
			return false
		}
		s.Approved = true
	case "publish":
		if s.Role != "customer" || !s.Approved || !allowedLink(s.PublicLinks, s.Material.URL) {
			return false
		}
		s.Published = true
	case "revoke":
		if s.Role != "customer" || !s.Published {
			return false
		}
		s.Published = false
	default:
		return false
	}
	s.Revision++
	return true
}

func Register(db *sql.DB, logger *slog.Logger) func(*http.ServeMux) {
	return func(mux *http.ServeMux) {
		mux.HandleFunc("GET /api/public/portfolio/{id}", func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Cache-Control", "no-store")
			var raw []byte
			err := db.QueryRowContext(r.Context(), `SELECT latest.publication FROM portfolio_accepted a
				JOIN LATERAL (SELECT publication FROM portfolio_history
				    WHERE id=a.id::text ORDER BY revision DESC LIMIT 1) latest ON true
				WHERE a.id::text=$1 AND (latest.publication->>'url'=''
				    OR a.public_links ? (latest.publication->>'url'))`, r.PathValue("id")).Scan(&raw)
			if err != nil && err != sql.ErrNoRows {
				httpapi.Fail(w, logger, err)
				return
			}
			var item Material
			if len(raw) == 0 || json.Unmarshal(raw, &item) != nil {
				httpapi.Fail(w, logger, httpapi.Problem(404, "not_found", "Unavailable"))
				return
			}
			httpapi.Data(w, 200, item)
		})
		handle := func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Cache-Control", "no-store")
			fail := func(err error) { httpapi.Fail(w, logger, err) }
			tx, err := db.BeginTx(r.Context(), nil)
			if err != nil {
				fail(err)
				return
			}
			defer tx.Rollback()
			entries, err := resolve(r, tx, r.PathValue("project"))
			if err != nil {
				fail(err)
				return
			}
			var c command
			write := r.Method == "POST"
			if write {
				if err := httpapi.Decode(w, r, &c); err != nil {
					fail(err)
					return
				}
			}
			denied := httpapi.Problem(403, "forbidden", "Action unavailable")
			stale := httpapi.Problem(409, "stale", "Reload portfolio")
			for i := range entries {
				s := &entries[i]
				if write && s.ID != c.ID {
					continue
				}
				var raw []byte
				err := tx.QueryRowContext(r.Context(), `SELECT revision, material, approved, publication IS NOT NULL
					FROM portfolio_history WHERE id=$1 ORDER BY revision DESC LIMIT 1`, s.ID).Scan(&s.Revision, &raw, &s.Approved, &s.Published)
				if err != nil && err != sql.ErrNoRows {
					fail(err)
					return
				}
				if err == nil {
					var stored Material
					if err := json.Unmarshal(raw, &stored); err != nil {
						fail(err)
						return
					}
					s.Material = stored
				}
				if !write {
					continue
				}
				if c.Revision != s.Revision {
					fail(stale)
					return
				}
				if !s.change(c) {
					fail(denied)
					return
				}
				raw, _ = json.Marshal(s.Material)
				var publication any
				if s.Published {
					publication = string(raw)
				}
				err = tx.QueryRowContext(r.Context(), `INSERT INTO portfolio_history(id,revision,material,approved,publication)
					VALUES($1,$2,$3,$4,$5) ON CONFLICT DO NOTHING RETURNING revision`,
					s.ID, s.Revision, string(raw), s.Approved, publication).Scan(&s.Revision)
				if err == sql.ErrNoRows {
					fail(stale)
					return
				}
				if err != nil {
					fail(err)
					return
				}
				if err := tx.Commit(); err != nil {
					fail(err)
					return
				}
				httpapi.Data(w, 200, s)
				return
			}
			if write {
				fail(denied)
				return
			}
			if err := tx.Commit(); err != nil {
				fail(err)
				return
			}
			httpapi.Data(w, 200, entries)
		}
		mux.HandleFunc("GET /api/portfolio/{project}", handle)
		mux.HandleFunc("POST /api/portfolio/{project}", handle)
	}
}
