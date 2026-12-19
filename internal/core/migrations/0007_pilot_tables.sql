-- description: The tables of Pilot's chats, settings, suggestions and other services
-- migrate: up
-- Pilot: AI providers, chats, suggestions, replies, usage and outside connections.

CREATE TABLE ai_chats (
    id uuid DEFAULT gen_random_uuid() PRIMARY KEY,
    person_id uuid NOT NULL REFERENCES people(id) ON DELETE CASCADE,
    title text DEFAULT '' NOT NULL,
    scope uuid[],
    item_id uuid REFERENCES work_items(id) ON DELETE SET NULL,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    used_at timestamp with time zone DEFAULT now() NOT NULL,
    read_only boolean DEFAULT false NOT NULL,
    page_id uuid REFERENCES wiki_pages(id) ON DELETE SET NULL,
    research text DEFAULT '' NOT NULL,
    working_until timestamp with time zone,
    working_on bigint,
    CHECK (research IN ('', 'cause', 'plan')),
    CHECK (length(title) <= 120)
);
CREATE INDEX ai_chats_owner ON ai_chats (person_id, used_at DESC);
CREATE INDEX ai_chats_used ON ai_chats (used_at);

CREATE TABLE ai_chat_projects (
    chat_id uuid NOT NULL REFERENCES ai_chats(id) ON DELETE CASCADE,
    project_id uuid NOT NULL,
    PRIMARY KEY (chat_id, project_id)
);

CREATE TABLE ai_messages (
    id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    chat_id uuid NOT NULL REFERENCES ai_chats(id) ON DELETE CASCADE,
    role text NOT NULL,
    content json NOT NULL,
    ending text DEFAULT '' NOT NULL,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    CHECK (ending IN ('', 'stopped', 'cut_off', 'declined', 'limit', 'failed')),
    CHECK (role IN ('user', 'assistant'))
);
CREATE INDEX ai_messages_chat ON ai_messages (chat_id, id);

CREATE TABLE ai_project_settings (
    project_id uuid PRIMARY KEY REFERENCES projects(id) ON DELETE CASCADE,
    mode text NOT NULL,
    read_files boolean DEFAULT false NOT NULL,
    read_code boolean DEFAULT false NOT NULL,
    read_source boolean DEFAULT false NOT NULL,
    in_comments boolean DEFAULT true NOT NULL,
    CHECK (mode IN ('off', 'read', 'propose'))
);

CREATE TABLE ai_providers (
    kind text PRIMARY KEY,
    sealed_key bytea NOT NULL,
    key_hint text NOT NULL,
    model text DEFAULT '' NOT NULL,
    input_price double precision DEFAULT 0 NOT NULL,
    output_price double precision DEFAULT 0 NOT NULL,
    enabled boolean DEFAULT true NOT NULL,
    "position" integer NOT NULL,
    failed_at timestamp with time zone,
    failure text DEFAULT '' NOT NULL,
    CHECK (failure IN ('', 'key', 'balance', 'busy', 'model', 'down')),
    CHECK ((input_price >= (0)::double precision) AND (input_price <= (10000)::double precision)),
    CHECK (length(model) <= 200),
    CHECK ((output_price >= (0)::double precision) AND (output_price <= (10000)::double precision)),
    CHECK (sealed_key <> '\x'::bytea)
);

CREATE TABLE ai_replies (
    question_id bigint PRIMARY KEY REFERENCES item_activity(id) ON DELETE CASCADE,
    item_id uuid NOT NULL REFERENCES work_items(id) ON DELETE CASCADE,
    person_id uuid NOT NULL REFERENCES people(id) ON DELETE CASCADE,
    chat_id uuid REFERENCES ai_chats(id) ON DELETE SET NULL,
    answer_id bigint UNIQUE REFERENCES item_activity(id) ON DELETE SET NULL,
    status text DEFAULT 'running' NOT NULL,
    message text DEFAULT '' NOT NULL,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    private_answer text,
    CHECK (status IN ('running', 'done', 'failed'))
);
CREATE INDEX ai_replies_chat ON ai_replies (chat_id);
CREATE INDEX ai_replies_item ON ai_replies (item_id);

CREATE TABLE ai_settings (
    one boolean DEFAULT true PRIMARY KEY,
    enabled boolean DEFAULT false NOT NULL,
    person_daily_limit bigint DEFAULT 2000000 NOT NULL,
    monthly_limit bigint DEFAULT 50000000 NOT NULL,
    web_mode text DEFAULT 'off' NOT NULL,
    web_sites text[] DEFAULT '{}'::text[] NOT NULL,
    keep_unclear boolean DEFAULT false NOT NULL,
    chat_instructions text DEFAULT '' NOT NULL,
    summary_instructions text DEFAULT '' NOT NULL,
    CHECK (length(chat_instructions) <= 4000),
    CHECK (monthly_limit >= 0),
    CHECK (one),
    CHECK (person_daily_limit >= 0),
    CHECK (length(summary_instructions) <= 4000),
    CHECK (web_mode IN ('off', 'list', 'any'))
);

CREATE TABLE ai_suggestions (
    id uuid PRIMARY KEY,
    chat_id uuid NOT NULL REFERENCES ai_chats(id) ON DELETE CASCADE,
    call_id text NOT NULL,
    "position" integer NOT NULL,
    project_id uuid NOT NULL REFERENCES projects(id) ON DELETE CASCADE,
    item_id uuid REFERENCES work_items(id) ON DELETE CASCADE,
    is_new boolean NOT NULL,
    fields jsonb NOT NULL,
    status text DEFAULT 'open' NOT NULL,
    activity bigint[] DEFAULT '{}'::bigint[] NOT NULL,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    CHECK (is_new OR (item_id IS NOT NULL)),
    CHECK (status IN ('open', 'applied', 'dismissed', 'undone'))
);
CREATE INDEX ai_suggestions_chat ON ai_suggestions (chat_id, created_at, call_id, "position");
CREATE INDEX ai_suggestions_item ON ai_suggestions (item_id);
CREATE INDEX ai_suggestions_project ON ai_suggestions (project_id);

CREATE TABLE ai_summaries (
    item_id uuid PRIMARY KEY REFERENCES work_items(id) ON DELETE CASCADE,
    body text NOT NULL,
    source_hash bytea NOT NULL,
    created_at timestamp with time zone DEFAULT now() NOT NULL
);

CREATE TABLE ai_usage (
    id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    person_id uuid NOT NULL REFERENCES people(id) ON DELETE CASCADE,
    project_id uuid REFERENCES projects(id) ON DELETE SET NULL,
    feature text NOT NULL,
    status text DEFAULT 'running' NOT NULL,
    model text DEFAULT '' NOT NULL,
    input_tokens bigint DEFAULT 0 NOT NULL,
    output_tokens bigint DEFAULT 0 NOT NULL,
    cost bigint NOT NULL,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    CHECK (status IN ('running', 'done', 'failed'))
);
CREATE INDEX ai_usage_period ON ai_usage (created_at);

CREATE TABLE pilot_connections (
    id uuid DEFAULT gen_random_uuid() PRIMARY KEY,
    name text NOT NULL,
    url text NOT NULL,
    sign_in text NOT NULL,
    header text DEFAULT 'Authorization' NOT NULL,
    sealed_key bytea,
    sealed_app bytea,
    enabled boolean DEFAULT true NOT NULL,
    for_everyone boolean DEFAULT false NOT NULL,
    all_projects boolean DEFAULT true NOT NULL,
    tools jsonb DEFAULT '[]'::jsonb NOT NULL,
    loaded_at timestamp with time zone,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    sealed_headers bytea,
    own_form jsonb DEFAULT '{}'::jsonb NOT NULL,
    scopes text DEFAULT '' NOT NULL,
    authorize_url text DEFAULT '' NOT NULL,
    token_url text DEFAULT '' NOT NULL,
    CHECK (char_length(authorize_url) <= 500),
    CHECK ((NOT for_everyone) OR (sign_in <> ALL (ARRAY['personal', 'own_key']))),
    CHECK ((char_length(name) >= 1) AND (char_length(name) <= 40)),
    CHECK (char_length(scopes) <= 1000),
    CHECK (sign_in IN ('none', 'key', 'own_key', 'personal', 'app')),
    CHECK (char_length(token_url) <= 500),
    CHECK (char_length(url) <= 500)
);
CREATE UNIQUE INDEX pilot_connections_name ON pilot_connections (lower(name));

CREATE TABLE pilot_connection_access (
    connection_id uuid NOT NULL REFERENCES pilot_connections(id) ON DELETE CASCADE,
    role_kind text GENERATED ALWAYS AS ('instance') STORED NOT NULL,
    role text,
    person_id uuid REFERENCES people(id) ON DELETE CASCADE,
    CHECK (num_nonnulls(role, person_id) = 1),
    CONSTRAINT pilot_connection_access_connection_id_role_person_id_key UNIQUE NULLS NOT DISTINCT (connection_id, role, person_id),
    FOREIGN KEY (role_kind, role) REFERENCES roles(kind, id) ON DELETE CASCADE
);

CREATE TABLE pilot_connection_accounts (
    connection_id uuid NOT NULL REFERENCES pilot_connections(id) ON DELETE CASCADE,
    person_id uuid NOT NULL REFERENCES people(id) ON DELETE CASCADE,
    sealed_token bytea NOT NULL,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    PRIMARY KEY (connection_id, person_id)
);

CREATE TABLE pilot_connection_projects (
    connection_id uuid NOT NULL REFERENCES pilot_connections(id) ON DELETE CASCADE,
    project_id uuid NOT NULL REFERENCES projects(id) ON DELETE CASCADE,
    PRIMARY KEY (connection_id, project_id)
);

CREATE TABLE pilot_connection_states (
    state_hash bytea PRIMARY KEY,
    connection_id uuid NOT NULL REFERENCES pilot_connections(id) ON DELETE CASCADE,
    person_id uuid NOT NULL REFERENCES people(id) ON DELETE CASCADE,
    sealed bytea NOT NULL,
    expires_at timestamp with time zone DEFAULT (now() + '00:10:00'::interval) NOT NULL
);

CREATE TABLE pilot_counts (
    day date DEFAULT ((now() AT TIME ZONE 'UTC'))::date NOT NULL,
    topic text NOT NULL,
    name text NOT NULL,
    count bigint DEFAULT 1 NOT NULL,
    CHECK (length(name) <= 40),
    CHECK (topic IN ('slack', 'request', 'suggestion')),
    PRIMARY KEY (day, topic, name)
);

CREATE TABLE pilot_unclear (
    id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    body text NOT NULL,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    CHECK (length(body) <= 1000)
);
CREATE INDEX pilot_unclear_time ON pilot_unclear (created_at);

CREATE TABLE ai_ratings (
    id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    message_id bigint UNIQUE REFERENCES ai_messages(id) ON DELETE SET NULL,
    good boolean NOT NULL,
    reason text DEFAULT '' NOT NULL,
    note text DEFAULT '' NOT NULL,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    CHECK (length(note) <= 500),
    CHECK (reason IN ('', 'wrong', 'missing', 'long', 'other'))
);
CREATE INDEX ai_ratings_created ON ai_ratings (created_at);

-- A tool with no rows here is for everyone who may use its service. With rows, only for those roles; root always.
CREATE TABLE pilot_connection_tool_access (
    connection_id uuid NOT NULL REFERENCES pilot_connections(id) ON DELETE CASCADE,
    tool text NOT NULL,
    role_kind text GENERATED ALWAYS AS ('instance') STORED NOT NULL,
    role text NOT NULL,
    CHECK (char_length(tool) <= 4000),
    PRIMARY KEY (connection_id, tool, role),
    FOREIGN KEY (role_kind, role) REFERENCES roles(kind, id) ON DELETE CASCADE
);

-- Only who, which tool and what came of it: what was sent or answered is never kept, because it can hold anything.
CREATE TABLE pilot_tool_calls (
    id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    connection_id uuid REFERENCES pilot_connections(id) ON DELETE SET NULL,
    -- Kept as they were, so the record still reads after a service is removed or renamed.
    connection_name text NOT NULL,
    tool text NOT NULL,
    tool_title text NOT NULL,
    person_id uuid REFERENCES people(id) ON DELETE SET NULL,
    -- allowed, refused or failed.
    outcome text NOT NULL,
    at timestamp with time zone DEFAULT now() NOT NULL,
    CHECK (char_length(connection_name) <= 40),
    CHECK (char_length(tool) <= 4000),
    CHECK (char_length(tool_title) <= 4000)
);
CREATE INDEX pilot_tool_calls_connection ON pilot_tool_calls (connection_id, id DESC);

-- migrate: down
DROP TABLE IF EXISTS pilot_tool_calls CASCADE;
DROP TABLE IF EXISTS pilot_connection_tool_access CASCADE;
DROP TABLE IF EXISTS ai_ratings CASCADE;
DROP TABLE IF EXISTS pilot_unclear CASCADE;
DROP TABLE IF EXISTS pilot_counts CASCADE;
DROP TABLE IF EXISTS pilot_connection_states CASCADE;
DROP TABLE IF EXISTS pilot_connection_projects CASCADE;
DROP TABLE IF EXISTS pilot_connection_accounts CASCADE;
DROP TABLE IF EXISTS pilot_connection_access CASCADE;
DROP TABLE IF EXISTS pilot_connections CASCADE;
DROP TABLE IF EXISTS ai_usage CASCADE;
DROP TABLE IF EXISTS ai_summaries CASCADE;
DROP TABLE IF EXISTS ai_suggestions CASCADE;
DROP TABLE IF EXISTS ai_settings CASCADE;
DROP TABLE IF EXISTS ai_replies CASCADE;
DROP TABLE IF EXISTS ai_providers CASCADE;
DROP TABLE IF EXISTS ai_project_settings CASCADE;
DROP TABLE IF EXISTS ai_messages CASCADE;
DROP TABLE IF EXISTS ai_chat_projects CASCADE;
DROP TABLE IF EXISTS ai_chats CASCADE;
