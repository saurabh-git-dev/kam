-- description: The tables of apps and the access they are given
-- migrate: up
-- Apps that act for people over OAuth, and their grants.

CREATE TABLE oauth_apps (
    id text NOT NULL,
    kind text NOT NULL,
    name text NOT NULL,
    redirects text[] DEFAULT '{}'::text[] NOT NULL,
    machine_id uuid,
    ends_at timestamp with time zone,
    created_by text DEFAULT ''::text NOT NULL,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    rights text[] DEFAULT '{}'::text[] NOT NULL,
    owner uuid,
    CONSTRAINT oauth_apps_check CHECK (((kind = 'machine'::text) = (machine_id IS NOT NULL))),
    CONSTRAINT oauth_apps_kind_check CHECK ((kind = ANY (ARRAY['web'::text, 'registered'::text, 'address'::text, 'machine'::text]))),
    CONSTRAINT oauth_apps_machine_id_key UNIQUE (machine_id),
    CONSTRAINT oauth_apps_pkey PRIMARY KEY (id),
    CONSTRAINT oauth_apps_machine_id_fkey FOREIGN KEY (machine_id) REFERENCES people(id) ON DELETE CASCADE,
    CONSTRAINT oauth_apps_owner_fkey FOREIGN KEY (owner) REFERENCES people(id) ON DELETE CASCADE
);
CREATE INDEX oauth_apps_owner ON oauth_apps (owner);
INSERT INTO oauth_apps (id, kind, name, redirects, machine_id, ends_at, created_by, created_at, rights, owner) VALUES ('web', 'web', 'Web app', '{}', NULL, NULL, '', now(), '{}', NULL);

CREATE TABLE oauth_grants (
    id uuid DEFAULT gen_random_uuid() NOT NULL,
    app_id text NOT NULL,
    person_id uuid NOT NULL,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    idle_until timestamp with time zone DEFAULT (now() + '4 days'::interval) NOT NULL,
    expires_at timestamp with time zone DEFAULT (now() + '30 days'::interval) NOT NULL,
    proved_at timestamp with time zone,
    only_mcp boolean DEFAULT false NOT NULL,
    rights text[] DEFAULT '{}'::text[] NOT NULL,
    provider_id uuid,
    provider_session text,
    sealed_id_token bytea,
    sealed_refresh_token bytea,
    provider_checked_at timestamp with time zone,
    device text,
    CONSTRAINT oauth_grants_pkey PRIMARY KEY (id),
    CONSTRAINT oauth_grants_app_id_fkey FOREIGN KEY (app_id) REFERENCES oauth_apps(id) ON DELETE CASCADE,
    CONSTRAINT oauth_grants_person_id_fkey FOREIGN KEY (person_id) REFERENCES people(id) ON DELETE CASCADE,
    CONSTRAINT oauth_grants_provider_id_fkey FOREIGN KEY (provider_id) REFERENCES sign_in_providers(id) ON DELETE SET NULL
);
CREATE INDEX oauth_grants_app ON oauth_grants (app_id);
CREATE INDEX oauth_grants_person ON oauth_grants (person_id);
CREATE INDEX oauth_grants_provider ON oauth_grants (provider_id, provider_session) WHERE (provider_id IS NOT NULL);

CREATE TABLE oauth_codes (
    code_hash bytea NOT NULL,
    app_id text NOT NULL,
    person_id uuid NOT NULL,
    redirect text NOT NULL,
    challenge text NOT NULL,
    used boolean DEFAULT false NOT NULL,
    grant_id uuid,
    expires_at timestamp with time zone DEFAULT (now() + '00:01:00'::interval) NOT NULL,
    only_mcp boolean DEFAULT false NOT NULL,
    rights text[] DEFAULT '{}'::text[] NOT NULL,
    CONSTRAINT oauth_codes_pkey PRIMARY KEY (code_hash),
    CONSTRAINT oauth_codes_app_id_fkey FOREIGN KEY (app_id) REFERENCES oauth_apps(id) ON DELETE CASCADE,
    CONSTRAINT oauth_codes_grant_id_fkey FOREIGN KEY (grant_id) REFERENCES oauth_grants(id) ON DELETE CASCADE,
    CONSTRAINT oauth_codes_person_id_fkey FOREIGN KEY (person_id) REFERENCES people(id) ON DELETE CASCADE
);

CREATE TABLE oauth_secrets (
    hash bytea NOT NULL,
    app_id text NOT NULL,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    expires_at timestamp with time zone,
    CONSTRAINT oauth_secrets_pkey PRIMARY KEY (hash),
    CONSTRAINT oauth_secrets_app_id_fkey FOREIGN KEY (app_id) REFERENCES oauth_apps(id) ON DELETE CASCADE
);
CREATE INDEX oauth_secrets_app ON oauth_secrets (app_id);

CREATE TABLE oauth_tokens (
    token_hash bytea NOT NULL,
    grant_id uuid NOT NULL,
    refresh boolean NOT NULL,
    replaced_at timestamp with time zone,
    expires_at timestamp with time zone NOT NULL,
    CONSTRAINT oauth_tokens_pkey PRIMARY KEY (token_hash),
    CONSTRAINT oauth_tokens_grant_id_fkey FOREIGN KEY (grant_id) REFERENCES oauth_grants(id) ON DELETE CASCADE
);
CREATE INDEX oauth_tokens_grant ON oauth_tokens (grant_id);

-- migrate: down
DROP TABLE oauth_tokens,
 oauth_secrets,
 oauth_codes,
 oauth_grants,
 oauth_apps;
