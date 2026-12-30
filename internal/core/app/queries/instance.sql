-- name: InstanceSettings :one
-- Root counts only while that person has a way to sign in.
SELECT s.password_login,s.two_step_required,s.root_two_step,s.step_app,s.step_passkey,s.step_email,s.mcp,s.own_apps,s.calendar_links,EXISTS(
 SELECT 1 FROM person_roles m JOIN people p ON p.id=m.person_id AND p.active WHERE m.role='root'
 AND (s.password_login AND p.password_hash IS NOT NULL OR EXISTS(SELECT 1 FROM sign_in_identities i JOIN sign_in_providers o ON o.issuer=i.issuer AND o.enabled WHERE i.person_id=p.id)))::boolean AS has_root
FROM instance_settings s;

-- name: LockInstance :exec
-- Changes to sign-in methods and roles wait for each other, so the last one always stays.
SELECT one FROM instance_settings FOR UPDATE;

-- name: AddHistory :exec
-- People are kept by their account, so the history shows the name they have now.
INSERT INTO instance_history(actor,actor_id,action,subject_id,detail) VALUES(sqlc.arg(actor)::text,sqlc.narg(actor_id)::uuid,sqlc.arg(action)::text,sqlc.narg(subject_id)::uuid,sqlc.arg(detail)::text);

-- name: InstanceName :one
SELECT name FROM instance_settings;

-- name: SecretKeyFingerprint :one
SELECT secret_key_fingerprint FROM instance_settings;

-- name: ClaimSecretKey :exec
-- Of several servers that start at once, the first saves its key and the others compare with it.
UPDATE instance_settings SET secret_key_fingerprint=sqlc.arg(fingerprint)::text WHERE secret_key_fingerprint='';

-- name: AcceptSecretKey :exec
UPDATE instance_settings SET secret_key_fingerprint=sqlc.arg(fingerprint)::text;

-- name: SaveJobSuccess :exec
INSERT INTO background_work(name,ran_at,ok_at,failures) VALUES($1,now(),now(),0)
ON CONFLICT(name) DO UPDATE SET ran_at=now(),ok_at=now(),failures=0;

-- name: SaveJobFailure :exec
INSERT INTO background_work(name,ran_at,failures,doing,error,error_at) VALUES($1,now(),$2,$3,$4,now())
ON CONFLICT(name) DO UPDATE SET ran_at=now(),failures=excluded.failures,doing=excluded.doing,error=excluded.error,error_at=now();

-- name: SaveIntegrationError :exec
-- The same error is written at most every ten seconds, because a service that is down fails all the time.
INSERT INTO integration_errors(integration,doing,message) VALUES($1,$2,$3)
ON CONFLICT(integration) DO UPDATE SET doing=excluded.doing,message=excluded.message,created_at=now()
WHERE integration_errors.message<>excluded.message OR integration_errors.doing<>excluded.doing OR integration_errors.created_at<now()-interval '10 seconds';

-- name: DiscardOldIntegrationErrors :exec
DELETE FROM integration_errors WHERE created_at<now()-interval '90 days';

-- name: SetEmailFailure :exec
-- Keeps the last failure until a message goes out again.
UPDATE instance_settings SET email_failure=sqlc.arg(failure)::text,email_failed_at=CASE WHEN sqlc.arg(failure)::text='' THEN NULL ELSE now() END
WHERE email_failure<>sqlc.arg(failure)::text OR sqlc.arg(failure)::text<>'';

-- name: AnnounceProject :exec
SELECT pg_notify('project_changes',sqlc.arg(project)::text);

-- name: Can :one
SELECT can(sqlc.arg(person_id)::uuid,sqlc.arg(permission)::text)::boolean;

-- name: RolePermissions :one
-- Nothing comes back for a role that does not exist.
SELECT r.name,r.fixed,coalesce((SELECT array_agg(p.permission) FROM role_permissions p WHERE p.kind=r.kind AND p.role=r.id),'{}')::text[] AS permissions
FROM roles r WHERE r.kind=sqlc.arg(kind)::text AND r.id=sqlc.arg(id)::text;

-- name: SessionPerson :one
-- A token of the web app only counts in its cookie, and a token of any other app never does. With grant_id it finds
-- who that access is for without a token, for what an app asked for earlier.
SELECT p.id,p.email,p.name,coalesce(m.role,'')::text AS role,coalesce((SELECT array_agg(r.permission) FROM role_permissions r WHERE r.kind=m.role_kind AND r.role=m.role),'{}')::text[] AS permissions,g.id AS grant_id,(a.kind='web')::boolean AS web,g.only_mcp,a.name AS app,
 -- Less access for the app counts at once, for tokens that are out already as well.
 (CASE WHEN a.kind='address' THEN g.rights ELSE ARRAY(SELECT one FROM unnest(g.rights) one WHERE one=ANY(a.rights)) END)::text[] AS rights,
 (CASE a.kind WHEN 'address' THEN NOT (SELECT mcp FROM instance_settings)
 WHEN 'registered' THEN NOT (SELECT own_apps FROM instance_settings) OR a.owner_id IS NOT NULL AND NOT EXISTS(SELECT 1 FROM people o JOIN person_roles w ON w.person_id=o.id
  JOIN role_permissions r ON r.kind='instance' AND r.role=w.role AND r.permission IN ('*','apps.create') WHERE o.id=a.owner_id AND o.active) ELSE false END)::boolean AS stopped,
 -- The providers that the role has to link come before anything else.
 EXISTS(SELECT 1 FROM sign_in_providers o WHERE must_link(o.id,p.id)
  AND NOT EXISTS(SELECT 1 FROM sign_in_identities i WHERE i.issuer=o.issuer AND i.person_id=p.id))::boolean AS must_link
FROM oauth_grants g JOIN oauth_apps a ON a.id=g.app_id JOIN people p ON p.id=g.person_id
LEFT JOIN person_roles m ON m.person_id=p.id
WHERE g.id=coalesce(sqlc.narg(grant_id)::uuid,(SELECT t.grant_id FROM oauth_tokens t WHERE t.token_hash=sqlc.arg(token_hash)::bytea AND NOT t.refresh AND t.expires_at>now()))
 AND g.idle_until>now() AND g.expires_at>now()
 AND p.active AND (a.ends_at IS NULL OR a.ends_at>now()) AND (a.kind='web')=sqlc.arg(web)::boolean;

-- name: KeyPerson :one
SELECT k.secret_hash,k.expires_at,k.last_used_at,p.id,p.email,p.name,m.role,
 coalesce((SELECT array_agg(r.permission) FROM role_permissions r WHERE r.kind=m.role_kind AND r.role=m.role),'{}')::text[] AS permissions
FROM account_keys k JOIN people p ON p.id=k.person_id AND p.active AND p.kind='machine' JOIN person_roles m ON m.person_id=p.id
WHERE k.id=sqlc.arg(id)::text;

-- name: KeyUsed :exec
UPDATE account_keys SET last_used_at=now() WHERE id=sqlc.arg(id)::text;

-- name: ProjectPermissionsAnywhere :many
SELECT DISTINCT r.permission FROM project_members pm JOIN projects p ON p.id=pm.project_id AND p.archived_at IS NULL
JOIN role_permissions r ON r.kind='project' AND r.role=pm.role WHERE pm.person_id=$1 ORDER BY r.permission;

-- name: EmailSettings :one
SELECT email_settings,sealed_email_secrets FROM instance_settings;

-- name: SaveEmailSettings :exec
UPDATE instance_settings SET email_settings=sqlc.arg(settings)::jsonb,sealed_email_secrets=sqlc.narg(sealed)::bytea;
