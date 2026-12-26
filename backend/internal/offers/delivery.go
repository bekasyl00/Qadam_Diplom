package offers

import (
	"database/sql"
	"encoding/json"
	"context"
	"crypto/sha256"
	"encoding/base64"
	"crypto/subtle"
	"net/http"
	"strings"

	"vibe-moggers/backend/internal/httpapi"
)

type DeliveryCommand struct {
	Revision int64
	Action, ID, Evidence, Verdict, Reason string
	Criteria []DeliveryCriterion
	Field, After, Impact, Reply string
	RequestID int64
	Rating int
	Comment string
	Marks map[string]float64
	Notes map[string]string
}

type agreement struct {
	Pending int64
	Version int64
	Business, Team bool
	Scope, Deadline string
	Marks map[string]float64
	Notes map[string]string
	Rubric int
}

// ApplyDelivery locks the session, membership and project for the duration
// of one command. Client roles and timestamps are never used.
func (s *Store) ApplyDelivery(r *http.Request, id string, c DeliveryCommand) error {
	ctx := r.Context()
	denied := httpapi.Problem(403, "forbidden", "Project action unavailable")
	stale := httpapi.Problem(409, "stale", "Reload project")
	invalid := httpapi.Problem(422, "invalid", "Check delivery fields")
	if !httpapi.UUID(id) {
		return invalid
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	user,err := deliveryAccount(r,tx)
	if err!=nil {
		return err
	}
	var side string
	var revision, version int64
	var closed bool
	var raw []byte
	err = tx.QueryRowContext(ctx, `SELECT m.side,p.revision,p.scope_version,p.closed_at IS NOT NULL,p.state
		FROM delivery_projects p JOIN delivery_members m USING(offer_id)
		JOIN offers o ON o.id=p.offer_id
		WHERE p.offer_id=$1 AND m.account_id=$2 AND m.revoked_at IS NULL AND m.project_role<>'teacher' AND o.status='accepted'
		FOR UPDATE OF p FOR SHARE OF m`, id, user).Scan(&side,&revision,&version,&closed,&raw)
	if err == sql.ErrNoRows {
		return denied
	}
	if err != nil {
		return err
	}
	if c.Revision != revision {
		return stale
	}
	var a agreement
	if err = json.Unmarshal(raw,&a); err != nil {
		return err
	}
	agreed := a.Business && a.Team
	business := side == "business"
	exec := func(query string, args ...any) error {
		result, e := tx.ExecContext(ctx,query,args...)
		if e != nil {
			return e
		}
		n, e := result.RowsAffected()
		if e == nil && n != 1 {
			return stale
		}
		return e
	}
	if closed != (c.Action == "review" || c.Action == "reply" || c.Action == "report") {
		return denied
	}
	switch c.Action {
	case "criteria":
		if agreed || !validCriteria(c.Criteria) {
			return invalid
		}
		a.Business, a.Team, a.Version, a.Rubric = false,false,a.Version+1,1
		for _, item := range c.Criteria {
			if !httpapi.UUID(item.ID) || item.ID != strings.ToLower(item.ID) {
				return invalid
			}
			body, e := json.Marshal(item)
			if e != nil {
				return e
			}
			if err = exec(`INSERT INTO delivery_criteria(offer_id,version,criterion_id,definition) VALUES($1,$2,$3,$4)`,id,a.Version,item.ID,string(body)); err != nil {
				return err
			}
		}
	case "agree":
		if a.Version == 0 {
			return stale
		}
		if err=exec(`INSERT INTO delivery_approvals(offer_id,version,side,account_id)
			VALUES($1,$2,$3,$4) ON CONFLICT DO NOTHING`,id,a.Version,side,user); err!=nil {
			return err
		}
		if a.Version == 0 || (business && a.Business) || (!business && a.Team) {
			return stale
		}
		if business {
			a.Business = true
		} else {
			a.Team = true
		}
	case "submit":
		if business || !agreed || strings.TrimSpace(c.Evidence)=="" || !httpapi.UUID(c.ID) {
			return denied
		}
		err = exec(`INSERT INTO delivery_attempts(offer_id,version,criterion_id,attempt,evidence,submitted_by)
			SELECT d.offer_id,d.version,d.criterion_id,1+coalesce(max(x.attempt),0),$4,$5
			FROM delivery_criteria d LEFT JOIN delivery_attempts x USING(offer_id,version,criterion_id)
			WHERE d.offer_id=$1 AND d.version=$2 AND d.criterion_id=$3
			GROUP BY d.offer_id,d.version,d.criterion_id ON CONFLICT DO NOTHING`,id,a.Version,c.ID,c.Evidence,user)
	case "check":
		if !business || !agreed || !httpapi.UUID(c.ID) {
			return denied
		}
		if c.Verdict!="Принято" && ((c.Verdict!="Доработать" && c.Verdict!="Частично") || strings.TrimSpace(c.Reason)=="") {
			return invalid
		}
		err = exec(`UPDATE delivery_attempts SET verdict=$4,reason=$5,checked_by=$6,checked=now()
			WHERE offer_id=$1 AND version=$2 AND criterion_id=$3 AND verdict IS NULL`,id,a.Version,c.ID,c.Verdict,c.Reason,user)

	default:
		if !agreed {
			return denied
		}
		payload,e:=json.Marshal(c)
		if e!=nil {
			return e
		}
		switch c.Action {
		case "close":
			module,ok:=any(s).(interface{ qualityCommand(context.Context,*sql.Tx,string,string,string,[]byte) error })
			if !ok {
				return httpapi.Problem(503,"unavailable","quality is not installed")
			}
			err=module.qualityCommand(ctx,tx,id,user,side,payload)
		case "propose","accept","reject":
			module,ok:=any(s).(interface{ changeCommand(context.Context,*sql.Tx,string,string,string,[]byte) error })
			if !ok {
				return httpapi.Problem(503,"unavailable","change is not installed")
			}
			err=module.changeCommand(ctx,tx,id,user,side,payload)
		case "review","reply","report":
			module,ok:=any(s).(interface{ feedbackCommand(context.Context,*sql.Tx,string,string,string,[]byte) error })
			if !ok {
				return httpapi.Problem(503,"unavailable","feedback is not installed")
			}
			err=module.feedbackCommand(ctx,tx,id,user,side,payload)
		default:
			return invalid
		}
		if err!=nil {
			return err
		}
		if err=exec(`UPDATE delivery_projects SET revision=revision+1 WHERE offer_id=$1`,id); err!=nil {
			return err
		}
		return tx.Commit()
	}
	if err != nil {
		return err
	}
	raw,err=json.Marshal(a)
	if err!=nil {
		return err
	}
	if err=exec(`UPDATE delivery_projects SET revision=revision+1,state=$2,scope_version=$3 WHERE offer_id=$1`,id,string(raw),version); err!=nil {
		return err
	}
	return tx.Commit()
}

// Reject demo actors even when the outer server is in demo mode.
func deliveryAccount(r *http.Request, tx *sql.Tx) (string,error) {
	unauthorized:=httpapi.Problem(401,"session_required","Sign in again")
	c,err:=r.Cookie("__Host-qadam")
	if err!=nil || len(c.Value)!=43 {
		return "",unauthorized
	}
	if r.Method!="GET" {
		key:=sha256.Sum256([]byte("csrf:"+c.Value))
		if subtle.ConstantTimeCompare([]byte(base64.RawURLEncoding.EncodeToString(key[:])),[]byte(r.Header.Get("X-CSRF-Token")))!=1 {
			return "",httpapi.Problem(403,"csrf","Refresh session")
		}
	}
	hash:=sha256.Sum256([]byte(c.Value))
	var user string
	err=tx.QueryRowContext(r.Context(),`SELECT a.id FROM qadam_accounts a JOIN qadam_sessions s ON a.id=s.account_id
		WHERE token_hash=$1 AND NOT a.disabled AND s.revoked_at IS NULL AND expires_at>now() FOR SHARE OF a,s`,hash[:]).Scan(&user)
	if err==sql.ErrNoRows {
		return "",unauthorized
	}
	return user,err
}
