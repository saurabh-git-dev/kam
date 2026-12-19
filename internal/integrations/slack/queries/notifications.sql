-- name: SetSlackNotifications :execrows
-- Core drops what waits for the person first, in the same transaction, when they turn messages off.
UPDATE slack_account_links link SET notify=sqlc.arg(enabled)::boolean
WHERE link.person_id=sqlc.arg(person_id)::uuid;

-- name: SlackRecipient :one
-- The person's Slack account, when they have one in the connected workspace and want its messages.
SELECT link.slack_user_id FROM slack_account_links link
JOIN slack_workspace_connections conn ON conn.team_id=link.team_id
WHERE link.person_id=sqlc.arg(person_id)::uuid AND link.notify;

-- name: SlackItemMessage :one
SELECT slack_user_id,channel,ts,posted_at,activity_ids FROM slack_item_messages
WHERE person_id=sqlc.arg(person_id)::uuid AND item_id=sqlc.arg(item_id)::uuid;

-- name: SaveSlackItemMessage :exec
-- A new message replaces the one before; an edit keeps when it was posted.
INSERT INTO slack_item_messages(person_id,item_id,slack_user_id,channel,ts,activity_ids)
VALUES(sqlc.arg(person_id)::uuid,sqlc.arg(item_id)::uuid,sqlc.arg(slack_user_id)::text,sqlc.arg(channel)::text,sqlc.arg(ts)::text,sqlc.arg(activity_ids)::bigint[])
ON CONFLICT(person_id,item_id) DO UPDATE SET activity_ids=excluded.activity_ids,
 posted_at=CASE WHEN slack_item_messages.ts=excluded.ts THEN slack_item_messages.posted_at ELSE now() END,
 slack_user_id=excluded.slack_user_id,channel=excluded.channel,ts=excluded.ts;
