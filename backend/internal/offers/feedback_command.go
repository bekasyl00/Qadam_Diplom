package offers

import (
	"context"
	"database/sql"
	"encoding/json"
	"vibe-moggers/backend/internal/httpapi"
	"strings"
)
func (s *Store) feedbackCommand(ctx context.Context,tx *sql.Tx,id,user,side string,payload []byte) error {
	var c struct {
		Action, Field, After, Impact, Reason, Reply, Comment string
		RequestID int64
		Rating int
		Marks map[string]float64
		Notes map[string]string
	}
	if err:=json.Unmarshal(payload,&c); err!=nil {
		return err
	}
	invalid:=httpapi.Problem(422,"invalid","Check fields")
	stale:=httpapi.Problem(409,"stale","Reload project")
	var err error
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
	switch c.Action {
	case "review":
		if c.Rating<1 || c.Rating>5 || strings.TrimSpace(c.Comment)=="" {
			return invalid
		}
		err=exec(`INSERT INTO delivery_reviews(offer_id,author,side,rating,comment)
			SELECT offer_id,$2,$3,$4,$5 FROM delivery_projects WHERE offer_id=$1 AND now()<closed_at+interval '168 hours'
			ON CONFLICT DO NOTHING`,id,user,side,c.Rating,c.Comment)
	case "reply","report":
		if c.Action=="reply" && strings.TrimSpace(c.Reply)=="" {
			return invalid
		}
		err=exec(`UPDATE delivery_reviews r SET reply=CASE WHEN $3 THEN $4 ELSE r.reply END,
			moderation=CASE WHEN $3 THEN r.moderation ELSE 'reported' END
			WHERE r.offer_id=$1 AND r.side<>$2 AND (NOT $3 OR r.reply IS NULL)
			AND EXISTS(SELECT 1 FROM released_delivery_reviews v WHERE v.offer_id=r.offer_id AND v.side=r.side)`,id,side,c.Action=="reply",c.Reply)
	default:
		return invalid
	}
	return err
}
