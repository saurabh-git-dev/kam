-- name: Webhooks :many
-- Projects are only named to the person who chose them.
SELECT h.id,h.name,h.url,h.events,h.texts,h.enabled,h.all_projects,h.stopped,h.failing_since,h.created_at,
 (h.owner_id=sqlc.arg(actor)::uuid)::boolean AS mine,p.name AS owner_name,(p.active AND p.deleted_at IS NULL)::boolean AS owner_active,
 ARRAY(SELECT x.key FROM webhook_projects w JOIN projects x ON x.id=w.project_id WHERE w.webhook_id=h.id AND h.owner_id=sqlc.arg(actor)::uuid
  AND project_can(x.id,sqlc.arg(actor)::uuid,'project.read',false) ORDER BY x.key)::text[] AS project_keys
FROM webhooks h JOIN people p ON p.id=h.owner_id ORDER BY lower(h.name),h.id;

-- name: AddWebhook :exec
INSERT INTO webhooks(id,owner_id,name,url,sealed_secret,events,texts,all_projects)
VALUES(sqlc.arg(id)::uuid,sqlc.arg(owner)::uuid,sqlc.arg(name)::text,sqlc.arg(url)::text,sqlc.arg(sealed_secret)::bytea,
 sqlc.arg(events)::text[],sqlc.arg(texts)::boolean,sqlc.arg(all_projects)::boolean);

-- name: ChangeWebhook :execrows
-- Only its owner. Someone else could otherwise read projects that they cannot open.
UPDATE webhooks SET name=sqlc.arg(name)::text,events=sqlc.arg(events)::text[],texts=sqlc.arg(texts)::boolean,all_projects=sqlc.arg(all_projects)::boolean,
 enabled=sqlc.arg(enabled)::boolean,stopped=CASE WHEN sqlc.arg(enabled)::boolean THEN '' ELSE stopped END,
 failing_since=CASE WHEN sqlc.arg(enabled)::boolean AND NOT enabled THEN NULL ELSE failing_since END
WHERE id=sqlc.arg(id)::uuid AND owner_id=sqlc.arg(owner)::uuid;

-- name: ClearWebhookProjects :exec
DELETE FROM webhook_projects WHERE webhook_id=sqlc.arg(id)::uuid;

-- name: AddWebhookProjects :execrows
INSERT INTO webhook_projects(webhook_id,project_id)
SELECT h.id,p.id FROM webhooks h JOIN projects p ON p.key=ANY(sqlc.arg(keys)::text[])
WHERE h.id=sqlc.arg(id)::uuid AND project_can(p.id,h.owner_id,'project.read',false);

-- name: SetWebhookSecret :one
UPDATE webhooks SET sealed_secret=sqlc.arg(sealed_secret)::bytea WHERE id=sqlc.arg(id)::uuid AND owner_id=sqlc.arg(owner)::uuid RETURNING name;

-- name: StopWebhook :one
WITH stopped AS (UPDATE webhooks SET enabled=false WHERE id=sqlc.arg(id)::uuid RETURNING id,name
), waiting AS (UPDATE webhook_deliveries d SET due_at=NULL,problem='off' FROM stopped s WHERE d.webhook_id=s.id AND d.due_at IS NOT NULL)
SELECT name FROM stopped;

-- name: RemoveWebhook :one
DELETE FROM webhooks WHERE id=sqlc.arg(id)::uuid RETURNING name;

-- name: WebhookDeliveries :many
SELECT d.id,d.event,d.created_at,d.due_at,d.attempts,d.status,d.problem,d.sent_at,coalesce(p.key||'-'||w.number,'')::text AS item
FROM webhook_deliveries d JOIN webhooks h ON h.id=d.webhook_id LEFT JOIN item_activities a ON a.id=d.activity_id LEFT JOIN work_items w ON w.id=a.item_id LEFT JOIN projects p ON p.id=w.project_id
WHERE h.id=sqlc.arg(id)::uuid AND h.owner_id=sqlc.arg(owner)::uuid AND (p.id IS NULL OR project_can(p.id,h.owner_id,'project.read',false))
 AND (sqlc.narg(created_before)::timestamptz IS NULL OR d.created_at<sqlc.narg(created_before)::timestamptz
  OR d.created_at=sqlc.narg(created_before)::timestamptz AND d.id>sqlc.narg(after_id)::uuid)
ORDER BY d.created_at DESC,d.id LIMIT 20;

-- name: TestWebhook :execrows
INSERT INTO webhook_deliveries(webhook_id,event) SELECT h.id,'test' FROM webhooks h
WHERE h.id=sqlc.arg(id)::uuid AND h.owner_id=sqlc.arg(owner)::uuid;

-- name: RepeatWebhookDelivery :execrows
UPDATE webhook_deliveries d SET due_at=now(),attempts=0,problem='',sent_at=NULL,status=0 FROM webhooks h
WHERE d.id=sqlc.arg(delivery)::uuid AND d.due_at IS NULL AND h.id=d.webhook_id AND h.id=sqlc.arg(id)::uuid AND h.owner_id=sqlc.arg(owner)::uuid;

-- name: LeaseWebhookDeliveries :many
-- A copy of kam that stops in the middle does not lose a message: it is due again later.
WITH next AS (
 SELECT d.id FROM webhook_deliveries d WHERE d.due_at<=now() ORDER BY d.due_at LIMIT 20 FOR UPDATE SKIP LOCKED
)
UPDATE webhook_deliveries d SET attempts=d.attempts+1,due_at=now()+(ARRAY['1 minute','5 minutes','30 minutes','2 hours','6 hours','1 minute'])[least(d.attempts+1,6)]::interval
FROM next WHERE d.id=next.id RETURNING d.id,d.attempts;

-- name: WebhookMessage :one
-- The access of its owner is checked again, because the message can be hours old.
SELECT d.event,d.created_at,h.id AS webhook_id,h.url,h.sealed_secret,h.texts,a.created_at AS at,coalesce(a.field,'')::text AS field,coalesce(a.via,'')::text AS via,coalesce(a.id,0)::bigint AS activity_id,
 coalesce(u.id::text,'')::text AS actor_id,coalesce(u.name,'')::text AS actor_name,coalesce(u.machine,false)::boolean AS actor_machine,
 coalesce(p.key,'')::text AS project_key,coalesce(p.name,'')::text AS project_name,
 coalesce(w.number,0)::bigint AS number,coalesce(w.title,'')::text AS title,coalesce(w.priority,'')::text AS priority,w.start_date,w.due_date,(w.archived_at IS NOT NULL)::boolean AS archived,
 coalesce(s.name,'')::text AS state,coalesce(s.state_group,'')::text AS state_group,
 ARRAY(SELECT x.name FROM item_assignees i JOIN people x ON x.id=i.person_id WHERE i.item_id=w.id ORDER BY x.name)::text[] AS assignees,
 ARRAY(SELECT l.name FROM item_labels i JOIN labels l ON l.id=i.label_id WHERE i.item_id=w.id ORDER BY l.name)::text[] AS labels,
 (CASE WHEN a.field='comment' AND h.texts THEN plain_mentions(coalesce((SELECT c.body FROM item_comments c WHERE c.id=a.comment_id AND c.deleted_at IS NULL),'')) ELSE '' END)::text AS comment,
 coalesce(change_text(a.field,a.old_value),'')::text AS changed_from,coalesce(change_text(a.field,a.new_value),'')::text AS changed_to
FROM webhook_deliveries d JOIN webhooks h ON h.id=d.webhook_id
LEFT JOIN item_activities a ON a.id=d.activity_id LEFT JOIN people u ON u.id=a.actor_id
LEFT JOIN work_items w ON w.id=a.item_id LEFT JOIN projects p ON p.id=w.project_id LEFT JOIN project_states s ON s.id=w.state_id
WHERE d.id=sqlc.arg(id)::uuid AND (d.activity_id IS NULL OR h.enabled AND webhook_reads(h,p.id));

-- name: DropWebhookDelivery :exec
DELETE FROM webhook_deliveries WHERE id=sqlc.arg(id)::uuid;

-- name: FinishWebhookDelivery :exec
WITH done AS (
 UPDATE webhook_deliveries d SET status=sqlc.arg(status)::integer,problem=sqlc.arg(problem)::text,sent_at=CASE WHEN sqlc.arg(ok)::boolean THEN now() END,
  due_at=CASE WHEN sqlc.arg(ok)::boolean OR sqlc.arg(last)::boolean THEN NULL ELSE d.due_at END WHERE d.id=sqlc.arg(id)::uuid RETURNING d.webhook_id,d.event
)
UPDATE webhooks h SET failing_since=CASE WHEN sqlc.arg(ok)::boolean THEN NULL ELSE coalesce(h.failing_since,now()) END,
 enabled=h.enabled AND NOT sqlc.arg(gone)::boolean AND (sqlc.arg(ok)::boolean OR NOT sqlc.arg(last)::boolean OR coalesce(h.failing_since,now())>now()-interval '3 days'),
 stopped=CASE WHEN sqlc.arg(gone)::boolean THEN 'gone'
  WHEN NOT sqlc.arg(ok)::boolean AND sqlc.arg(last)::boolean AND h.failing_since<=now()-interval '3 days' THEN 'failing' ELSE h.stopped END
FROM done WHERE h.id=done.webhook_id AND done.event<>'test';

-- name: DeleteOldWebhookDeliveries :exec
DELETE FROM webhook_deliveries WHERE due_at IS NULL AND created_at<now()-interval '7 days';

-- name: SealedWebhookSecrets :many
SELECT id,name,sealed_secret FROM webhooks ORDER BY name;

-- name: QueueWebhooks :exec
-- A delivery of the change to each enabled webhook that takes its event and whose owner may open its project; an item
-- moved away also goes to those who could open the project it left.
INSERT INTO webhook_deliveries(webhook_id,activity_id,event)
SELECT h.id,a.id,sqlc.arg(event)::text FROM webhooks h
JOIN item_activities a ON a.id=sqlc.arg(activity_id)::bigint JOIN work_items w ON w.id=a.item_id
WHERE h.enabled AND sqlc.arg(event)::text=ANY(h.events) AND (webhook_reads(h,w.project_id) OR a.field='moved' AND EXISTS(
 SELECT 1 FROM item_former_keys f JOIN projects p ON p.id=f.project_id
 WHERE f.item_id=a.item_id AND p.key||'-'||f.number::text=a.old_value AND webhook_reads(h,f.project_id)));
