package offers

import (
	"context"
	"database/sql"
	"encoding/json"
	"vibe-moggers/backend/internal/httpapi"
	"strings"
)
func (s *Store) changeCommand(ctx context.Context,tx *sql.Tx,id,user,side string,payload []byte) error {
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
	case "propose":
		if (c.Field!="scope" && c.Field!="deadline") || strings.TrimSpace(c.After)=="" ||
			strings.TrimSpace(c.Impact)=="" || strings.TrimSpace(c.Reason)=="" {
			return invalid
		}
		before := a.Scope
		if c.Field=="deadline" {
			before = a.Deadline
		}
		if before==c.After {
			return invalid
		}
		err = exec(`INSERT INTO change_requests(offer_id,base_version,field,before_value,after_value,reason,impact,author,author_side)
			VALUES($1,$2,$3,$4,$5,$6,$7,$8,$9)`,id,version,c.Field,before,c.After,c.Reason,c.Impact,user,side)
		a.Pending++
	case "accept","reject":
		if strings.TrimSpace(c.Reply)=="" {
			return invalid
		}
		var field, after, decision string
		err = tx.QueryRowContext(ctx,`UPDATE change_requests SET decided_by=$3,reply=$4,decided_at=now(),
			decision=CASE WHEN base_version<>$5 THEN 'conflict' WHEN $6 THEN 'accepted' ELSE 'rejected' END
			WHERE offer_id=$1 AND id=$2 AND author<>$3 AND author_side<>$7 AND decision IS NULL
			RETURNING field,after_value,decision`,id,c.RequestID,user,c.Reply,version,c.Action=="accept",side).Scan(&field,&after,&decision)
		if err == sql.ErrNoRows {
			return denied
		}
		a.Pending--
		if decision=="accepted" {
			version++
			if field=="scope" {
				a.Scope=after
			} else {
				a.Deadline=after
			}
		}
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
