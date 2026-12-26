// Package access stores opaque sessions. Issue only after verified OIDC login.
package access

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"database/sql"
	"encoding/base64"
	"errors"
	"net/http"
	"time"
)

const cookie = "__Host-qadam"

var ErrDenied = errors.New("invalid session or csrf token")

func digest(value string) []byte {
	h := sha256.Sum256([]byte(value))
	return h[:]
}

func Issue(ctx context.Context, db *sql.DB, w http.ResponseWriter, account, device string) error {
	var secret [32]byte
	if _, err := rand.Read(secret[:]); err != nil {
		return err
	}
	token := base64.RawURLEncoding.EncodeToString(secret[:])
	expiry := time.Now().Add(8 * time.Hour)
	_, err := db.ExecContext(ctx, `INSERT INTO qadam_sessions(token_hash, account_id, device, expires_at)
		VALUES($1,$2,$3,$4)`, digest(token), account, device, expiry)
	if err != nil {
		return err
	}
	http.SetCookie(w, &http.Cookie{Name: cookie, Value: token, Path: "/", Secure: true,
		HttpOnly: true, SameSite: http.SameSiteLaxMode, Expires: expiry})
	return nil
}

// Current returns a CSRF token for the same-origin session endpoint.
// The caller must disable caching and must never log this value.
func Current(r *http.Request, tx *sql.Tx) (string, string, error) {
	c, err := r.Cookie(cookie)
	if err != nil || len(c.Value) != 43 {
		return "", "", ErrDenied
	}
	csrf := base64.RawURLEncoding.EncodeToString(digest("csrf:" + c.Value))
	if r.Method != http.MethodGet && subtle.ConstantTimeCompare([]byte(r.Header.Get("X-CSRF-Token")), []byte(csrf)) != 1 {
		return "", "", ErrDenied
	}
	var id string
	err = tx.QueryRowContext(r.Context(), `SELECT a.id FROM qadam_sessions s
		JOIN qadam_accounts a ON a.id=s.account_id
		WHERE s.token_hash=$1 AND s.revoked_at IS NULL AND s.expires_at>now()
		AND NOT a.disabled FOR UPDATE OF a FOR SHARE OF s`, digest(c.Value)).Scan(&id)
	if err == sql.ErrNoRows {
		return "", "", ErrDenied
	}
	return id, csrf, err
}

func RevokeAll(ctx context.Context, tx *sql.Tx, account string) error {
	_, err := tx.ExecContext(ctx, `UPDATE qadam_sessions SET revoked_at=now()
		WHERE account_id=$1 AND revoked_at IS NULL`, account)
	return err
}
