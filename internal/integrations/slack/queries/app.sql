-- name: SaveSlackAppConfiguration :exec
INSERT INTO slack_app_configurations(encrypted_access_token,encrypted_refresh_token,expires_at)
VALUES ($1,$2,$3)
ON CONFLICT(one) DO UPDATE SET encrypted_access_token=excluded.encrypted_access_token,
 encrypted_refresh_token=excluded.encrypted_refresh_token,expires_at=excluded.expires_at;

-- name: LockSlackAppConfiguration :one
SELECT encrypted_access_token,encrypted_refresh_token,(expires_at>now()+interval '5 minutes')::boolean AS current
FROM slack_app_configurations FOR UPDATE;

-- name: HasSlackAppConfiguration :one
SELECT EXISTS(SELECT 1 FROM slack_app_configurations);

-- name: DeleteSlackAppConfiguration :exec
DELETE FROM slack_app_configurations;

-- name: StartSlackInstall :exec
INSERT INTO slack_install_states(person_id,config_id,state_hash,expires_at)
VALUES ($1,$2,$3,now()+interval '10 minutes')
ON CONFLICT(person_id) DO UPDATE SET config_id=excluded.config_id,state_hash=excluded.state_hash,expires_at=excluded.expires_at;

-- name: ConsumeSlackInstall :one
DELETE FROM slack_install_states WHERE person_id=$1 AND state_hash=$2 AND expires_at>now()
RETURNING config_id;

-- name: SaveReinstalledSlackBot :execrows
UPDATE slack_workspace_connections SET encrypted_token=sqlc.arg(encrypted_token)::bytea,team_name=sqlc.arg(team_name)::text,verified_at=now()
WHERE team_id=sqlc.arg(team_id)::text AND bot_id=sqlc.arg(bot_id)::text AND disconnected_at IS NULL;

-- name: SavePendingSlackApp :exec
INSERT INTO slack_pending_apps(app_id,client_id,encrypted_client_secret,encrypted_signing_secret)
VALUES ($1,$2,$3,$4)
ON CONFLICT(one) DO UPDATE SET config_id=gen_random_uuid(),app_id=excluded.app_id,client_id=excluded.client_id,
 encrypted_client_secret=excluded.encrypted_client_secret,encrypted_signing_secret=excluded.encrypted_signing_secret,
 team_id=NULL,team_name=NULL,bot_id=NULL,encrypted_token=NULL;

-- name: GetPendingSlackApp :one
SELECT config_id,app_id,client_id,encrypted_client_secret,encrypted_signing_secret FROM slack_pending_apps;

-- name: HoldSlackInstall :execrows
-- The new app was installed in another workspace than the one kept: it waits until an admin says to replace that one.
UPDATE slack_pending_apps SET team_id=sqlc.arg(team_id)::text,team_name=sqlc.arg(team_name)::text,bot_id=sqlc.arg(bot_id)::text,
 encrypted_token=sqlc.arg(encrypted_token)::bytea
WHERE config_id=sqlc.arg(config_id)::uuid;

-- name: HeldSlackInstall :one
SELECT config_id,app_id,client_id,encrypted_client_secret,encrypted_signing_secret,
 team_id::text AS team_id,team_name::text AS team_name,bot_id::text AS bot_id,encrypted_token
FROM slack_pending_apps WHERE encrypted_token IS NOT NULL;

-- name: DropHeldSlackInstall :exec
UPDATE slack_pending_apps SET team_id=NULL,team_name=NULL,bot_id=NULL,encrypted_token=NULL;

-- name: DeletePendingSlackApp :exec
DELETE FROM slack_pending_apps;

-- name: GetSlackApp :one
SELECT coalesce(max(name),'')::text AS name,coalesce(max(command),'')::text AS command,
 coalesce(max(applied_command),'')::text AS applied_command,coalesce(bool_or(icon IS NOT NULL),false)::boolean AS has_icon
FROM slack_app_names;

-- name: SlackAppIcon :one
SELECT icon FROM slack_app_names WHERE icon IS NOT NULL;

-- name: SaveSlackAppIcon :exec
-- Without an icon it forgets the one that is kept. An empty name is as good as none, so an icon can come first.
INSERT INTO slack_app_names(name,icon) VALUES ('',sqlc.narg(icon)::bytea)
ON CONFLICT(one) DO UPDATE SET icon=excluded.icon;

-- name: SaveSlackApp :exec
-- The command the app in Slack has stays applied_command until the app is updated with the new one.
INSERT INTO slack_app_names(name,command,applied_command)
VALUES (sqlc.arg(name)::text,sqlc.arg(command)::text,nullif(sqlc.arg(default_command)::text,sqlc.arg(command)::text))
ON CONFLICT(one) DO UPDATE SET name=excluded.name,command=excluded.command,
 applied_command=nullif(coalesce(slack_app_names.applied_command,slack_app_names.command,sqlc.arg(default_command)::text),excluded.command);

-- name: ClearAppliedSlackCommand :exec
UPDATE slack_app_names SET applied_command=NULL WHERE command=sqlc.arg(command)::text;
