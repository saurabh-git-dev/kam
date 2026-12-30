-- description: GitHub's sealed secrets are in sealed_ columns
-- needs: core/0058_codehosts_sealed_columns
-- migrate: up
ALTER TABLE github_account_states RENAME COLUMN encrypted_verifier TO sealed_verifier;
ALTER TABLE github_accounts RENAME COLUMN encrypted_token TO sealed_token;
ALTER TABLE github_registered_apps RENAME COLUMN encrypted_credentials TO sealed_credentials;
ALTER TABLE github_settings RENAME COLUMN encrypted_secret TO sealed_secret;
-- migrate: down
ALTER TABLE github_settings RENAME COLUMN sealed_secret TO encrypted_secret;
ALTER TABLE github_registered_apps RENAME COLUMN sealed_credentials TO encrypted_credentials;
ALTER TABLE github_accounts RENAME COLUMN sealed_token TO encrypted_token;
ALTER TABLE github_account_states RENAME COLUMN sealed_verifier TO encrypted_verifier;
