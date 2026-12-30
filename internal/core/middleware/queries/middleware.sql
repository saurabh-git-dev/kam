-- name: ProjectArchived :one
-- No row for those who cannot open it, so nobody learns that it exists.
SELECT (p.archived_at IS NOT NULL)::boolean FROM projects p
WHERE p.key=sqlc.arg(key)::text AND project_can(p.id,sqlc.arg(actor)::uuid,'project.read',false);
