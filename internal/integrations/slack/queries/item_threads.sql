-- What the web app shows of an item's Slack threads. Core keeps the links and says what the person may do with the
-- item; Slack shows a thread only to who is in its channel.

-- name: SlackMember :one
-- The person's Slack account in the connected workspace, with the bot's token to look at channels as them.
SELECT link.slack_user_id,c.encrypted_token FROM slack_account_links link
JOIN slack_workspace_connections c ON c.team_id=link.team_id AND c.disconnected_at IS NULL
WHERE link.person_id=sqlc.arg(actor)::uuid;

-- name: SlackCommentMessages :many
-- The Slack messages of comments, in the workspace where the person has a Slack account. Core gave the activity of the
-- item, its comments among it.
SELECT m.comment_id,m.channel_id,m.message_ts,m.thread_ts,link.slack_user_id,c.encrypted_token
FROM slack_comment_messages m
JOIN slack_workspace_connections c ON c.team_id=m.team_id AND c.disconnected_at IS NULL
JOIN slack_account_links link ON link.team_id=m.team_id AND link.person_id=sqlc.arg(actor)::uuid
WHERE m.comment_id=ANY(sqlc.arg(activity_ids)::bigint[])
ORDER BY m.comment_id DESC,m.message_ts LIMIT 200;
