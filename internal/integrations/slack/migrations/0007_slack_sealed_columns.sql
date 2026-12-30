-- description: Slack's sealed secrets are in sealed_ columns
-- needs: core/0058_codehosts_sealed_columns
-- migrate: up
ALTER TABLE slack_app_configurations RENAME COLUMN encrypted_access_token TO sealed_access_token;
ALTER TABLE slack_app_configurations RENAME COLUMN encrypted_refresh_token TO sealed_refresh_token;
ALTER TABLE slack_pending_apps RENAME COLUMN encrypted_client_secret TO sealed_client_secret;
ALTER TABLE slack_pending_apps RENAME COLUMN encrypted_signing_secret TO sealed_signing_secret;
ALTER TABLE slack_pending_apps RENAME COLUMN encrypted_token TO sealed_token;
ALTER TABLE slack_sign_in_configs RENAME COLUMN encrypted_client_secret TO sealed_client_secret;
ALTER TABLE slack_workspace_connections RENAME COLUMN encrypted_signing_secret TO sealed_signing_secret;
ALTER TABLE slack_workspace_connections RENAME COLUMN encrypted_token TO sealed_token;
-- migrate: down
ALTER TABLE slack_workspace_connections RENAME COLUMN sealed_token TO encrypted_token;
ALTER TABLE slack_workspace_connections RENAME COLUMN sealed_signing_secret TO encrypted_signing_secret;
ALTER TABLE slack_sign_in_configs RENAME COLUMN sealed_client_secret TO encrypted_client_secret;
ALTER TABLE slack_pending_apps RENAME COLUMN sealed_token TO encrypted_token;
ALTER TABLE slack_pending_apps RENAME COLUMN sealed_signing_secret TO encrypted_signing_secret;
ALTER TABLE slack_pending_apps RENAME COLUMN sealed_client_secret TO encrypted_client_secret;
ALTER TABLE slack_app_configurations RENAME COLUMN sealed_refresh_token TO encrypted_refresh_token;
ALTER TABLE slack_app_configurations RENAME COLUMN sealed_access_token TO encrypted_access_token;
