-- name: SaveSlackCommentMessage :exec
-- Core handed the comment as a change to post just before, so it is a comment.
INSERT INTO slack_comment_messages(comment_id,team_id,channel_id,message_ts,thread_ts)
SELECT sqlc.arg(comment_id)::bigint,c.team_id,sqlc.arg(channel_id)::text,sqlc.arg(message_ts)::text,sqlc.arg(thread_ts)::text
FROM slack_workspace_connections c ON CONFLICT DO NOTHING;
