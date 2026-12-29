-- description: A disconnected workspace is kept without its secrets, and an install of another one waits for a yes
-- needs: core/0053_notification_channel_ready
-- migrate: up
ALTER TABLE slack_workspace_connections ALTER COLUMN encrypted_token DROP NOT NULL,
 ADD COLUMN disconnected_at timestamp with time zone,
 ADD CONSTRAINT slack_workspace_connections_token_check CHECK ((encrypted_token IS NULL) = (disconnected_at IS NOT NULL));
ALTER TABLE slack_pending_apps ADD COLUMN team_id text, ADD COLUMN team_name text, ADD COLUMN bot_id text,
 ADD COLUMN encrypted_token bytea;
-- migrate: down
ALTER TABLE slack_pending_apps DROP COLUMN team_id, DROP COLUMN team_name, DROP COLUMN bot_id, DROP COLUMN encrypted_token;
DELETE FROM slack_workspace_connections WHERE disconnected_at IS NOT NULL;
ALTER TABLE slack_workspace_connections DROP CONSTRAINT slack_workspace_connections_token_check,
 DROP COLUMN disconnected_at, ALTER COLUMN encrypted_token SET NOT NULL;
