package offers

import (
	"database/sql"
	"encoding/json"
	"net/http"

	"vibe-moggers/backend/internal/httpapi"
)

func (h *Handler) delivery(w http.ResponseWriter,r *http.Request) {
	w.Header().Set("Cache-Control","no-store")
	fail:=func(err error){ httpapi.Fail(w,h.logger,err) }
	id:=r.PathValue("offer_id")
	if !httpapi.UUID(id) {
		fail(httpapi.Problem(422,"invalid","Invalid project"))
		return
	}
	if r.Method=="POST" {
		var c DeliveryCommand
		if err:=httpapi.Decode(w,r,&c); err!=nil {
			fail(err)
			return
		}
		if err:=h.store.ApplyDelivery(r,id,c); err!=nil {
			fail(err)
			return
		}
	}
	ctx:=r.Context()
	tx,err:=h.store.db.BeginTx(ctx,nil)
	if err!=nil {
		fail(err)
		return
	}
	defer tx.Rollback()
	user,err:=deliveryAccount(r,tx)
	if err!=nil {
		fail(err)
		return
	}
	var data []byte
	err=tx.QueryRowContext(ctx,`SELECT jsonb_build_object(
		'proposalId',p.offer_id,'taskId',o.task_id,'side',m.side,'readOnly',m.project_role='teacher','revision',p.revision,
		'version',p.scope_version,'title',p.snapshot->>'title','readiness',p.snapshot->'total',
		'fields',p.snapshot->'fields','scope',p.state->>'Scope','deadline',p.state->>'Deadline',
		'criteriaVersion',coalesce((p.state->>'Version')::int,0),
		'agreed',coalesce((SELECT jsonb_agg(side) FROM delivery_approvals
			WHERE offer_id=p.offer_id AND version=(p.state->>'Version')::int),'[]'),
		'criteria',coalesce((SELECT jsonb_agg(d.definition || jsonb_build_object('history',coalesce(
			(SELECT jsonb_agg(jsonb_strip_nulls(jsonb_build_object('evidence',x.evidence,'sent',x.sent,
				'verdict',x.verdict,'reason',x.reason,'checked',x.checked)) ORDER BY x.attempt)
			 FROM delivery_attempts x WHERE x.offer_id=d.offer_id AND x.version=d.version
			 AND x.criterion_id=d.criterion_id),'[]')) ORDER BY d.position)
			FROM delivery_criteria d WHERE d.offer_id=p.offer_id AND d.version=(p.state->>'Version')::int),'[]'),
		'progress',coalesce((SELECT sum((d.definition->>'weight')::int)
			FROM delivery_criteria d JOIN delivery_attempts x USING(offer_id,version,criterion_id)
			WHERE d.offer_id=p.offer_id AND d.version=(p.state->>'Version')::int AND x.verdict='Принято'),0),
		'closed',coalesce((extract(epoch FROM p.closed_at)*1000)::bigint,0),
		'result',p.result,'marks',p.state->'Marks','notes',p.state->'Notes',
		'hasChanges',to_regclass('change_requests') IS NOT NULL,
		'hasReviews',to_regclass('delivery_reviews') IS NOT NULL,
		'hasQuality',to_regclass('delivery_rewards') IS NOT NULL,
		'changes',delivery_changes(p.offer_id),'reviews',delivery_feedback(p.offer_id,CASE WHEN m.project_role='teacher' THEN 'observer' ELSE m.side END))
		FROM delivery_projects p JOIN delivery_members m USING(offer_id)
		JOIN offers o ON o.id=p.offer_id WHERE p.offer_id=$1 AND o.status='accepted'
		AND m.account_id=$2 AND m.revoked_at IS NULL`,id,user).Scan(&data)
	if err==sql.ErrNoRows {
		fail(httpapi.Problem(403,"forbidden","Project unavailable"))
		return
	}
	if err!=nil {
		fail(err)
		return
	}
	if err=tx.Commit(); err!=nil {
		fail(err)
		return
	}
	httpapi.Data(w,200,json.RawMessage(data))
}
