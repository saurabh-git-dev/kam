-- description: The tables, functions and triggers of the GitHub integration, as its migrations up to 0003 left them.
-- needs: core/0001_core_tables
-- migrate: up
-- GitHub: the app kam registers, its installation, accounts and deliveries.

CREATE FUNCTION github_forget_person() RETURNS trigger
    LANGUAGE plpgsql
    AS $$
BEGIN
 DELETE FROM github_accounts WHERE person_id=NEW.id;
 DELETE FROM github_account_states WHERE person_id=NEW.id;
 DELETE FROM github_app_registration_states WHERE actor=NEW.id;
 RETURN NULL;
END $$;

CREATE FUNCTION github_keep_login() RETURNS trigger
    LANGUAGE plpgsql
    AS $$
BEGIN
 IF TG_OP<>'INSERT' THEN
  DELETE FROM code_host_people WHERE site='github' AND person_id=OLD.person_id;
 END IF;
 IF TG_OP<>'DELETE' THEN
  INSERT INTO code_host_people(site,person_id,login) VALUES ('github',NEW.person_id,NEW.login)
  ON CONFLICT (site,person_id) DO UPDATE SET login=EXCLUDED.login;
 END IF;
 RETURN NULL;
END $$;

CREATE FUNCTION github_keep_site() RETURNS trigger
    LANGUAGE plpgsql
    AS $$
BEGIN
 IF TG_OP='DELETE' THEN
  DELETE FROM code_host_sites WHERE kind='github';
 ELSE
  INSERT INTO code_host_sites(kind,name,installation_id,address) VALUES ('github','GitHub',NEW.active_installation_id,NEW.address)
  ON CONFLICT (kind) DO UPDATE SET installation_id=EXCLUDED.installation_id,address=EXCLUDED.address;
 END IF;
 RETURN NULL;
END $$;

CREATE TABLE github_account_states (
    one boolean DEFAULT true NOT NULL,
    person_id uuid NOT NULL,
    state_hash bytea NOT NULL,
    encrypted_verifier bytea NOT NULL,
    expires_at timestamp with time zone NOT NULL,
    CONSTRAINT github_account_states_one_check CHECK (one)
);

CREATE TABLE github_accounts (
    one boolean DEFAULT true NOT NULL,
    person_id uuid NOT NULL,
    github_user_id bigint NOT NULL,
    login text NOT NULL,
    encrypted_token bytea NOT NULL,
    expires_at timestamp with time zone,
    CONSTRAINT github_accounts_github_user_id_check CHECK ((github_user_id > 0)),
    CONSTRAINT github_accounts_one_check CHECK (one)
);

CREATE TABLE github_app_registration_states (
    one boolean DEFAULT true NOT NULL,
    actor uuid NOT NULL,
    state_hash bytea NOT NULL,
    organization text NOT NULL,
    expires_at timestamp with time zone NOT NULL,
    replace_app_id bigint,
    address text DEFAULT 'https://github.com'::text NOT NULL,
    CONSTRAINT github_app_registration_states_one_check CHECK (one),
    CONSTRAINT github_app_registration_states_replace_app_id_check CHECK ((replace_app_id > 0))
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
    CONSTRAINT github_deliveries_subject_number_check CHECK ((subject_number > 0))
);

CREATE TABLE github_installation_deliveries (
    one boolean DEFAULT true NOT NULL,
    id uuid NOT NULL,
    CONSTRAINT github_installation_deliveries_one_check CHECK (one)
);

CREATE TABLE github_observed_repositories (
    installation_id bigint NOT NULL,
    repository_id bigint NOT NULL,
    CONSTRAINT github_observed_repositories_installation_id_check CHECK ((installation_id > 0)),
    CONSTRAINT github_observed_repositories_repository_id_check CHECK ((repository_id > 0))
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
    CONSTRAINT github_registered_apps_one_check CHECK (one)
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
    CONSTRAINT github_settings_one_check CHECK (one)
);

ALTER TABLE ONLY github_account_states
    ADD CONSTRAINT github_account_states_pkey PRIMARY KEY (person_id);

ALTER TABLE ONLY github_accounts
    ADD CONSTRAINT github_accounts_pkey PRIMARY KEY (person_id);

ALTER TABLE ONLY github_app_registration_states
    ADD CONSTRAINT github_app_registration_states_pkey PRIMARY KEY (one);

ALTER TABLE ONLY github_deliveries
    ADD CONSTRAINT github_deliveries_pkey PRIMARY KEY (id);

ALTER TABLE ONLY github_installation_deliveries
    ADD CONSTRAINT github_installation_deliveries_pkey PRIMARY KEY (id);

ALTER TABLE ONLY github_observed_repositories
    ADD CONSTRAINT github_observed_repositories_pkey PRIMARY KEY (installation_id, repository_id);

ALTER TABLE ONLY github_registered_apps
    ADD CONSTRAINT github_registered_apps_app_id_key UNIQUE (app_id);

ALTER TABLE ONLY github_registered_apps
    ADD CONSTRAINT github_registered_apps_pkey PRIMARY KEY (one);

ALTER TABLE ONLY github_settings
    ADD CONSTRAINT github_settings_pkey PRIMARY KEY (one);

CREATE INDEX github_deliveries_received ON github_deliveries USING btree (received_at DESC);

CREATE TRIGGER github_forget_person AFTER UPDATE OF deleted_at ON people FOR EACH ROW WHEN (((old.deleted_at IS NULL) AND (new.deleted_at IS NOT NULL))) EXECUTE FUNCTION github_forget_person();

CREATE TRIGGER github_keep_login AFTER INSERT OR DELETE OR UPDATE OF login, person_id ON github_accounts FOR EACH ROW EXECUTE FUNCTION github_keep_login();

CREATE TRIGGER github_keep_site AFTER INSERT OR DELETE OR UPDATE OF active_installation_id, address ON github_registered_apps FOR EACH ROW EXECUTE FUNCTION github_keep_site();

ALTER TABLE ONLY github_account_states
    ADD CONSTRAINT github_account_states_one_fkey FOREIGN KEY (one) REFERENCES github_registered_apps(one) ON DELETE CASCADE;

ALTER TABLE ONLY github_account_states
    ADD CONSTRAINT github_account_states_person_id_fkey FOREIGN KEY (person_id) REFERENCES people(id) ON DELETE CASCADE;

ALTER TABLE ONLY github_accounts
    ADD CONSTRAINT github_accounts_one_fkey FOREIGN KEY (one) REFERENCES github_registered_apps(one) ON DELETE CASCADE;

ALTER TABLE ONLY github_accounts
    ADD CONSTRAINT github_accounts_person_id_fkey FOREIGN KEY (person_id) REFERENCES people(id) ON DELETE CASCADE;

ALTER TABLE ONLY github_app_registration_states
    ADD CONSTRAINT github_app_registration_states_actor_fkey FOREIGN KEY (actor) REFERENCES people(id) ON DELETE CASCADE;

ALTER TABLE ONLY github_installation_deliveries
    ADD CONSTRAINT github_installation_deliveries_one_fkey FOREIGN KEY (one) REFERENCES github_registered_apps(one) ON DELETE CASCADE;

-- migrate: down
DROP TRIGGER github_forget_person ON people;
DROP TABLE github_account_states,
 github_accounts,
 github_app_registration_states,
 github_deliveries,
 github_installation_deliveries,
 github_observed_repositories,
 github_registered_apps,
 github_settings;
DROP FUNCTION github_forget_person(),
 github_keep_login(),
 github_keep_site();
