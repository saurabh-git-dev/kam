-- description: The tables of GitHub: its app, installation, accounts and deliveries
-- needs: core/0036_notifications_reaction_notes
-- migrate: up
-- GitHub: the app kam registers, its installation, accounts and deliveries.

CREATE TABLE github_app_registration_states (
    one boolean DEFAULT true PRIMARY KEY,
    actor uuid NOT NULL REFERENCES people(id) ON DELETE CASCADE,
    state_hash bytea NOT NULL,
    organization text NOT NULL,
    expires_at timestamp with time zone NOT NULL,
    replace_app_id bigint,
    CHECK (one),
    CHECK (replace_app_id > 0)
);

CREATE TABLE github_deliveries (
    id uuid PRIMARY KEY,
    installation_id bigint NOT NULL,
    repository_id bigint,
    project_key text,
    event text NOT NULL,
    action text NOT NULL,
    subject_id bigint,
    subject_number bigint,
    received_at timestamp with time zone DEFAULT now() NOT NULL,
    CHECK (event ~ '^[a-z0-9_]{1,64}$'),
    CHECK (subject_id > 0),
    CHECK (subject_number > 0)
);

CREATE INDEX github_deliveries_received ON github_deliveries (received_at DESC);

CREATE TABLE github_observed_repositories (
    installation_id bigint NOT NULL,
    repository_id bigint NOT NULL,
    CHECK (installation_id > 0),
    CHECK (repository_id > 0),
    PRIMARY KEY (installation_id, repository_id)
);

CREATE TABLE github_registered_apps (
    one boolean DEFAULT true PRIMARY KEY,
    app_id bigint NOT NULL UNIQUE,
    slug text NOT NULL,
    owner_id bigint NOT NULL,
    owner_login text NOT NULL,
    owner_type text NOT NULL,
    encrypted_credentials bytea NOT NULL,
    approved_permissions jsonb,
    active_installation_id bigint,
    CHECK (one)
);

CREATE TABLE github_account_states (
    one boolean DEFAULT true NOT NULL REFERENCES github_registered_apps(one) ON DELETE CASCADE,
    person_id uuid PRIMARY KEY REFERENCES people(id) ON DELETE CASCADE,
    state_hash bytea NOT NULL,
    encrypted_verifier bytea NOT NULL,
    expires_at timestamp with time zone NOT NULL,
    CHECK (one)
);

CREATE TABLE github_accounts (
    one boolean DEFAULT true NOT NULL REFERENCES github_registered_apps(one) ON DELETE CASCADE,
    person_id uuid PRIMARY KEY REFERENCES people(id) ON DELETE CASCADE,
    github_user_id bigint NOT NULL,
    login text NOT NULL,
    encrypted_token bytea NOT NULL,
    expires_at timestamp with time zone,
    CHECK (github_user_id > 0),
    CHECK (one)
);

CREATE TABLE github_installation_deliveries (
    one boolean DEFAULT true NOT NULL REFERENCES github_registered_apps(one) ON DELETE CASCADE,
    id uuid PRIMARY KEY,
    CHECK (one)
);

CREATE TABLE github_settings (
    one boolean DEFAULT true PRIMARY KEY,
    installation_id bigint NOT NULL,
    encrypted_secret bytea NOT NULL,
    revision bigint DEFAULT 1 NOT NULL,
    last_ping_at timestamp with time zone,
    last_rejected_at timestamp with time zone,
    last_rejection text,
    CHECK (installation_id > 0),
    CHECK (last_rejection IN ('missing_signature', 'invalid_signature', 'signature_mismatch')),
    CHECK (one)
);

-- migrate: down
DROP TABLE IF EXISTS github_settings CASCADE;
DROP TABLE IF EXISTS github_installation_deliveries CASCADE;
DROP TABLE IF EXISTS github_accounts CASCADE;
DROP TABLE IF EXISTS github_account_states CASCADE;
DROP TABLE IF EXISTS github_registered_apps CASCADE;
DROP TABLE IF EXISTS github_observed_repositories CASCADE;
DROP TABLE IF EXISTS github_deliveries CASCADE;
DROP TABLE IF EXISTS github_app_registration_states CASCADE;
