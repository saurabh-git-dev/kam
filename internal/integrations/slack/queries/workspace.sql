-- name: GetSlackWorkspaceStatus :one
SELECT team_id,team_name,bot_id,verified_at,(encrypted_signing_secret IS NOT NULL)::boolean AS commands_configured
FROM slack_workspace_connections WHERE disconnected_at IS NULL;

-- name: KeptSlackWorkspace :one
-- The workspace this kam is or was connected to, with how many people linked an account to it.
SELECT c.team_id,c.team_name,c.disconnected_at,
 (SELECT count(*) FROM slack_account_links l WHERE l.team_id=c.team_id)::bigint AS accounts
FROM slack_workspace_connections c;

-- name: LockSlackWorkspace :one
-- The workspace kept or connected, held until the transaction ends, to tell whether a new one is the same.
SELECT c.team_id,c.team_name,(SELECT count(*) FROM slack_account_links l WHERE l.team_id=c.team_id)::bigint AS accounts
FROM slack_workspace_connections c FOR UPDATE;

-- name: SlackConnected :one
SELECT EXISTS(SELECT FROM slack_workspace_connections WHERE disconnected_at IS NULL);

-- name: GetSlackWorkspaceConnection :one
SELECT team_id,bot_id,encrypted_token FROM slack_workspace_connections WHERE disconnected_at IS NULL;

-- name: SaveSlackWorkspaceConnection :exec
-- Only for the workspace that is kept, or none: another one is removed with its data first.
INSERT INTO slack_workspace_connections(team_id,team_name,bot_id,encrypted_token)
VALUES ($1,$2,$3,$4)
ON CONFLICT(one) DO UPDATE SET team_id=excluded.team_id,team_name=excluded.team_name,
 bot_id=excluded.bot_id,encrypted_token=excluded.encrypted_token,verified_at=now(),disconnected_at=NULL,
 encrypted_signing_secret=CASE WHEN slack_workspace_connections.team_id=excluded.team_id
  AND slack_workspace_connections.bot_id=excluded.bot_id THEN slack_workspace_connections.encrypted_signing_secret END;

-- name: VerifySlackWorkspaceConnection :execrows
UPDATE slack_workspace_connections SET verified_at=now(),team_name=sqlc.arg(team_name)::text
WHERE encrypted_token=sqlc.arg(encrypted_token)::bytea AND disconnected_at IS NULL;

-- name: DisconnectSlackWorkspace :exec
-- The workspace and what people linked to it stay; its secrets, the app's and the sign-ins that were under way go.
WITH token AS (DELETE FROM slack_app_configurations),
installs AS (DELETE FROM slack_install_states),
pending AS (DELETE FROM slack_pending_apps),
sign_in AS (DELETE FROM slack_sign_in_configs)
UPDATE slack_workspace_connections SET encrypted_token=NULL,encrypted_signing_secret=NULL,disconnected_at=now()
WHERE disconnected_at IS NULL;

-- name: DropSlackWorkspace :exec
-- Another workspace replaces this one: it goes with what people linked to it. The new app's settings stay.
DELETE FROM slack_workspace_connections;

-- name: DeleteSlackWorkspaceConnection :exec
-- The workspace with everything of it.
WITH token AS (DELETE FROM slack_app_configurations),
installs AS (DELETE FROM slack_install_states),
pending AS (DELETE FROM slack_pending_apps)
DELETE FROM slack_workspace_connections;

-- name: SealedSecrets :many
SELECT 'bot'::text AS scope,encrypted_token AS value FROM slack_workspace_connections WHERE encrypted_token IS NOT NULL
UNION ALL SELECT 'bot',encrypted_token FROM slack_pending_apps WHERE encrypted_token IS NOT NULL
UNION ALL SELECT 'signing',encrypted_signing_secret FROM slack_workspace_connections WHERE encrypted_signing_secret IS NOT NULL
UNION ALL SELECT 'sign-in',encrypted_client_secret FROM slack_sign_in_configs
UNION ALL SELECT 'app-refresh',encrypted_refresh_token FROM slack_app_configurations;
