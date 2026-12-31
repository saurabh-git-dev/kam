-- The background work of discussions: bringing in the earlier messages of a channel or a thread that waits, and the
-- hourly look at each channel.

-- name: ClaimChannelImport :one
-- The next channel that waits for earlier messages. Claiming it moves it five minutes on, so a round that dies is
-- taken up again, and several kam processes do not bring in the same page.
UPDATE discussion_channels c SET import_due_at=now()+interval '5 minutes'
WHERE c.id=(SELECT w.id FROM discussion_channels w WHERE w.import_due_at<=now() AND w.archived_at IS NULL
 ORDER BY w.import_due_at LIMIT 1 FOR UPDATE SKIP LOCKED)
RETURNING c.id,c.source,c.key,c.sync,c.import_days,coalesce(c.import_cursor,'')::text AS cursor;

-- name: FinishChannelImport :exec
-- With a cursor the next page waits for as long as the provider asked; without one the import is over.
UPDATE discussion_channels SET import_cursor=nullif(sqlc.arg(cursor)::text,''),
 import_due_at=CASE WHEN sqlc.arg(cursor)::text<>'' THEN now()+make_interval(secs=>sqlc.arg(wait_seconds)::float8) END
WHERE id=sqlc.arg(channel_id)::uuid AND import_due_at IS NOT NULL;

-- name: ClaimThreadImport :one
-- The next synced thread that waits for its earlier messages, claimed as a channel is.
UPDATE item_discussion_links l SET import_due_at=now()+interval '5 minutes'
FROM discussion_channels c
WHERE c.id=l.channel_id AND l.id=(SELECT w.id FROM item_discussion_links w JOIN discussion_channels wc ON wc.id=w.channel_id
 WHERE w.import_due_at<=now() AND wc.archived_at IS NULL ORDER BY w.import_due_at LIMIT 1 FOR UPDATE OF w SKIP LOCKED)
RETURNING l.id,l.channel_id,l.thread_key,l.synced,c.source,c.key,coalesce(l.import_cursor,'')::text AS cursor;

-- name: FinishThreadImport :exec
UPDATE item_discussion_links SET import_cursor=nullif(sqlc.arg(cursor)::text,''),
 import_due_at=CASE WHEN sqlc.arg(cursor)::text<>'' THEN now()+make_interval(secs=>sqlc.arg(wait_seconds)::float8) END
WHERE id=sqlc.arg(link_id)::bigint AND import_due_at IS NOT NULL;

-- name: GetUnconfirmedChannel :one
-- A channel whose members its provider was never asked for, such as one made by linking a thread of it: until then
-- nobody reads it. One the provider does not reach waits for the hourly look instead.
SELECT c.id,c.source,c.key FROM discussion_channels c
WHERE c.members_synced_at IS NULL AND c.unreachable_at IS NULL AND c.archived_at IS NULL AND c.kind='external'
 AND c.source=ANY(sqlc.arg(connected)::text[])
ORDER BY c.created_at LIMIT 1;

-- name: ListChannelsToRefresh :many
-- The channels of a provider in the workspace it is connected to now.
SELECT c.id,c.key FROM discussion_channels c
WHERE c.source=sqlc.arg(provider)::text AND c.archived_at IS NULL AND c.kind='external' ORDER BY c.created_at;
