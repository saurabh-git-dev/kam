-- name: GetSlackCommandSettings :one
SELECT team_id,encrypted_signing_secret,encrypted_token FROM slack_workspace_connections WHERE encrypted_signing_secret IS NOT NULL;

-- name: ClaimSlackItemAction :execrows
-- A form or a click is saved once, however often Slack sends it.
INSERT INTO slack_item_action_receipts(team_id,view_id) VALUES ($1,$2)
ON CONFLICT DO NOTHING;

-- name: LinkSlackItemThread :exec
-- Core said that the person may edit the item.
INSERT INTO slack_item_threads(team_id,channel_id,thread_ts,item_id,linked_by,updates_by)
SELECT c.team_id,sqlc.arg(channel_id)::text,sqlc.arg(thread_ts)::text,sqlc.arg(item_id)::uuid,sqlc.arg(actor)::uuid,CASE WHEN sqlc.arg(updates)::boolean THEN sqlc.arg(actor)::uuid END
FROM slack_workspace_connections c
WHERE c.team_id=sqlc.arg(team_id)::text
ON CONFLICT(team_id,channel_id,thread_ts,item_id) DO UPDATE SET updates_by=coalesce(excluded.updates_by,slack_item_threads.updates_by);

-- name: QueueSlackFiles :exec
-- Core said that the person may edit the item.
INSERT INTO slack_files(item_id,comment_id,actor,file_id)
SELECT sqlc.arg(item_id)::uuid,sqlc.narg(comment_id)::bigint,sqlc.arg(actor)::uuid,f
FROM unnest(sqlc.arg(files)::text[]) f;

-- name: ReleaseSlackItemAction :exec
-- An event whose answer Slack refused is taken back, so that Slack's retry answers it.
DELETE FROM slack_item_action_receipts WHERE team_id=$1 AND view_id=$2;
