-- name: SetRules :exec
UPDATE instance_settings SET password_login=sqlc.arg(password_login)::boolean,two_step_required=sqlc.arg(two_step_required)::boolean,root_two_step=coalesce(sqlc.narg(root_two_step)::boolean,root_two_step),
 step_app=coalesce(sqlc.narg(step_app)::boolean,step_app),step_passkey=coalesce(sqlc.narg(step_passkey)::boolean,step_passkey),step_email=coalesce(sqlc.narg(step_email)::boolean,step_email),
 mcp=coalesce(sqlc.narg(mcp)::boolean,mcp),own_apps=coalesce(sqlc.narg(own_apps)::boolean,own_apps),calendar_links=coalesce(sqlc.narg(calendar_links)::boolean,calendar_links);

-- name: InstanceHistory :many
SELECT h.id,h.at,coalesce(a.name,h.actor)::text AS actor,h.action,concat_ws(' · ',p.name,nullif(h.detail,''))::text AS detail
FROM instance_history h LEFT JOIN people a ON a.id=h.actor_id LEFT JOIN people p ON p.id=h.subject_id
WHERE sqlc.narg(before)::bigint IS NULL OR h.id<sqlc.narg(before)::bigint ORDER BY h.id DESC LIMIT 200;

-- name: RenameInstance :exec
UPDATE instance_settings SET name=sqlc.arg(name)::text;

-- name: BackgroundWork :many
SELECT name,ran_at,ok_at,failures,doing,error,error_at FROM background_work ORDER BY name;

-- name: ClearWorkError :exec
UPDATE background_work SET doing='',error='',error_at=NULL WHERE name=$1;

-- name: WorkRanRecently :one
-- True when some kam process did background work in the last few minutes.
SELECT EXISTS(SELECT 1 FROM background_work WHERE ran_at>now()-interval '3 minutes')::boolean;

-- name: IntegrationErrors :many
SELECT integration,doing,message,at FROM integration_errors ORDER BY integration;

-- name: ClearIntegrationError :exec
DELETE FROM integration_errors WHERE integration=$1;

-- name: EmailStatus :one
SELECT email_failure,email_failed_at FROM instance_settings;

-- name: Machines :many
SELECT a.id,a.name,a.rights,a.ends_at,a.created_by,a.created_at,
 (SELECT count(*) FROM oauth_secrets s WHERE s.app_id=a.id AND (s.expires_at IS NULL OR s.expires_at>now()))::int AS secrets,
 (SELECT max(g.idle_until)-interval '4 days' FROM oauth_grants g WHERE g.app_id=a.id)::timestamptz AS used_at,
 coalesce((SELECT m.role FROM members m WHERE m.person_id=a.machine_id),'')::text AS role
FROM oauth_apps a WHERE a.kind='machine' ORDER BY lower(a.name),a.id;

-- name: CreateMachine :one
INSERT INTO people(name,email,machine,kind) VALUES(sqlc.arg(name)::text,sqlc.arg(email)::text,true,'machine') RETURNING id;

-- name: MachineName :one
SELECT name FROM oauth_apps WHERE id=sqlc.arg(id)::text AND kind='machine';

-- name: MachinePermissions :one
-- Empty for an app that has no account of its own.
SELECT coalesce((SELECT array_agg(r.permission) FROM oauth_apps a JOIN members m ON m.person_id=a.machine_id JOIN role_permissions r ON r.kind='instance' AND r.role=m.role WHERE a.id=sqlc.arg(id)::text),'{}')::text[] AS permissions;

-- name: SignInProviders :many
SELECT p.id,p.kind,p.only_from,p.name,p.issuer,p.client_id,(p.sealed_secret IS NOT NULL)::boolean AS has_secret,p.scopes,p.roles_path,p.enabled,p.create_people,p.sync_roles,p.sync_name,p.sign_out_there,p.follow_session,p.required_roles,(SELECT count(*) FROM oidc_identities i WHERE i.issuer=p.issuer)::int AS people,
 coalesce((SELECT jsonb_agg(jsonb_build_object('value',r.value,'role',r.role) ORDER BY r.position,r.value) FROM sign_in_roles r WHERE r.provider_id=p.id),'[]')::jsonb AS roles
FROM sign_in_providers p ORDER BY lower(p.name),p.id;

-- name: RemoveProvider :one
DELETE FROM sign_in_providers WHERE id=sqlc.arg(id)::uuid RETURNING name;

-- name: ClearProviderRoles :exec
DELETE FROM sign_in_roles WHERE provider_id=sqlc.arg(provider_id)::uuid;

-- name: AdminNotices :many
SELECT id,kind,title,body,link,at FROM admin_notices WHERE dismissed_at IS NULL ORDER BY at DESC LIMIT 20;

-- name: DismissAdminNotice :exec
UPDATE admin_notices SET dismissed_at=now() WHERE id=$1 AND dismissed_at IS NULL;

-- name: WorkspaceIcon :one
SELECT image,type,uploaded_at FROM workspace_logos WHERE name=$1;

-- name: SaveWorkspaceIcon :exec
-- now() is the same all through the change, so every icon of one logo has the same time.
INSERT INTO workspace_logos(name,image,type) VALUES(sqlc.arg(name)::text,sqlc.arg(image)::bytea,sqlc.arg(type)::text);

-- name: RemoveWorkspaceLogo :execrows
DELETE FROM workspace_logos;
