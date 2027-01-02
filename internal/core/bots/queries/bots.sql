-- name: Bots :many
SELECT b.id,b.key,b.person_id,u.name,b.enabled FROM bots b JOIN people u ON u.id=b.person_id
WHERE b.retired_at IS NULL ORDER BY b.connection IS NOT NULL,u.name,b.id;

-- name: SetBot :one
UPDATE bots b SET enabled=sqlc.arg(enabled)::boolean FROM people u
WHERE b.id=sqlc.arg(id)::uuid AND b.retired_at IS NULL AND u.id=b.person_id
RETURNING u.name;

-- name: MentionedBots :many
SELECT b.key,b.person_id FROM bots b JOIN people u ON u.id=b.person_id AND u.active
WHERE b.person_id=ANY(sqlc.arg(people)::uuid[]) AND b.enabled AND b.retired_at IS NULL;
