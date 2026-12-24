-- description: The tables of Pilot's chats, settings, suggestions and other services
-- migrate: up
-- Pilot: chats, requests, the models for each task, suggestions, replies and outside connections.

CREATE TABLE pilot_chats (
    id uuid DEFAULT gen_random_uuid() NOT NULL,
    person_id uuid NOT NULL,
    title text DEFAULT ''::text NOT NULL,
    scope uuid[],
    item_id uuid,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    used_at timestamp with time zone DEFAULT now() NOT NULL,
    read_only boolean DEFAULT false NOT NULL,
    page_id uuid,
    -- The last choice of research mode, for the chat's next message.
    research boolean DEFAULT false NOT NULL,
    working_until timestamp with time zone,
    working_on bigint,
    -- How the chat started, such as chat, summary, cause, plan, slack or comment.
    category text DEFAULT 'chat'::text NOT NULL,
    archived_at timestamp with time zone,
    -- When its person last opened it, so the list can mark a new answer.
    seen_at timestamp with time zone DEFAULT now() NOT NULL,
    -- The model goes when it is removed from the registry; the person then picks another.
    model_id uuid,
    effort text DEFAULT ''::text NOT NULL,
    -- The prompt size of the chat's last call, as the provider counted it, or an estimate from the text before any answer.
    context_tokens integer,
    context_estimated boolean DEFAULT true NOT NULL,
    CONSTRAINT pilot_chats_category_check CHECK ((length(category) <= 60)),
    CONSTRAINT pilot_chats_title_check CHECK ((length(title) <= 120)),
    CONSTRAINT pilot_chats_pkey PRIMARY KEY (id),
    CONSTRAINT pilot_chats_item_id_fkey FOREIGN KEY (item_id) REFERENCES work_items(id) ON DELETE SET NULL,
    CONSTRAINT pilot_chats_model_id_fkey FOREIGN KEY (model_id) REFERENCES ai_models(id) ON DELETE SET NULL,
    CONSTRAINT pilot_chats_page_id_fkey FOREIGN KEY (page_id) REFERENCES wiki_pages(id) ON DELETE SET NULL,
    CONSTRAINT pilot_chats_person_id_fkey FOREIGN KEY (person_id) REFERENCES people(id) ON DELETE CASCADE
);
CREATE INDEX pilot_chats_owner ON pilot_chats (person_id, used_at DESC);
CREATE INDEX pilot_chats_used ON pilot_chats (used_at);
-- Every archived chat goes after the days in Pilot's settings.
CREATE INDEX pilot_chats_archived ON pilot_chats (used_at) WHERE archived_at IS NOT NULL;
CREATE INDEX pilot_chats_item ON pilot_chats (item_id) WHERE item_id IS NOT NULL;

CREATE TABLE pilot_chat_files (
    id uuid NOT NULL,
    chat_id uuid NOT NULL,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    CONSTRAINT pilot_chat_files_pkey PRIMARY KEY (chat_id, id),
    CONSTRAINT pilot_chat_files_chat_id_fkey FOREIGN KEY (chat_id) REFERENCES pilot_chats(id) ON DELETE CASCADE,
    CONSTRAINT pilot_chat_files_id_fkey FOREIGN KEY (id) REFERENCES files(id)
);
CREATE INDEX pilot_chat_files_chat ON pilot_chat_files (chat_id);
CREATE INDEX pilot_chat_files_file ON pilot_chat_files (id);

CREATE TABLE pilot_chat_projects (
    chat_id uuid NOT NULL,
    project_id uuid NOT NULL,
    CONSTRAINT pilot_chat_projects_pkey PRIMARY KEY (chat_id, project_id),
    CONSTRAINT pilot_chat_projects_chat_id_fkey FOREIGN KEY (chat_id) REFERENCES pilot_chats(id) ON DELETE CASCADE
);

-- One row for each thing a person asks Pilot. A running request is being answered. It keeps the category of its chat,
-- so usage keeps it after the chat is gone. Kind is what it did: answer, summary or compact. Research says it ran in
-- research mode.
CREATE TABLE pilot_requests (
    id bigint GENERATED ALWAYS AS IDENTITY,
    person_id uuid NOT NULL,
    project_id uuid,
    chat_id uuid,
    status text DEFAULT 'running'::text NOT NULL,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    ended_at timestamp with time zone,
    category text NOT NULL,
    kind text NOT NULL,
    research boolean DEFAULT false NOT NULL,
    CONSTRAINT pilot_requests_pkey PRIMARY KEY (id),
    CONSTRAINT pilot_requests_chat_id_fkey FOREIGN KEY (chat_id) REFERENCES pilot_chats(id) ON DELETE SET NULL,
    CONSTRAINT pilot_requests_person_id_fkey FOREIGN KEY (person_id) REFERENCES people(id) ON DELETE CASCADE,
    CONSTRAINT pilot_requests_project_id_fkey FOREIGN KEY (project_id) REFERENCES projects(id) ON DELETE SET NULL
);
CREATE INDEX pilot_requests_period ON pilot_requests (created_at);
-- Whether someone is being answered right now.
CREATE INDEX pilot_requests_running ON pilot_requests (person_id) WHERE status = 'running';

-- A call to a provider belongs to the one request that made it.
CREATE TABLE pilot_request_calls (
    usage_id bigint NOT NULL,
    request_id bigint NOT NULL,
    CONSTRAINT pilot_request_calls_pkey PRIMARY KEY (usage_id),
    CONSTRAINT pilot_request_calls_request_id_fkey FOREIGN KEY (request_id) REFERENCES pilot_requests(id) ON DELETE CASCADE,
    CONSTRAINT pilot_request_calls_usage_id_fkey FOREIGN KEY (usage_id) REFERENCES ai_usage(id) ON DELETE CASCADE
);
CREATE INDEX pilot_request_calls_request ON pilot_request_calls (request_id);

CREATE TABLE pilot_messages (
    id bigint GENERATED ALWAYS AS IDENTITY,
    chat_id uuid NOT NULL,
    role text NOT NULL,
    content json NOT NULL,
    ending text DEFAULT ''::text NOT NULL,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    -- A summary answer keeps what it was written from.
    summary jsonb,
    source_hash bytea,
    -- The request that wrote the message, for what its answer used.
    request_id bigint,
    -- A summary message stands for the messages up to covers_id: models read it in their place, people still see them.
    covers_id bigint,
    CONSTRAINT pilot_messages_ending_check CHECK ((ending = ANY (ARRAY[''::text, 'stopped'::text, 'cut_off'::text, 'declined'::text, 'limit'::text, 'failed'::text]))),
    CONSTRAINT pilot_messages_role_check CHECK ((role = ANY (ARRAY['user'::text, 'assistant'::text, 'summary'::text]))),
    CONSTRAINT pilot_messages_pkey PRIMARY KEY (id),
    CONSTRAINT pilot_messages_chat_id_fkey FOREIGN KEY (chat_id) REFERENCES pilot_chats(id) ON DELETE CASCADE,
    CONSTRAINT pilot_messages_request_id_fkey FOREIGN KEY (request_id) REFERENCES pilot_requests(id) ON DELETE SET NULL
);
CREATE INDEX pilot_messages_chat ON pilot_messages (chat_id, id);

CREATE TABLE pilot_project_settings (
    project_id uuid NOT NULL,
    mode text NOT NULL,
    read_files boolean DEFAULT false NOT NULL,
    read_code boolean DEFAULT false NOT NULL,
    read_source boolean DEFAULT false NOT NULL,
    in_comments boolean DEFAULT true NOT NULL,
    CONSTRAINT pilot_project_settings_mode_check CHECK ((mode = ANY (ARRAY['off'::text, 'read'::text, 'propose'::text]))),
    CONSTRAINT pilot_project_settings_pkey PRIMARY KEY (project_id),
    CONSTRAINT pilot_project_settings_project_id_fkey FOREIGN KEY (project_id) REFERENCES projects(id) ON DELETE CASCADE
);

CREATE TABLE pilot_ratings (
    id bigint GENERATED ALWAYS AS IDENTITY,
    message_id bigint,
    good boolean NOT NULL,
    reason text DEFAULT ''::text NOT NULL,
    note text DEFAULT ''::text NOT NULL,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    CONSTRAINT pilot_ratings_note_check CHECK ((length(note) <= 500)),
    CONSTRAINT pilot_ratings_reason_check CHECK ((reason = ANY (ARRAY[''::text, 'wrong'::text, 'missing'::text, 'long'::text, 'other'::text]))),
    CONSTRAINT pilot_ratings_message_id_key UNIQUE (message_id),
    CONSTRAINT pilot_ratings_pkey PRIMARY KEY (id),
    CONSTRAINT pilot_ratings_message_id_fkey FOREIGN KEY (message_id) REFERENCES pilot_messages(id) ON DELETE SET NULL
);
CREATE INDEX pilot_ratings_created ON pilot_ratings (created_at);

CREATE TABLE pilot_replies (
    question_id bigint NOT NULL,
    item_id uuid NOT NULL,
    person_id uuid NOT NULL,
    chat_id uuid,
    answer_id bigint,
    status text DEFAULT 'running'::text NOT NULL,
    message text DEFAULT ''::text NOT NULL,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    private_answer text,
    CONSTRAINT pilot_replies_status_check CHECK ((status = ANY (ARRAY['running'::text, 'done'::text, 'failed'::text]))),
    CONSTRAINT pilot_replies_answer_id_key UNIQUE (answer_id),
    CONSTRAINT pilot_replies_pkey PRIMARY KEY (question_id),
    CONSTRAINT pilot_replies_answer_id_fkey FOREIGN KEY (answer_id) REFERENCES item_comments(id) ON DELETE SET NULL,
    CONSTRAINT pilot_replies_chat_id_fkey FOREIGN KEY (chat_id) REFERENCES pilot_chats(id) ON DELETE SET NULL,
    CONSTRAINT pilot_replies_item_id_fkey FOREIGN KEY (item_id) REFERENCES work_items(id) ON DELETE CASCADE,
    CONSTRAINT pilot_replies_person_id_fkey FOREIGN KEY (person_id) REFERENCES people(id) ON DELETE CASCADE,
    CONSTRAINT pilot_replies_question_id_fkey FOREIGN KEY (question_id) REFERENCES item_comments(id) ON DELETE CASCADE
);
CREATE INDEX pilot_replies_chat ON pilot_replies (chat_id);
CREATE INDEX pilot_replies_item ON pilot_replies (item_id);

CREATE TABLE pilot_settings (
    one boolean DEFAULT true NOT NULL,
    enabled boolean DEFAULT false NOT NULL,
    web_mode text DEFAULT 'off'::text NOT NULL,
    web_sites text[] DEFAULT '{}'::text[] NOT NULL,
    chat_instructions text DEFAULT ''::text NOT NULL,
    summary_instructions text DEFAULT ''::text NOT NULL,
    archived_days integer DEFAULT 90 NOT NULL,
    -- Allowances are in dollars, and an empty one is no limit.
    person_daily_allowance double precision DEFAULT 2,
    person_monthly_allowance double precision,
    team_monthly_allowance double precision DEFAULT 50,
    CONSTRAINT pilot_settings_allowances_check CHECK (((COALESCE(person_daily_allowance, 0) >= 0) AND (COALESCE(person_monthly_allowance, 0) >= 0) AND (COALESCE(team_monthly_allowance, 0) >= 0))),
    CONSTRAINT pilot_settings_archived_days_check CHECK (((archived_days >= 1) AND (archived_days <= 3650))),
    CONSTRAINT pilot_settings_chat_instructions_check CHECK ((length(chat_instructions) <= 4000)),
    CONSTRAINT pilot_settings_one_check CHECK (one),
    CONSTRAINT pilot_settings_summary_instructions_check CHECK ((length(summary_instructions) <= 4000)),
    CONSTRAINT pilot_settings_web_mode_check CHECK ((web_mode = ANY (ARRAY['off'::text, 'list'::text, 'any'::text]))),
    CONSTRAINT pilot_settings_pkey PRIMARY KEY (one)
);

CREATE TABLE pilot_suggestions (
    id uuid NOT NULL,
    chat_id uuid NOT NULL,
    call_id text NOT NULL,
    "position" integer NOT NULL,
    project_id uuid NOT NULL,
    item_id uuid,
    is_new boolean NOT NULL,
    fields jsonb NOT NULL,
    status text DEFAULT 'open'::text NOT NULL,
    activity bigint[] DEFAULT '{}'::bigint[] NOT NULL,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    CONSTRAINT pilot_suggestions_check CHECK ((is_new OR (item_id IS NOT NULL))),
    CONSTRAINT pilot_suggestions_status_check CHECK ((status = ANY (ARRAY['open'::text, 'applied'::text, 'dismissed'::text, 'undone'::text]))),
    CONSTRAINT pilot_suggestions_pkey PRIMARY KEY (id),
    CONSTRAINT pilot_suggestions_chat_id_fkey FOREIGN KEY (chat_id) REFERENCES pilot_chats(id) ON DELETE CASCADE,
    CONSTRAINT pilot_suggestions_item_id_fkey FOREIGN KEY (item_id) REFERENCES work_items(id) ON DELETE CASCADE,
    CONSTRAINT pilot_suggestions_project_id_fkey FOREIGN KEY (project_id) REFERENCES projects(id) ON DELETE CASCADE
);
CREATE INDEX pilot_suggestions_chat ON pilot_suggestions (chat_id, created_at, call_id, "position");
CREATE INDEX pilot_suggestions_item ON pilot_suggestions (item_id);
CREATE INDEX pilot_suggestions_project ON pilot_suggestions (project_id);

-- Which models Pilot uses for each kind of task: chat, summary or general. For chat the one row is the model a new chat
-- starts with; for the others the rows in rank order are the model and the ones tried after it.
CREATE TABLE pilot_task_models (
    task text NOT NULL,
    model_id uuid NOT NULL,
    effort text DEFAULT ''::text NOT NULL,
    rank integer NOT NULL,
    CONSTRAINT pilot_task_models_effort_check CHECK ((length(effort) <= 20)),
    CONSTRAINT pilot_task_models_pkey PRIMARY KEY (task, model_id),
    CONSTRAINT pilot_task_models_rank_key UNIQUE (task, rank),
    CONSTRAINT pilot_task_models_model_id_fkey FOREIGN KEY (model_id) REFERENCES ai_models(id) ON DELETE CASCADE
);

CREATE TABLE pilot_connections (
    id uuid DEFAULT gen_random_uuid() NOT NULL,
    name text NOT NULL,
    url text NOT NULL,
    sign_in text NOT NULL,
    header text DEFAULT 'Authorization'::text NOT NULL,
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
    scopes text DEFAULT ''::text NOT NULL,
    authorize_url text DEFAULT ''::text NOT NULL,
    token_url text DEFAULT ''::text NOT NULL,
    CONSTRAINT pilot_connections_authorize_url_check CHECK ((char_length(authorize_url) <= 500)),
    CONSTRAINT pilot_connections_check CHECK (((NOT for_everyone) OR (sign_in <> ALL (ARRAY['personal'::text, 'own_key'::text])))),
    CONSTRAINT pilot_connections_name_check CHECK (((char_length(name) >= 1) AND (char_length(name) <= 40))),
    CONSTRAINT pilot_connections_scopes_check CHECK ((char_length(scopes) <= 1000)),
    CONSTRAINT pilot_connections_sign_in_check CHECK ((sign_in = ANY (ARRAY['none'::text, 'key'::text, 'own_key'::text, 'personal'::text, 'app'::text]))),
    CONSTRAINT pilot_connections_token_url_check CHECK ((char_length(token_url) <= 500)),
    CONSTRAINT pilot_connections_url_check CHECK ((char_length(url) <= 500)),
    CONSTRAINT pilot_connections_pkey PRIMARY KEY (id)
);
CREATE UNIQUE INDEX pilot_connections_name ON pilot_connections (lower(name));

CREATE TABLE pilot_connection_access (
    connection_id uuid NOT NULL,
    role_kind text GENERATED ALWAYS AS ('instance'::text) STORED NOT NULL,
    role text,
    person_id uuid,
    CONSTRAINT pilot_connection_access_check CHECK ((num_nonnulls(role, person_id) = 1)),
    CONSTRAINT pilot_connection_access_connection_id_role_person_id_key UNIQUE NULLS NOT DISTINCT (connection_id, role, person_id),
    CONSTRAINT pilot_connection_access_connection_id_fkey FOREIGN KEY (connection_id) REFERENCES pilot_connections(id) ON DELETE CASCADE,
    CONSTRAINT pilot_connection_access_person_id_fkey FOREIGN KEY (person_id) REFERENCES people(id) ON DELETE CASCADE,
    CONSTRAINT pilot_connection_access_role_kind_role_fkey FOREIGN KEY (role_kind, role) REFERENCES roles(kind, id) ON DELETE CASCADE
);

CREATE TABLE pilot_connection_accounts (
    connection_id uuid NOT NULL,
    person_id uuid NOT NULL,
    sealed_token bytea NOT NULL,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    CONSTRAINT pilot_connection_accounts_pkey PRIMARY KEY (connection_id, person_id),
    CONSTRAINT pilot_connection_accounts_connection_id_fkey FOREIGN KEY (connection_id) REFERENCES pilot_connections(id) ON DELETE CASCADE,
    CONSTRAINT pilot_connection_accounts_person_id_fkey FOREIGN KEY (person_id) REFERENCES people(id) ON DELETE CASCADE
);

CREATE TABLE pilot_connection_projects (
    connection_id uuid NOT NULL,
    project_id uuid NOT NULL,
    CONSTRAINT pilot_connection_projects_pkey PRIMARY KEY (connection_id, project_id),
    CONSTRAINT pilot_connection_projects_connection_id_fkey FOREIGN KEY (connection_id) REFERENCES pilot_connections(id) ON DELETE CASCADE,
    CONSTRAINT pilot_connection_projects_project_id_fkey FOREIGN KEY (project_id) REFERENCES projects(id) ON DELETE CASCADE
);

CREATE TABLE pilot_connection_states (
    state_hash bytea NOT NULL,
    connection_id uuid NOT NULL,
    person_id uuid NOT NULL,
    sealed bytea NOT NULL,
    expires_at timestamp with time zone DEFAULT (now() + '00:10:00'::interval) NOT NULL,
    CONSTRAINT pilot_connection_states_pkey PRIMARY KEY (state_hash),
    CONSTRAINT pilot_connection_states_connection_id_fkey FOREIGN KEY (connection_id) REFERENCES pilot_connections(id) ON DELETE CASCADE,
    CONSTRAINT pilot_connection_states_person_id_fkey FOREIGN KEY (person_id) REFERENCES people(id) ON DELETE CASCADE
);

CREATE TABLE pilot_connection_tool_access (
    connection_id uuid NOT NULL,
    tool text NOT NULL,
    role_kind text GENERATED ALWAYS AS ('instance'::text) STORED NOT NULL,
    role text NOT NULL,
    CONSTRAINT pilot_connection_tool_access_tool_check CHECK ((char_length(tool) <= 4000)),
    CONSTRAINT pilot_connection_tool_access_pkey PRIMARY KEY (connection_id, tool, role),
    CONSTRAINT pilot_connection_tool_access_connection_id_fkey FOREIGN KEY (connection_id) REFERENCES pilot_connections(id) ON DELETE CASCADE,
    CONSTRAINT pilot_connection_tool_access_role_kind_role_fkey FOREIGN KEY (role_kind, role) REFERENCES roles(kind, id) ON DELETE CASCADE
);

CREATE TABLE pilot_counts (
    day date DEFAULT ((now() AT TIME ZONE 'UTC'::text))::date NOT NULL,
    topic text NOT NULL,
    name text NOT NULL,
    count bigint DEFAULT 1 NOT NULL,
    CONSTRAINT pilot_counts_name_check CHECK ((length(name) <= 40)),
    CONSTRAINT pilot_counts_topic_check CHECK ((topic = ANY (ARRAY['slack'::text, 'request'::text, 'suggestion'::text]))),
    CONSTRAINT pilot_counts_pkey PRIMARY KEY (day, topic, name)
);

CREATE TABLE pilot_tool_calls (
    id bigint GENERATED ALWAYS AS IDENTITY,
    connection_id uuid,
    connection_name text NOT NULL,
    tool text NOT NULL,
    tool_title text NOT NULL,
    person_id uuid,
    outcome text NOT NULL,
    at timestamp with time zone DEFAULT now() NOT NULL,
    CONSTRAINT pilot_tool_calls_connection_name_check CHECK ((char_length(connection_name) <= 40)),
    CONSTRAINT pilot_tool_calls_tool_check CHECK ((char_length(tool) <= 4000)),
    CONSTRAINT pilot_tool_calls_tool_title_check CHECK ((char_length(tool_title) <= 4000)),
    CONSTRAINT pilot_tool_calls_pkey PRIMARY KEY (id),
    CONSTRAINT pilot_tool_calls_connection_id_fkey FOREIGN KEY (connection_id) REFERENCES pilot_connections(id) ON DELETE SET NULL,
    CONSTRAINT pilot_tool_calls_person_id_fkey FOREIGN KEY (person_id) REFERENCES people(id) ON DELETE SET NULL
);
CREATE INDEX pilot_tool_calls_connection ON pilot_tool_calls (connection_id, id DESC);

-- migrate: down
DROP TABLE pilot_tool_calls,
 pilot_counts,
 pilot_connection_tool_access,
 pilot_connection_states,
 pilot_connection_projects,
 pilot_connection_accounts,
 pilot_connection_access,
 pilot_connections,
 pilot_task_models,
 pilot_suggestions,
 pilot_settings,
 pilot_replies,
 pilot_ratings,
 pilot_project_settings,
 pilot_messages,
 pilot_request_calls,
 pilot_requests,
 pilot_chat_projects,
 pilot_chat_files,
 pilot_chats;
