-- name: AddOAuthCode :exec
INSERT INTO oauth_codes(code_hash,app_id,person_id,rights,only_mcp,redirect,challenge)
VALUES(sqlc.arg(code_hash)::bytea,sqlc.arg(app_id)::text,sqlc.arg(person_id)::uuid,sqlc.arg(rights)::text[],sqlc.arg(only_mcp)::boolean,sqlc.arg(redirect)::text,sqlc.arg(challenge)::text);

-- name: SaveAddressApp :exec
INSERT INTO oauth_apps(id,kind,name,redirects) VALUES(sqlc.arg(id)::text,'address',sqlc.arg(name)::text,sqlc.arg(redirects)::text[])
ON CONFLICT(id) DO UPDATE SET name=excluded.name,redirects=excluded.redirects WHERE oauth_apps.kind='address';

-- name: ConnectedApps :many
SELECT g.id,a.name,a.kind,a.id AS app_id,g.rights,a.rights AS app_rights,g.only_mcp,g.created_at,(g.idle_until-interval '4 days')::timestamptz AS used_at,
 (CASE a.kind WHEN 'address' THEN NOT (SELECT mcp FROM instance_settings)
 WHEN 'registered' THEN NOT (SELECT own_apps FROM instance_settings) OR a.owner_id IS NOT NULL AND NOT EXISTS(SELECT 1 FROM people o JOIN person_roles w ON w.person_id=o.id
  JOIN role_permissions r ON r.kind='instance' AND r.role=w.role AND r.permission IN ('*','apps.create') WHERE o.id=a.owner_id AND o.active) ELSE false END)::boolean AS stopped
FROM oauth_grants g JOIN oauth_apps a ON a.id=g.app_id
WHERE g.person_id=sqlc.arg(person_id)::uuid AND a.kind<>'web' AND g.idle_until>now() AND g.expires_at>now() ORDER BY g.created_at DESC,g.id;

-- name: ConnectedApp :one
SELECT g.only_mcp,a.kind,a.rights AS app_rights FROM oauth_grants g JOIN oauth_apps a ON a.id=g.app_id WHERE a.kind<>'web' AND g.id=sqlc.arg(id)::uuid AND g.person_id=sqlc.arg(person_id)::uuid FOR UPDATE OF g;

-- name: SetGrantRights :exec
UPDATE oauth_grants SET rights=sqlc.arg(rights)::text[] WHERE id=sqlc.arg(id)::uuid;

-- name: OwnApps :many
SELECT a.id,a.name,a.redirects,a.rights,a.created_at,
 (SELECT count(*) FROM oauth_secrets s WHERE s.app_id=a.id AND (s.expires_at IS NULL OR s.expires_at>now()))::int AS secrets,
 (SELECT max(g.idle_until)-interval '4 days' FROM oauth_grants g WHERE g.app_id=a.id)::timestamptz AS used_at
FROM oauth_apps a WHERE a.kind='registered' AND a.owner_id=sqlc.arg(owner)::uuid ORDER BY lower(a.name),a.id;

-- name: OwnApp :one
SELECT name FROM oauth_apps WHERE id=sqlc.arg(id)::text AND kind='registered' AND owner_id=sqlc.arg(owner)::uuid FOR UPDATE;

-- name: DisconnectApp :execrows
DELETE FROM oauth_grants g USING oauth_apps a WHERE a.id=g.app_id AND a.kind<>'web' AND g.id=sqlc.arg(id)::uuid AND g.person_id=sqlc.arg(person_id)::uuid;

-- name: AppWithSecret :one
SELECT name FROM oauth_apps a WHERE id=sqlc.arg(id)::text AND (kind='machine' OR kind='registered' AND EXISTS(SELECT 1 FROM oauth_secrets s WHERE s.app_id=a.id));
