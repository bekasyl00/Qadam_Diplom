package access

import (
	"database/sql"
	"errors"
	"log/slog"
	"net/http"
	"strings"

	"vibe-moggers/backend/internal/httpapi"
)

type Session struct {
	Account string `json:"accountId"`
	Role string `json:"role"`
	Actor string `json:"actorId"`
	Name string `json:"name"`
	CSRF string `json:"csrf"`
	Devices []string `json:"devices"`
}

func lookup(db *sql.DB, r *http.Request) (Session, error) {
	s := Session{Devices: []string{}}
	ctx := r.Context()
	tx, err := db.BeginTx(ctx,nil)
	if err != nil {
		return s, err
	}
	defer tx.Rollback()
	s.Account, s.CSRF, err = Current(r,tx)
	if err != nil {
		return s,err
	}
	if r.URL.Path=="/api/auth/logout-all" {
		if r.Method!="POST" {
			return s,ErrDenied
		}
		if err=RevokeAll(ctx,tx,s.Account); err!=nil {
			return s,err
		}
		return s,tx.Commit()
	}
	err=tx.QueryRowContext(ctx,`SELECT role,actor_id,display_name FROM qadam_actor_bindings
		WHERE account_id=$1 AND revoked_at IS NULL`,s.Account).Scan(&s.Role,&s.Actor,&s.Name)
	if err!=nil && err!=sql.ErrNoRows {
		return s,err
	}
	if r.URL.Path=="/api/auth/session" {
		rows,err:=tx.QueryContext(ctx,`SELECT device FROM qadam_sessions WHERE account_id=$1
			AND revoked_at IS NULL AND expires_at>now() ORDER BY created_at DESC`,s.Account)
		if err!=nil {
			return s,err
		}
		defer rows.Close()
		for rows.Next() {
			var device string
			if err=rows.Scan(&device); err!=nil {
				return s,err
			}
			s.Devices=append(s.Devices,device)
		}
		if err=rows.Err(); err!=nil {
			return s,err
		}
	}
	return s,tx.Commit()
}

func Enabled() bool {
	_,ok:=config()
	return ok
}

func Protect(db *sql.DB, logger *slog.Logger, next http.Handler) http.Handler {
	cfg,ok:=config()
	return http.HandlerFunc(func(w http.ResponseWriter,r *http.Request) {
		w.Header().Set("Cache-Control","no-store")
		w.Header().Set("Referrer-Policy","no-referrer")
		r.Header.Del("X-Demo-Actor")
		if r.URL.Path=="/health" || r.URL.Path=="/api/health" {
			next.ServeHTTP(w,r)
			return
		}
		fail:=func(err error) {
			if errors.Is(err,ErrDenied) {
				err=httpapi.Problem(401,"session_required","Войдите в аккаунт.")
			}
			httpapi.Fail(w,logger,err)
		}
		if id, public := strings.CutPrefix(r.URL.Path, "/api/public/portfolio/"); public && r.Method == http.MethodGet && httpapi.UUID(id) {
			next.ServeHTTP(w, r)
			return
		}
		if !ok {
			fail(httpapi.Problem(503,"auth_unavailable","Keycloak is not configured."))
			return
		}
		if r.Method=="GET" {
			switch r.URL.Path {
			case "/api/auth/login","/api/auth/register":
				if err:=cfg.start(db,w,r); err!=nil {
					fail(err)
				}
				return
			case "/api/auth/callback":
				if err:=cfg.callback(db,w,r); err!=nil {
					fail(err)
				}
				return
			}
		}
		if r.URL.Path=="/api/auth/invitations" {
			invitations(db,logger,w,r)
			return
		}
		s,err:=lookup(db,r)
		if err!=nil {
			fail(err)
			return
		}
		switch r.URL.Path {
		case "/api/auth/session":
			httpapi.Data(w,200,s)
		case "/api/auth/logout-all":
			http.SetCookie(w,&http.Cookie{Name:cookie,Path:"/",Secure:true,HttpOnly:true,MaxAge:-1})
			httpapi.Data(w,200,nil)
		default:
			if id,ok:=strings.CutPrefix(r.URL.Path,"/api/delivery/"); ok && httpapi.UUID(id) {
				// The delivery handler requires an active project membership.
				next.ServeHTTP(w,r)
				return
			}
			if s.Actor=="" {
				fail(httpapi.Problem(403,"unassigned","Роль ещё не назначена."))
				return
			}
			// Adapter for legacy task and proposal handlers. No incoming actor survives.
			r.Header.Set("X-Demo-Actor",s.Role+":"+s.Actor)
			next.ServeHTTP(w,r)
		}
	})
}
