-- name: LeaseSlackThreadPosts :many
WITH next AS (
 SELECT x.thread_id FROM slack_thread_posts x WHERE x.sent_at IS NULL AND x.due_at<=now() ORDER BY x.due_at LIMIT 1 FOR UPDATE SKIP LOCKED
)
UPDATE slack_thread_posts x SET attempts=x.attempts+1,due_at=now()+interval '1 minute'*(2^(x.attempts+1))
FROM next WHERE x.thread_id=next.thread_id AND x.sent_at IS NULL AND x.due_at<=now()+interval '20 seconds'
RETURNING x.thread_id,x.activity_id,x.attempts;

-- name: SlackThreadPosts :many
-- Where the posts of a thread go, and who turned updates on or shared each one. Core leaves out what they may no
-- longer see.
SELECT t.channel_id,t.thread_ts,c.encrypted_token,t.item_id,x.activity_id,coalesce(x.shared_by,t.updates_by)::uuid AS sharer_id
FROM slack_thread_posts x JOIN slack_item_threads t ON t.id=x.thread_id
JOIN slack_workspace_connections c ON c.team_id=t.team_id
WHERE x.thread_id=sqlc.arg(thread_id)::uuid AND x.activity_id=ANY(sqlc.arg(activity_ids)::bigint[]) AND x.sent_at IS NULL
 AND coalesce(x.shared_by,t.updates_by) IS NOT NULL;

-- name: FinishSlackThreadPosts :exec
-- Delivered comments are kept, so the same one is not shared to a thread twice.
WITH kept AS (
 UPDATE slack_thread_posts x SET sent_at=now() WHERE x.thread_id=sqlc.arg(thread_id)::uuid AND x.activity_id=ANY(sqlc.arg(activity_ids)::bigint[])
  AND x.shared_by IS NOT NULL AND sqlc.arg(delivered)::boolean
)
DELETE FROM slack_thread_posts d WHERE d.thread_id=sqlc.arg(thread_id)::uuid AND d.activity_id=ANY(sqlc.arg(activity_ids)::bigint[])
 AND (d.shared_by IS NULL OR NOT sqlc.arg(delivered)::boolean);

-- name: SetSlackThreadUpdates :exec
WITH dropped AS (
 DELETE FROM slack_thread_posts x WHERE x.thread_id=sqlc.arg(thread_id)::uuid AND x.shared_by IS NULL AND sqlc.narg(updates_by)::uuid IS NULL
)
UPDATE slack_item_threads t SET updates_by=sqlc.narg(updates_by)::uuid WHERE t.id=sqlc.arg(thread_id)::uuid;

-- name: SaveSlackCommentMessage :exec
-- The comment was read from the thread's posts just before, so it is a comment.
INSERT INTO slack_comment_messages(comment_id,team_id,channel_id,message_ts,thread_ts)
SELECT sqlc.arg(comment_id)::bigint,c.team_id,sqlc.arg(channel_id)::text,sqlc.arg(message_ts)::text,sqlc.arg(thread_ts)::text
FROM slack_workspace_connections c ON CONFLICT DO NOTHING;
