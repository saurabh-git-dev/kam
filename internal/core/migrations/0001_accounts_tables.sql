-- description: The tables of people, roles, sign-in and the settings of this kam
-- migrate: up
-- People, their roles and how they sign in.

CREATE TABLE instance_settings (
    one boolean DEFAULT true PRIMARY KEY,
    password_login boolean DEFAULT true NOT NULL,
    imported boolean DEFAULT false NOT NULL,
    setup_code bytea,
    two_step_required boolean DEFAULT false NOT NULL,
    email_failure text DEFAULT '' NOT NULL,
    email_failed_at timestamp with time zone,
    root_two_step boolean DEFAULT true NOT NULL,
    step_app boolean DEFAULT true NOT NULL,
    step_passkey boolean DEFAULT false NOT NULL,
    step_email boolean DEFAULT false NOT NULL,
    mcp boolean DEFAULT true NOT NULL,
    own_apps boolean DEFAULT true NOT NULL,
    calendar_links boolean DEFAULT true NOT NULL,
    name text DEFAULT '' NOT NULL,
    CHECK (one)
);

CREATE TABLE people (
    id uuid DEFAULT gen_random_uuid() PRIMARY KEY,
    email text NOT NULL UNIQUE,
    name text NOT NULL,
    password_hash text,
    active boolean DEFAULT true NOT NULL,
    username text UNIQUE,
    machine boolean DEFAULT false NOT NULL,
    deleted_at timestamp with time zone,
    kind text DEFAULT 'person' NOT NULL,
    password_allowed boolean DEFAULT true NOT NULL,
    time_zone text DEFAULT '' NOT NULL,
    CONSTRAINT deleted_is_off CHECK ((deleted_at IS NULL) OR (NOT active)),
    CONSTRAINT machine_without_password CHECK ((NOT machine) OR (password_hash IS NULL)),
    CHECK (email = lower(email)),
    CONSTRAINT people_kind CHECK ((kind <> 'person') = machine),
    CHECK (kind IN ('person', 'machine', 'bot', 'system')),
    CHECK (username ~ '^[a-z0-9][a-z0-9._-]{1,39}$')
);

CREATE TABLE instance_history (
    id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    at timestamp with time zone DEFAULT now() NOT NULL,
    actor text NOT NULL,
    action text NOT NULL,
    detail text DEFAULT '' NOT NULL,
    actor_id uuid REFERENCES people(id),
    subject_id uuid REFERENCES people(id)
);

CREATE TABLE oidc_identities (
    issuer text NOT NULL,
    subject text NOT NULL,
    person_id uuid NOT NULL REFERENCES people(id) ON DELETE CASCADE,
    account text DEFAULT '' NOT NULL,
    PRIMARY KEY (issuer, subject),
    UNIQUE (issuer, person_id)
);

CREATE TABLE passkeys (
    id uuid DEFAULT gen_random_uuid() PRIMARY KEY,
    person_id uuid NOT NULL REFERENCES people(id) ON DELETE CASCADE,
    name text NOT NULL,
    credential_id bytea NOT NULL UNIQUE,
    credential jsonb NOT NULL,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    used_at timestamp with time zone,
    CHECK ((length(name) >= 1) AND (length(name) <= 60))
);
CREATE INDEX passkeys_person ON passkeys (person_id);

CREATE TABLE password_links (
    token_hash bytea PRIMARY KEY,
    person_id uuid NOT NULL REFERENCES people(id) ON DELETE CASCADE,
    expires_at timestamp with time zone NOT NULL,
    by_email boolean DEFAULT false NOT NULL,
    created_at timestamp with time zone DEFAULT now() NOT NULL
);

CREATE TABLE roles (
    kind text NOT NULL,
    id text NOT NULL,
    name text NOT NULL,
    about text DEFAULT '' NOT NULL,
    fixed boolean DEFAULT false NOT NULL,
    "position" integer DEFAULT 100 NOT NULL,
    CHECK (length(about) <= 200),
    CHECK (kind IN ('instance', 'project')),
    CHECK ((length(name) >= 1) AND (length(name) <= 60)),
    PRIMARY KEY (kind, id)
);
CREATE UNIQUE INDEX roles_name ON roles (kind, lower(name));

CREATE TABLE role_permissions (
    kind text NOT NULL,
    role text NOT NULL,
    permission text NOT NULL,
    CHECK ((permission = '*') = ((kind = 'instance') AND (role = 'root'))),
    PRIMARY KEY (kind, role, permission),
    FOREIGN KEY (kind, role) REFERENCES roles(kind, id) ON DELETE CASCADE
);

CREATE TABLE sign_in_attempts (
    key text PRIMARY KEY,
    count integer NOT NULL,
    until timestamp with time zone NOT NULL
);

CREATE TABLE sign_in_providers (
    id uuid DEFAULT gen_random_uuid() PRIMARY KEY,
    kind text DEFAULT 'oidc' NOT NULL,
    name text NOT NULL,
    issuer text NOT NULL UNIQUE,
    client_id text NOT NULL,
    sealed_secret bytea,
    scopes text DEFAULT 'openid profile email' NOT NULL,
    roles_path text DEFAULT '' NOT NULL,
    enabled boolean DEFAULT false NOT NULL,
    create_people boolean DEFAULT false NOT NULL,
    changed_at timestamp with time zone DEFAULT now() NOT NULL,
    only_from text DEFAULT '' NOT NULL,
    sync_roles boolean DEFAULT true NOT NULL,
    sync_name boolean DEFAULT false NOT NULL,
    required_roles text[] DEFAULT '{}'::text[] NOT NULL,
    sign_out_there boolean DEFAULT false NOT NULL,
    follow_session boolean DEFAULT false NOT NULL,
    CHECK ((length(name) >= 1) AND (length(name) <= 60))
);

CREATE TABLE sign_in_roles (
    provider_id uuid NOT NULL REFERENCES sign_in_providers(id) ON DELETE CASCADE,
    value text NOT NULL,
    role text NOT NULL,
    "position" integer DEFAULT 0 NOT NULL,
    role_kind text GENERATED ALWAYS AS ('instance') STORED NOT NULL,
    CONSTRAINT sign_in_roles_no_root CHECK (role <> 'root'),
    PRIMARY KEY (provider_id, value),
    CONSTRAINT sign_in_roles_role FOREIGN KEY (role_kind, role) REFERENCES roles(kind, id)
);

CREATE TABLE sign_in_steps (
    token_hash bytea PRIMARY KEY,
    person_id uuid NOT NULL REFERENCES people(id) ON DELETE CASCADE,
    expires_at timestamp with time zone DEFAULT (now() + '00:10:00'::interval) NOT NULL
);

CREATE TABLE two_step_challenges (
    person_id uuid NOT NULL REFERENCES people(id) ON DELETE CASCADE,
    kind text NOT NULL,
    data bytea NOT NULL,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    expires_at timestamp with time zone DEFAULT (now() + '00:10:00'::interval) NOT NULL,
    CHECK (kind IN ('email', 'passkey-use', 'passkey-add')),
    PRIMARY KEY (person_id, kind)
);

CREATE TABLE two_steps (
    person_id uuid NOT NULL UNIQUE REFERENCES people(id) ON DELETE CASCADE,
    sealed_secret bytea,
    confirmed boolean DEFAULT false NOT NULL,
    last_step bigint DEFAULT 0 NOT NULL,
    recovery bytea[] DEFAULT '{}'::bytea[] NOT NULL,
    email boolean DEFAULT false NOT NULL,
    prefer text DEFAULT '' NOT NULL,
    CONSTRAINT two_steps_app CHECK ((NOT confirmed) OR (sealed_secret IS NOT NULL)),
    CHECK (prefer IN ('', 'app', 'passkey', 'email'))
);

CREATE TABLE calendar_links (
    person_id uuid PRIMARY KEY REFERENCES people(id) ON DELETE CASCADE,
    token_hash bytea NOT NULL UNIQUE,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    used_at timestamp with time zone
);

CREATE TABLE sign_in_paused (
    id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    kind text NOT NULL,
    person_id uuid REFERENCES people(id) ON DELETE CASCADE,
    provider_id uuid REFERENCES sign_in_providers(id) ON DELETE CASCADE,
    data jsonb DEFAULT '{}'::jsonb NOT NULL,
    paused_at timestamp with time zone DEFAULT now() NOT NULL,
    CHECK (kind IN ('provider', 'passkey', 'two_step', 'rules'))
);

CREATE TABLE pending_sign_in_links (
    token_hash bytea PRIMARY KEY,
    provider_id uuid NOT NULL REFERENCES sign_in_providers(id) ON DELETE CASCADE,
    person_id uuid NOT NULL REFERENCES people(id) ON DELETE CASCADE,
    issuer text NOT NULL,
    subject text NOT NULL,
    account text DEFAULT '' NOT NULL,
    expires_at timestamp with time zone DEFAULT (now() + '00:10:00'::interval) NOT NULL
);
CREATE INDEX pending_sign_in_links_expires ON pending_sign_in_links (expires_at);

CREATE TABLE members (
    person_id uuid PRIMARY KEY REFERENCES people(id),
    role text NOT NULL,
    provider_id uuid REFERENCES sign_in_providers(id) ON DELETE SET NULL,
    role_kind text GENERATED ALWAYS AS ('instance') STORED NOT NULL,
    CONSTRAINT members_role FOREIGN KEY (role_kind, role) REFERENCES roles(kind, id)
);

INSERT INTO instance_settings DEFAULT VALUES;
INSERT INTO people (id, email, name, machine, kind) VALUES
    ('00000000-0000-4000-8000-000000000001', 'pilot@bot.invalid', 'Pilot', true, 'bot'),
    ('00000000-0000-4000-8000-000000000002', 'imported@system.invalid', 'Imported', true, 'system');
INSERT INTO roles (kind, id, name, about, fixed, position) VALUES
    ('instance', 'root', 'Root', 'Everything, including sign-in methods and rules', true, 0),
    ('instance', 'admin', 'Admin', 'People, settings and every project', false, 1),
    ('instance', 'member', 'Member', 'The wiki, Pilot, and projects they are added to', false, 2),
    ('instance', 'viewer', 'Viewer', 'Reads the wiki, and projects they are added to', false, 3),
    ('project', 'admin', 'Project admin', 'Everything in the project', true, 0),
    ('project', 'member', 'Member', 'Works on items and plans', false, 1),
    ('project', 'viewer', 'Viewer', 'Only reads', false, 2);
INSERT INTO role_permissions (kind, role, permission) VALUES
    ('instance', 'root', '*'),
    ('instance', 'admin', 'people.manage'),
    ('instance', 'admin', 'roles.manage'),
    ('instance', 'admin', 'apps.manage'),
    ('instance', 'admin', 'integrations.manage'),
    ('instance', 'admin', 'ai.manage'),
    ('instance', 'admin', 'ai.use'),
    ('instance', 'admin', 'history.read'),
    ('instance', 'admin', 'projects.create'),
    ('instance', 'admin', 'wiki.read'),
    ('instance', 'admin', 'wiki.write'),
    ('instance', 'admin', 'wiki.manage'),
    ('instance', 'admin', 'project.read'),
    ('instance', 'admin', 'comments.write'),
    ('instance', 'admin', 'items.write'),
    ('instance', 'admin', 'project.manage'),
    ('instance', 'admin', 'members.manage'),
    ('instance', 'member', 'ai.use'),
    ('instance', 'member', 'projects.create'),
    ('instance', 'member', 'wiki.read'),
    ('instance', 'member', 'wiki.write'),
    ('instance', 'viewer', 'ai.use'),
    ('instance', 'viewer', 'wiki.read'),
    ('project', 'admin', 'project.read'),
    ('project', 'admin', 'comments.write'),
    ('project', 'admin', 'items.write'),
    ('project', 'admin', 'project.manage'),
    ('project', 'admin', 'members.manage'),
    ('project', 'member', 'project.read'),
    ('project', 'member', 'comments.write'),
    ('project', 'member', 'items.write'),
    ('project', 'viewer', 'project.read'),
    ('instance', 'admin', 'mcp.use'),
    ('instance', 'member', 'mcp.use'),
    ('instance', 'admin', 'apps.create'),
    ('instance', 'admin', 'repositories.manage'),
    ('project', 'admin', 'repositories.manage');

-- migrate: down
DROP TABLE IF EXISTS members CASCADE;
DROP TABLE IF EXISTS pending_sign_in_links CASCADE;
DROP TABLE IF EXISTS sign_in_paused CASCADE;
DROP TABLE IF EXISTS calendar_links CASCADE;
DROP TABLE IF EXISTS two_steps CASCADE;
DROP TABLE IF EXISTS two_step_challenges CASCADE;
DROP TABLE IF EXISTS sign_in_steps CASCADE;
DROP TABLE IF EXISTS sign_in_roles CASCADE;
DROP TABLE IF EXISTS sign_in_providers CASCADE;
DROP TABLE IF EXISTS sign_in_attempts CASCADE;
DROP TABLE IF EXISTS role_permissions CASCADE;
DROP TABLE IF EXISTS roles CASCADE;
DROP TABLE IF EXISTS password_links CASCADE;
DROP TABLE IF EXISTS passkeys CASCADE;
DROP TABLE IF EXISTS oidc_identities CASCADE;
DROP TABLE IF EXISTS instance_history CASCADE;
DROP TABLE IF EXISTS people CASCADE;
DROP TABLE IF EXISTS instance_settings CASCADE;
