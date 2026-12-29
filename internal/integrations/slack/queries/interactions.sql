-- name: GetSlackCommandSettings :one
SELECT team_id,encrypted_signing_secret,encrypted_token FROM slack_workspace_connections
WHERE encrypted_signing_secret IS NOT NULL AND disconnected_at IS NULL;

-- name: ClaimSlackItemAction :execrows
-- A form or a click is saved once, however often Slack sends it.
INSERT INTO slack_item_action_receipts(team_id,view_id) VALUES ($1,$2)
ON CONFLICT DO NOTHING;

-- name: QueueSlackFiles :exec
-- Core said that the person may edit the item.
INSERT INTO slack_files(item_id,comment_id,actor,file_id)
SELECT sqlc.arg(item_id)::uuid,sqlc.narg(comment_id)::bigint,sqlc.arg(actor)::uuid,f
FROM unnest(sqlc.arg(files)::text[]) f;

-- name: ReleaseSlackItemAction :exec
-- An event whose answer Slack refused is taken back, so that Slack's retry answers it.
DELETE FROM slack_item_action_receipts WHERE team_id=$1 AND view_id=$2;
