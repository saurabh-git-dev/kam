-- name: Bots :many
-- The bots there are, for Settings: Pilot first, then by name. What each does comes from code.
SELECT b.id,b.key,b.person_id,u.name,b.enabled FROM bots b JOIN people u ON u.id=b.person_id
WHERE b.retired_at IS NULL ORDER BY b.connection IS NOT NULL,u.name,b.id;

-- name: SetBot :execrows
UPDATE bots SET enabled=sqlc.arg(enabled)::boolean WHERE id=sqlc.arg(id)::uuid AND retired_at IS NULL;

-- name: MentionedBots :many
-- The bots among those a comment mentions that are on.
SELECT b.key,b.person_id FROM bots b JOIN people u ON u.id=b.person_id AND u.active
WHERE b.person_id=ANY(sqlc.arg(people)::uuid[]) AND b.enabled AND b.retired_at IS NULL;
