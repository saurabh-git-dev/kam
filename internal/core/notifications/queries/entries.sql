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
-- Each change is added once: a second time returns nothing.
INSERT INTO inbox_entries(recipient_id,item_activity_id,at,read_at)
VALUES(sqlc.arg(recipient)::uuid,sqlc.arg(activity_id)::bigint,sqlc.narg(at)::timestamptz,sqlc.narg(read_at)::timestamptz)
ON CONFLICT(recipient_id,item_activity_id) DO NOTHING RETURNING id;

-- name: TakeBackUnread :exec
WITH queued AS (
 DELETE FROM item_change_queue WHERE activity_id=sqlc.arg(activity_id)::bigint
), waiting AS (
 DELETE FROM notification_queue WHERE item_activity_id=sqlc.arg(activity_id)::bigint
), due AS (
 DELETE FROM notification_deliveries n USING inbox_entries e WHERE e.id=n.entry_id AND e.item_activity_id=sqlc.arg(activity_id)::bigint
)
DELETE FROM inbox_entries WHERE item_activity_id=sqlc.arg(activity_id)::bigint AND read_at IS NULL;

-- name: PendingDeliveries :many
-- The item changes waiting to go out to the person and not tried yet, in one channel or, without provider, in all of
-- them. Only item changes: rules, bundles and quiet hours are theirs, and never hold a note such as a reminder.
SELECT d.provider,d.entry_id,a.id AS activity_id,d.schedule,d.minutes,d.day,d.at,d.due_at,d.batch_started,a.item_id,w.priority
FROM notification_deliveries d JOIN inbox_entries e ON e.id=d.entry_id JOIN item_activities a ON a.id=e.item_activity_id
JOIN work_items w ON w.id=a.item_id
WHERE d.person_id=sqlc.arg(person)::uuid AND d.attempts=0
 AND (sqlc.narg(provider)::text IS NULL OR d.provider=sqlc.narg(provider)::text)
ORDER BY a.id;

-- name: AddDelivery :exec
INSERT INTO notification_deliveries(person_id,provider,entry_id,due_at,batch_started,minutes,schedule,day,at)
VALUES(sqlc.arg(person)::uuid,sqlc.arg(provider)::text,sqlc.arg(entry)::bigint,sqlc.arg(due_at)::timestamptz,
 sqlc.arg(batch_started)::timestamptz,sqlc.narg(minutes)::int,sqlc.arg(schedule)::text,sqlc.narg(day)::smallint,sqlc.narg(at)::time);

-- name: MoveDelivery :exec
UPDATE notification_deliveries SET due_at=sqlc.arg(due_at)::timestamptz
WHERE entry_id=sqlc.arg(entry)::bigint AND provider=sqlc.arg(provider)::text;

-- name: DropDelivery :exec
DELETE FROM notification_deliveries WHERE entry_id=sqlc.arg(entry)::bigint AND provider=sqlc.arg(provider)::text;

-- name: QuietOf :many
SELECT enabled,days,start_time,end_time,urgent_through,snoozed_until FROM quiet_hours WHERE person_id=sqlc.arg(person)::uuid;

-- name: PersonZone :one
SELECT coalesce((SELECT time_zone FROM people WHERE id=sqlc.arg(person)::uuid),'')::text;
