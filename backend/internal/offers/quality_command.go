package offers

import (
	"context"
	"database/sql"
	"encoding/json"
	"vibe-moggers/backend/internal/httpapi"
)
func (s *Store) qualityCommand(ctx context.Context,tx *sql.Tx,id,user,side string,payload []byte) error {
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
	denied:=httpapi.Problem(403,"forbidden","Action unavailable")
	var a struct {
		Version, Pending int64
		Scope,Deadline string
		Marks map[string]float64
		Notes map[string]string
	}
	var version int64
	var raw []byte
	if err=tx.QueryRowContext(ctx,`SELECT state,scope_version FROM delivery_projects WHERE offer_id=$1`,id).Scan(&raw,&version); err!=nil {
		return err
	}
	if err=json.Unmarshal(raw,&a); err!=nil {
		return err
	}
	business:=side=="business"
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
	case "close":
		if !business {
			return denied
		}
		score, e := qualityResult(c.Marks,c.Notes)
		if e!=nil {
			return invalid
		}
		a.Marks,a.Notes=c.Marks,c.Notes
		err=exec(`UPDATE delivery_projects SET result=$3,closed_at=now() WHERE offer_id=$1
			AND EXISTS(SELECT 1 FROM delivery_rewards WHERE offer_id=$1 AND version=$2)
			AND NOT EXISTS(SELECT 1 FROM delivery_attempts WHERE offer_id=$1 AND verdict IS NULL)
			AND coalesce((state->>'Pending')::int,0)=0
			AND NOT EXISTS(SELECT 1 FROM delivery_criteria d LEFT JOIN delivery_rewards x USING(offer_id,version,criterion_id)
				WHERE d.offer_id=$1 AND d.version=$2 AND (definition->>'required')::boolean AND x.points IS NULL)`,id,a.Version,score)
	default:
		return invalid
	}
	if err!=nil {
		return err
	}
	raw,err=json.Marshal(a)
	if err!=nil {
		return err
	}
	return exec(`UPDATE delivery_projects SET state=state || $2::jsonb,scope_version=$3 WHERE offer_id=$1`,id,string(raw),version)
}
