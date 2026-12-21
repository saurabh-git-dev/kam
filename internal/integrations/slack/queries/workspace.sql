-- name: GetSlackWorkspaceStatus :one
SELECT team_id,team_name,bot_id,verified_at,(encrypted_signing_secret IS NOT NULL)::boolean AS commands_configured
FROM slack_workspace_connections;

-- name: SlackConnected :one
SELECT EXISTS(SELECT FROM slack_workspace_connections);

-- name: GetSlackWorkspaceConnection :one
SELECT team_id,bot_id,encrypted_token FROM slack_workspace_connections;

-- name: SaveSlackWorkspaceConnection :exec
INSERT INTO slack_workspace_connections(team_id,team_name,bot_id,encrypted_token)
VALUES ($1,$2,$3,$4)
ON CONFLICT(one) DO UPDATE SET team_id=excluded.team_id,team_name=excluded.team_name,
 bot_id=excluded.bot_id,encrypted_token=excluded.encrypted_token,verified_at=now(),
 encrypted_signing_secret=CASE WHEN slack_workspace_connections.team_id=excluded.team_id
  AND slack_workspace_connections.bot_id=excluded.bot_id THEN slack_workspace_connections.encrypted_signing_secret END;

-- name: VerifySlackWorkspaceConnection :execrows
UPDATE slack_workspace_connections SET verified_at=now(),team_name=sqlc.arg(team_name)::text
WHERE encrypted_token=sqlc.arg(encrypted_token)::bytea;

-- name: DeleteSlackWorkspaceConnection :exec
WITH token AS (DELETE FROM slack_app_configurations),
installs AS (DELETE FROM slack_install_states),
pending AS (DELETE FROM slack_pending_apps)
DELETE FROM slack_workspace_connections;

-- name: SealedSecrets :many
SELECT 'bot'::text AS scope,encrypted_token AS value FROM slack_workspace_connections
UNION ALL SELECT 'signing',encrypted_signing_secret FROM slack_workspace_connections WHERE encrypted_signing_secret IS NOT NULL
UNION ALL SELECT 'sign-in',encrypted_client_secret FROM slack_sign_in_configs
UNION ALL SELECT 'app-refresh',encrypted_refresh_token FROM slack_app_configurations;
