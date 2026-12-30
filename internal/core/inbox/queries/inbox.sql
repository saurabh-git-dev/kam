-- name: ListInbox :many
-- picked takes the newest 100 entries the caller may still see before anything else is looked up, so a long inbox
-- stays quick; allowed decides each project once.
WITH allowed AS MATERIALIZED (
 SELECT p.id FROM projects p WHERE project_can(p.id,sqlc.arg(actor)::uuid,'project.read',false)
), picked AS MATERIALIZED (
 SELECT e.activity_id,e.recipient_id,e.read_at,e.first_activity_id,e.reaction,e.reacted_by,e.reacted_at FROM inbox_entries e
 WHERE e.recipient_id=sqlc.arg(actor)::uuid
  AND (NOT sqlc.arg(web_only)::boolean AND e.shown_at<=now() OR sqlc.arg(web_only)::boolean AND e.activity_id=ANY(sqlc.arg(ids)::bigint[]) AND e.read_at IS NULL)
  -- An entry about a deleted comment is hidden while it is deleted.
  AND EXISTS(SELECT 1 FROM item_activities a JOIN work_items w ON w.id=a.item_id WHERE a.id=e.activity_id AND w.project_id IN (SELECT id FROM allowed)
   AND (a.comment_id IS NULL OR (SELECT c.deleted_at FROM item_comments c WHERE c.id=a.comment_id) IS NULL))
  AND (sqlc.narg(before)::bigint IS NULL OR e.activity_id<sqlc.narg(before)::bigint)
  AND (NOT sqlc.arg(unread)::boolean OR e.read_at IS NULL)
 ORDER BY e.activity_id DESC LIMIT 100
)
-- A note of a reaction is about the author's own comment: who reacted, and when, stand in for the comment's.
-- An edit that newly mentions the person is told as the comment it changed.
SELECT e.activity_id,w.id AS item_id,p.key AS project_key,w.number,w.title,(CASE WHEN a.field='comment edited' THEN 'comment' ELSE a.field END)::text AS field,coalesce(a.comment_id,a.id)::bigint AS comment_id,coalesce(rb.name,u.name)::text AS actor_name,coalesce(e.reacted_by,a.actor_id)::uuid AS actor_id,coalesce(e.reacted_at,a.created_at)::timestamptz AS at,(e.read_at IS NOT NULL)::boolean AS seen,p.name AS project_name,
 (CASE WHEN coalesce(initial.old_value,'')='' THEN ''
  WHEN a.field='state' THEN coalesce((SELECT x.name FROM project_states x WHERE x.id::text=initial.old_value AND x.project_id=p.id),'Deleted status')
  WHEN a.field IN ('assignee','also assigned') AND initial.old_value<>e.recipient_id::text THEN coalesce((SELECT x.name FROM people x WHERE x.id::text=initial.old_value),'Unknown person')
  WHEN a.field='module' THEN coalesce((SELECT x.name FROM modules x WHERE x.id::text=initial.old_value AND x.project_id=p.id),'Deleted module')
  WHEN a.field='cycle' THEN coalesce((SELECT x.name FROM cycles x WHERE x.id::text=initial.old_value AND x.project_id=p.id),'Deleted cycle')
  WHEN a.field IN ('assignee','also assigned') AND initial.old_value=e.recipient_id::text THEN 'you' ELSE left(plain_mentions(initial.old_value),240) END)::text AS old_value,
 (CASE WHEN a.field IN ('comment','comment edited') THEN left(plain_mentions(coalesce((SELECT c.body FROM item_comments c WHERE c.id=a.comment_id),'')),240)
  WHEN coalesce(a.new_value,'')='' THEN ''
  WHEN a.field='state' THEN coalesce((SELECT x.name FROM project_states x WHERE x.id::text=a.new_value AND x.project_id=p.id),'Deleted status')
  WHEN a.field IN ('assignee','also assigned') AND a.new_value<>e.recipient_id::text THEN coalesce((SELECT x.name FROM people x WHERE x.id::text=a.new_value),'Unknown person')
  WHEN a.field='module' THEN coalesce((SELECT x.name FROM modules x WHERE x.id::text=a.new_value AND x.project_id=p.id),'Deleted module')
  WHEN a.field='cycle' THEN coalesce((SELECT x.name FROM cycles x WHERE x.id::text=a.new_value AND x.project_id=p.id),'Deleted cycle')
  WHEN a.field IN ('assignee','also assigned') AND a.new_value=e.recipient_id::text THEN 'you' ELSE left(plain_mentions(a.new_value),240) END)::text AS new_value,
 (e.recipient_id=ANY(a.mentions))::boolean AS mentioned,EXISTS(SELECT 1 FROM item_comments c WHERE c.id=a.comment_id AND c.reply_to IS NOT NULL)::boolean AS reply,
 coalesce(before_state.color,'')::text AS old_color,coalesce(after_state.color,'')::text AS new_color,
 coalesce(before_state.icon,'')::text AS old_icon,coalesce(after_state.icon,'')::text AS new_icon,coalesce(e.reaction,'')::text AS reaction
FROM picked e JOIN item_activities a ON a.id=e.activity_id JOIN work_items w ON w.id=a.item_id JOIN projects p ON p.id=w.project_id JOIN people u ON u.id=a.actor_id
LEFT JOIN people rb ON rb.id=e.reacted_by
JOIN item_activities initial ON initial.id=coalesce(e.first_activity_id,a.id) AND initial.item_id=a.item_id
LEFT JOIN project_states before_state ON a.field='state' AND before_state.project_id=p.id AND before_state.id::text=initial.old_value
LEFT JOIN project_states after_state ON a.field='state' AND after_state.project_id=p.id AND after_state.id::text=a.new_value
ORDER BY coalesce(e.reacted_at,a.created_at) DESC,e.activity_id DESC;

-- name: ReadInbox :execrows
-- An entry read in the inbox counts as read everywhere: every change it holds stops showing on open boards. Marked
-- unread, they show again.
WITH cleared AS (
 DELETE FROM notification_deliveries d WHERE d.person_id=sqlc.arg(actor)::uuid
 AND d.activity_id=ANY(sqlc.arg(ids)::bigint[]) AND sqlc.arg(seen)::boolean
), held AS (
 SELECT x.id FROM inbox_entries e JOIN item_activities a ON a.id=e.activity_id JOIN item_activities x ON x.item_id=a.item_id
 AND x.id BETWEEN coalesce(e.first_activity_id,e.activity_id) AND e.activity_id AND x.actor_id<>sqlc.arg(actor)::uuid
 JOIN work_items w ON w.id=a.item_id JOIN projects p ON p.id=w.project_id
 WHERE e.recipient_id=sqlc.arg(actor)::uuid AND e.activity_id=ANY(sqlc.arg(ids)::bigint[])
 AND project_can(p.id,sqlc.arg(actor)::uuid,'project.read',false)
), marked AS (
 INSERT INTO seen_changes(person_id,activity_id) SELECT sqlc.arg(actor)::uuid,held.id FROM held WHERE sqlc.arg(seen)::boolean
 ON CONFLICT DO NOTHING
), unmarked AS (
 DELETE FROM seen_changes s USING held WHERE s.person_id=sqlc.arg(actor)::uuid AND s.activity_id=held.id AND NOT sqlc.arg(seen)::boolean
)
UPDATE inbox_entries e SET read_at=CASE WHEN sqlc.arg(seen)::boolean THEN coalesce(e.read_at,now()) ELSE NULL END FROM item_activities a JOIN work_items w ON w.id=a.item_id JOIN projects p ON p.id=w.project_id
WHERE a.id=e.activity_id AND e.recipient_id=sqlc.arg(actor)::uuid AND e.activity_id=ANY(sqlc.arg(ids)::bigint[]) AND project_can(p.id,sqlc.arg(actor)::uuid,'project.read',false);

-- name: ReadAllInbox :execrows
-- Every unread entry the caller's inbox shows counts as read, as ReadInbox does for the ones it is given, older
-- pages too. Entries about projects the caller can't read any more stay as they are.
WITH allowed AS MATERIALIZED (
 SELECT p.id FROM projects p WHERE project_can(p.id,sqlc.arg(actor)::uuid,'project.read',false)
), picked AS MATERIALIZED (
 SELECT e.activity_id,coalesce(e.first_activity_id,e.activity_id) AS first_id,a.item_id FROM inbox_entries e
 JOIN item_activities a ON a.id=e.activity_id JOIN work_items w ON w.id=a.item_id
 WHERE e.recipient_id=sqlc.arg(actor)::uuid AND e.read_at IS NULL AND e.shown_at<=now() AND w.project_id IN (SELECT id FROM allowed)
  AND NOT EXISTS(SELECT 1 FROM item_comments c WHERE c.id=a.comment_id AND c.deleted_at IS NOT NULL)
), cleared AS (
 DELETE FROM notification_deliveries d USING picked WHERE d.person_id=sqlc.arg(actor)::uuid AND d.activity_id=picked.activity_id
), marked AS (
 INSERT INTO seen_changes(person_id,activity_id) SELECT DISTINCT sqlc.arg(actor)::uuid,x.id FROM picked
 JOIN item_activities x ON x.item_id=picked.item_id AND x.id BETWEEN picked.first_id AND picked.activity_id AND x.actor_id<>sqlc.arg(actor)::uuid
 ON CONFLICT DO NOTHING
)
UPDATE inbox_entries e SET read_at=now() FROM picked WHERE e.recipient_id=sqlc.arg(actor)::uuid AND e.activity_id=picked.activity_id;

-- name: MyWork :many
SELECT p.key AS project_key,p.name AS project_name,w.id,w.number,w.title,s.name AS state,s.state_group,w.priority,coalesce(w.due_date::text,'')::text AS due_date
FROM work_items w JOIN projects p ON p.id=w.project_id JOIN project_states s ON s.id=w.state_id
WHERE w.archived_at IS NULL AND p.archived_at IS NULL
 AND (EXISTS(SELECT 1 FROM item_assignees a WHERE a.item_id=w.id AND a.person_id=sqlc.arg(actor)::uuid))
AND project_can(p.id,sqlc.arg(actor)::uuid,'project.read',false)
ORDER BY (s.state_group IN ('completed','cancelled')),w.due_date NULLS LAST,p.key,w.number;

-- name: ReminderEntries :many
-- The runs of the caller's own reminders, newest first, 100 to a page, while their role keeps reminders. A snoozed run
-- shows again when its time comes.
SELECT x.id,x.reminder_id,r.kind,r.title,x.body,x.status,x.reason,x.created_at,greatest(x.created_at,coalesce(x.deliver_at,x.created_at))::timestamptz AS shown_at,(x.read_at IS NOT NULL)::boolean AS seen,r.session_id,x.message_id
FROM reminder_runs x JOIN reminders r ON r.id=x.reminder_id
WHERE x.person_id=sqlc.arg(actor)::uuid AND x.status<>'running' AND (x.deliver_at IS NULL OR x.deliver_at<=now())
 AND can(sqlc.arg(actor)::uuid,'reminders.read')
 AND (sqlc.narg(before)::bigint IS NULL OR x.id<sqlc.narg(before)::bigint)
 AND (NOT sqlc.arg(unread)::boolean OR x.read_at IS NULL)
ORDER BY x.id DESC LIMIT 100;

-- name: ReadReminderEntries :execrows
UPDATE reminder_runs SET read_at=CASE WHEN sqlc.arg(seen)::boolean THEN coalesce(read_at,now()) ELSE NULL END
WHERE person_id=sqlc.arg(actor)::uuid AND id=ANY(sqlc.arg(ids)::bigint[]);

-- name: ReadAllReminderEntries :exec
UPDATE reminder_runs SET read_at=now() WHERE person_id=sqlc.arg(actor)::uuid AND read_at IS NULL AND status<>'running'
 AND (deliver_at IS NULL OR deliver_at<=now());
