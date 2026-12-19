-- name: ProveGrant :exec
UPDATE oauth_grants SET proved_at=now() WHERE id=sqlc.arg(id)::uuid;

-- name: GrantRecent :one
-- Whether the session signed in, or confirmed that it is the person, within the seconds given. Only services/stepup asks.
SELECT coalesce(greatest(proved_at,created_at)>now()-make_interval(secs => sqlc.arg(seconds)::float8),false)::boolean FROM oauth_grants WHERE id=sqlc.arg(id)::uuid;
