-- description: The tables of people, roles, sign-in and the settings of this kam
-- migrate: up
-- People, their roles and how they sign in.

CREATE TABLE instance_settings (
    one boolean DEFAULT true NOT NULL,
    password_login boolean DEFAULT true NOT NULL,
    setup_code bytea,
    two_step_required boolean DEFAULT false NOT NULL,
    email_failure text DEFAULT ''::text NOT NULL,
    email_failed_at timestamp with time zone,
    root_two_step boolean DEFAULT false NOT NULL,
    step_app boolean DEFAULT true NOT NULL,
    step_passkey boolean DEFAULT false NOT NULL,
    step_email boolean DEFAULT false NOT NULL,
    mcp boolean DEFAULT true NOT NULL,
    own_apps boolean DEFAULT true NOT NULL,
    calendar_links boolean DEFAULT true NOT NULL,
    name text DEFAULT ''::text NOT NULL,
    setup_open_until timestamp with time zone,
    onboarding text DEFAULT 'done'::text NOT NULL,
    secret_key_fingerprint text DEFAULT ''::text NOT NULL,
    email_settings jsonb DEFAULT '{}'::jsonb NOT NULL,
    sealed_email_secrets bytea,
    CONSTRAINT instance_settings_one_check CHECK (one),
    CONSTRAINT instance_settings_pkey PRIMARY KEY (one)
);

CREATE TABLE people (
    id uuid DEFAULT gen_random_uuid() NOT NULL,
    email text NOT NULL,
    name text NOT NULL,
    password_hash text,
    active boolean DEFAULT true NOT NULL,
    username text,
    machine boolean DEFAULT false NOT NULL,
    deleted_at timestamp with time zone,
    kind text DEFAULT 'person'::text NOT NULL,
    password_allowed boolean DEFAULT true NOT NULL,
    time_zone text DEFAULT ''::text NOT NULL,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    welcomed_at timestamp with time zone,
    pilot_memory boolean DEFAULT true NOT NULL,
    CONSTRAINT deleted_is_off CHECK (((deleted_at IS NULL) OR (NOT active))),
    CONSTRAINT machine_without_password CHECK (((NOT machine) OR (password_hash IS NULL))),
    CONSTRAINT people_email_check CHECK ((email = lower(email))),
    CONSTRAINT people_email_key UNIQUE (email),
    CONSTRAINT people_kind CHECK (((kind <> 'person'::text) = machine)),
    CONSTRAINT people_kind_check CHECK ((kind = ANY (ARRAY['person'::text, 'machine'::text, 'bot'::text, 'system'::text]))),
    CONSTRAINT people_pkey PRIMARY KEY (id),
    CONSTRAINT people_username_check CHECK ((username ~ '^[a-z0-9][a-z0-9._-]{1,39}$'::text)),
    CONSTRAINT people_username_key UNIQUE (username)
);

CREATE TABLE account_keys (
    id text NOT NULL,
    person_id uuid NOT NULL,
    secret_hash bytea NOT NULL,
    created_by text NOT NULL,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    expires_at timestamp with time zone,
    last_used_at timestamp with time zone,
    CONSTRAINT account_keys_id_check CHECK ((char_length(id) <= 40)),
    CONSTRAINT account_keys_person_id_key UNIQUE (person_id),
    CONSTRAINT account_keys_pkey PRIMARY KEY (id),
    CONSTRAINT account_keys_person_id_fkey FOREIGN KEY (person_id) REFERENCES people(id) ON DELETE CASCADE
);

CREATE TABLE bots (
    id uuid DEFAULT gen_random_uuid() NOT NULL,
    key text NOT NULL,
    connection text,
    person_id uuid NOT NULL,
    enabled boolean DEFAULT true NOT NULL,
    retired_at timestamp with time zone,
    CONSTRAINT bots_person_id_key UNIQUE (person_id),
    CONSTRAINT bots_pkey PRIMARY KEY (id),
    CONSTRAINT bots_person_id_fkey FOREIGN KEY (person_id) REFERENCES people(id)
);
CREATE UNIQUE INDEX bots_current ON bots (key, COALESCE(connection, ''::text)) WHERE (retired_at IS NULL);

CREATE TABLE calendar_links (
    person_id uuid NOT NULL,
    token_hash bytea NOT NULL,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    used_at timestamp with time zone,
    CONSTRAINT calendar_links_pkey PRIMARY KEY (person_id),
    CONSTRAINT calendar_links_token_hash_key UNIQUE (token_hash),
    CONSTRAINT calendar_links_person_id_fkey FOREIGN KEY (person_id) REFERENCES people(id) ON DELETE CASCADE
);

CREATE TABLE instance_history (
    id bigint GENERATED ALWAYS AS IDENTITY NOT NULL,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    actor text NOT NULL,
    action text NOT NULL,
    detail text DEFAULT ''::text NOT NULL,
    actor_id uuid,
    subject_id uuid,
    CONSTRAINT instance_history_pkey PRIMARY KEY (id),
    CONSTRAINT instance_history_actor_id_fkey FOREIGN KEY (actor_id) REFERENCES people(id),
    CONSTRAINT instance_history_subject_id_fkey FOREIGN KEY (subject_id) REFERENCES people(id)
);

CREATE TABLE sign_in_identities (
    issuer text NOT NULL,
    subject text NOT NULL,
    person_id uuid NOT NULL,
    account text DEFAULT ''::text NOT NULL,
    CONSTRAINT sign_in_identities_issuer_person_id_key UNIQUE (issuer, person_id),
    CONSTRAINT sign_in_identities_pkey PRIMARY KEY (issuer, subject),
    CONSTRAINT sign_in_identities_person_id_fkey FOREIGN KEY (person_id) REFERENCES people(id) ON DELETE CASCADE
);

CREATE TABLE passkeys (
    id uuid DEFAULT gen_random_uuid() NOT NULL,
    person_id uuid NOT NULL,
    name text NOT NULL,
    credential_id bytea NOT NULL,
    credential jsonb NOT NULL,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    used_at timestamp with time zone,
    CONSTRAINT passkeys_credential_id_key UNIQUE (credential_id),
    CONSTRAINT passkeys_name_check CHECK (((length(name) >= 1) AND (length(name) <= 60))),
    CONSTRAINT passkeys_pkey PRIMARY KEY (id),
    CONSTRAINT passkeys_person_id_fkey FOREIGN KEY (person_id) REFERENCES people(id) ON DELETE CASCADE
);
CREATE INDEX passkeys_person ON passkeys (person_id);

CREATE TABLE password_links (
    token_hash bytea NOT NULL,
    person_id uuid NOT NULL,
    expires_at timestamp with time zone NOT NULL,
    by_email boolean DEFAULT false NOT NULL,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    CONSTRAINT password_links_pkey PRIMARY KEY (token_hash),
    CONSTRAINT password_links_person_id_fkey FOREIGN KEY (person_id) REFERENCES people(id) ON DELETE CASCADE
);

CREATE TABLE roles (
    kind text NOT NULL,
    id text NOT NULL,
    name text NOT NULL,
    about text DEFAULT ''::text NOT NULL,
    fixed boolean DEFAULT false NOT NULL,
    "position" integer DEFAULT 100 NOT NULL,
    CONSTRAINT roles_about_check CHECK ((length(about) <= 200)),
    CONSTRAINT roles_kind_check CHECK ((kind = ANY (ARRAY['instance'::text, 'project'::text, 'machine'::text]))),
    CONSTRAINT roles_name_check CHECK (((length(name) >= 1) AND (length(name) <= 60))),
    CONSTRAINT roles_pkey PRIMARY KEY (kind, id)
);
CREATE UNIQUE INDEX roles_name ON roles (kind, lower(name));

CREATE TABLE role_permissions (
    kind text NOT NULL,
    role text NOT NULL,
    permission text NOT NULL,
    CONSTRAINT role_permissions_check CHECK (((permission = '*'::text) = ((kind = 'instance'::text) AND (role = 'root'::text)))),
    CONSTRAINT role_permissions_pkey PRIMARY KEY (kind, role, permission),
    CONSTRAINT role_permissions_kind_role_fkey FOREIGN KEY (kind, role) REFERENCES roles(kind, id) ON DELETE CASCADE
);

CREATE TABLE sign_in_attempts (
    key text NOT NULL,
    count integer NOT NULL,
    until timestamp with time zone NOT NULL,
    CONSTRAINT sign_in_attempts_pkey PRIMARY KEY (key)
);

CREATE TABLE sign_in_providers (
    id uuid DEFAULT gen_random_uuid() NOT NULL,
    kind text DEFAULT 'oidc'::text NOT NULL,
    name text NOT NULL,
    issuer text NOT NULL,
    client_id text NOT NULL,
    sealed_secret bytea,
    scopes text DEFAULT 'openid profile email'::text NOT NULL,
    roles_path text DEFAULT ''::text NOT NULL,
    enabled boolean DEFAULT false NOT NULL,
    create_people boolean DEFAULT false NOT NULL,
    only_from text DEFAULT ''::text NOT NULL,
    sync_roles boolean DEFAULT true NOT NULL,
    sync_name boolean DEFAULT false NOT NULL,
    required_roles text[] DEFAULT '{}'::text[] NOT NULL,
    sign_out_there boolean DEFAULT false NOT NULL,
    follow_session boolean DEFAULT false NOT NULL,
    CONSTRAINT sign_in_providers_issuer_key UNIQUE (issuer),
    CONSTRAINT sign_in_providers_name_check CHECK (((length(name) >= 1) AND (length(name) <= 60))),
    CONSTRAINT sign_in_providers_pkey PRIMARY KEY (id)
);

CREATE TABLE person_roles (
    person_id uuid NOT NULL,
    role text NOT NULL,
    provider_id uuid,
    role_kind text NOT NULL,
    CONSTRAINT person_roles_pkey PRIMARY KEY (person_id),
    CONSTRAINT person_roles_person_id_fkey FOREIGN KEY (person_id) REFERENCES people(id),
    CONSTRAINT person_roles_provider_id_fkey FOREIGN KEY (provider_id) REFERENCES sign_in_providers(id) ON DELETE SET NULL,
    CONSTRAINT person_roles_role FOREIGN KEY (role_kind, role) REFERENCES roles(kind, id)
);
CREATE UNIQUE INDEX person_roles_machine_role ON person_roles (role) WHERE (role_kind = 'machine'::text);

CREATE TABLE pending_sign_in_links (
    token_hash bytea NOT NULL,
    provider_id uuid NOT NULL,
    person_id uuid NOT NULL,
    issuer text NOT NULL,
    subject text NOT NULL,
    account text DEFAULT ''::text NOT NULL,
    expires_at timestamp with time zone DEFAULT (now() + '00:10:00'::interval) NOT NULL,
    CONSTRAINT pending_sign_in_links_pkey PRIMARY KEY (token_hash),
    CONSTRAINT pending_sign_in_links_person_id_fkey FOREIGN KEY (person_id) REFERENCES people(id) ON DELETE CASCADE,
    CONSTRAINT pending_sign_in_links_provider_id_fkey FOREIGN KEY (provider_id) REFERENCES sign_in_providers(id) ON DELETE CASCADE
);
CREATE INDEX pending_sign_in_links_expires ON pending_sign_in_links (expires_at);

CREATE TABLE sign_in_pauses (
    id bigint GENERATED ALWAYS AS IDENTITY NOT NULL,
    kind text NOT NULL,
    person_id uuid,
    provider_id uuid,
    data jsonb DEFAULT '{}'::jsonb NOT NULL,
    paused_at timestamp with time zone DEFAULT now() NOT NULL,
    CONSTRAINT sign_in_pauses_kind_check CHECK ((kind = ANY (ARRAY['provider'::text, 'passkey'::text, 'two_step'::text, 'rules'::text]))),
    CONSTRAINT sign_in_pauses_pkey PRIMARY KEY (id),
    CONSTRAINT sign_in_pauses_person_id_fkey FOREIGN KEY (person_id) REFERENCES people(id) ON DELETE CASCADE,
    CONSTRAINT sign_in_pauses_provider_id_fkey FOREIGN KEY (provider_id) REFERENCES sign_in_providers(id) ON DELETE CASCADE
);

CREATE TABLE sign_in_roles (
    provider_id uuid NOT NULL,
    value text NOT NULL,
    role text NOT NULL,
    "position" integer DEFAULT 0 NOT NULL,
    role_kind text GENERATED ALWAYS AS ('instance'::text) STORED NOT NULL,
    CONSTRAINT sign_in_roles_no_root CHECK ((role <> 'root'::text)),
    CONSTRAINT sign_in_roles_pkey PRIMARY KEY (provider_id, value),
    CONSTRAINT sign_in_roles_provider_id_fkey FOREIGN KEY (provider_id) REFERENCES sign_in_providers(id) ON DELETE CASCADE,
    CONSTRAINT sign_in_roles_role FOREIGN KEY (role_kind, role) REFERENCES roles(kind, id)
);

CREATE TABLE sign_in_steps (
    token_hash bytea NOT NULL,
    person_id uuid NOT NULL,
    expires_at timestamp with time zone DEFAULT (now() + '00:10:00'::interval) NOT NULL,
    CONSTRAINT sign_in_steps_pkey PRIMARY KEY (token_hash),
    CONSTRAINT sign_in_steps_person_id_fkey FOREIGN KEY (person_id) REFERENCES people(id) ON DELETE CASCADE
);

CREATE TABLE two_step_challenges (
    person_id uuid NOT NULL,
    kind text NOT NULL,
    data bytea NOT NULL,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    expires_at timestamp with time zone DEFAULT (now() + '00:10:00'::interval) NOT NULL,
    CONSTRAINT two_step_challenges_kind_check CHECK ((kind = ANY (ARRAY['email'::text, 'passkey-use'::text, 'passkey-add'::text]))),
    CONSTRAINT two_step_challenges_pkey PRIMARY KEY (person_id, kind),
    CONSTRAINT two_step_challenges_person_id_fkey FOREIGN KEY (person_id) REFERENCES people(id) ON DELETE CASCADE
);

CREATE TABLE two_steps (
    person_id uuid NOT NULL,
    sealed_secret bytea,
    confirmed boolean DEFAULT false NOT NULL,
    last_step bigint DEFAULT 0 NOT NULL,
    recovery bytea[] DEFAULT '{}'::bytea[] NOT NULL,
    email boolean DEFAULT false NOT NULL,
    prefer text DEFAULT ''::text NOT NULL,
    CONSTRAINT two_steps_app CHECK (((NOT confirmed) OR (sealed_secret IS NOT NULL))),
    CONSTRAINT two_steps_person_id_key UNIQUE (person_id),
    CONSTRAINT two_steps_prefer_check CHECK ((prefer = ANY (ARRAY[''::text, 'app'::text, 'passkey'::text, 'email'::text]))),
    CONSTRAINT two_steps_person_id_fkey FOREIGN KEY (person_id) REFERENCES people(id) ON DELETE CASCADE
);

CREATE TABLE workspace_logos (
    name text NOT NULL,
    image bytea NOT NULL,
    type text NOT NULL,
    uploaded_at timestamp with time zone DEFAULT now() NOT NULL,
    CONSTRAINT workspace_logos_pkey PRIMARY KEY (name)
);

INSERT INTO instance_settings (one, password_login, setup_code, two_step_required, email_failure, email_failed_at, root_two_step, step_app, step_passkey, step_email, mcp, own_apps, calendar_links, name, setup_open_until, onboarding, secret_key_fingerprint, email_settings, sealed_email_secrets) VALUES (true, true, NULL, false, '', NULL, false, true, false, false, true, true, true, '', NULL, 'done', '', '{}', NULL);

INSERT INTO people (id, email, name, password_hash, active, username, machine, deleted_at, kind, password_allowed, time_zone, welcomed_at, pilot_memory) VALUES ('00000000-0000-4000-8000-000000000001', 'pilot@bot.invalid', 'Pilot', NULL, true, NULL, true, NULL, 'bot', true, '', NULL, true);
INSERT INTO people (id, email, name, password_hash, active, username, machine, deleted_at, kind, password_allowed, time_zone, welcomed_at, pilot_memory) VALUES ('00000000-0000-4000-8000-000000000002', 'imported@system.invalid', 'Imported', NULL, true, NULL, true, NULL, 'system', true, '', NULL, true);
INSERT INTO people (id, email, name, password_hash, active, username, machine, deleted_at, kind, password_allowed, time_zone, welcomed_at, pilot_memory) VALUES ('00000000-0000-4000-8000-000000000003', 'kam@system.invalid', 'kam', NULL, true, NULL, true, NULL, 'system', true, '', NULL, true);

INSERT INTO bots (id, key, connection, person_id, enabled, retired_at) VALUES ('00000000-0000-4000-8000-000000000001', 'pilot', NULL, '00000000-0000-4000-8000-000000000001', true, NULL);

INSERT INTO roles (kind, id, name, about, fixed, "position") VALUES ('instance', 'root', 'Root', 'Everything, including sign-in methods and rules', true, 0);
INSERT INTO roles (kind, id, name, about, fixed, "position") VALUES ('instance', 'admin', 'Admin', 'People, settings and every project', false, 1);
INSERT INTO roles (kind, id, name, about, fixed, "position") VALUES ('instance', 'member', 'Member', 'The wiki, Pilot, and projects they are added to', false, 2);
INSERT INTO roles (kind, id, name, about, fixed, "position") VALUES ('instance', 'viewer', 'Viewer', 'Reads the wiki, and projects they are added to', false, 3);
INSERT INTO roles (kind, id, name, about, fixed, "position") VALUES ('project', 'admin', 'Project admin', 'Everything in the project', true, 0);
INSERT INTO roles (kind, id, name, about, fixed, "position") VALUES ('project', 'member', 'Member', 'Works on items and plans', false, 1);
INSERT INTO roles (kind, id, name, about, fixed, "position") VALUES ('project', 'viewer', 'Viewer', 'Only reads', false, 2);
INSERT INTO roles (kind, id, name, about, fixed, "position") VALUES ('project', 'bot', 'Bot', 'Reads, comments and changes items, for a bot', true, 3);

INSERT INTO role_permissions (kind, role, permission) VALUES ('instance', 'root', '*');
INSERT INTO role_permissions (kind, role, permission) VALUES ('instance', 'admin', 'people.manage');
INSERT INTO role_permissions (kind, role, permission) VALUES ('instance', 'admin', 'roles.manage');
INSERT INTO role_permissions (kind, role, permission) VALUES ('instance', 'admin', 'integrations.manage');
INSERT INTO role_permissions (kind, role, permission) VALUES ('instance', 'admin', 'ai.manage');
INSERT INTO role_permissions (kind, role, permission) VALUES ('instance', 'admin', 'history.read');
INSERT INTO role_permissions (kind, role, permission) VALUES ('instance', 'admin', 'projects.create');
INSERT INTO role_permissions (kind, role, permission) VALUES ('instance', 'admin', 'wiki.read');
INSERT INTO role_permissions (kind, role, permission) VALUES ('instance', 'admin', 'wiki.write');
INSERT INTO role_permissions (kind, role, permission) VALUES ('instance', 'admin', 'wiki.manage');
INSERT INTO role_permissions (kind, role, permission) VALUES ('instance', 'admin', 'project.read');
INSERT INTO role_permissions (kind, role, permission) VALUES ('instance', 'admin', 'comments.write');
INSERT INTO role_permissions (kind, role, permission) VALUES ('instance', 'admin', 'items.write');
INSERT INTO role_permissions (kind, role, permission) VALUES ('instance', 'admin', 'project.manage');
INSERT INTO role_permissions (kind, role, permission) VALUES ('instance', 'admin', 'members.manage');
INSERT INTO role_permissions (kind, role, permission) VALUES ('instance', 'member', 'projects.create');
INSERT INTO role_permissions (kind, role, permission) VALUES ('instance', 'member', 'wiki.read');
INSERT INTO role_permissions (kind, role, permission) VALUES ('instance', 'member', 'wiki.write');
INSERT INTO role_permissions (kind, role, permission) VALUES ('instance', 'viewer', 'wiki.read');
INSERT INTO role_permissions (kind, role, permission) VALUES ('project', 'admin', 'project.read');
INSERT INTO role_permissions (kind, role, permission) VALUES ('project', 'admin', 'comments.write');
INSERT INTO role_permissions (kind, role, permission) VALUES ('project', 'admin', 'items.write');
INSERT INTO role_permissions (kind, role, permission) VALUES ('project', 'admin', 'project.manage');
INSERT INTO role_permissions (kind, role, permission) VALUES ('project', 'admin', 'members.manage');
INSERT INTO role_permissions (kind, role, permission) VALUES ('project', 'member', 'project.read');
INSERT INTO role_permissions (kind, role, permission) VALUES ('project', 'member', 'comments.write');
INSERT INTO role_permissions (kind, role, permission) VALUES ('project', 'member', 'items.write');
INSERT INTO role_permissions (kind, role, permission) VALUES ('project', 'viewer', 'project.read');
INSERT INTO role_permissions (kind, role, permission) VALUES ('instance', 'admin', 'mcp.use');
INSERT INTO role_permissions (kind, role, permission) VALUES ('instance', 'member', 'mcp.use');
INSERT INTO role_permissions (kind, role, permission) VALUES ('instance', 'admin', 'apps.create');
INSERT INTO role_permissions (kind, role, permission) VALUES ('instance', 'admin', 'repositories.manage');
INSERT INTO role_permissions (kind, role, permission) VALUES ('project', 'admin', 'repositories.manage');
INSERT INTO role_permissions (kind, role, permission) VALUES ('project', 'bot', 'project.read');
INSERT INTO role_permissions (kind, role, permission) VALUES ('project', 'bot', 'comments.write');
INSERT INTO role_permissions (kind, role, permission) VALUES ('project', 'bot', 'items.write');
INSERT INTO role_permissions (kind, role, permission) VALUES ('instance', 'admin', 'reminders.read');
INSERT INTO role_permissions (kind, role, permission) VALUES ('instance', 'admin', 'reminders.write');
INSERT INTO role_permissions (kind, role, permission) VALUES ('instance', 'member', 'reminders.read');
INSERT INTO role_permissions (kind, role, permission) VALUES ('instance', 'member', 'reminders.write');
INSERT INTO role_permissions (kind, role, permission) VALUES ('instance', 'admin', 'memories.read');
INSERT INTO role_permissions (kind, role, permission) VALUES ('instance', 'admin', 'memories.write');
INSERT INTO role_permissions (kind, role, permission) VALUES ('instance', 'member', 'memories.read');
INSERT INTO role_permissions (kind, role, permission) VALUES ('instance', 'member', 'memories.write');
INSERT INTO role_permissions (kind, role, permission) VALUES ('instance', 'admin', 'pilot.use');
INSERT INTO role_permissions (kind, role, permission) VALUES ('instance', 'member', 'pilot.use');
INSERT INTO role_permissions (kind, role, permission) VALUES ('instance', 'viewer', 'pilot.use');
INSERT INTO role_permissions (kind, role, permission) VALUES ('instance', 'admin', 'pilot.manage');

-- migrate: down
DROP TABLE workspace_logos,
 two_steps,
 two_step_challenges,
 sign_in_steps,
 sign_in_roles,
 sign_in_pauses,
 pending_sign_in_links,
 person_roles,
 sign_in_providers,
 sign_in_attempts,
 role_permissions,
 roles,
 password_links,
 passkeys,
 sign_in_identities,
 instance_history,
 calendar_links,
 bots,
 account_keys,
 people,
 instance_settings;
