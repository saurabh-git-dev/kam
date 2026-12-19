-- description: The tables of apps and the access they are given
-- migrate: up
-- Apps that act for people over OAuth, and their grants.

CREATE TABLE oauth_apps (
    id text PRIMARY KEY,
    kind text NOT NULL,
    name text NOT NULL,
    redirects text[] DEFAULT '{}'::text[] NOT NULL,
    machine_id uuid UNIQUE REFERENCES people(id) ON DELETE CASCADE,
    ends_at timestamp with time zone,
    created_by text DEFAULT '' NOT NULL,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    rights text[] DEFAULT '{}'::text[] NOT NULL,
    owner uuid REFERENCES people(id) ON DELETE CASCADE,
    CHECK ((kind = 'machine') = (machine_id IS NOT NULL)),
    CHECK (kind IN ('web', 'registered', 'address', 'machine'))
);
CREATE INDEX oauth_apps_owner ON oauth_apps (owner);

CREATE TABLE oauth_grants (
    id uuid DEFAULT gen_random_uuid() PRIMARY KEY,
    app_id text NOT NULL REFERENCES oauth_apps(id) ON DELETE CASCADE,
    person_id uuid NOT NULL REFERENCES people(id) ON DELETE CASCADE,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    idle_until timestamp with time zone DEFAULT (now() + '4 days'::interval) NOT NULL,
    expires_at timestamp with time zone DEFAULT (now() + '30 days'::interval) NOT NULL,
    proved_at timestamp with time zone,
    only_mcp boolean DEFAULT false NOT NULL,
    rights text[] DEFAULT '{}'::text[] NOT NULL,
    provider_id uuid REFERENCES sign_in_providers(id) ON DELETE SET NULL,
    provider_session text,
    sealed_id_token bytea,
    sealed_refresh_token bytea,
    provider_checked_at timestamp with time zone
);
CREATE INDEX oauth_grants_app ON oauth_grants (app_id);
CREATE INDEX oauth_grants_person ON oauth_grants (person_id);
CREATE INDEX oauth_grants_provider ON oauth_grants (provider_id, provider_session) WHERE (provider_id IS NOT NULL);

CREATE TABLE oauth_codes (
    code_hash bytea PRIMARY KEY,
    app_id text NOT NULL REFERENCES oauth_apps(id) ON DELETE CASCADE,
    person_id uuid NOT NULL REFERENCES people(id) ON DELETE CASCADE,
    redirect text NOT NULL,
    challenge text NOT NULL,
    used boolean DEFAULT false NOT NULL,
    grant_id uuid REFERENCES oauth_grants(id) ON DELETE CASCADE,
    expires_at timestamp with time zone DEFAULT (now() + '00:01:00'::interval) NOT NULL,
    only_mcp boolean DEFAULT false NOT NULL,
    rights text[] DEFAULT '{}'::text[] NOT NULL
);

CREATE TABLE oauth_secrets (
    hash bytea PRIMARY KEY,
    app_id text NOT NULL REFERENCES oauth_apps(id) ON DELETE CASCADE,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    expires_at timestamp with time zone
);
CREATE INDEX oauth_secrets_app ON oauth_secrets (app_id);

CREATE TABLE oauth_tokens (
    token_hash bytea PRIMARY KEY,
    grant_id uuid NOT NULL REFERENCES oauth_grants(id) ON DELETE CASCADE,
    refresh boolean NOT NULL,
    replaced_at timestamp with time zone,
    expires_at timestamp with time zone NOT NULL
);
CREATE INDEX oauth_tokens_grant ON oauth_tokens (grant_id);

INSERT INTO oauth_apps (id, kind, name) VALUES
    ('web', 'web', 'Web app');

-- migrate: down
DROP TABLE IF EXISTS oauth_tokens CASCADE;
DROP TABLE IF EXISTS oauth_secrets CASCADE;
DROP TABLE IF EXISTS oauth_codes CASCADE;
DROP TABLE IF EXISTS oauth_grants CASCADE;
DROP TABLE IF EXISTS oauth_apps CASCADE;
