-- name: SlackMessagesOfComment :many
SELECT m.channel_id,m.message_ts,c.encrypted_token FROM slack_comment_messages m
JOIN slack_workspace_connections c ON c.team_id=m.team_id AND c.disconnected_at IS NULL
WHERE m.comment_id=sqlc.arg(comment_id)::bigint ORDER BY m.message_ts LIMIT 10;

-- name: SlackCommentOfMessage :one
SELECT m.comment_id FROM slack_comment_messages m
WHERE m.team_id=sqlc.arg(team_id)::text AND m.channel_id=sqlc.arg(channel_id)::text AND m.message_ts=sqlc.arg(message_ts)::text
ORDER BY m.comment_id LIMIT 1;
