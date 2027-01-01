-- The channels kam knows of, for the Discussions page. A channel is seen by its members, and by who manages
-- discussions, who reads its name, settings and members without being one.

-- name: ListChannels :many
SELECT x.id,x.source,x.name,x.sync,x.archived_at,x.unreachable_at,x.importing,x.member
FROM (
 SELECT c.id,c.source,c.name,c.sync,c.archived_at,c.unreachable_at,(c.import_due_at IS NOT NULL)::boolean AS importing,
  EXISTS(SELECT 1 FROM discussion_members dm JOIN people me ON me.id=sqlc.arg(actor)::uuid AND me.active
   LEFT JOIN discussion_people dp ON dp.id=dm.discussion_person_id
   WHERE dm.channel_id=c.id AND (dm.person_id=me.id OR dp.person_id=me.id
    AND (c.archived_at IS NOT NULL OR NOT c.source=ANY(sqlc.arg(connected)::text[]) OR c.members_synced_at>now()-interval '24 hours')))::boolean AS member
 FROM discussion_channels c WHERE c.kind='external'
) x
WHERE x.member OR can(sqlc.arg(actor)::uuid,'discussions.manage')
ORDER BY lower(x.name),x.id LIMIT 1000;

-- name: GetChannel :one
SELECT x.id,x.source,x.workspace,x.key,x.name,x.sync,x.keep_days,x.keep_files,x.import_days,x.import_due_at,x.members_synced_at,x.unreachable_at,x.archived_at,x.member,
 x.members,x.messages,x.oldest_at,x.synced_threads,x.subscribed_items,x.linked_items
FROM (
 SELECT c.id,c.source,c.workspace,c.key,c.name,c.sync,c.keep_days,c.keep_files,c.import_days,c.import_due_at,c.members_synced_at,c.unreachable_at,c.archived_at,
  EXISTS(SELECT 1 FROM discussion_members dm JOIN people me ON me.id=sqlc.arg(actor)::uuid AND me.active
   LEFT JOIN discussion_people dp ON dp.id=dm.discussion_person_id
   WHERE dm.channel_id=c.id AND (dm.person_id=me.id OR dp.person_id=me.id
    AND (c.archived_at IS NOT NULL OR NOT c.source=ANY(sqlc.arg(connected)::text[]) OR c.members_synced_at>now()-interval '24 hours')))::boolean AS member,
  (SELECT count(DISTINCT coalesce(dm.person_id,dp.person_id,dp.id)) FROM discussion_members dm
   LEFT JOIN discussion_people dp ON dp.id=dm.discussion_person_id WHERE dm.channel_id=c.id)::bigint AS members,
  (SELECT count(*) FROM discussion_messages g WHERE g.channel_id=c.id)::bigint AS messages,
  (SELECT min(g.sent_at) FROM discussion_messages g WHERE g.channel_id=c.id)::timestamptz AS oldest_at,
  (SELECT count(DISTINCT l.thread_key) FROM item_discussion_links l WHERE l.channel_id=c.id AND l.thread_key<>'')::bigint AS synced_threads,
  (SELECT count(DISTINCT s.item_id) FROM item_subscriptions s WHERE s.channel_id=c.id AND s.stopped_at IS NULL)::bigint AS subscribed_items,
  (SELECT count(*) FROM (SELECT l.item_id FROM item_discussion_links l WHERE l.channel_id=c.id
   UNION SELECT s.item_id FROM item_subscriptions s WHERE s.channel_id=c.id AND s.stopped_at IS NULL) linked)::bigint AS linked_items
 FROM discussion_channels c WHERE c.id=sqlc.arg(channel_id)::uuid AND c.kind='external'
) x
WHERE x.member OR can(sqlc.arg(actor)::uuid,'discussions.manage');

-- name: GetManagedChannel :one
-- A channel as someone who manages discussions changes it; nothing for anyone else.
SELECT c.id,c.source,c.workspace,c.key,c.name,c.sync,c.import_days,(c.archived_at IS NOT NULL)::boolean AS archived
FROM discussion_channels c
WHERE c.id=sqlc.arg(channel_id)::uuid AND c.kind='external' AND can(sqlc.arg(actor)::uuid,'discussions.manage');

-- name: ListProviderChannelKeys :many
-- The provider's channels that are here already, in the workspace it is connected to now.
SELECT c.key FROM discussion_channels c WHERE c.source=sqlc.arg(provider)::text AND c.archived_at IS NULL;

-- name: GetArchivedChannel :one
-- The archived channel of a place in a workspace: adding that channel again brings it back. One whose workspace was
-- never learned counts for the workspace that reaches its key now.
SELECT c.id FROM discussion_channels c
WHERE c.source=sqlc.arg(provider)::text AND c.key=sqlc.arg(channel)::text AND c.archived_at IS NOT NULL
 AND (c.workspace=sqlc.arg(workspace)::text OR c.workspace='')
ORDER BY (c.workspace=''),c.created_at LIMIT 1;

-- name: ListArchivedProviderChannels :many
-- The provider's archived channels, to tell which of them it reaches again.
SELECT c.id,c.workspace,c.key FROM discussion_channels c
WHERE c.source=sqlc.arg(provider)::text AND c.kind='external' AND c.archived_at IS NOT NULL
ORDER BY (c.workspace=''),c.created_at;

-- name: AddChannel :one
INSERT INTO discussion_channels(kind,source,workspace,key,name,created_by)
VALUES ('external',sqlc.arg(provider)::text,sqlc.arg(workspace)::text,sqlc.arg(channel)::text,sqlc.arg(name)::text,sqlc.arg(actor)::uuid)
RETURNING id;

-- name: SetChannelSync :exec
-- Stored messages stay whatever sync becomes. Earlier messages are brought in whenever the whole channel is asked
-- for with days to bring in, also when they were brought in before: what is stored already is read again. With no
-- days an import that runs goes on, and none runs once it is not the whole channel. Files that wait to be fetched
-- are left out once the channel keeps none.
WITH skipped AS (
 UPDATE discussion_message_files f SET skipped='off',due_at=NULL FROM discussion_messages m
 WHERE m.id=f.message_id AND m.channel_id=sqlc.arg(channel_id)::uuid AND f.due_at IS NOT NULL AND NOT sqlc.narg(keep_files)::boolean
)
UPDATE discussion_channels c SET sync=sqlc.arg(sync)::text,keep_days=sqlc.narg(keep_days)::int,keep_files=coalesce(sqlc.narg(keep_files)::boolean,c.keep_files),archived_at=NULL,
 import_days=CASE WHEN sqlc.arg(sync)::text='channel' AND c.sync='channel' AND sqlc.arg(import_days)::int=0 THEN c.import_days ELSE sqlc.arg(import_days)::int END,
 import_cursor=CASE WHEN sqlc.arg(sync)::text='channel' AND (c.sync<>'channel' OR sqlc.arg(import_days)::int>0) THEN NULL
  WHEN sqlc.arg(sync)::text='channel' THEN c.import_cursor END,
 import_due_at=CASE WHEN sqlc.arg(sync)::text='channel' AND sqlc.arg(import_days)::int>0 THEN now()
  WHEN sqlc.arg(sync)::text='channel' THEN c.import_due_at END
WHERE c.id=sqlc.arg(channel_id)::uuid;

-- name: StopChannelSync :one
-- The whole channel is no longer stored, as someone who manages discussions asks from the channel itself. Its linked
-- threads stay synced, and stored messages stay. stopped is 0 when the whole channel was not stored.
WITH stopped AS (
 UPDATE discussion_channels c SET import_due_at=NULL,import_cursor=NULL,
  sync=CASE WHEN EXISTS(SELECT 1 FROM item_discussion_links l WHERE l.channel_id=c.id AND l.thread_key<>'') THEN 'thread' ELSE 'off' END
 WHERE c.source=sqlc.arg(provider)::text AND c.key=sqlc.arg(channel)::text AND c.archived_at IS NULL AND c.sync='channel'
  AND can(sqlc.arg(actor)::uuid,'discussions.manage')
 RETURNING c.id
)
SELECT can(sqlc.arg(actor)::uuid,'discussions.manage')::boolean AS allowed,(SELECT count(*) FROM stopped)::bigint AS stopped;

-- name: SetArchivedChannelSettings :exec
UPDATE discussion_channels SET keep_days=sqlc.narg(keep_days)::int,keep_files=coalesce(sqlc.narg(keep_files)::boolean,keep_files) WHERE id=sqlc.arg(channel_id)::uuid;

-- name: ArchiveChannel :exec
-- Read-only from now on: nothing is read from the provider, files included, and nothing is posted there, so its
-- subscriptions stop and what waits for them is dropped.
WITH archived AS (
 UPDATE discussion_channels c SET archived_at=now(),sync='off',import_due_at=NULL,import_cursor=NULL
 WHERE c.id=sqlc.arg(channel_id)::uuid AND c.archived_at IS NULL RETURNING c.id
), waiting AS (
 UPDATE item_discussion_links l SET import_due_at=NULL,import_cursor=NULL FROM archived WHERE l.channel_id=archived.id AND l.import_due_at IS NOT NULL
), files AS (
 UPDATE discussion_message_files f SET skipped='off',due_at=NULL FROM discussion_messages m,archived
 WHERE m.id=f.message_id AND m.channel_id=archived.id AND f.due_at IS NOT NULL
), dropped AS (
 DELETE FROM discussion_posts x USING archived WHERE x.channel_id=archived.id AND x.sent_at IS NULL AND x.shared_by IS NULL
)
UPDATE item_subscriptions s SET stopped_at=now() FROM archived WHERE s.channel_id=archived.id AND s.stopped_at IS NULL;

-- name: GetArchivedPlace :one
-- The archived channel that a place names, for someone who may edit the item that is about to post its changes there.
-- One archived with its workspace is that channel only while the same workspace is connected; with no workspace given,
-- only one archived by hand, or one whose workspace was never learned, is.
SELECT c.id FROM discussion_channels c
WHERE c.source=sqlc.arg(provider)::text AND c.key=sqlc.arg(channel)::text AND c.archived_at IS NOT NULL
 AND (c.workspace IN ('',sqlc.arg(workspace)::text) OR sqlc.arg(workspace)::text='' AND c.unreachable_at IS NULL)
 AND EXISTS(SELECT 1 FROM work_items w WHERE w.id=sqlc.arg(item_id)::uuid AND project_can(w.project_id,sqlc.arg(actor)::uuid,'items.write',false))
ORDER BY (c.workspace=''),c.created_at LIMIT 1;

-- name: RestoreChannel :exec
-- An archived channel comes back keeping nothing new. When a row was made for it meanwhile, which is merged into it
-- next, it takes what that row keeps, and the updates that are on there win over those that archiving stopped here.
-- Its members are confirmed again before those of the provider read it.
WITH twin AS (
 SELECT t.* FROM discussion_channels c JOIN discussion_channels t ON t.source=c.source AND t.key=c.key AND t.id<>c.id AND t.archived_at IS NULL
 WHERE c.id=sqlc.arg(channel_id)::uuid ORDER BY t.created_at LIMIT 1
), replaced AS (
 DELETE FROM item_subscriptions s USING twin,item_subscriptions o
 WHERE s.channel_id=sqlc.arg(channel_id)::uuid AND s.stopped_at IS NOT NULL
  AND o.channel_id=twin.id AND o.item_id=s.item_id AND o.thread_key=s.thread_key AND o.stopped_at IS NULL
)
UPDATE discussion_channels c SET archived_at=NULL,members_synced_at=NULL,sync=coalesce(twin.sync,'off'),
 keep_days=CASE WHEN twin.id IS NULL THEN c.keep_days ELSE twin.keep_days END,keep_files=coalesce(twin.keep_files,c.keep_files),
 import_days=coalesce(twin.import_days,c.import_days),import_cursor=twin.import_cursor,import_due_at=twin.import_due_at
FROM discussion_channels self LEFT JOIN twin ON true
WHERE self.id=sqlc.arg(channel_id)::uuid AND c.id=self.id AND c.archived_at IS NOT NULL;

-- name: GetChannelTwin :one
-- The row made for the same channel of the provider while this one was archived, when something of it was linked.
SELECT t.id FROM discussion_channels c JOIN discussion_channels t ON t.source=c.source AND t.key=c.key AND t.id<>c.id AND t.archived_at IS NULL
WHERE c.id=sqlc.arg(channel_id)::uuid ORDER BY t.created_at LIMIT 1;

-- name: MoveChannelRows :exec
-- What hangs on the twin moves to the channel that comes back, unless it is there already.
WITH links AS (
 UPDATE item_discussion_links l SET channel_id=sqlc.arg(channel_id)::uuid WHERE l.channel_id=sqlc.arg(twin_id)::uuid
  AND NOT EXISTS(SELECT 1 FROM item_discussion_links o WHERE o.channel_id=sqlc.arg(channel_id)::uuid AND o.item_id=l.item_id AND o.thread_key=l.thread_key AND o.message_key=l.message_key)
), subscriptions AS (
 UPDATE item_subscriptions s SET channel_id=sqlc.arg(channel_id)::uuid WHERE s.channel_id=sqlc.arg(twin_id)::uuid
  AND NOT EXISTS(SELECT 1 FROM item_subscriptions o WHERE o.channel_id=sqlc.arg(channel_id)::uuid AND o.item_id=s.item_id AND o.thread_key=s.thread_key)
), posts AS (
 UPDATE discussion_posts x SET channel_id=sqlc.arg(channel_id)::uuid WHERE x.channel_id=sqlc.arg(twin_id)::uuid
  AND NOT EXISTS(SELECT 1 FROM discussion_posts o WHERE o.channel_id=sqlc.arg(channel_id)::uuid AND o.item_id=x.item_id AND o.thread_key=x.thread_key AND o.activity_id=x.activity_id)
), members AS (
 UPDATE discussion_members m SET channel_id=sqlc.arg(channel_id)::uuid WHERE m.channel_id=sqlc.arg(twin_id)::uuid AND m.person_id IS NOT NULL
  AND NOT EXISTS(SELECT 1 FROM discussion_members o WHERE o.channel_id=sqlc.arg(channel_id)::uuid AND o.person_id=m.person_id)
)
UPDATE discussion_messages g SET channel_id=sqlc.arg(channel_id)::uuid WHERE g.channel_id=sqlc.arg(twin_id)::uuid
 AND NOT EXISTS(SELECT 1 FROM discussion_messages o WHERE o.channel_id=sqlc.arg(channel_id)::uuid AND o.key=g.key);

-- name: DeleteChannel :exec
DELETE FROM discussion_channels WHERE id=sqlc.arg(channel_id)::uuid;

-- name: SetChannelFacts :exec
-- What the provider says of a channel now. Its workspace is filled once, unless another row holds that place.
UPDATE discussion_channels c SET name=CASE WHEN sqlc.arg(name)::text<>'' THEN sqlc.arg(name)::text ELSE c.name END,
 workspace=CASE WHEN c.workspace='' AND sqlc.arg(workspace)::text<>'' AND NOT EXISTS(SELECT 1 FROM discussion_channels o
   WHERE o.source=c.source AND o.workspace=sqlc.arg(workspace)::text AND o.key=c.key) THEN sqlc.arg(workspace)::text ELSE c.workspace END,
 unreachable_at=CASE WHEN sqlc.arg(unreachable)::boolean THEN coalesce(c.unreachable_at,now()) END
WHERE c.id=sqlc.arg(channel_id)::uuid;

-- name: GetChannelPlace :one
SELECT c.source,c.key FROM discussion_channels c WHERE c.id=sqlc.arg(channel_id)::uuid;
