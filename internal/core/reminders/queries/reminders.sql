-- Every query takes the owner: a reminder is only ever read or changed by the person who made it.

-- name: OwnerZone :one
SELECT time_zone FROM people WHERE id=sqlc.arg(person)::uuid;

-- name: ReadableProjects :many
-- The projects of these keys the person may read; the rest are left out.
SELECT p.id,p.key FROM projects p WHERE p.key=ANY(sqlc.arg(keys)::text[]) AND project_can(p.id,sqlc.arg(person)::uuid,'project.read',false);

-- name: AddReminder :one
INSERT INTO reminders(person_id,kind,title,body,projects,schedule,time_zone,ends_on,channels,paused,next_at,created_via,places,item_id)
VALUES(sqlc.arg(person)::uuid,sqlc.arg(kind),sqlc.arg(title),sqlc.arg(body),sqlc.arg(projects)::uuid[],sqlc.arg(schedule)::jsonb,
 sqlc.arg(time_zone),sqlc.narg(ends_on)::date,sqlc.arg(channels)::text[],sqlc.arg(paused),sqlc.narg(next_at)::timestamptz,sqlc.arg(created_via),
 sqlc.arg(places)::jsonb,sqlc.narg(item)::uuid)
RETURNING id;

-- name: ChangeReminder :execrows
-- A change starts the count of failed runs again.
UPDATE reminders SET title=sqlc.arg(title),body=sqlc.arg(body),projects=sqlc.arg(projects)::uuid[],schedule=sqlc.arg(schedule)::jsonb,
 time_zone=sqlc.arg(time_zone),ends_on=sqlc.narg(ends_on)::date,channels=sqlc.arg(channels)::text[],
 paused=sqlc.arg(paused),failures=0,next_at=sqlc.narg(next_at)::timestamptz,places=sqlc.arg(places)::jsonb,item_id=sqlc.narg(item)::uuid,updated_at=now()
WHERE id=sqlc.arg(id)::uuid AND person_id=sqlc.arg(person)::uuid AND deleted_at IS NULL;

-- name: RemoveReminder :execrows
UPDATE reminders SET deleted_at=now(),next_at=NULL,updated_at=now()
WHERE id=sqlc.arg(id)::uuid AND person_id=sqlc.arg(person)::uuid AND deleted_at IS NULL;

-- name: RestoreReminder :execrows
-- Only within the 90 days a removed reminder is kept.
UPDATE reminders SET deleted_at=NULL,failures=0,next_at=sqlc.narg(next_at)::timestamptz,updated_at=now()
WHERE id=sqlc.arg(id)::uuid AND person_id=sqlc.arg(person)::uuid AND deleted_at>now()-interval '90 days';

-- name: Reminders :many
-- The person's reminders, or those removed in the last 90 days, each with its last run. Of the project scope only the
-- projects the owner may still read are named, and the work item only while they may read it.
SELECT r.id,r.kind,r.title,r.body,r.schedule,r.time_zone,coalesce(o.time_zone,'')::text AS owner_zone,r.ends_on,r.channels,r.paused,
 r.failures,r.next_at,r.session_id,r.created_via,r.created_at,r.updated_at,r.deleted_at,r.places,r.item_id,
 coalesce((SELECT p.key || '-' || w.number FROM work_items w JOIN projects p ON p.id=w.project_id
  WHERE w.id=r.item_id AND project_can(p.id,r.person_id,'project.read',false)),'')::text AS item_key,
 ARRAY(SELECT p.key FROM projects p WHERE p.id=ANY(r.projects) AND project_can(p.id,r.person_id,'project.read',false) ORDER BY p.key)::text[] AS project_keys,
 last.due_at AS last_at,coalesce(last.status,'')::text AS last_status,coalesce(last.reason,'')::text AS last_reason,
 coalesce((SELECT sum(u.cost) FROM pilot_request_calls c JOIN ai_usage u ON u.id=c.usage_id WHERE c.request_id=last.request_id),0)::float8 AS last_cost
FROM reminders r JOIN people o ON o.id=r.person_id
LEFT JOIN LATERAL (SELECT x.due_at,x.status,x.reason,x.request_id FROM reminder_runs x WHERE x.reminder_id=r.id ORDER BY x.due_at DESC LIMIT 1) last ON true
WHERE r.person_id=sqlc.arg(person)::uuid
 AND (sqlc.narg(id)::uuid IS NULL OR r.id=sqlc.narg(id)::uuid)
 AND (sqlc.narg(removed)::boolean IS NULL OR (r.deleted_at IS NOT NULL)=sqlc.narg(removed)::boolean)
 AND (r.deleted_at IS NULL OR r.deleted_at>now()-interval '90 days')
ORDER BY r.created_at,r.id;

-- name: ReminderRuns :many
-- The history of one of the person's reminders, newest first.
SELECT x.id,x.due_at,x.status,x.reason,x.body,x.message_id,e.read_at,x.created_at,
 coalesce((SELECT sum(u.cost) FROM pilot_request_calls c JOIN ai_usage u ON u.id=c.usage_id WHERE c.request_id=x.request_id),0)::float8 AS cost
FROM reminder_runs x LEFT JOIN inbox_entries e ON e.reminder_run_id=x.id
WHERE x.reminder_id=sqlc.arg(reminder)::uuid AND x.person_id=sqlc.arg(person)::uuid
 AND (sqlc.narg(before)::bigint IS NULL OR x.id<sqlc.narg(before)::bigint)
ORDER BY x.id DESC LIMIT 50;

-- name: ClaimDue :many
-- Reminders whose time has come. Several kam processes may run the round: each takes reminders no other holds.
SELECT r.id,r.person_id,r.kind,r.title,r.body,r.schedule,r.time_zone,coalesce(o.time_zone,'')::text AS owner_zone,r.ends_on,r.channels,
 r.next_at::timestamptz AS due_at,r.projects,r.session_id,o.name AS owner_name,r.places,
 (SELECT max(x.due_at) FROM reminder_runs x WHERE x.reminder_id=r.id)::timestamptz AS last_at
FROM reminders r JOIN people o ON o.id=r.person_id
WHERE r.next_at<=now() AND r.deleted_at IS NULL AND NOT r.paused AND o.active AND r.kind=ANY(sqlc.arg(kinds)::text[])
 -- Without the permission they wait, and run again when the role allows them.
 AND can(r.person_id,'reminders.read') AND (r.kind<>'pilot' OR can(r.person_id,'pilot.use'))
ORDER BY r.next_at LIMIT 50
FOR UPDATE OF r SKIP LOCKED;

-- name: MoveNext :exec
UPDATE reminders SET next_at=sqlc.narg(next_at)::timestamptz WHERE id=sqlc.arg(id)::uuid;

-- name: FinishReminder :exec
-- A reminder whose last run was sent is removed, and can be restored as any removed one. A change since that gave
-- it a next run, or a pause, keeps it.
UPDATE reminders SET deleted_at=now(),updated_at=now()
WHERE id=sqlc.arg(id)::uuid AND deleted_at IS NULL AND next_at IS NULL AND NOT paused;

-- name: AddRun :one
-- A run that exists for that time already is not made again. A Pilot run starts as running, with no channels yet,
-- and enters the inbox when it ends; any other run enters it now. One delivered at once takes the database's time,
-- which the delivery round compares with.
WITH run AS (
 INSERT INTO reminder_runs(reminder_id,person_id,due_at,status,body,pending,deliver_at,retry_at)
 VALUES(sqlc.arg(reminder)::uuid,sqlc.arg(person)::uuid,sqlc.arg(due_at)::timestamptz,sqlc.arg(status),sqlc.arg(body),
  sqlc.arg(pending)::text[],CASE WHEN sqlc.arg(at_once)::boolean THEN now() END,CASE WHEN sqlc.arg(at_once)::boolean THEN now() END)
 ON CONFLICT (reminder_id,due_at) DO NOTHING
 RETURNING id,person_id,status,created_at,deliver_at
), entry AS (
 INSERT INTO inbox_entries(recipient_id,kind,reminder_run_id,at)
 SELECT person_id,'reminder',id,greatest(created_at,coalesce(deliver_at,created_at)) FROM run WHERE status<>'running'
)
SELECT id FROM run;

-- name: ShownChannels :many
-- Of these channels, those this kam shows, whether or not the person can use them now, and whether they are switched on.
SELECT provider,enabled FROM notification_channels WHERE NOT hidden AND NOT keeps AND provider=ANY(sqlc.arg(kinds)::text[]) ORDER BY provider;

-- name: UsableChannels :many
-- Of these channels, those the person can get messages in now: switched on, and with their account where the channel
-- needs one. With none named, their default reminder channels: their own place's choice, else everyone's.
SELECT c.provider FROM notification_channels c
LEFT JOIN LATERAL (SELECT p.reminders FROM notification_channel_settings p WHERE p.provider=c.provider
 AND (p.person_id=sqlc.arg(person)::uuid OR p.person_id IS NULL) ORDER BY p.person_id NULLS LAST LIMIT 1) pl ON true
WHERE c.enabled AND NOT c.hidden AND NOT c.keeps AND c.provider=ANY(sqlc.arg(kinds)::text[])
 AND (NOT c.needs_account OR EXISTS(SELECT 1 FROM notification_accounts a WHERE a.person_id=sqlc.arg(person)::uuid AND a.provider=c.provider))
 AND (NOT sqlc.arg(defaults)::boolean OR coalesce(pl.reminders,false))
ORDER BY c.provider;

-- name: ClaimDeliveries :many
-- Runs that still go to some channels and whose time has come, each held by one kam process, with the work item of
-- their reminder while its owner may read it.
SELECT x.id,x.person_id,x.pending,x.attempts,x.body,x.status,x.reason,x.created_at,r.title,r.kind,r.session_id,r.places,r.schedule,r.next_at,
 r.created_at AS set_at,coalesce(nullif(r.time_zone,''),o.time_zone,'')::text AS zone,
 coalesce(w.id,'00000000-0000-0000-0000-000000000000'::uuid)::uuid AS item_id,coalesce(p.id,'00000000-0000-0000-0000-000000000000'::uuid)::uuid AS project_id,
 coalesce(p.key || '-' || w.number,'')::text AS item_key,coalesce(w.title,'')::text AS item_title,coalesce(st.name,'')::text AS item_state,
 coalesce(st.icon,'')::text AS item_icon,coalesce(st.state_group='completed',false)::boolean AS item_completed
FROM reminder_runs x JOIN reminders r ON r.id=x.reminder_id JOIN people o ON o.id=r.person_id
LEFT JOIN work_items w ON w.id=r.item_id AND project_can(w.project_id,r.person_id,'project.read',false)
LEFT JOIN projects p ON p.id=w.project_id LEFT JOIN project_states st ON st.id=w.state_id
WHERE x.pending<>'{}' AND x.retry_at<=now()
ORDER BY x.retry_at LIMIT 20
FOR UPDATE OF x SKIP LOCKED;

-- name: FinishDelivery :exec
-- Retries move only retry_at: the run stays in the inbox while its channels are tried again.
UPDATE reminder_runs SET pending=sqlc.arg(pending)::text[],attempts=sqlc.arg(attempts),retry_at=sqlc.narg(retry_at)::timestamptz,
 reason=sqlc.arg(reason)
WHERE id=sqlc.arg(id)::bigint;

-- name: RunOf :one
-- One of the person's runs, with what a snooze needs of its reminder.
SELECT x.id,x.reminder_id,r.channels,r.places,r.time_zone,coalesce(o.time_zone,'')::text AS owner_zone
FROM reminder_runs x JOIN reminders r ON r.id=x.reminder_id JOIN people o ON o.id=r.person_id
WHERE x.id=sqlc.arg(id)::bigint AND x.person_id=sqlc.arg(person)::uuid AND x.status<>'running';

-- name: SnoozeRun :execrows
-- The run leaves the inbox until then, comes back unread, and goes to its channels again, which may take it this time.
WITH entry AS (
 UPDATE inbox_entries SET at=sqlc.arg(until)::timestamptz,read_at=NULL
 WHERE reminder_run_id=sqlc.arg(id)::bigint AND recipient_id=sqlc.arg(person)::uuid
)
UPDATE reminder_runs SET deliver_at=sqlc.arg(until)::timestamptz,retry_at=sqlc.arg(until)::timestamptz,pending=sqlc.arg(pending)::text[],
 attempts=0,reason=CASE WHEN status='sent' THEN '' ELSE reason END
WHERE id=sqlc.arg(id)::bigint AND person_id=sqlc.arg(person)::uuid;

-- name: AfterPilotRun :one
-- Keeps the reminder's chat, and counts the runs that did not happen in a row: so many pause it. A run that was sent
-- and left no next one, such as a once reminder's or the last before its end date, removes the reminder.
UPDATE reminders SET session_id=coalesce(session_id,sqlc.narg(chat)::uuid),
 deleted_at=CASE WHEN NOT sqlc.arg(failed)::boolean AND next_at IS NULL AND NOT paused THEN now() ELSE deleted_at END,
 failures=CASE WHEN sqlc.arg(failed)::boolean THEN failures+1 ELSE 0 END,
 paused=paused OR (sqlc.arg(failed)::boolean AND failures+1>=sqlc.arg(paused_after)::int),
 next_at=CASE WHEN sqlc.arg(failed)::boolean AND failures+1>=sqlc.arg(paused_after)::int THEN NULL ELSE next_at END
WHERE id=sqlc.arg(id)::uuid
RETURNING paused;

-- name: FinishRun :exec
-- A Pilot run that ends enters the inbox at the time it is delivered.
WITH run AS (
 UPDATE reminder_runs SET status=sqlc.arg(status),reason=sqlc.arg(reason),body=sqlc.arg(body),message_id=sqlc.narg(message_id)::bigint,
  request_id=sqlc.narg(request_id)::bigint,pending=sqlc.arg(pending)::text[],deliver_at=sqlc.arg(deliver_at)::timestamptz,
  retry_at=sqlc.arg(deliver_at)::timestamptz
 WHERE id=sqlc.arg(id)::bigint
 RETURNING id,person_id,status
)
INSERT INTO inbox_entries(recipient_id,kind,reminder_run_id,at)
SELECT person_id,'reminder',id,sqlc.arg(deliver_at)::timestamptz FROM run WHERE status<>'running'
ON CONFLICT (reminder_run_id) WHERE reminder_run_id IS NOT NULL DO NOTHING;

-- name: StartNow :execrows
-- Run now of a Pilot reminder: the round runs it within a minute, as if it were due.
UPDATE reminders SET next_at=now() WHERE id=sqlc.arg(id)::uuid AND person_id=sqlc.arg(person)::uuid AND deleted_at IS NULL AND NOT paused;

-- name: ReadableItem :one
-- A work item by its key, when the person may read it.
SELECT w.id,(p.key || '-' || w.number)::text AS key,w.title FROM work_items w JOIN projects p ON p.id=w.project_id
WHERE upper(p.key)=upper(sqlc.arg(project)::text) AND w.number=sqlc.arg(number)::int AND project_can(p.id,sqlc.arg(person)::uuid,'project.read',false);

-- name: May :one
SELECT can(sqlc.arg(person)::uuid,sqlc.arg(permission)::text)::boolean;

-- name: DiscardOldRuns :execrows
DELETE FROM reminder_runs WHERE id IN (SELECT id FROM reminder_runs WHERE created_at<now()-interval '90 days' LIMIT 500);

-- name: DiscardRemovedReminders :execrows
-- Their runs go with them.
DELETE FROM reminders WHERE id IN (SELECT id FROM reminders WHERE deleted_at<now()-interval '90 days' LIMIT 100);

-- name: InboxRuns :many
-- The person's inbox entries of these ids that are runs of their own reminders, while their role keeps reminders.
SELECT e.id AS entry_id,x.id,x.reminder_id,r.kind,r.title,x.body,x.status,x.reason,r.session_id,x.message_id
FROM inbox_entries e JOIN reminder_runs x ON x.id=e.reminder_run_id JOIN reminders r ON r.id=x.reminder_id
WHERE e.id=ANY(sqlc.arg(ids)::bigint[]) AND e.recipient_id=sqlc.arg(person)::uuid AND x.person_id=sqlc.arg(person)::uuid
 AND can(sqlc.arg(person)::uuid,'reminders.read');

-- name: UnreadRuns :one
-- What InboxRuns would show unread.
SELECT count(*) FROM inbox_entries e JOIN reminder_runs x ON x.id=e.reminder_run_id
WHERE e.recipient_id=sqlc.arg(person)::uuid AND e.kind='reminder' AND e.read_at IS NULL AND e.at<=now()
 AND x.person_id=sqlc.arg(person)::uuid AND can(sqlc.arg(person)::uuid,'reminders.read');
