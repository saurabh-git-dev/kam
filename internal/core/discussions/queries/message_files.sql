-- The files of stored messages. A file waits while it has no stored file, no reason in skipped and a time in due_at;
-- it is stored once file_id is set; else skipped says why kam does not have it.

-- name: DeleteAbsentMessageFiles :exec
-- The files that the messages no longer have at their provider.
DELETE FROM discussion_message_files f USING discussion_messages m
WHERE m.id=f.message_id AND m.channel_id=sqlc.arg(channel_id)::uuid AND m.key=ANY(sqlc.arg(message_keys)::text[])
 AND NOT EXISTS(SELECT 1 FROM (SELECT unnest(sqlc.arg(file_messages)::text[]) AS message,unnest(sqlc.arg(file_keys)::text[]) AS key) x
  WHERE x.message=m.key AND x.key=f.key);

-- name: SaveMessageFiles :exec
-- The files of messages that are stored. A stored file stays as it is. One that waits goes on waiting, unless its
-- provider has no content for it any more. With again, as for earlier messages brought in, every file that is not
-- stored is looked at afresh.
WITH x AS (
 SELECT unnest(sqlc.arg(messages)::text[]) AS message,unnest(sqlc.arg(keys)::text[]) AS key,unnest(sqlc.arg(positions)::int[]) AS position,
  unnest(sqlc.arg(names)::text[]) AS name,unnest(sqlc.arg(sizes)::bigint[]) AS size_bytes,unnest(sqlc.arg(media_types)::text[]) AS media_type,
  unnest(sqlc.arg(reasons)::text[]) AS reason
), seen AS (
 SELECT m.id AS message_id,x.key,x.position,x.name,x.size_bytes,x.media_type,CASE WHEN c.keep_files THEN x.reason ELSE 'off' END AS skipped
 FROM x JOIN discussion_messages m ON m.channel_id=sqlc.arg(channel_id)::uuid AND m.key=x.message JOIN discussion_channels c ON c.id=m.channel_id
)
INSERT INTO discussion_message_files AS f(message_id,key,position,name,size_bytes,media_type,skipped,due_at)
SELECT s.message_id,s.key,s.position,s.name,s.size_bytes,s.media_type,s.skipped,CASE WHEN s.skipped='' THEN now() END FROM seen s
ON CONFLICT(message_id,key) DO UPDATE SET position=excluded.position,
 name=excluded.name,
 size_bytes=CASE WHEN f.file_id IS NULL THEN excluded.size_bytes ELSE f.size_bytes END,
 media_type=CASE WHEN f.file_id IS NULL THEN excluded.media_type ELSE f.media_type END,
 skipped=CASE WHEN f.file_id IS NULL AND (sqlc.arg(again)::boolean OR f.skipped='' AND excluded.skipped='gone') THEN excluded.skipped ELSE f.skipped END,
 due_at=CASE WHEN f.file_id IS NULL AND (sqlc.arg(again)::boolean OR f.skipped='' AND excluded.skipped='gone') THEN excluded.due_at ELSE f.due_at END,
 attempts=CASE WHEN f.file_id IS NULL AND sqlc.arg(again)::boolean THEN 0 ELSE f.attempts END;

-- name: LeaseMessageFile :one
-- The next file to fetch, of a provider that is connected. The newest message comes first, so the file of a new one
-- does not wait behind those of an import. The lease outlasts the longest download; a failure sets an earlier retry.
UPDATE discussion_message_files f SET attempts=f.attempts+1,due_at=now()+interval '15 minutes'
FROM discussion_messages m,discussion_channels c
WHERE m.id=f.message_id AND c.id=m.channel_id AND f.id=(
 SELECT w.id FROM discussion_message_files w JOIN discussion_messages wm ON wm.id=w.message_id JOIN discussion_channels wc ON wc.id=wm.channel_id
 WHERE w.due_at<=now() AND wc.archived_at IS NULL AND wc.source=ANY(sqlc.arg(connected)::text[])
 ORDER BY wm.sent_at DESC,w.position,w.id LIMIT 1 FOR UPDATE OF w SKIP LOCKED)
RETURNING f.id,f.key,f.name,f.size_bytes,f.attempts,c.source,c.key AS channel,coalesce(m.thread_key,'')::text AS thread_key,coalesce(m.key,'')::text AS message_key;

-- name: RetryMessageFile :exec
UPDATE discussion_message_files SET due_at=now()+attempts*attempts*interval '1 minute' WHERE id=sqlc.arg(id)::bigint AND due_at IS NOT NULL;

-- name: DelayMessageFiles :exec
-- The provider asked kam to wait, which counts as no attempt: the file it was asked for waits that long, and so do
-- the others of the provider.
UPDATE discussion_message_files f SET due_at=now()+make_interval(secs=>sqlc.arg(wait_seconds)::float8),
 attempts=CASE WHEN f.id=sqlc.arg(id)::bigint THEN f.attempts-1 ELSE f.attempts END
FROM discussion_messages m JOIN discussion_channels c ON c.id=m.channel_id
WHERE m.id=f.message_id AND c.source=sqlc.arg(provider)::text
 AND (f.id=sqlc.arg(id)::bigint AND f.due_at IS NOT NULL OR f.due_at<now()+make_interval(secs=>sqlc.arg(wait_seconds)::float8));

-- name: SkipMessageFile :exec
UPDATE discussion_message_files SET skipped=sqlc.arg(reason)::text,due_at=NULL WHERE id=sqlc.arg(id)::bigint AND due_at IS NOT NULL;

-- name: SetStoredMessageFile :execrows
-- No row when the file no longer waits: its message was deleted or edited, or its channel stopped keeping files.
UPDATE discussion_message_files SET file_id=sqlc.arg(file_id)::uuid,size_bytes=sqlc.arg(size_bytes)::bigint,media_type=sqlc.arg(media_type)::text,due_at=NULL
WHERE id=sqlc.arg(id)::bigint AND due_at IS NOT NULL;

-- name: ListMessageFiles :many
-- The files of messages that a query with the person's rights gave.
SELECT f.message_id,f.name,f.size_bytes,f.media_type,f.file_id,f.skipped FROM discussion_message_files f
WHERE f.message_id=ANY(sqlc.arg(message_ids)::bigint[]) ORDER BY f.message_id,f.position,f.id;

-- name: GetReadableMessageFile :one
-- A stored file of a message in a channel that the person reads as a member, by the rule of ListReadableChannels.
SELECT f.file_id::uuid AS id,f.name,f.size_bytes
FROM discussion_message_files f JOIN discussion_messages m ON m.id=f.message_id JOIN discussion_channels c ON c.id=m.channel_id
WHERE f.file_id=sqlc.arg(file_id)::uuid AND c.id=sqlc.arg(channel_id)::uuid
 AND EXISTS(SELECT 1 FROM discussion_members dm JOIN people me ON me.id=sqlc.arg(actor)::uuid AND me.active
  LEFT JOIN discussion_people dp ON dp.id=dm.discussion_person_id
  WHERE dm.channel_id=c.id AND (dm.person_id=me.id OR dp.person_id=me.id
   AND (c.archived_at IS NOT NULL OR NOT c.source=ANY(sqlc.arg(connected)::text[]) OR c.members_synced_at>now()-interval '24 hours')))
LIMIT 1;
