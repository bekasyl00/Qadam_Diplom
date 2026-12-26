package access

import (
	"context"
	"crypto/rand"
	"database/sql"
	"encoding/base64"
	"encoding/json"
	"errors"
	"io"
	"net"
	"net/http"
	"net/url"
	"os"
	"strings"
	"time"
)

type settings struct {
	issuer, client, secret, redirect string
}

func config() (settings, bool) {
	s := settings{strings.TrimRight(os.Getenv("KEYCLOAK_ISSUER"), "/"), os.Getenv("KEYCLOAK_CLIENT_ID"),
		os.Getenv("KEYCLOAK_CLIENT_SECRET"), os.Getenv("KEYCLOAK_REDIRECT_URI")}
	for _, raw := range []string{s.issuer, s.redirect} {
		u, err := url.Parse(raw)
		if err != nil || u.Scheme != "https" || u.Host == "" || u.User != nil || u.RawQuery != "" || u.Fragment != "" {
			return s, false
		}
	}
	return s, s.client != "" && s.secret != ""
}

const flow = "__Host-qadam-login"

func (s settings) start(db *sql.DB, w http.ResponseWriter, r *http.Request) error {
	ip, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		return ErrDenied
	}
	var tries int
	err = db.QueryRowContext(r.Context(), `INSERT INTO qadam_login_limits AS l(source,attempts) VALUES($1,1)
		ON CONFLICT(source) DO UPDATE SET
		attempts=CASE WHEN l.started < now()-interval '1 minute' THEN 1 ELSE l.attempts+1 END,
		started=CASE WHEN l.started < now()-interval '1 minute' THEN now() ELSE l.started END
		RETURNING attempts`, ip).Scan(&tries)
	if err != nil {
		return err
	}
	if tries > 20 {
		http.Error(w, "Retry later", 429)
		return nil
	}
	var buf [64]byte
	if _, err = rand.Read(buf[:]); err != nil {
		return err
	}
	state := base64.RawURLEncoding.EncodeToString(buf[:32])
	verifier := base64.RawURLEncoding.EncodeToString(buf[32:])
	http.SetCookie(w, &http.Cookie{Name: flow, Value: state+"."+verifier, MaxAge: 300,
		HttpOnly: true, Path: "/", Secure: true, SameSite: http.SameSiteLaxMode})
	q := url.Values{"client_id": {s.client}, "response_type": {"code"}, "redirect_uri": {s.redirect},
		"scope": {"openid email"}, "state": {state}, "code_challenge_method": {"S256"},
		"code_challenge": {base64.RawURLEncoding.EncodeToString(digest(verifier))}}
	path := "/protocol/openid-connect/auth"
	if r.URL.Path == "/api/auth/register" {
		path = "/protocol/openid-connect/registrations"
	}
	http.Redirect(w, r, s.issuer+path+"?"+q.Encode(), http.StatusFound)
	return nil
}

func providerJSON(req *http.Request, out any) error {
	client := http.Client{Timeout: 8*time.Second, CheckRedirect: func(*http.Request, []*http.Request) error {
		return http.ErrUseLastResponse
	}}
	res, err := client.Do(req)
	if err != nil {
		return ErrDenied
	}
	defer res.Body.Close()
	if res.StatusCode != 200 || json.NewDecoder(io.LimitReader(res.Body, 1<<20)).Decode(out) != nil {
		return ErrDenied
	}
	return nil
}

// Trust only UserInfo fetched directly from the configured realm, never
// identity, roles or token claims supplied by the browser.
func (s settings) callback(db *sql.DB, w http.ResponseWriter, r *http.Request) error {
	c, err := r.Cookie(flow)
	if err != nil {
		return ErrDenied
	}
	http.SetCookie(w, &http.Cookie{Name: flow, Path: "/", Secure: true, HttpOnly: true, MaxAge: -1})
	state, verifier, ok := strings.Cut(c.Value, ".")
	q := r.URL.Query()
	if !ok || len(state)!=43 || len(verifier)!=43 || q.Get("state")!=state || q.Get("code")=="" {
		return ErrDenied
	}
	ctx, cancel := context.WithTimeout(r.Context(), 15*time.Second)
	defer cancel()
	form := url.Values{"client_id": {s.client}, "client_secret": {s.secret}, "code": {q.Get("code")},
		"grant_type": {"authorization_code"}, "redirect_uri": {s.redirect}, "code_verifier": {verifier}}
	base := s.issuer+"/protocol/openid-connect/"
	req, err := http.NewRequestWithContext(ctx, "POST", base+"token", strings.NewReader(form.Encode()))
	if err != nil {
		return ErrDenied
	}
	req.Header.Set("Content-Type","application/x-www-form-urlencoded")
	var tokens struct { Access string `json:"access_token"` }
	if providerJSON(req,&tokens)!=nil || tokens.Access=="" {
		return ErrDenied
	}
	req, err = http.NewRequestWithContext(ctx,"GET",base+"userinfo",nil)
	if err != nil {
		return ErrDenied
	}
	req.Header.Set("Authorization","Bearer "+tokens.Access)
	var profile struct {
		Subject string `json:"sub"`
		Verified bool `json:"email_verified"`
	}
	if providerJSON(req,&profile)!=nil || profile.Subject=="" || !profile.Verified {
		return ErrDenied
	}
	var id string
	err = db.QueryRowContext(ctx,`INSERT INTO qadam_accounts AS a(issuer,subject) VALUES($1,$2)
		ON CONFLICT(issuer,subject) DO UPDATE SET subject=excluded.subject WHERE NOT a.disabled RETURNING id`,
		s.issuer,profile.Subject).Scan(&id)
	if errors.Is(err,sql.ErrNoRows) {
		return ErrDenied
	}
	if err!=nil {
		return err
	}
	if err=Issue(ctx,db,w,id,r.UserAgent()); err==nil {
		http.Redirect(w,r,"/login",http.StatusSeeOther)
	}
	return err
}
