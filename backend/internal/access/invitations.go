package access

import (
	"database/sql"
	"log/slog"
	"net/http"

	"vibe-moggers/backend/internal/httpapi"
)

// Invitations grant a single accepted project. They never grant the account
// an organization-wide actor binding or access to the owner's other drafts.
func invitations(db *sql.DB, logger *slog.Logger, w http.ResponseWriter, r *http.Request) {
	fail:=func(err error){ httpapi.Fail(w,logger,err) }
	denied:=httpapi.Problem(403,"invitation_denied","Invitation unavailable")
	var in struct { Action, OfferID, Target, Role string }
	if r.Method!="POST" {
		fail(denied)
		return
	}
	if err:=httpapi.Decode(w,r,&in); err!=nil {
		fail(err)
		return
	}
	if !httpapi.UUID(in.OfferID) {
		fail(denied)
		return
	}
	ctx:=r.Context()
	tx,err:=db.BeginTx(ctx,nil)
	if err!=nil {
		fail(err)
		return
	}
	defer tx.Rollback()
	user,_,err:=Current(r,tx)
	if err!=nil {
		fail(denied)
		return
	}
	if in.Action=="accept" {
		var role string
		err=tx.QueryRowContext(ctx,`UPDATE qadam_invitations i SET status='accepted'
			WHERE offer_id=$1 AND target=$2 AND status='pending' AND expires_at>now()
			AND EXISTS (SELECT 1 FROM offers o JOIN tasks t ON t.id=o.task_id
				JOIN qadam_actor_bindings b ON b.actor_id=t.owner_id
				WHERE o.id=i.offer_id AND o.status='accepted' AND b.role='business'
				AND b.account_id=i.invited_by AND b.revoked_at IS NULL)
			RETURNING project_role`,in.OfferID,user).Scan(&role)
		if err!=nil {
			fail(denied)
			return
		}
		var target string
		err=tx.QueryRowContext(ctx,`INSERT INTO delivery_members AS m(offer_id,account_id,side,project_role)
			VALUES($1,$2,'business',$3) ON CONFLICT(offer_id,account_id) DO UPDATE
			SET revoked_at=NULL,project_role=excluded.project_role
			WHERE m.project_role<>'participant' AND m.revoked_at IS NOT NULL RETURNING account_id`,
			in.OfferID,user,role).Scan(&target)
	} else {
		if !httpapi.UUID(in.Target) || in.Target==user {
			fail(denied)
			return
		}
		var owner string
		err=tx.QueryRowContext(ctx,`SELECT b.account_id FROM qadam_actor_bindings b
			JOIN tasks t ON t.owner_id=b.actor_id JOIN offers o ON o.task_id=t.id
			WHERE b.account_id=$1 AND b.revoked_at IS NULL AND b.role='business'
			AND o.id=$2 AND o.status='accepted' FOR SHARE OF b`,user,in.OfferID).Scan(&owner)
		if err!=nil {
			fail(denied)
			return
		}
		switch in.Action {
		case "invite":
			if in.Role!="manager" && in.Role!="teacher" {
				fail(denied)
				return
			}
			err=tx.QueryRowContext(ctx,`INSERT INTO qadam_invitations AS i(offer_id,target,invited_by,project_role,status)
				SELECT $1,id,$3,$4,'pending' FROM qadam_accounts WHERE id=$2 AND NOT disabled
				ON CONFLICT(offer_id,target) DO UPDATE SET status='pending',project_role=excluded.project_role,
				invited_by=excluded.invited_by,expires_at=now()+interval '7 days'
				WHERE i.status<>'accepted' RETURNING invited_by`,in.OfferID,in.Target,user,in.Role).Scan(&owner)
		case "revoke":
			err=tx.QueryRowContext(ctx,`UPDATE qadam_invitations SET status='revoked'
				WHERE offer_id=$1 AND target=$2 RETURNING invited_by`,in.OfferID,in.Target).Scan(&owner)
			if err==nil {
				_,err=tx.ExecContext(ctx,`UPDATE delivery_members SET revoked_at=now()
					WHERE offer_id=$1 AND account_id=$2 AND project_role<>'participant'`,in.OfferID,in.Target)
			}
		default:
			fail(denied)
			return
		}
	}
	if err==sql.ErrNoRows {
		fail(denied)
		return
	}
	if err==nil {
		err=tx.Commit()
	}
	if err!=nil {
		fail(err)
		return
	}
	httpapi.Data(w,200,map[string]string{"offerId":in.OfferID,"action":in.Action})
}
