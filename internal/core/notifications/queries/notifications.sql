-- name: NotificationPlaces :many
-- Each place of a person, with their own settings or the defaults, and the defaults beside them. Reachable: the person
-- can get messages there, with their own account where the channel needs one.
SELECT c.provider,(pl.person_id IS NOT NULL)::boolean AS customized,pl.reminders,
 (NOT c.needs_account OR EXISTS(SELECT 1 FROM notification_accounts a WHERE a.person_id=m.person_id AND a.provider=c.provider))::boolean AS reachable,
 coalesce((SELECT jsonb_agg(jsonb_strip_nulls(jsonb_build_object('schedule',r.schedule,'minutes',r.minutes,'day',r.day,
  'at',to_char(r.at,'HH24:MI'),'events',r.events,'priorities',r.priorities,'relations',r.relations,'projects',r.projects,
  'scope',r.scope,'enabled',r.enabled)) ORDER BY r.position) FROM notification_rules r WHERE r.place_id=pl.id),'[]')::jsonb AS rules,
 coalesce((SELECT jsonb_agg(jsonb_strip_nulls(jsonb_build_object('schedule',r.schedule,'minutes',r.minutes,'day',r.day,
  'at',to_char(r.at,'HH24:MI'),'events',r.events,'priorities',r.priorities,'relations',r.relations,'projects',r.projects,
  'scope',r.scope,'enabled',r.enabled)) ORDER BY r.position) FROM notification_rules r WHERE r.place_id=d.id),'[]')::jsonb AS default_rules
FROM person_roles m JOIN notification_channels c ON NOT c.hidden
CROSS JOIN LATERAL (SELECT p.id,p.person_id,p.reminders FROM notification_channel_settings p WHERE p.provider=c.provider
 AND (p.person_id=m.person_id OR p.person_id IS NULL) ORDER BY p.person_id NULLS LAST LIMIT 1) pl
JOIN notification_channel_settings d ON d.person_id IS NULL AND d.provider=c.provider
WHERE m.person_id=sqlc.arg(person_id)::uuid
ORDER BY c.keeps DESC,c.provider;

-- name: SaveNotificationPlace :one
WITH place AS (
 INSERT INTO notification_channel_settings(person_id,provider)
 SELECT m.person_id,sqlc.arg(provider)::text FROM person_roles m
 WHERE m.person_id=sqlc.arg(person_id)::uuid
 ON CONFLICT(person_id,provider) DO UPDATE SET provider=excluded.provider RETURNING id
), cleared AS (
 DELETE FROM notification_rules r USING place WHERE r.place_id=place.id
)
SELECT id FROM place;

-- name: AddNotificationRule :exec
INSERT INTO notification_rules(place_id,position,schedule,minutes,day,at,events,priorities,relations,projects,scope,enabled)
VALUES(sqlc.arg(place_id)::bigint,sqlc.arg(position)::int,sqlc.arg(schedule)::text,sqlc.narg(minutes)::int,
 sqlc.narg(day)::smallint,sqlc.narg(at)::time,sqlc.arg(events)::text[],sqlc.arg(priorities)::text[],sqlc.arg(relations)::text[],
 sqlc.arg(projects)::uuid[],sqlc.arg(scope)::text,sqlc.arg(enabled)::boolean);

-- name: SetPlaceReminders :execrows
-- Whether the person's reminders that name no channels go to this place. A person who had no place of their own gets
-- one with everyone's rules, so their other notifications stay as they were.
WITH team AS (
 SELECT id FROM notification_channel_settings WHERE person_id IS NULL AND provider=sqlc.arg(provider)::text
), place AS (
 INSERT INTO notification_channel_settings(person_id,provider,reminders)
 SELECT m.person_id,sqlc.arg(provider)::text,sqlc.arg(reminders)::boolean FROM person_roles m WHERE m.person_id=sqlc.arg(person_id)::uuid
 ON CONFLICT(person_id,provider) DO UPDATE SET reminders=excluded.reminders RETURNING id,(xmax=0) AS fresh
), copied AS (
 INSERT INTO notification_rules(place_id,position,minutes,events,priorities,relations,projects,scope,enabled,schedule,day,at)
 SELECT place.id,r.position,r.minutes,r.events,r.priorities,r.relations,r.projects,r.scope,r.enabled,r.schedule,r.day,r.at
 FROM place CROSS JOIN team JOIN notification_rules r ON r.place_id=team.id WHERE place.fresh
)
SELECT 1 FROM place;

-- name: ResetNotificationPlace :exec
DELETE FROM notification_channel_settings WHERE person_id=sqlc.arg(person_id)::uuid AND provider=sqlc.arg(provider)::text;

-- name: ClaimWebNotifications :many
-- Claim in the same transaction as ListInbox and FinishWebNotifications.
WITH due AS MATERIALIZED (
 SELECT e.item_activity_id AS activity_id FROM notification_deliveries n
 JOIN inbox_entries e ON e.id=n.entry_id
 JOIN item_activities a ON a.id=e.item_activity_id JOIN work_items w ON w.id=a.item_id
 JOIN projects p ON p.id=w.project_id
 WHERE n.provider='web' AND n.person_id=sqlc.arg(person_id)::uuid
  AND e.read_at IS NULL AND n.attempts<3 AND n.due_at<=now() AND n.due_at>now()-interval '2 minutes'
  AND project_can(p.id,n.person_id,'project.read',false)
 ORDER BY e.item_activity_id LIMIT 100 FOR UPDATE OF n SKIP LOCKED
), claimed AS (
 INSERT INTO browser_notification_windows(person_id,next_at)
 SELECT sqlc.arg(person_id)::uuid,now()+interval '30 seconds' WHERE EXISTS(SELECT 1 FROM due)
 ON CONFLICT(person_id) DO UPDATE SET next_at=excluded.next_at
 WHERE browser_notification_windows.next_at<=now() RETURNING person_id
)
SELECT due.activity_id::bigint AS activity_id FROM due CROSS JOIN claimed;

-- name: LeasePush :exec
-- The first attempt marks the entry as told of by an alert.
WITH leased AS (
 UPDATE notification_deliveries n SET attempts=n.attempts+1,due_at=now()+interval '45 seconds' FROM inbox_entries e
 WHERE n.provider='web' AND n.person_id=$1 AND e.id=n.entry_id AND e.item_activity_id=ANY(sqlc.arg(ids)::bigint[]) RETURNING n.entry_id,n.attempts
)
UPDATE inbox_entries e SET alerted=true FROM leased l WHERE l.attempts=1 AND e.id=l.entry_id AND NOT e.alerted;

-- name: FinishWebNotifications :exec
WITH told AS (UPDATE inbox_entries SET alerted=true WHERE recipient_id=$1 AND item_activity_id=ANY(sqlc.arg(ids)::bigint[]))
DELETE FROM notification_deliveries n USING inbox_entries e
WHERE n.provider='web' AND n.person_id=$1 AND e.id=n.entry_id AND e.item_activity_id=ANY(sqlc.arg(ids)::bigint[]);

-- name: QuietHours :one
SELECT coalesce(q.enabled,false)::boolean AS enabled,coalesce(q.days,'{0,1,2,3,4,5,6}')::int[] AS days,
 to_char(coalesce(q.start_time,'22:00'),'HH24:MI')::text AS start,to_char(coalesce(q.end_time,'08:00'),'HH24:MI')::text AS "end",
 coalesce(q.urgent_through,true)::boolean AS urgent_through,
 CASE WHEN q.snoozed_until>now() THEN q.snoozed_until END::timestamptz AS snoozed_until,
 time_zone(m.person_id)::text AS time_zone
FROM person_roles m LEFT JOIN quiet_hours q ON q.person_id=m.person_id
WHERE m.person_id=sqlc.arg(person_id)::uuid;

-- name: SetQuietHours :execrows
INSERT INTO quiet_hours(person_id,enabled,days,start_time,end_time,urgent_through)
SELECT m.person_id,sqlc.arg(enabled)::boolean,sqlc.arg(days)::int[],sqlc.arg(start)::text::time,sqlc.arg(finish)::text::time,sqlc.arg(urgent_through)::boolean
FROM person_roles m WHERE m.person_id=sqlc.arg(person_id)::uuid
ON CONFLICT(person_id) DO UPDATE SET enabled=excluded.enabled,days=excluded.days,start_time=excluded.start_time,
 end_time=excluded.end_time,urgent_through=excluded.urgent_through;

-- name: SnoozeNotifications :execrows
-- A one-off pause: an hour, until 08:00 tomorrow or until 08:00 on Monday in the person's time zone, or none.
INSERT INTO quiet_hours(person_id,snoozed_until)
SELECT m.person_id,CASE sqlc.arg(until)::text
  WHEN 'hour' THEN now()+interval '1 hour'
  WHEN 'tomorrow' THEN ((today(m.person_id)+1)+time '08:00') AT TIME ZONE time_zone(m.person_id)
  WHEN 'monday' THEN ((today(m.person_id)+(8-extract(isodow FROM today(m.person_id))::int))+time '08:00') AT TIME ZONE time_zone(m.person_id)
 END
FROM person_roles m WHERE m.person_id=sqlc.arg(person_id)::uuid
 AND sqlc.arg(until)::text IN ('hour','tomorrow','monday','off')
ON CONFLICT(person_id) DO UPDATE SET snoozed_until=excluded.snoozed_until;

-- name: DeliveryStatus :one
SELECT
 -- Push: web push is on and has its keys, so it, not the open pages, shows what comes.
 (coalesce(d.public_key,'')<>'' AND EXISTS(SELECT FROM notification_channels c WHERE c.provider='web' AND c.enabled AND NOT c.hidden))::boolean AS push,
 coalesce(d.contact,'')::text AS contact, coalesce(d.public_key,'')::text AS public_key,
 EXISTS(SELECT FROM push_devices WHERE grant_id=sqlc.arg(grant_id)) AS registered
FROM instance_settings i LEFT JOIN delivery_settings d ON true;


-- name: ConfigurePush :exec
-- The contact of web push, and its key the first time.
INSERT INTO delivery_settings(contact,public_key,sealed_key) VALUES($1,$2,$3)
ON CONFLICT(one) DO UPDATE SET contact=excluded.contact,
 public_key=CASE WHEN delivery_settings.public_key='' THEN excluded.public_key ELSE delivery_settings.public_key END,
 sealed_key=CASE WHEN delivery_settings.public_key='' THEN excluded.sealed_key ELSE delivery_settings.sealed_key END;

-- name: SaveDevice :execrows
INSERT INTO push_devices(person_id,grant_id,endpoint_hash,subscription)
SELECT s.person_id,s.id,sqlc.arg(endpoint_hash),sqlc.arg(subscription)
FROM delivery_settings d CROSS JOIN oauth_grants s
JOIN notification_channels c ON c.provider='web' AND c.enabled AND NOT c.hidden
WHERE d.public_key=sqlc.arg(public_key)
 AND s.id=sqlc.arg(grant_id) AND s.person_id=sqlc.arg(person_id)
ON CONFLICT(grant_id) DO UPDATE SET endpoint_hash=excluded.endpoint_hash, subscription=excluded.subscription;

-- name: RemoveDevice :exec
DELETE FROM push_devices WHERE grant_id=$1;

-- name: ExpireDevice :exec
DELETE FROM push_devices WHERE endpoint_hash=$1 AND subscription=$2;

-- name: DuePush :many
SELECT n.person_id,min(n.due_at) AS due
FROM notification_deliveries n JOIN notification_channels c ON c.provider=n.provider AND c.enabled AND NOT c.hidden
JOIN inbox_entries e ON e.id=n.entry_id AND e.item_activity_id IS NOT NULL
LEFT JOIN browser_notification_windows b ON b.person_id=n.person_id
WHERE n.provider='web' AND n.attempts<3 AND n.due_at<=now() AND n.due_at>now()-interval '2 minutes'
AND (b.next_at IS NULL OR b.next_at<=now()) AND EXISTS(
 SELECT FROM push_devices p JOIN oauth_grants s ON s.id=p.grant_id
 WHERE p.person_id=n.person_id AND s.idle_until>now() AND s.expires_at>now())
GROUP BY n.person_id ORDER BY min(n.due_at) LIMIT 50;

-- name: PushDevices :many
SELECT p.endpoint_hash,p.subscription,d.contact,d.sealed_key,d.public_key
FROM push_devices p JOIN oauth_grants s ON s.id=p.grant_id AND s.person_id=p.person_id
JOIN people u ON u.id=p.person_id AND u.active
JOIN person_roles m ON m.person_id=p.person_id
CROSS JOIN delivery_settings d JOIN notification_channels c ON c.provider='web' AND c.enabled AND NOT c.hidden
WHERE p.person_id=$1 AND s.idle_until>now() AND s.expires_at>now()
 AND (sqlc.narg(grant_id)::uuid IS NULL OR p.grant_id=sqlc.narg(grant_id));
-- name: ReminderCandidates :many
-- The assignees of open work due within days of today, wide enough for every time zone, with theirs: each person's own
-- day decides whether they are reminded.
SELECT w.id AS item_id,w.due_date::date AS due_date,a.person_id,u.time_zone,now()::timestamptz AS now
FROM work_items w JOIN project_states s ON s.id=w.state_id JOIN projects p ON p.id=w.project_id
JOIN item_assignees a ON a.item_id=w.id JOIN people u ON u.id=a.person_id
WHERE w.due_date BETWEEN current_date-4 AND current_date+2 AND w.archived_at IS NULL AND p.archived_at IS NULL
 AND s.state_group NOT IN ('completed','cancelled') AND (w.snoozed_until IS NULL OR w.snoozed_until<=now())
 AND u.active AND u.kind='person' AND NOT u.machine AND project_can(w.project_id,a.person_id,'project.read',false)
ORDER BY w.id,a.person_id;

-- name: AddReminder :execrows
-- Notes that a reminder goes out, once: a second kam process that got here first leaves nothing to add.
INSERT INTO item_reminders(item_id,person_id,kind,due_on)
VALUES(sqlc.arg(item_id)::uuid,sqlc.arg(person_id)::uuid,sqlc.arg(kind)::text,sqlc.arg(due_on)::date)
ON CONFLICT DO NOTHING;

-- name: ReminderChange :one
-- The item's change that says it is due, made by kam, which every reminder of that kind and day shares.
WITH found AS (
 SELECT id FROM item_activities WHERE item_id=sqlc.arg(item_id)::uuid AND field='reminder'
  AND new_value=sqlc.arg(kind)::text AND old_value=sqlc.arg(due_on)::date::text ORDER BY id DESC LIMIT 1
), added AS (
 INSERT INTO item_activities(item_id,actor_id,field,old_value,new_value)
 SELECT sqlc.arg(item_id)::uuid,sqlc.arg(actor)::uuid,'reminder',sqlc.arg(due_on)::date::text,sqlc.arg(kind)::text
 WHERE NOT EXISTS(SELECT 1 FROM found) RETURNING id
)
SELECT id FROM found UNION ALL SELECT id FROM added;

-- name: LiveChangeSettings :one
SELECT coalesce(s.show_on_board,true)::boolean AS show_on_board,coalesce(s.sound,false)::boolean AS sound,coalesce(s.sound_minutes,5)::int AS sound_minutes
FROM person_roles m LEFT JOIN live_change_settings s ON s.person_id=m.person_id
WHERE m.person_id=sqlc.arg(person_id)::uuid;

-- name: SetLiveChangeSettings :execrows
INSERT INTO live_change_settings(person_id,show_on_board,sound,sound_minutes)
SELECT m.person_id,sqlc.arg(show_on_board)::boolean,sqlc.arg(sound)::boolean,sqlc.arg(sound_minutes)::int
FROM person_roles m WHERE m.person_id=sqlc.arg(person_id)::uuid
ON CONFLICT(person_id) DO UPDATE SET show_on_board=excluded.show_on_board,sound=excluded.sound,sound_minutes=excluded.sound_minutes;

-- name: SealedPushKey :one
SELECT sealed_key FROM delivery_settings;

-- name: DropPushKey :exec
-- The browsers' subscriptions belong to the key, so they go with it.
WITH devices AS (DELETE FROM push_devices) UPDATE delivery_settings SET public_key='',sealed_key='';

-- name: LeaseChannel :many
-- The due deliveries of a channel to one person. What a rule bundles or a digest holds goes together; what is sent right away goes by
-- item when the channel sends each item apart, else all together. Each attempt waits longer before the next. What
-- waited past expire seconds (0 for never) stays for ExpireChannel. The first attempt marks the entry as told of by an alert.
-- Only item changes: the notes of other kinds go through LeaseNotes.
WITH batch AS (
 SELECT n.person_id,a.item_id,n.attempts,(n.schedule<>'every_minute' OR n.minutes>0) AS bundled FROM notification_deliveries n
 JOIN inbox_entries e ON e.id=n.entry_id JOIN item_activities a ON a.id=e.item_activity_id JOIN person_roles m ON m.person_id=n.person_id
 WHERE n.provider=sqlc.arg(provider)::text AND n.due_at<=now()
  AND (sqlc.arg(expire)::int=0 OR n.due_at>now()-make_interval(secs=>sqlc.arg(expire)::int))
 ORDER BY n.due_at,e.item_activity_id LIMIT 1 FOR NO KEY UPDATE OF m SKIP LOCKED
), leased AS (
UPDATE notification_deliveries n SET attempts=n.attempts+1,due_at=now()+interval '1 minute'*(2^least(8,n.attempts+1))
FROM batch b,inbox_entries e,item_activities a WHERE n.provider=sqlc.arg(provider)::text AND n.person_id=b.person_id
 AND e.id=n.entry_id AND a.id=e.item_activity_id
 AND (n.schedule<>'every_minute' OR n.minutes>0)=b.bundled AND (b.bundled OR NOT sqlc.arg(per_item)::boolean OR a.item_id=b.item_id)
 AND n.due_at<=now() AND n.attempts=b.attempts
 AND (sqlc.arg(expire)::int=0 OR n.due_at>now()-make_interval(secs=>sqlc.arg(expire)::int))
RETURNING n.person_id,n.entry_id,a.id AS activity_id,n.attempts,b.bundled,n.schedule
), told AS (
 UPDATE inbox_entries e SET alerted=true FROM leased l WHERE l.attempts=1 AND e.id=l.entry_id AND NOT e.alerted
)
SELECT person_id,activity_id,attempts,bundled,schedule FROM leased;

-- name: FinishChannel :exec
DELETE FROM notification_deliveries n USING inbox_entries e WHERE n.provider=sqlc.arg(provider)::text AND n.person_id=sqlc.arg(person_id)::uuid
 AND e.id=n.entry_id AND e.item_activity_id=ANY(sqlc.arg(activity_ids)::bigint[]);

-- name: ChannelLater :exec
-- Try again after a while. Not counted, the attempt the lease counted is taken back.
UPDATE notification_deliveries n SET attempts=CASE WHEN sqlc.arg(counted)::boolean THEN n.attempts ELSE greatest(n.attempts-1,0) END,
 due_at=now()+make_interval(secs=>sqlc.arg(after_seconds)::int)
FROM inbox_entries e WHERE n.provider=sqlc.arg(provider)::text AND n.person_id=sqlc.arg(person_id)::uuid
 AND e.id=n.entry_id AND e.item_activity_id=ANY(sqlc.arg(activity_ids)::bigint[]);

-- name: SetChannelReady :exec
-- Whether the channel is set up now. One that is not keeps no item change waiting: it could not send it. The notes of
-- other kinds stay for the note round, which tells their kind that they were not delivered.
WITH dropped AS (
 DELETE FROM notification_deliveries n USING inbox_entries e
 WHERE n.provider=sqlc.arg(provider)::text AND NOT sqlc.arg(ready)::boolean AND e.id=n.entry_id AND e.item_activity_id IS NOT NULL
)
UPDATE notification_channels SET ready=sqlc.arg(ready)::boolean WHERE provider=sqlc.arg(provider)::text AND ready<>sqlc.arg(ready)::boolean;

-- name: AddChannelAccount :exec
-- The channel can reach the person.
INSERT INTO notification_accounts(person_id,provider) VALUES (sqlc.arg(person_id)::uuid,sqlc.arg(provider)::text) ON CONFLICT DO NOTHING;

-- name: DeleteChannelAccount :exec
-- The channel can no longer reach the person, so the item changes waiting for them in it go. Notes stay for their
-- round, which reports them not delivered.
WITH waiting AS (
 DELETE FROM notification_deliveries n USING inbox_entries e WHERE n.provider=sqlc.arg(provider)::text AND n.person_id=sqlc.arg(person_id)::uuid
  AND e.id=n.entry_id AND e.item_activity_id IS NOT NULL
)
DELETE FROM notification_accounts WHERE provider=sqlc.arg(provider)::text AND person_id=sqlc.arg(person_id)::uuid;

-- name: DeleteChannelAccounts :exec
-- The channel reaches nobody, so no item change waits in it. Notes stay for their round, which reports them.
WITH waiting AS (
 DELETE FROM notification_deliveries n USING inbox_entries e WHERE n.provider=sqlc.arg(provider)::text AND e.id=n.entry_id AND e.item_activity_id IS NOT NULL
)
DELETE FROM notification_accounts WHERE provider=sqlc.arg(provider)::text;

-- name: ExpireChannel :exec
-- Item changes only: a note, such as a reminder, never expires.
DELETE FROM notification_deliveries n USING inbox_entries e WHERE n.provider=sqlc.arg(provider)::text
 AND n.due_at<now()-make_interval(secs=>sqlc.arg(expire)::int) AND e.id=n.entry_id AND e.item_activity_id IS NOT NULL;

-- name: PersonEmail :one
SELECT u.email FROM people u JOIN person_roles m ON m.person_id=u.id WHERE u.id=$1 AND u.active;

-- name: ChannelNotices :many
-- The changes to send (pending): still waiting for the channel and not seen. Otherwise the changes a message already
-- showed, which an edit shows again. Access is checked now, not when the change was made. The change as it was
-- stored comes too, to tell a run of changes in one line.
SELECT h.id AS activity_id,w.id AS item_id,p.key AS project_key,w.number,w.title,st.name AS state,st.state_group,st.icon AS state_icon,w.priority,ARRAY(SELECT l.icon||':'||l.name FROM labels l JOIN item_labels il ON il.label_id=l.id
 WHERE il.item_id=w.id ORDER BY l.position,l.name)::text[] AS labels,
 assignee_names(w.id)::text AS assignee,coalesce(w.due_date::text,'')::text AS due_date,coalesce(m.name,'')::text AS module,coalesce(c.name,'')::text AS cycle,
 CASE WHEN h.field IN ('assignee','also assigned') AND h.new_value<>person.id::text THEN 'assignees' WHEN h.field='blocked' THEN h.new_value WHEN h.field='reminder' THEN h.new_value WHEN h.field='comment edited' THEN 'comment' ELSE h.field END::text AS field,u.name::text AS actor_name,(CASE WHEN h.field='reaction' THEN h.new_value ELSE '' END)::text AS reaction,h.created_at AS at,coalesce(changed.name,'')::text AS changed_state,coalesce(changed.icon,'')::text AS changed_icon,
 CASE WHEN h.field='priority' THEN coalesce(h.old_value,'') ELSE '' END::text AS prior_priority,
 CASE WHEN h.field='priority' THEN h.new_value ELSE '' END::text AS next_priority,
 CASE WHEN h.field IN ('comment','comment edited','reaction') THEN left(coalesce((SELECT c.body FROM item_comments c WHERE c.id=h.comment_id AND c.deleted_at IS NULL),''),3000) ELSE '' END::text AS comment,
 (person.id=ANY(h.mentions))::boolean AS mentioned,
 project_can(p.id,person.id,'items.write',false) AS can_edit,
 h.field AS activity_field,coalesce(h.old_value,'')::text AS activity_old,h.new_value AS activity_new
FROM people person
JOIN person_roles wm ON wm.person_id=person.id
JOIN item_activities h ON h.id=ANY(sqlc.arg(activity_ids)::bigint[]) JOIN people u ON u.id=h.actor_id
LEFT JOIN inbox_entries e ON e.recipient_id=person.id AND e.item_activity_id=h.id
JOIN work_items w ON w.id=h.item_id JOIN projects p ON p.id=w.project_id
JOIN project_states st ON st.id=w.state_id
LEFT JOIN modules m ON m.id=w.module_id LEFT JOIN cycles c ON c.id=w.cycle_id
LEFT JOIN project_states changed ON h.field='state' AND changed.project_id=p.id AND changed.id::text=h.new_value
WHERE person.id=sqlc.arg(person_id)::uuid AND person.active
 AND (sqlc.arg(provider)::text='' OR e.recipient_id IS NOT NULL AND e.read_at IS NULL AND EXISTS(SELECT 1 FROM notification_deliveries n
  WHERE n.provider=sqlc.arg(provider)::text AND n.entry_id=e.id))
 AND project_can(p.id,person.id,'project.read',false)
ORDER BY h.created_at,h.id;

-- name: ChannelFor :one
-- The channel as it stands for one person: switched on, shown, and whether they have their account there.
SELECT c.enabled,c.hidden,c.needs_account,
 EXISTS(SELECT 1 FROM notification_accounts a WHERE a.person_id=sqlc.arg(person)::uuid AND a.provider=c.provider)::boolean AS has_account
FROM notification_channels c WHERE c.provider=sqlc.arg(provider)::text;

-- name: ChannelRows :many
SELECT provider,hidden,enabled FROM notification_channels;

-- name: SwitchChannel :execrows
-- Root's switch of a channel. Off, the item changes waiting in it are dropped; notes stay for their round, which
-- reports them.
WITH switched AS (
 UPDATE notification_channels SET enabled=sqlc.arg(enabled)::boolean
 WHERE provider=sqlc.arg(provider)::text AND NOT keeps AND NOT hidden RETURNING provider
), dropped AS (
 DELETE FROM notification_deliveries n USING switched s,inbox_entries e
 WHERE n.provider=s.provider AND NOT sqlc.arg(enabled)::boolean AND e.id=n.entry_id AND e.item_activity_id IS NOT NULL
)
SELECT provider FROM switched;

-- name: SaveChannel :exec
-- What the channel declares in code. A channel that comes back is shown again.
INSERT INTO notification_channels(provider,hidden,keeps,needs_account,least_minutes,gather_seconds,bundle,digests)
VALUES(sqlc.arg(provider)::text,false,sqlc.arg(keeps)::boolean,sqlc.arg(needs_account)::boolean,sqlc.arg(least_minutes)::int,
 sqlc.arg(gather_seconds)::int,sqlc.arg(bundle)::text,sqlc.arg(digests)::text[])
ON CONFLICT(provider) DO UPDATE SET hidden=false,keeps=excluded.keeps,needs_account=excluded.needs_account,
 least_minutes=excluded.least_minutes,gather_seconds=excluded.gather_seconds,bundle=excluded.bundle,digests=excluded.digests;

-- name: HideChannels :exec
-- Channels whose provider is gone: not shown, nothing sent, and what waited in them is dropped, notes too: no round
-- reaches a channel that is not registered. What people set stays for when the provider is back.
WITH hidden AS (
 UPDATE notification_channels SET hidden=true WHERE NOT hidden AND provider<>ALL(sqlc.arg(registered)::text[]) RETURNING provider
)
DELETE FROM notification_deliveries n USING hidden h WHERE n.provider=h.provider;

-- name: AddDefaultPlace :one
INSERT INTO notification_channel_settings(person_id,provider,reminders) VALUES(NULL,sqlc.arg(provider)::text,sqlc.arg(reminders)::boolean) RETURNING id;

-- name: CancelUndoneMessages :exec
-- Whoever has not been told about a change does not hear about its undo either. Reassigning back is never announced.
-- The posts waiting for linked conversations go the same way (externalconversations.CancelUndone).
WITH people_waiting AS (
 DELETE FROM notification_deliveries n USING inbox_entries e
 WHERE e.id=n.entry_id AND e.item_activity_id=ANY(sqlc.arg(undone)::bigint[]) RETURNING n.person_id,n.provider
)
DELETE FROM notification_deliveries n USING inbox_entries e WHERE e.id=n.entry_id AND e.item_activity_id=ANY(sqlc.arg(reverted)::bigint[])
 AND (EXISTS(SELECT 1 FROM people_waiting p WHERE p.person_id=n.person_id AND p.provider=n.provider)
  OR EXISTS(SELECT 1 FROM item_activities h WHERE h.id=e.item_activity_id AND h.field='assignee'));

-- name: SendEntry :exec
-- What goes out of an entry that is not an item change, such as a reminder run: to these channels at that time (the
-- database's now without one), each tried afresh; what waited for it in other channels goes.
WITH dropped AS (
 DELETE FROM notification_deliveries WHERE entry_id=sqlc.arg(entry)::bigint AND provider<>ALL(sqlc.arg(providers)::text[])
)
INSERT INTO notification_deliveries(entry_id,person_id,provider,due_at,batch_started,minutes,schedule)
SELECT e.id,e.recipient_id,c.provider,coalesce(sqlc.narg(due_at)::timestamptz,now()),now(),NULL,'every_minute'
FROM inbox_entries e JOIN person_roles m ON m.person_id=e.recipient_id
JOIN notification_channels c ON c.provider=ANY(sqlc.arg(providers)::text[])
WHERE e.id=sqlc.arg(entry)::bigint AND e.recipient_id=sqlc.arg(person)::uuid AND e.item_activity_id IS NULL
ON CONFLICT(entry_id,provider) DO UPDATE SET due_at=excluded.due_at,attempts=0,batch_started=excluded.batch_started;

-- name: LeaseNotes :many
-- The due notes of a channel: what waits of entries that are not item changes, each sent on its own. Each attempt waits
-- longer before the next, as LeaseChannel's. The first attempt marks the entry as told of by an alert.
WITH due AS (
 SELECT n.entry_id FROM notification_deliveries n JOIN inbox_entries e ON e.id=n.entry_id
 WHERE n.provider=sqlc.arg(provider)::text AND n.due_at<=now() AND e.item_activity_id IS NULL
 ORDER BY n.due_at,n.entry_id LIMIT sqlc.arg(max)::int FOR UPDATE OF n SKIP LOCKED
), leased AS (
 UPDATE notification_deliveries n SET attempts=n.attempts+1,due_at=now()+interval '1 minute'*(2^least(8,n.attempts+1))
 FROM due WHERE n.entry_id=due.entry_id AND n.provider=sqlc.arg(provider)::text
 RETURNING n.entry_id,n.person_id,n.attempts
), told AS (
 UPDATE inbox_entries e SET alerted=true FROM leased l WHERE l.attempts=1 AND e.id=l.entry_id AND NOT e.alerted
)
SELECT l.entry_id,l.person_id,l.attempts,e.kind FROM leased l JOIN inbox_entries e ON e.id=l.entry_id ORDER BY l.entry_id;

-- name: FinishNote :exec
DELETE FROM notification_deliveries WHERE entry_id=sqlc.arg(entry)::bigint AND provider=sqlc.arg(provider)::text;

-- name: NoteLater :exec
-- Try again after a while. Not counted, the attempt the lease counted is taken back.
UPDATE notification_deliveries SET attempts=CASE WHEN sqlc.arg(counted)::boolean THEN attempts ELSE greatest(attempts-1,0) END,
 due_at=now()+make_interval(secs=>sqlc.arg(after_seconds)::int)
WHERE entry_id=sqlc.arg(entry)::bigint AND provider=sqlc.arg(provider)::text;
