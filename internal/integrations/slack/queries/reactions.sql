-- name: SlackMessagesOfComment :many
-- Where a comment is in Slack: the messages it was posted as or made from, in tracked threads.
SELECT m.channel_id,m.message_ts,c.encrypted_token FROM slack_comment_messages m
JOIN slack_workspace_connections c ON c.team_id=m.team_id
WHERE m.comment_id=sqlc.arg(comment_id)::bigint ORDER BY m.message_ts LIMIT 10;

-- name: SlackCommentOfMessage :one
-- The comment that a Slack message was posted as or made from.
SELECT m.comment_id FROM slack_comment_messages m
WHERE m.team_id=sqlc.arg(team_id)::text AND m.channel_id=sqlc.arg(channel_id)::text AND m.message_ts=sqlc.arg(message_ts)::text
ORDER BY m.comment_id LIMIT 1;
