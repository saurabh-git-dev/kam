-- The notification job: who hears of each queued change, and the inbox filled from what waits.

-- name: ClaimQueued :many
-- The oldest queued change of each item, so that one item's changes are told of in order also with several kam
-- processes: a later one waits while an earlier one is claimed elsewhere.
SELECT q.id,q.recipients,a.id AS activity_id,a.item_id,a.actor,a.field,coalesce(a.old_value,'')::text AS old_value,
 a.new_value,a.via,a.mentions,a.comment_id
FROM notification_queue q JOIN item_activities a ON a.id=q.activity_id
WHERE NOT EXISTS(SELECT 1 FROM notification_queue o JOIN item_activities b ON b.id=o.activity_id
 WHERE b.item_id=a.item_id AND o.id<q.id)
ORDER BY q.id LIMIT sqlc.arg(max)::int FOR UPDATE OF q SKIP LOCKED;

-- name: QueueFor :exec
-- Queues a change for only these people, such as an assignee reminded that work is due.
INSERT INTO notification_queue(activity_id,recipients) VALUES(sqlc.arg(activity_id)::bigint,sqlc.arg(recipients)::uuid[]);

-- name: Unqueue :exec
DELETE FROM notification_queue WHERE id=sqlc.arg(id)::bigint;

-- name: Now :one
SELECT now()::timestamptz;

-- name: GroupExists :one
-- Whether the module or cycle that a change took the item out of still exists.
SELECT (EXISTS(SELECT 1 FROM modules m WHERE sqlc.arg(field)::text='module' AND m.id::text=sqlc.arg(id)::text)
 OR EXISTS(SELECT 1 FROM cycles c WHERE sqlc.arg(field)::text='cycle' AND c.id::text=sqlc.arg(id)::text))::boolean AS exists;

-- name: ChangedItem :one
SELECT project_id,priority,created_by FROM work_items WHERE id=sqlc.arg(id)::uuid;

-- name: WaitingOnItem :many
-- What waits to enter an inbox for earlier changes of the same field of the item, with the change its run started at.
SELECT w.recipient,w.started_at,a.id,a.field,coalesce(a.old_value,'')::text AS old_value,a.new_value,a.mentions,
 f.id AS first_id,coalesce(f.old_value,'')::text AS first_old
FROM inbox_queue w JOIN item_activities a ON a.id=w.activity_id
JOIN item_activities f ON f.id=coalesce(w.first_activity_id,w.activity_id)
WHERE a.item_id=sqlc.arg(item_id)::uuid AND a.field=sqlc.arg(field)::text AND a.id<sqlc.arg(before)::bigint
ORDER BY a.id;

-- name: UnreadOnItem :many
-- Unread inbox entries for earlier changes of the same field of the item, with the change their run started at.
SELECT e.recipient,e.alerted,a.id,a.field,coalesce(a.old_value,'')::text AS old_value,a.new_value,a.mentions,
 f.id AS first_id,coalesce(f.old_value,'')::text AS first_old
FROM inbox_entries e JOIN item_activities a ON a.id=e.activity_id
JOIN item_activities f ON f.id=coalesce(e.first_activity_id,e.activity_id)
WHERE e.read_at IS NULL AND a.item_id=sqlc.arg(item_id)::uuid AND a.field=sqlc.arg(field)::text
 AND a.id<sqlc.arg(before)::bigint AND (sqlc.narg(recipient)::uuid IS NULL OR e.recipient=sqlc.narg(recipient)::uuid)
ORDER BY a.id DESC;

-- name: DropWaiting :exec
DELETE FROM inbox_queue WHERE recipient=sqlc.arg(recipient)::uuid AND activity_id=sqlc.arg(activity_id)::bigint;

-- name: DropEntry :exec
DELETE FROM inbox_entries WHERE recipient=sqlc.arg(recipient)::uuid AND activity_id=sqlc.arg(activity_id)::bigint;

-- name: Followers :many
-- The assignees and watchers of the item, and whether each watches it, as item_followers says.
SELECT x.person_id::uuid AS person_id,coalesce(k.watching,true)::boolean AS watching,(k.person_id IS NOT NULL)::boolean AS watcher,
 EXISTS(SELECT 1 FROM item_assignees a WHERE a.item_id=sqlc.arg(item_id)::uuid AND a.person_id=x.person_id)::boolean AS assigned FROM (
 SELECT a.person_id FROM item_assignees a WHERE a.item_id=sqlc.arg(item_id)::uuid
 UNION SELECT o.person_id FROM item_watchers o WHERE o.item_id=sqlc.arg(item_id)::uuid
) x LEFT JOIN item_watchers k ON k.item_id=sqlc.arg(item_id)::uuid AND k.person_id=x.person_id;

-- name: LaterAssignments :many
-- The changes of the item's assignees after a change, newest first, to know who was assigned at the change.
SELECT coalesce(old_value,'')::text AS old_value,new_value FROM item_activities
WHERE item_id=sqlc.arg(item_id)::uuid AND id>sqlc.arg(after)::bigint AND field IN ('assignee','also assigned')
ORDER BY id DESC;

-- name: ThreadAuthors :many
-- Who wrote in the thread a comment answers, other than its author, while they may read the item.
SELECT DISTINCT x.author FROM item_comments reply
JOIN item_comments x ON x.item_id=reply.item_id AND (x.id=reply.reply_to OR x.reply_to=reply.reply_to)
JOIN people who ON who.id=x.author AND who.active AND who.kind='person' AND NOT who.machine
JOIN work_items w ON w.id=x.item_id
WHERE reply.id=sqlc.arg(comment_id)::bigint AND x.deleted_at IS NULL AND x.author<>sqlc.arg(actor)::uuid
 AND project_can(w.project_id,x.author,'project.read');

-- name: PersonTies :one
-- Whether the change is a comment in a thread where the person wrote, and the time zone and channel accounts the rules read.
SELECT EXISTS(SELECT 1 FROM item_comments reply JOIN item_comments x ON x.item_id=reply.item_id
  AND (x.id=reply.reply_to OR x.reply_to=reply.reply_to)
  WHERE reply.id=sqlc.narg(comment_id)::bigint AND x.author=sqlc.arg(person)::uuid AND x.deleted_at IS NULL) AS in_thread,
 coalesce((SELECT p.time_zone FROM people p WHERE p.id=sqlc.arg(person)::uuid),'')::text AS time_zone,
 coalesce((SELECT array_agg(n.provider) FROM notification_accounts n WHERE n.person_id=sqlc.arg(person)::uuid),'{}')::text[] AS accounts;

-- name: Channels :many
SELECT provider,enabled,hidden,keeps,needs_account,least_minutes,gather_seconds,bundle,digests FROM notification_providers;

-- name: PersonRules :many
-- The rules of each channel's place for the person: their own, else everyone's.
SELECT pl.provider,r.position,r.enabled,r.schedule,r.minutes,r.day,r.at,r.events,r.priorities,r.relations,r.scope,r.projects
FROM (SELECT DISTINCT ON (provider) id,provider FROM notification_places
 WHERE person_id=sqlc.arg(person)::uuid OR person_id IS NULL ORDER BY provider,person_id NULLS LAST) pl
JOIN notification_rules r ON r.place_id=pl.id
ORDER BY pl.provider,r.position;

-- name: EarliestWaiting :one
SELECT min(w.started_at)::timestamptz FROM inbox_queue w JOIN item_activities a ON a.id=w.activity_id
WHERE w.recipient=sqlc.arg(recipient)::uuid AND a.item_id=sqlc.arg(item_id)::uuid;

-- name: ReadyOnItem :exec
UPDATE inbox_queue w SET ready_at=sqlc.arg(ready)::timestamptz FROM item_activities a
WHERE a.id=w.activity_id AND w.recipient=sqlc.arg(recipient)::uuid AND a.item_id=sqlc.arg(item_id)::uuid;

-- name: Enqueue :exec
INSERT INTO inbox_queue(recipient,activity_id,first_activity_id,started_at,ready_at)
VALUES(sqlc.arg(recipient)::uuid,sqlc.arg(activity_id)::bigint,sqlc.narg(first_activity_id)::bigint,
 sqlc.arg(started_at)::timestamptz,sqlc.arg(ready_at)::timestamptz)
ON CONFLICT DO NOTHING;

-- name: ClaimReady :many
-- What waited long enough to enter the inbox, taken out of the queue, with its change.
WITH due AS (
 SELECT recipient,activity_id FROM inbox_queue WHERE ready_at<=now()
 ORDER BY activity_id,recipient LIMIT 500 FOR UPDATE SKIP LOCKED
), gone AS (
 DELETE FROM inbox_queue w USING due WHERE w.recipient=due.recipient AND w.activity_id=due.activity_id RETURNING w.*
)
SELECT g.recipient,g.first_activity_id,a.id,a.item_id,a.field,coalesce(a.old_value,'')::text AS old_value,a.new_value,a.mentions
FROM gone g JOIN item_activities a ON a.id=g.activity_id
ORDER BY a.id,g.recipient;

-- name: AddEntry :execrows
INSERT INTO inbox_entries(recipient,activity_id,first_activity_id,alerted)
VALUES(sqlc.arg(recipient)::uuid,sqlc.arg(activity_id)::bigint,sqlc.narg(first_activity_id)::bigint,sqlc.arg(alerted)::boolean)
ON CONFLICT DO NOTHING;
