-- name: LeaseSlackFile :one
-- The lease outlasts the longest download. A failure sets an earlier retry. While the workspace is disconnected the
-- files wait.
UPDATE slack_files f SET attempts=f.attempts+1,due_at=now()+interval '15 minutes'
WHERE f.id=(SELECT x.id FROM slack_files x JOIN slack_workspace_connections c ON c.one=x.one AND c.disconnected_at IS NULL
 WHERE x.due_at<=now() ORDER BY x.due_at,x.id LIMIT 1 FOR UPDATE OF x SKIP LOCKED)
RETURNING f.id,f.file_id,f.attempts;

-- name: RetrySlackFile :exec
UPDATE slack_files SET due_at=now()+attempts*interval '30 seconds' WHERE id=sqlc.arg(id)::bigint;

-- name: TakeSlackFile :one
-- The file is no longer waiting: core attaches it in the same transaction, or drops it without access.
DELETE FROM slack_files f WHERE f.id=sqlc.arg(id)::bigint RETURNING f.item_id,f.comment_id,f.actor_id;

-- name: GiveUpSlackFiles :one
-- Returns who to tell. A missing permission stops every file waiting for the same person and item.
WITH failed AS (
 SELECT f.* FROM slack_files f WHERE f.id=sqlc.arg(id)::bigint
), gone AS (
 DELETE FROM slack_files f USING failed x
 WHERE f.id=x.id OR (sqlc.arg(whole_item)::boolean AND f.item_id=x.item_id AND f.actor_id=x.actor_id) RETURNING f.id
)
SELECT x.item_id,l.slack_user_id,(SELECT count(*) FROM gone)::int AS files
FROM failed x JOIN slack_account_links l ON l.person_id=x.actor_id;
