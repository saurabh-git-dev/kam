-- description: The tables of GitHub: its app, installation, accounts and deliveries
-- needs: core/0020_webhooks_functions
-- migrate: up
-- GitHub: the app kam registers, its installation, accounts and deliveries.

CREATE TABLE github_app_registration_states (
    one boolean DEFAULT true NOT NULL,
    actor uuid NOT NULL,
    state_hash bytea NOT NULL,
    organization text NOT NULL,
    expires_at timestamp with time zone NOT NULL,
    replace_app_id bigint,
    address text DEFAULT 'https://github.com'::text NOT NULL,
    CONSTRAINT github_app_registration_states_one_check CHECK (one),
    CONSTRAINT github_app_registration_states_replace_app_id_check CHECK ((replace_app_id > 0)),
    CONSTRAINT github_app_registration_states_pkey PRIMARY KEY (one),
    CONSTRAINT github_app_registration_states_actor_fkey FOREIGN KEY (actor) REFERENCES people(id) ON DELETE CASCADE
);

CREATE TABLE github_deliveries (
    id uuid NOT NULL,
    installation_id bigint NOT NULL,
    repository_id bigint,
    project_key text,
    event text NOT NULL,
    action text NOT NULL,
    subject_id bigint,
    subject_number bigint,
    received_at timestamp with time zone DEFAULT now() NOT NULL,
    CONSTRAINT github_deliveries_event_check CHECK ((event ~ '^[a-z0-9_]{1,64}$'::text)),
    CONSTRAINT github_deliveries_subject_id_check CHECK ((subject_id > 0)),
    CONSTRAINT github_deliveries_subject_number_check CHECK ((subject_number > 0)),
    CONSTRAINT github_deliveries_pkey PRIMARY KEY (id)
);
CREATE INDEX github_deliveries_received ON github_deliveries (received_at DESC);

CREATE TABLE github_observed_repositories (
    installation_id bigint NOT NULL,
    repository_id bigint NOT NULL,
    CONSTRAINT github_observed_repositories_installation_id_check CHECK ((installation_id > 0)),
    CONSTRAINT github_observed_repositories_repository_id_check CHECK ((repository_id > 0)),
    CONSTRAINT github_observed_repositories_pkey PRIMARY KEY (installation_id, repository_id)
);

CREATE TABLE github_registered_apps (
    one boolean DEFAULT true NOT NULL,
    app_id bigint NOT NULL,
    slug text NOT NULL,
    owner_id bigint NOT NULL,
    owner_login text NOT NULL,
    owner_type text NOT NULL,
    encrypted_credentials bytea NOT NULL,
    approved_permissions jsonb,
    active_installation_id bigint,
    address text DEFAULT 'https://github.com'::text NOT NULL,
    CONSTRAINT github_registered_apps_one_check CHECK (one),
    CONSTRAINT github_registered_apps_app_id_key UNIQUE (app_id),
    CONSTRAINT github_registered_apps_pkey PRIMARY KEY (one)
);

CREATE TABLE github_account_states (
    one boolean DEFAULT true NOT NULL,
    person_id uuid NOT NULL,
    state_hash bytea NOT NULL,
    encrypted_verifier bytea NOT NULL,
    expires_at timestamp with time zone NOT NULL,
    CONSTRAINT github_account_states_one_check CHECK (one),
    CONSTRAINT github_account_states_pkey PRIMARY KEY (person_id),
    CONSTRAINT github_account_states_one_fkey FOREIGN KEY (one) REFERENCES github_registered_apps(one) ON DELETE CASCADE,
    CONSTRAINT github_account_states_person_id_fkey FOREIGN KEY (person_id) REFERENCES people(id) ON DELETE CASCADE
);

CREATE TABLE github_accounts (
    one boolean DEFAULT true NOT NULL,
    person_id uuid NOT NULL,
    github_user_id bigint NOT NULL,
    login text NOT NULL,
    encrypted_token bytea NOT NULL,
    expires_at timestamp with time zone,
    CONSTRAINT github_accounts_github_user_id_check CHECK ((github_user_id > 0)),
    CONSTRAINT github_accounts_one_check CHECK (one),
    CONSTRAINT github_accounts_pkey PRIMARY KEY (person_id),
    CONSTRAINT github_accounts_one_fkey FOREIGN KEY (one) REFERENCES github_registered_apps(one) ON DELETE CASCADE,
    CONSTRAINT github_accounts_person_id_fkey FOREIGN KEY (person_id) REFERENCES people(id) ON DELETE CASCADE
);

CREATE TABLE github_installation_deliveries (
    one boolean DEFAULT true NOT NULL,
    id uuid NOT NULL,
    CONSTRAINT github_installation_deliveries_one_check CHECK (one),
    CONSTRAINT github_installation_deliveries_pkey PRIMARY KEY (id),
    CONSTRAINT github_installation_deliveries_one_fkey FOREIGN KEY (one) REFERENCES github_registered_apps(one) ON DELETE CASCADE
);

CREATE TABLE github_settings (
    one boolean DEFAULT true NOT NULL,
    installation_id bigint NOT NULL,
    encrypted_secret bytea NOT NULL,
    revision bigint DEFAULT 1 NOT NULL,
    last_ping_at timestamp with time zone,
    last_rejected_at timestamp with time zone,
    last_rejection text,
    CONSTRAINT github_settings_installation_id_check CHECK ((installation_id > 0)),
    CONSTRAINT github_settings_last_rejection_check CHECK ((last_rejection = ANY (ARRAY['missing_signature'::text, 'invalid_signature'::text, 'signature_mismatch'::text]))),
    CONSTRAINT github_settings_one_check CHECK (one),
    CONSTRAINT github_settings_pkey PRIMARY KEY (one)
);

-- migrate: down
DROP TABLE github_settings,
 github_installation_deliveries,
 github_accounts,
 github_account_states,
 github_registered_apps,
 github_observed_repositories,
 github_deliveries,
 github_app_registration_states;
