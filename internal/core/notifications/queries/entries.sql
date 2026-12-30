-- name: EntryFacts :one
-- What deciding an inbox entry reads: the change, its item, and how the person stands to them now.
SELECT a.item_id,a.actor_id,a.field,coalesce(a.old_value,'')::text AS old_value,a.new_value,a.via,a.mentions,a.comment_id,
 w.project_id,w.priority,(w.created_by=p.id)::boolean AS created,p.machine,p.kind,coalesce(p.time_zone,'')::text AS time_zone,
 EXISTS(SELECT 1 FROM person_roles m WHERE m.person_id=p.id)::boolean AS member,
 EXISTS(SELECT 1 FROM seen_changes s WHERE s.person_id=p.id AND s.activity_id=a.id)::boolean AS seen,
 EXISTS(SELECT 1 FROM item_assignees x WHERE x.item_id=a.item_id AND x.person_id=p.id)::boolean AS assigned,
 ((EXISTS(SELECT 1 FROM item_assignees x WHERE x.item_id=a.item_id AND x.person_id=p.id)
   OR EXISTS(SELECT 1 FROM item_watchers k WHERE k.item_id=a.item_id AND k.person_id=p.id))
  AND coalesce((SELECT k.watching FROM item_watchers k WHERE k.item_id=a.item_id AND k.person_id=p.id),true))::boolean AS watching,
 EXISTS(SELECT 1 FROM item_comments reply JOIN item_comments x ON x.item_id=reply.item_id
  AND (x.id=reply.reply_to OR x.reply_to=reply.reply_to)
  WHERE reply.id=a.comment_id AND x.author_id=p.id AND x.deleted_at IS NULL)::boolean AS in_thread,
 coalesce((SELECT array_agg(n.provider) FROM notification_accounts n WHERE n.person_id=p.id),'{}')::text[] AS accounts,
 now()::timestamptz AS now
FROM item_activities a JOIN work_items w ON w.id=a.item_id JOIN people p ON p.id=sqlc.arg(person)::uuid
WHERE a.id=sqlc.arg(activity_id)::bigint;

-- name: InsertEntry :many
-- A note of a reaction replaces the earlier note of the change, unread and shown again; anything else is added once.
-- Returns whether the entry is new.
INSERT INTO inbox_entries(recipient_id,activity_id,first_activity_id,alerted,shown_at,read_at,reaction,reacted_by,reacted_at)
VALUES(sqlc.arg(recipient)::uuid,sqlc.arg(activity_id)::bigint,sqlc.narg(first_activity_id)::bigint,sqlc.arg(alerted)::boolean,
 sqlc.narg(shown_at)::timestamptz,sqlc.narg(read_at)::timestamptz,sqlc.narg(reaction)::text,sqlc.narg(reacted_by)::uuid,
 CASE WHEN sqlc.narg(reaction)::text IS NOT NULL THEN now() END)
ON CONFLICT(recipient_id,activity_id) DO UPDATE SET reaction=excluded.reaction,reacted_by=excluded.reacted_by,
 reacted_at=excluded.reacted_at,read_at=NULL,shown_at=excluded.shown_at
 WHERE excluded.reaction IS NOT NULL
RETURNING (xmax=0)::boolean AS added;

-- name: PendingDeliveries :many
-- What waits to go out to the person and was not tried yet, in one channel or, without provider, in all of them.
SELECT d.provider,d.activity_id,d.schedule,d.minutes,d.day,d.at,d.due_at,d.batch_started,a.item_id,w.priority
FROM notification_deliveries d JOIN item_activities a ON a.id=d.activity_id JOIN work_items w ON w.id=a.item_id
WHERE d.person_id=sqlc.arg(person)::uuid AND d.attempts=0
 AND (sqlc.narg(provider)::text IS NULL OR d.provider=sqlc.narg(provider)::text)
ORDER BY d.activity_id;

-- name: AddDelivery :exec
INSERT INTO notification_deliveries(person_id,provider,activity_id,due_at,batch_started,minutes,schedule,day,at)
VALUES(sqlc.arg(person)::uuid,sqlc.arg(provider)::text,sqlc.arg(activity_id)::bigint,sqlc.arg(due_at)::timestamptz,
 sqlc.arg(batch_started)::timestamptz,sqlc.narg(minutes)::int,sqlc.arg(schedule)::text,sqlc.narg(day)::smallint,sqlc.narg(at)::time);

-- name: MoveDelivery :exec
UPDATE notification_deliveries SET due_at=sqlc.arg(due_at)::timestamptz
WHERE person_id=sqlc.arg(person)::uuid AND provider=sqlc.arg(provider)::text AND activity_id=sqlc.arg(activity_id)::bigint;

-- name: DropDelivery :exec
DELETE FROM notification_deliveries
WHERE person_id=sqlc.arg(person)::uuid AND provider=sqlc.arg(provider)::text AND activity_id=sqlc.arg(activity_id)::bigint;

-- name: QuietOf :many
SELECT enabled,days,start_time,end_time,urgent_through,snoozed_until FROM quiet_hours WHERE person_id=sqlc.arg(person)::uuid;

-- name: PersonZone :one
SELECT coalesce((SELECT time_zone FROM people WHERE id=sqlc.arg(person)::uuid),'')::text;
