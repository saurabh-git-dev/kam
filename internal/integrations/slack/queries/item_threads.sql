-- What the web app shows of an item's Slack threads. Core said what the person may do with the item: read it for the
-- lists, edit it for the rest.

-- name: SlackItemThreads :many
-- The threads tracked for an item, in the workspace where the person has a Slack account.
SELECT t.id,t.channel_id,t.thread_ts,t.linked_at,t.linked_by,link.slack_user_id,c.encrypted_token,(t.updates_by IS NOT NULL)::boolean AS updates,
 ARRAY(SELECT x.activity_id FROM slack_thread_posts x WHERE x.thread_id=t.id AND x.shared_by IS NOT NULL)::bigint[] AS shared
FROM slack_item_threads t
JOIN slack_workspace_connections c ON c.team_id=t.team_id
JOIN slack_account_links link ON link.team_id=t.team_id AND link.person_id=sqlc.arg(actor)::uuid
WHERE t.item_id=sqlc.arg(item_id)::uuid
ORDER BY t.linked_at DESC,t.channel_id,t.thread_ts LIMIT 25;

-- name: SlackCommentMessages :many
-- The Slack messages of comments, in the workspace where the person has a Slack account. Core gave the activity of the
-- item, its comments among it.
SELECT m.comment_id,m.channel_id,m.message_ts,m.thread_ts,link.slack_user_id,c.encrypted_token
FROM slack_comment_messages m
JOIN slack_workspace_connections c ON c.team_id=m.team_id
JOIN slack_account_links link ON link.team_id=m.team_id AND link.person_id=sqlc.arg(actor)::uuid
WHERE m.comment_id=ANY(sqlc.arg(activity_ids)::bigint[])
ORDER BY m.comment_id DESC,m.message_ts LIMIT 200;

-- name: WritableSlackThread :one
-- A thread tracked for an item, in the workspace where the person has a Slack account.
SELECT t.id,t.channel_id,link.slack_user_id,c.encrypted_token
FROM slack_item_threads t
JOIN slack_workspace_connections c ON c.team_id=t.team_id
JOIN slack_account_links link ON link.team_id=t.team_id AND link.person_id=sqlc.arg(actor)::uuid
WHERE t.item_id=sqlc.arg(item_id)::uuid AND t.id=sqlc.arg(thread_id)::uuid;

-- name: RemoveSlackItemThread :execrows
DELETE FROM slack_item_threads WHERE item_id=sqlc.arg(item_id)::uuid AND id=sqlc.arg(thread_id)::uuid;

-- name: ShareSlackComment :execrows
-- Core said that the comment is of the thread's item.
INSERT INTO slack_thread_posts(thread_id,activity_id,shared_by,due_at)
SELECT t.id,sqlc.arg(activity_id)::bigint,sqlc.arg(actor)::uuid,now() FROM slack_item_threads t
WHERE t.id=sqlc.arg(thread_id)::uuid
ON CONFLICT DO NOTHING;
