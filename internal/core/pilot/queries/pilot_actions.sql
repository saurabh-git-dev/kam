-- name: AddAction :exec
-- An action that needs earlier ones waits for them. A card lasts by its kind, as the team set it.
INSERT INTO pilot_actions(id,session_id,request_id,call_id,position,project_id,item_id,kind,input,needs,needs_approval,reason,status,expires_at)
SELECT sqlc.arg(id)::uuid,sqlc.arg(session_id)::uuid,sqlc.narg(request_id)::bigint,sqlc.arg(call_id)::text,sqlc.arg(position)::int,p.id,sqlc.narg(item_id)::uuid,sqlc.arg(kind)::text,sqlc.arg(input)::jsonb,
 sqlc.arg(needs)::uuid[],sqlc.arg(needs_approval)::boolean,sqlc.arg(reason)::text,CASE WHEN cardinality(sqlc.arg(needs)::uuid[])>0 THEN 'waiting' ELSE 'open' END,
 now()+make_interval(hours => CASE WHEN sqlc.arg(kind)::text='create_item' THEN coalesce(a.create_card_hours,6) ELSE coalesce(a.card_hours,24) END)
FROM projects p LEFT JOIN pilot_settings a ON true WHERE p.key=sqlc.arg(key)::text;

-- name: Actions :many
-- Only called for a session that its owner may open.
-- Work that moved to another project since is shown with its key there.
SELECT s.id,s.call_id,s.request_id,s.kind,s.input,s.needs,s.needs_approval,s.reason,s.failure,coalesce(wp.key,p.key,'')::text AS project_key,coalesce(wp.name,p.name,'')::text AS project_name,coalesce(w.number,0)::bigint AS number,coalesce(w.title,'')::text AS title,
 (CASE WHEN s.status IN ('open','waiting') AND s.expires_at<now() THEN 'expired' ELSE s.status END)::text AS status
FROM pilot_actions s LEFT JOIN projects p ON p.id=s.project_id LEFT JOIN work_items w ON w.id=s.item_id LEFT JOIN projects wp ON wp.id=w.project_id
WHERE s.session_id=sqlc.arg(session_id)::uuid ORDER BY s.created_at,s.call_id,s.position;

-- name: LockAction :one
-- The lock makes a second click wait, and then find it already done. fresh says whether the card is younger than the
-- time after which a button checks again what it changes.
SELECT s.id,s.item_id,s.kind,s.input,s.activity,s.needs,s.needs_approval,s.failure,coalesce(p.key,'')::text AS project_key,
 (CASE WHEN coalesce(a.mode,'propose') IN ('off','read') THEN coalesce(a.mode,'propose') ELSE (ARRAY['read','propose','act'])[least(array_position(ARRAY['read','propose','act'],coalesce(a.mode,'propose')),
  array_position(ARRAY['read','propose','act'],coalesce((SELECT t.highest_mode FROM pilot_settings t),'act')))] END)::text AS mode,
 (s.created_at>now()-make_interval(mins => coalesce((SELECT t.card_refresh_minutes FROM pilot_settings t),15)))::boolean AS fresh,
 (CASE WHEN s.status IN ('open','waiting') AND s.expires_at<now() THEN 'expired' ELSE s.status END)::text AS status
FROM pilot_actions s LEFT JOIN projects p ON p.id=s.project_id LEFT JOIN pilot_project_settings a ON a.project_id=p.id
WHERE s.id=sqlc.arg(id)::uuid AND s.session_id=sqlc.arg(session_id)::uuid FOR UPDATE OF s;

-- name: SaveAction :exec
UPDATE pilot_actions SET status=sqlc.arg(status)::text,input=sqlc.arg(input)::jsonb,item_id=sqlc.narg(item_id)::uuid,activity=sqlc.arg(activity)::bigint[],
 result=sqlc.narg(result)::jsonb,failure=sqlc.arg(failure)::text WHERE id=sqlc.arg(id)::uuid;

-- name: RenewAction :exec
-- Show current values: the card is checked again from now on.
UPDATE pilot_actions SET input=sqlc.arg(input)::jsonb,created_at=now() WHERE id=sqlc.arg(id)::uuid;

-- name: RequestActions :many
-- The plan of one answer, in its order. Work that moved since is named with its key there.
SELECT s.id,s.kind,s.input,s.needs_approval,s.reason,s.failure,coalesce(wp.key,p.key,'')::text AS project_key,coalesce(w.number,0)::bigint AS number,
 coalesce(wp.name,p.name,'')::text AS project_name,coalesce(w.title,'')::text AS title,
 (CASE WHEN s.status IN ('open','waiting') AND s.expires_at<now() THEN 'expired' ELSE s.status END)::text AS status
FROM pilot_actions s LEFT JOIN projects p ON p.id=s.project_id LEFT JOIN work_items w ON w.id=s.item_id LEFT JOIN projects wp ON wp.id=w.project_id
WHERE s.request_id=sqlc.arg(request_id)::bigint ORDER BY s.created_at,s.call_id,s.position;

-- name: ActionRequest :one
-- The request whose plan an action of the person's session belongs to.
SELECT s.request_id FROM pilot_actions s JOIN pilot_sessions c ON c.id=s.session_id
WHERE s.id=sqlc.arg(id)::uuid AND s.session_id=sqlc.arg(session_id)::uuid AND c.person_id=sqlc.arg(actor)::uuid AND s.request_id IS NOT NULL;

-- name: Needed :many
-- What the earlier actions of a plan became, for the one that waits for them.
SELECT id,kind,status,input,result FROM pilot_actions WHERE id=ANY(sqlc.arg(ids)::uuid[]) ORDER BY created_at,call_id,position;

-- name: NextActions :many
-- The actions that waited for this one and need nothing else now, in the plan's order.
SELECT s.id,s.needs_approval FROM pilot_actions s
WHERE s.session_id=sqlc.arg(session_id)::uuid AND sqlc.arg(id)::uuid=ANY(s.needs) AND s.status='waiting'
 AND NOT EXISTS(SELECT 1 FROM pilot_actions n WHERE n.id=ANY(s.needs) AND n.status<>'applied')
ORDER BY s.created_at,s.call_id,s.position FOR UPDATE OF s;

-- name: OpenAction :exec
UPDATE pilot_actions SET status='open' WHERE id=sqlc.arg(id)::uuid;

-- name: CancelAfter :exec
-- Whatever needs an action that will not happen is cancelled, step by step down the plan.
WITH RECURSIVE gone AS (
 SELECT sqlc.arg(id)::uuid AS id
 UNION
 SELECT s.id FROM pilot_actions s JOIN gone g ON g.id=ANY(s.needs) WHERE s.session_id=sqlc.arg(session_id)::uuid
)
UPDATE pilot_actions s SET status='cancelled' FROM gone g WHERE s.id=g.id AND s.id<>sqlc.arg(id)::uuid AND s.status IN ('open','waiting');

-- name: DismissOpenActions :exec
-- A new run of a reminder replaces what earlier runs proposed and nobody decided.
UPDATE pilot_actions SET status='dismissed' WHERE session_id=sqlc.arg(session_id)::uuid AND status IN ('open','waiting');
