-- name: PilotToolAllowed :one
-- Asked again just before every call, so a role or a setting changed during an answer stops its next call.
SELECT connection_tool_can(sqlc.arg(connection_id)::uuid,sqlc.arg(tool)::text,sqlc.arg(actor)::uuid);

-- name: AddPilotToolCall :exec
INSERT INTO pilot_tool_calls(connection_id,connection_name,tool,tool_title,person_id,outcome)
VALUES(sqlc.arg(connection_id)::uuid,sqlc.arg(connection_name)::text,sqlc.arg(tool)::text,sqlc.arg(tool_title)::text,sqlc.arg(person_id)::uuid,sqlc.arg(outcome)::text);

-- name: PilotToolCalls :many
-- Newest first, for people who manage AI. A person is shown by the name they have now.
SELECT k.id,k.at,k.connection_id,k.connection_name,k.tool,k.tool_title,k.outcome,k.person_id,coalesce(nullif(p.name,''),p.email,'')::text AS person_name
FROM pilot_tool_calls k LEFT JOIN people p ON p.id=k.person_id
WHERE (sqlc.narg(connection_id)::uuid IS NULL OR k.connection_id=sqlc.narg(connection_id)::uuid)
 AND (sqlc.narg(before)::bigint IS NULL OR k.id<sqlc.narg(before)::bigint)
ORDER BY k.id DESC LIMIT 100;
