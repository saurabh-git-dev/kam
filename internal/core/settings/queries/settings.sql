-- name: SetRules :exec
UPDATE instance_settings SET password_login=sqlc.arg(password_login)::boolean,two_step_required=sqlc.arg(two_step_required)::boolean,root_two_step=coalesce(sqlc.narg(root_two_step)::boolean,root_two_step),
 step_app=coalesce(sqlc.narg(step_app)::boolean,step_app),step_passkey=coalesce(sqlc.narg(step_passkey)::boolean,step_passkey),step_email=coalesce(sqlc.narg(step_email)::boolean,step_email);

-- name: SetExternalApps :exec
UPDATE instance_settings SET mcp=coalesce(sqlc.narg(mcp)::boolean,mcp),own_apps=coalesce(sqlc.narg(own_apps)::boolean,own_apps),
 calendar_links=coalesce(sqlc.narg(calendar_links)::boolean,calendar_links);

-- name: InstanceHistory :many
SELECT h.id,h.created_at AS at,coalesce(a.name,h.actor)::text AS actor,h.action,concat_ws(' · ',p.name,nullif(h.detail,''))::text AS detail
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
SELECT integration,doing,message,created_at AS at FROM integration_errors ORDER BY integration;

-- name: ClearIntegrationError :exec
DELETE FROM integration_errors WHERE integration=$1;

-- name: EmailStatus :one
SELECT email_failure,email_failed_at FROM instance_settings;

-- name: Machines :many
SELECT p.id,p.name,
 coalesce((SELECT array_agg(r.permission ORDER BY r.permission) FROM role_permissions r WHERE r.kind='machine' AND r.role=m.role),'{}')::text[] AS permissions,
 k.id AS key_id,k.expires_at,k.last_used_at,k.created_by AS key_created_by,k.created_at AS key_created_at
FROM people p JOIN person_roles m ON m.person_id=p.id AND m.role_kind='machine' LEFT JOIN account_keys k ON k.person_id=p.id
WHERE p.kind='machine' AND p.deleted_at IS NULL ORDER BY lower(p.name),p.id;

-- name: CreateMachine :one
INSERT INTO people(name,email,machine,kind) VALUES(sqlc.arg(name)::text,sqlc.arg(email)::text,true,'machine') RETURNING id;

-- name: CreateMachineRole :exec
-- The role is hidden and belongs to this account alone, so it is named after the account's id.
WITH r AS (INSERT INTO roles(kind,id,name) VALUES('machine',sqlc.arg(person_id)::uuid::text,sqlc.arg(person_id)::uuid::text))
INSERT INTO person_roles(person_id,role) VALUES(sqlc.arg(person_id)::uuid,sqlc.arg(person_id)::uuid::text);

-- name: RenameMachine :one
UPDATE people SET name=sqlc.arg(name)::text WHERE id=sqlc.arg(id)::uuid AND kind='machine' AND deleted_at IS NULL RETURNING id;

-- name: MachineName :one
SELECT name FROM people WHERE id=sqlc.arg(id)::uuid AND kind='machine' AND deleted_at IS NULL;

-- name: MachinePermissions :one
SELECT coalesce((SELECT array_agg(r.permission) FROM role_permissions r WHERE r.kind='machine' AND r.role=sqlc.arg(id)::uuid::text),'{}')::text[] AS permissions;

-- name: ClearMachinePermissions :exec
DELETE FROM role_permissions WHERE kind='machine' AND role=sqlc.arg(id)::uuid::text;

-- name: FillMachinePermissions :exec
INSERT INTO role_permissions(kind,role,permission) SELECT 'machine',sqlc.arg(id)::uuid::text,unnest(sqlc.arg(permissions)::text[]);

-- name: SetMachineKey :exec
-- A new key replaces the old one at once.
INSERT INTO account_keys(id,person_id,secret_hash,created_by,expires_at)
VALUES(sqlc.arg(key_id)::text,sqlc.arg(person_id)::uuid,sqlc.arg(secret_hash)::bytea,sqlc.arg(created_by)::text,sqlc.narg(expires_at)::timestamptz)
ON CONFLICT(person_id) DO UPDATE SET id=excluded.id,secret_hash=excluded.secret_hash,created_by=excluded.created_by,created_at=now(),expires_at=excluded.expires_at,last_used_at=NULL;

-- name: SetMachineKeyExpiry :exec
UPDATE account_keys SET expires_at=sqlc.narg(expires_at)::timestamptz WHERE person_id=sqlc.arg(person_id)::uuid;

-- name: RemoveMachineKey :execrows
DELETE FROM account_keys WHERE person_id=sqlc.arg(person_id)::uuid;

-- name: RemoveMachine :one
-- The person row stays, deleted, so the history of what it did still names it.
WITH p AS (UPDATE people SET active=false,deleted_at=now() WHERE id=sqlc.arg(id)::uuid AND kind='machine' AND deleted_at IS NULL RETURNING id,name),
 k AS (DELETE FROM account_keys USING p WHERE person_id=p.id),
 m AS (DELETE FROM person_roles USING p WHERE person_id=p.id)
SELECT name FROM p;

-- name: RemoveMachineRole :exec
DELETE FROM roles WHERE kind='machine' AND id=sqlc.arg(id)::uuid::text;

-- name: SignInProviders :many
SELECT p.id,p.kind,p.only_from,p.name,p.issuer,p.client_id,(p.sealed_secret IS NOT NULL)::boolean AS has_secret,p.scopes,p.roles_path,p.enabled,p.create_people,p.sync_roles,p.sync_name,p.sign_out_there,p.follow_session,p.required_roles,(SELECT count(*) FROM sign_in_identities i WHERE i.issuer=p.issuer)::int AS people,
 coalesce((SELECT jsonb_agg(jsonb_build_object('value',r.value,'role',r.role) ORDER BY r.position,r.value) FROM sign_in_roles r WHERE r.provider_id=p.id),'[]')::jsonb AS roles
FROM sign_in_providers p ORDER BY lower(p.name),p.id;

-- name: RemoveProvider :one
DELETE FROM sign_in_providers WHERE id=sqlc.arg(id)::uuid RETURNING name;

-- name: ClearProviderRoles :exec
DELETE FROM sign_in_roles WHERE provider_id=sqlc.arg(provider_id)::uuid;

-- name: AdminNotices :many
SELECT id,kind,title,body,link,created_at AS at FROM admin_notices WHERE dismissed_at IS NULL ORDER BY created_at DESC LIMIT 20;

-- name: DismissAdminNotice :exec
UPDATE admin_notices SET dismissed_at=now() WHERE id=$1 AND dismissed_at IS NULL;

-- name: WorkspaceIcon :one
SELECT image,type,uploaded_at FROM workspace_logos WHERE name=$1;

-- name: SaveWorkspaceIcon :exec
-- now() is the same all through the change, so every icon of one logo has the same time.
INSERT INTO workspace_logos(name,image,type) VALUES(sqlc.arg(name)::text,sqlc.arg(image)::bytea,sqlc.arg(type)::text);

-- name: RemoveWorkspaceLogo :execrows
DELETE FROM workspace_logos;

-- name: Onboarding :one
SELECT onboarding AS step,(name<>'')::boolean AS named,
 (SELECT count(*) FROM people WHERE kind='person' AND deleted_at IS NULL)::int AS people
FROM instance_settings;

-- name: SetOnboarding :execrows
-- Once done, it never starts again.
UPDATE instance_settings SET onboarding=sqlc.arg(step)::text WHERE onboarding<>'done';

-- name: Features :one
SELECT cycles,modules,wiki,schedule_views,templates,custom_fields,decisions,brand_color,
 EXISTS(SELECT 1 FROM workspace_logos)::boolean AS own_logo FROM instance_settings;

-- name: SetFeatures :exec
UPDATE instance_settings SET cycles=coalesce(sqlc.narg(cycles)::boolean,cycles),modules=coalesce(sqlc.narg(modules)::boolean,modules),
 wiki=coalesce(sqlc.narg(wiki)::boolean,wiki),schedule_views=coalesce(sqlc.narg(schedule_views)::boolean,schedule_views),
 templates=coalesce(sqlc.narg(templates)::boolean,templates),custom_fields=coalesce(sqlc.narg(custom_fields)::boolean,custom_fields),
 decisions=coalesce(sqlc.narg(decisions)::boolean,decisions);

-- name: FeaturesOffInProjects :many
-- How many projects that are not archived turn off each feature themselves.
SELECT f.feature::text AS feature,count(*)::int AS projects FROM projects p CROSS JOIN unnest(p.features_off) AS f(feature)
WHERE p.archived_at IS NULL GROUP BY f.feature;

-- name: SetBrandColor :exec
UPDATE instance_settings SET brand_color=sqlc.arg(color)::text;

-- name: Defaults :one
SELECT person_defaults,project_defaults FROM instance_settings;

-- name: SetDefaults :exec
UPDATE instance_settings SET person_defaults=coalesce(sqlc.narg(person_defaults)::text::jsonb,person_defaults),
 project_defaults=coalesce(sqlc.narg(project_defaults)::text::jsonb,project_defaults);
