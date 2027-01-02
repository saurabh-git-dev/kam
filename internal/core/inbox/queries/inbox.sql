-- name: PickEntries :many
-- The newest entries of the caller's inbox before the cursor, of these kinds: only their ids, kinds, times and read
-- state. Each kind then shows its own and leaves out what the caller may no longer see.
SELECT id,kind,at::timestamptz AS at,(read_at IS NOT NULL)::boolean AS seen FROM inbox_entries
WHERE recipient_id=sqlc.arg(actor)::uuid AND at<=now() AND kind=ANY(sqlc.arg(kinds)::text[])
 AND (sqlc.narg(before_at)::timestamptz IS NULL OR (at,id)<(sqlc.narg(before_at)::timestamptz,sqlc.narg(before_id)::bigint))
ORDER BY at DESC,id DESC LIMIT sqlc.arg(max)::int;

-- name: PickUnreadEntries :many
-- PickEntries of the unread entries only, on their own index.
SELECT id,kind,at::timestamptz AS at,false AS seen FROM inbox_entries
WHERE recipient_id=sqlc.arg(actor)::uuid AND at<=now() AND read_at IS NULL AND kind=ANY(sqlc.arg(kinds)::text[])
 AND (sqlc.narg(before_at)::timestamptz IS NULL OR (at,id)<(sqlc.narg(before_at)::timestamptz,sqlc.narg(before_id)::bigint))
ORDER BY at DESC,id DESC LIMIT sqlc.arg(max)::int;

-- name: SetEntriesSeen :many
-- Only the caller's own entries that their inbox shows now.
UPDATE inbox_entries SET read_at=CASE WHEN sqlc.arg(seen)::boolean THEN coalesce(read_at,now()) END
WHERE recipient_id=sqlc.arg(actor)::uuid AND id=ANY(sqlc.arg(ids)::bigint[]) AND kind=ANY(sqlc.arg(kinds)::text[]) AND at<=now()
RETURNING id,kind;

-- name: ReadAllEntries :many
-- Every unread entry of these kinds the caller's inbox shows now, older pages too.
UPDATE inbox_entries SET read_at=now()
WHERE recipient_id=sqlc.arg(actor)::uuid AND read_at IS NULL AND at<=now() AND kind=ANY(sqlc.arg(kinds)::text[])
RETURNING id,kind;

-- name: ItemEntries :many
-- The caller's entries about changes to work, by entry, or unread by change for an alert, while they may read the
-- project. An entry about a deleted comment is hidden while it is deleted. An edit that newly mentions the person is
-- told as the comment it changed. A reaction says the emoji and the text of the comment it is on. The run_ columns are
-- the old value of the run of changes an entry ends, which Go fills in.
SELECT e.id AS entry_id,a.id AS activity_id,w.id AS item_id,p.key AS project_key,w.number,w.title,(CASE WHEN a.field='comment edited' THEN 'comment' ELSE a.field END)::text AS field,coalesce(a.comment_id,a.id)::bigint AS comment_id,u.name::text AS actor_name,a.actor_id::uuid AS actor_id,a.created_at::timestamptz AS changed_at,coalesce(e.at,a.created_at)::timestamptz AS at,(e.read_at IS NOT NULL)::boolean AS seen,p.name AS project_name,
 (CASE WHEN coalesce(a.old_value,'')='' THEN ''
  WHEN a.field='state' THEN coalesce((SELECT x.name FROM project_states x WHERE x.id::text=a.old_value AND x.project_id=p.id),'Deleted status')
  WHEN a.field IN ('assignee','also assigned') AND a.old_value<>e.recipient_id::text THEN coalesce((SELECT x.name FROM people x WHERE x.id::text=a.old_value),'Unknown person')
  WHEN a.field='module' THEN coalesce((SELECT x.name FROM modules x WHERE x.id::text=a.old_value AND x.project_id=p.id),'Deleted module')
  WHEN a.field='cycle' THEN coalesce((SELECT x.name FROM cycles x WHERE x.id::text=a.old_value AND x.project_id=p.id),'Deleted cycle')
  WHEN a.field IN ('assignee','also assigned') AND a.old_value=e.recipient_id::text THEN 'you' ELSE left(plain_mentions(a.old_value),240) END)::text AS old_value,
 (CASE WHEN a.field IN ('comment','comment edited','reaction') THEN left(plain_mentions(coalesce((SELECT c.body FROM item_comments c WHERE c.id=a.comment_id),'')),240)
  WHEN coalesce(a.new_value,'')='' THEN ''
  WHEN a.field='state' THEN coalesce((SELECT x.name FROM project_states x WHERE x.id::text=a.new_value AND x.project_id=p.id),'Deleted status')
  WHEN a.field IN ('assignee','also assigned') AND a.new_value<>e.recipient_id::text THEN coalesce((SELECT x.name FROM people x WHERE x.id::text=a.new_value),'Unknown person')
  WHEN a.field='module' THEN coalesce((SELECT x.name FROM modules x WHERE x.id::text=a.new_value AND x.project_id=p.id),'Deleted module')
  WHEN a.field='cycle' THEN coalesce((SELECT x.name FROM cycles x WHERE x.id::text=a.new_value AND x.project_id=p.id),'Deleted cycle')
  WHEN a.field IN ('assignee','also assigned') AND a.new_value=e.recipient_id::text THEN 'you' ELSE left(plain_mentions(a.new_value),240) END)::text AS new_value,
 (e.recipient_id=ANY(a.mentions))::boolean AS mentioned,EXISTS(SELECT 1 FROM item_comments c WHERE c.id=a.comment_id AND c.reply_to IS NOT NULL)::boolean AS reply,
 coalesce(before_state.color,'')::text AS old_color,coalesce(after_state.color,'')::text AS new_color,
 coalesce(before_state.icon,'')::text AS old_icon,coalesce(after_state.icon,'')::text AS new_icon,(CASE WHEN a.field='reaction' THEN a.new_value ELSE '' END)::text AS reaction
FROM inbox_entries e JOIN item_activities a ON a.id=e.item_activity_id JOIN work_items w ON w.id=a.item_id JOIN projects p ON p.id=w.project_id JOIN people u ON u.id=a.actor_id
LEFT JOIN project_states before_state ON a.field='state' AND before_state.project_id=p.id AND before_state.id::text=a.old_value
LEFT JOIN project_states after_state ON a.field='state' AND after_state.project_id=p.id AND after_state.id::text=a.new_value
WHERE e.recipient_id=sqlc.arg(actor)::uuid
 AND (e.id=ANY(sqlc.arg(ids)::bigint[]) OR e.item_activity_id=ANY(sqlc.arg(alerts)::bigint[]) AND e.read_at IS NULL)
 AND project_can(p.id,sqlc.arg(actor)::uuid,'project.read',false)
 AND (a.comment_id IS NULL OR (SELECT c.deleted_at FROM item_comments c WHERE c.id=a.comment_id) IS NULL)
ORDER BY e.at DESC NULLS LAST,e.id DESC;

-- name: UnreadItemEntries :one
-- What ItemEntries would show unread, reactions to the caller's comments included.
WITH allowed AS MATERIALIZED (
 SELECT p.id FROM projects p WHERE project_can(p.id,sqlc.arg(actor)::uuid,'project.read',false)
)
SELECT count(*) FROM inbox_entries e JOIN item_activities a ON a.id=e.item_activity_id JOIN work_items w ON w.id=a.item_id
WHERE e.recipient_id=sqlc.arg(actor)::uuid AND e.kind='item' AND e.read_at IS NULL AND e.at<=now() AND w.project_id IN (SELECT id FROM allowed)
 AND NOT EXISTS(SELECT 1 FROM item_comments c WHERE c.id=a.comment_id AND c.deleted_at IS NOT NULL);

-- name: MarkItemEntries :exec
-- An entry read in the inbox counts as read everywhere: its change stops showing on open boards, and no other place
-- sends it. Marked unread, it shows on boards again.
WITH allowed AS MATERIALIZED (
 SELECT p.id FROM projects p WHERE project_can(p.id,sqlc.arg(actor)::uuid,'project.read',false)
), changes AS MATERIALIZED (
 SELECT a.id,a.actor_id,e.id AS entry_id FROM inbox_entries e JOIN item_activities a ON a.id=e.item_activity_id JOIN work_items w ON w.id=a.item_id
 WHERE e.recipient_id=sqlc.arg(actor)::uuid AND e.id=ANY(sqlc.arg(ids)::bigint[]) AND w.project_id IN (SELECT id FROM allowed)
), cleared AS (
 DELETE FROM notification_deliveries d USING changes WHERE d.entry_id=changes.entry_id AND sqlc.arg(seen)::boolean
), marked AS (
 INSERT INTO seen_changes(person_id,activity_id) SELECT sqlc.arg(actor)::uuid,changes.id FROM changes
 WHERE changes.actor_id<>sqlc.arg(actor)::uuid AND sqlc.arg(seen)::boolean ON CONFLICT DO NOTHING
)
DELETE FROM seen_changes s USING changes WHERE s.person_id=sqlc.arg(actor)::uuid AND s.activity_id=changes.id AND NOT sqlc.arg(seen)::boolean;

-- name: MyWork :many
-- The caller's assigned items; the finished ones last, the latest finished first.
SELECT p.key AS project_key,p.name AS project_name,w.id,w.number,w.title,s.name AS state,s.state_group,w.priority,coalesce(w.due_date::text,'')::text AS due_date
FROM work_items w JOIN projects p ON p.id=w.project_id JOIN project_states s ON s.id=w.state_id
WHERE w.archived_at IS NULL AND p.archived_at IS NULL
 AND (EXISTS(SELECT 1 FROM item_assignees a WHERE a.item_id=w.id AND a.person_id=sqlc.arg(actor)::uuid))
AND project_can(p.id,sqlc.arg(actor)::uuid,'project.read',false)
ORDER BY (s.state_group IN ('completed','cancelled')),w.closed_at DESC NULLS LAST,w.due_date NULLS LAST,p.key,w.number;
