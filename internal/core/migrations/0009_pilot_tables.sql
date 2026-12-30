-- description: The tables of Pilot's chats, settings, suggestions and other services
-- migrate: up
-- Pilot: chats, requests, the models for each task, suggestions, replies and outside connections.

CREATE TABLE pilot_sessions (
    id uuid DEFAULT gen_random_uuid() NOT NULL,
    person_id uuid NOT NULL,
    title text DEFAULT ''::text NOT NULL,
    scope uuid[],
    item_id uuid,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    used_at timestamp with time zone DEFAULT now() NOT NULL,
    read_only boolean DEFAULT false NOT NULL,
    page_id uuid,
    research boolean DEFAULT false NOT NULL,
    working_until timestamp with time zone,
    working_on bigint,
    surface text DEFAULT 'chat'::text NOT NULL,
    archived_at timestamp with time zone,
    seen_at timestamp with time zone DEFAULT now() NOT NULL,
    model_id uuid,
    effort text DEFAULT ''::text NOT NULL,
    context_tokens integer,
    context_estimated boolean DEFAULT true NOT NULL,
    web boolean DEFAULT false NOT NULL,
    place_key text DEFAULT ''::text NOT NULL,
    place jsonb,
    parent_id uuid,
    CONSTRAINT pilot_sessions_pkey PRIMARY KEY (id),
    CONSTRAINT pilot_sessions_place_check CHECK (((place IS NULL) OR (jsonb_typeof(place) = 'object'::text))),
    CONSTRAINT pilot_sessions_place_key_check CHECK ((length(place_key) <= 300)),
    CONSTRAINT pilot_sessions_surface_check CHECK ((length(surface) <= 60)),
    CONSTRAINT pilot_sessions_title_check CHECK ((length(title) <= 120)),
    CONSTRAINT pilot_sessions_item_id_fkey FOREIGN KEY (item_id) REFERENCES work_items(id) ON DELETE SET NULL,
    CONSTRAINT pilot_sessions_model_id_fkey FOREIGN KEY (model_id) REFERENCES ai_models(id) ON DELETE SET NULL,
    CONSTRAINT pilot_sessions_page_id_fkey FOREIGN KEY (page_id) REFERENCES wiki_pages(id) ON DELETE SET NULL,
    CONSTRAINT pilot_sessions_parent_id_fkey FOREIGN KEY (parent_id) REFERENCES pilot_sessions(id) ON DELETE CASCADE,
    CONSTRAINT pilot_sessions_person_id_fkey FOREIGN KEY (person_id) REFERENCES people(id) ON DELETE CASCADE
);
CREATE INDEX pilot_sessions_archived ON pilot_sessions (used_at) WHERE (archived_at IS NOT NULL);
CREATE INDEX pilot_sessions_item ON pilot_sessions (item_id) WHERE (item_id IS NOT NULL);
CREATE INDEX pilot_sessions_owner ON pilot_sessions (person_id, used_at DESC);
CREATE INDEX pilot_sessions_parent ON pilot_sessions (parent_id) WHERE (parent_id IS NOT NULL);
CREATE INDEX pilot_sessions_place ON pilot_sessions (person_id, surface, place_key, used_at DESC) WHERE (place_key <> ''::text);
CREATE INDEX pilot_sessions_used ON pilot_sessions (used_at);

CREATE TABLE pilot_session_files (
    id uuid NOT NULL,
    session_id uuid NOT NULL,
    CONSTRAINT pilot_session_files_pkey PRIMARY KEY (session_id, id),
    CONSTRAINT pilot_session_files_id_fkey FOREIGN KEY (id) REFERENCES files(id),
    CONSTRAINT pilot_session_files_session_id_fkey FOREIGN KEY (session_id) REFERENCES pilot_sessions(id) ON DELETE CASCADE
);
CREATE INDEX pilot_session_files_file ON pilot_session_files (id);

CREATE TABLE pilot_session_projects (
    session_id uuid NOT NULL,
    project_id uuid NOT NULL,
    CONSTRAINT pilot_session_projects_pkey PRIMARY KEY (session_id, project_id),
    CONSTRAINT pilot_session_projects_session_id_fkey FOREIGN KEY (session_id) REFERENCES pilot_sessions(id) ON DELETE CASCADE
);

CREATE TABLE pilot_requests (
    id bigint GENERATED ALWAYS AS IDENTITY NOT NULL,
    person_id uuid NOT NULL,
    project_id uuid,
    session_id uuid,
    status text DEFAULT 'running'::text NOT NULL,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    ended_at timestamp with time zone,
    surface text NOT NULL,
    kind text NOT NULL,
    research boolean DEFAULT false NOT NULL,
    delivered jsonb,
    trigger text DEFAULT 'message'::text NOT NULL,
    failure text DEFAULT ''::text NOT NULL,
    model_list text DEFAULT 'chat'::text NOT NULL,
    sub boolean DEFAULT false NOT NULL,
    private_context boolean DEFAULT false NOT NULL,
    question_kind text,
    CONSTRAINT pilot_requests_delivered_check CHECK (((delivered IS NULL) OR (jsonb_typeof(delivered) = 'object'::text))),
    CONSTRAINT pilot_requests_pkey PRIMARY KEY (id),
    CONSTRAINT pilot_requests_person_id_fkey FOREIGN KEY (person_id) REFERENCES people(id) ON DELETE CASCADE,
    CONSTRAINT pilot_requests_project_id_fkey FOREIGN KEY (project_id) REFERENCES projects(id) ON DELETE SET NULL,
    CONSTRAINT pilot_requests_session_id_fkey FOREIGN KEY (session_id) REFERENCES pilot_sessions(id) ON DELETE SET NULL
);
CREATE INDEX pilot_requests_period ON pilot_requests (created_at);
CREATE INDEX pilot_requests_running ON pilot_requests (person_id) WHERE (status = 'running'::text);

CREATE TABLE pilot_request_calls (
    usage_id bigint NOT NULL,
    request_id bigint NOT NULL,
    CONSTRAINT pilot_request_calls_pkey PRIMARY KEY (usage_id),
    CONSTRAINT pilot_request_calls_request_id_fkey FOREIGN KEY (request_id) REFERENCES pilot_requests(id) ON DELETE CASCADE,
    CONSTRAINT pilot_request_calls_usage_id_fkey FOREIGN KEY (usage_id) REFERENCES ai_usage(id) ON DELETE CASCADE
);
CREATE INDEX pilot_request_calls_request ON pilot_request_calls (request_id);

CREATE TABLE pilot_messages (
    id bigint GENERATED ALWAYS AS IDENTITY NOT NULL,
    session_id uuid NOT NULL,
    role text NOT NULL,
    content json NOT NULL,
    ending text DEFAULT ''::text NOT NULL,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    summary jsonb,
    source_hash bytea,
    request_id bigint,
    covers_id bigint,
    origin jsonb,
    state text DEFAULT ''::text NOT NULL,
    text text DEFAULT ''::text NOT NULL,
    audience text DEFAULT 'private'::text NOT NULL,
    refers_session_id uuid,
    refers_until_id bigint,
    CONSTRAINT pilot_messages_origin_check CHECK (((origin IS NULL) OR (jsonb_typeof(origin) = 'object'::text))),
    CONSTRAINT pilot_messages_pkey PRIMARY KEY (id),
    CONSTRAINT pilot_messages_refers_session_id_fkey FOREIGN KEY (refers_session_id) REFERENCES pilot_sessions(id) ON DELETE SET NULL,
    CONSTRAINT pilot_messages_request_id_fkey FOREIGN KEY (request_id) REFERENCES pilot_requests(id) ON DELETE SET NULL,
    CONSTRAINT pilot_messages_session_id_fkey FOREIGN KEY (session_id) REFERENCES pilot_sessions(id) ON DELETE CASCADE
);
CREATE INDEX pilot_messages_session ON pilot_messages (session_id, id);
CREATE INDEX pilot_messages_waiting ON pilot_messages (session_id, id) WHERE (state <> ''::text);
CREATE INDEX pilot_messages_words ON pilot_messages USING gin (to_tsvector('english'::regconfig, text)) WHERE (text <> ''::text);

CREATE TABLE pilot_project_settings (
    project_id uuid NOT NULL,
    mode text NOT NULL,
    read_files boolean DEFAULT false NOT NULL,
    read_code boolean DEFAULT false NOT NULL,
    read_source boolean DEFAULT false NOT NULL,
    in_comments boolean DEFAULT true NOT NULL,
    CONSTRAINT pilot_project_settings_mode_check CHECK ((mode = ANY (ARRAY['off'::text, 'read'::text, 'propose'::text, 'act'::text]))),
    CONSTRAINT pilot_project_settings_pkey PRIMARY KEY (project_id),
    CONSTRAINT pilot_project_settings_project_id_fkey FOREIGN KEY (project_id) REFERENCES projects(id) ON DELETE CASCADE
);

CREATE TABLE pilot_ratings (
    id bigint GENERATED ALWAYS AS IDENTITY NOT NULL,
    message_id bigint,
    good boolean NOT NULL,
    reason text DEFAULT ''::text NOT NULL,
    note text DEFAULT ''::text NOT NULL,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    CONSTRAINT pilot_ratings_message_id_key UNIQUE (message_id),
    CONSTRAINT pilot_ratings_note_check CHECK ((length(note) <= 500)),
    CONSTRAINT pilot_ratings_pkey PRIMARY KEY (id),
    CONSTRAINT pilot_ratings_reason_check CHECK ((reason = ANY (ARRAY[''::text, 'wrong'::text, 'missing'::text, 'long'::text, 'other'::text]))),
    CONSTRAINT pilot_ratings_message_id_fkey FOREIGN KEY (message_id) REFERENCES pilot_messages(id) ON DELETE SET NULL
);
CREATE INDEX pilot_ratings_created ON pilot_ratings (created_at);

CREATE TABLE pilot_replies (
    question_id bigint NOT NULL,
    answer_id bigint,
    request_id bigint,
    CONSTRAINT pilot_replies_answer_id_key UNIQUE (answer_id),
    CONSTRAINT pilot_replies_pkey PRIMARY KEY (question_id),
    CONSTRAINT pilot_replies_request_id_key UNIQUE (request_id),
    CONSTRAINT pilot_replies_answer_id_fkey FOREIGN KEY (answer_id) REFERENCES item_comments(id) ON DELETE SET NULL,
    CONSTRAINT pilot_replies_question_id_fkey FOREIGN KEY (question_id) REFERENCES item_comments(id) ON DELETE CASCADE,
    CONSTRAINT pilot_replies_request_id_fkey FOREIGN KEY (request_id) REFERENCES pilot_requests(id) ON DELETE SET NULL
);

CREATE TABLE pilot_settings (
    one boolean DEFAULT true NOT NULL,
    enabled boolean DEFAULT false NOT NULL,
    web_mode text DEFAULT 'off'::text NOT NULL,
    web_sites text[] DEFAULT '{}'::text[] NOT NULL,
    chat_instructions text DEFAULT ''::text NOT NULL,
    summary_instructions text DEFAULT ''::text NOT NULL,
    archived_days integer DEFAULT 90 NOT NULL,
    person_daily_allowance double precision DEFAULT 2,
    person_monthly_allowance double precision,
    team_monthly_allowance double precision DEFAULT 50,
    session_gap_hours integer DEFAULT 12 NOT NULL,
    waiting_messages integer DEFAULT 10 NOT NULL,
    sessions_at_once integer DEFAULT 15 NOT NULL,
    restart_resume_minutes integer DEFAULT 5 NOT NULL,
    create_card_hours integer DEFAULT 6 NOT NULL,
    card_hours integer DEFAULT 24 NOT NULL,
    card_refresh_minutes integer DEFAULT 15 NOT NULL,
    highest_mode text DEFAULT 'act'::text NOT NULL,
    post_retry_minutes integer DEFAULT 5 NOT NULL,
    sub_sessions integer DEFAULT 5 NOT NULL,
    advisor_at_once integer DEFAULT 3 NOT NULL,
    answer_minutes integer DEFAULT 10 NOT NULL,
    collector_minutes integer DEFAULT 15 NOT NULL,
    progress_minutes integer DEFAULT 5 NOT NULL,
    memory boolean DEFAULT true NOT NULL,
    memory_limit integer DEFAULT 200 NOT NULL,
    surfaces_off text[] DEFAULT '{}'::text[] NOT NULL,
    nearby_exchanges integer DEFAULT 3 NOT NULL,
    nearby_hours integer DEFAULT 24 NOT NULL,
    helper_tokens bigint DEFAULT 2000000 NOT NULL,
    answer_lookups integer DEFAULT 15 NOT NULL,
    sub_session_lookups integer DEFAULT 150 NOT NULL,
    answer_tokens bigint DEFAULT 4000000 NOT NULL,
    sub_session_minutes integer DEFAULT 30 NOT NULL,
    CONSTRAINT pilot_settings_advisor_at_once_check CHECK (((advisor_at_once >= 0) AND (advisor_at_once <= 20))),
    CONSTRAINT pilot_settings_allowances_check CHECK (((COALESCE(person_daily_allowance, (0)::double precision) >= (0)::double precision) AND (COALESCE(person_monthly_allowance, (0)::double precision) >= (0)::double precision) AND (COALESCE(team_monthly_allowance, (0)::double precision) >= (0)::double precision))),
    CONSTRAINT pilot_settings_answer_lookups_check CHECK (((answer_lookups >= 1) AND (answer_lookups <= 200))),
    CONSTRAINT pilot_settings_answer_minutes_check CHECK (((answer_minutes >= 1) AND (answer_minutes <= 60))),
    CONSTRAINT pilot_settings_answer_tokens_check CHECK (((answer_tokens >= 100000) AND (answer_tokens <= 100000000))),
    CONSTRAINT pilot_settings_archived_days_check CHECK (((archived_days >= 1) AND (archived_days <= 3650))),
    CONSTRAINT pilot_settings_card_hours_check CHECK (((card_hours >= 1) AND (card_hours <= 720))),
    CONSTRAINT pilot_settings_card_refresh_minutes_check CHECK (((card_refresh_minutes >= 1) AND (card_refresh_minutes <= 1440))),
    CONSTRAINT pilot_settings_chat_instructions_check CHECK ((length(chat_instructions) <= 4000)),
    CONSTRAINT pilot_settings_collector_minutes_check CHECK (((collector_minutes >= 1) AND (collector_minutes <= 120))),
    CONSTRAINT pilot_settings_create_card_hours_check CHECK (((create_card_hours >= 1) AND (create_card_hours <= 720))),
    CONSTRAINT pilot_settings_helper_tokens_check CHECK (((helper_tokens >= 0) AND (helper_tokens <= 100000000))),
    CONSTRAINT pilot_settings_highest_mode_check CHECK ((highest_mode = ANY (ARRAY['read'::text, 'propose'::text, 'act'::text]))),
    CONSTRAINT pilot_settings_memory_limit_check CHECK (((memory_limit >= 1) AND (memory_limit <= 2000))),
    CONSTRAINT pilot_settings_nearby_exchanges_check CHECK (((nearby_exchanges >= 0) AND (nearby_exchanges <= 10))),
    CONSTRAINT pilot_settings_nearby_hours_check CHECK (((nearby_hours >= 1) AND (nearby_hours <= 720))),
    CONSTRAINT pilot_settings_one_check CHECK (one),
    CONSTRAINT pilot_settings_pkey PRIMARY KEY (one),
    CONSTRAINT pilot_settings_post_retry_minutes_check CHECK (((post_retry_minutes >= 0) AND (post_retry_minutes <= 60))),
    CONSTRAINT pilot_settings_progress_minutes_check CHECK (((progress_minutes >= 0) AND (progress_minutes <= 60))),
    CONSTRAINT pilot_settings_restart_resume_minutes_check CHECK (((restart_resume_minutes >= 0) AND (restart_resume_minutes <= 60))),
    CONSTRAINT pilot_settings_session_gap_hours_check CHECK (((session_gap_hours >= 1) AND (session_gap_hours <= 720))),
    CONSTRAINT pilot_settings_sessions_at_once_check CHECK (((sessions_at_once >= 1) AND (sessions_at_once <= 100))),
    CONSTRAINT pilot_settings_sub_session_lookups_check CHECK (((sub_session_lookups >= 1) AND (sub_session_lookups <= 1000))),
    CONSTRAINT pilot_settings_sub_session_minutes_check CHECK (((sub_session_minutes >= 1) AND (sub_session_minutes <= 240))),
    CONSTRAINT pilot_settings_sub_sessions_check CHECK (((sub_sessions >= 0) AND (sub_sessions <= 20))),
    CONSTRAINT pilot_settings_summary_instructions_check CHECK ((length(summary_instructions) <= 4000)),
    CONSTRAINT pilot_settings_waiting_messages_check CHECK (((waiting_messages >= 1) AND (waiting_messages <= 100))),
    CONSTRAINT pilot_settings_web_mode_check CHECK ((web_mode = ANY (ARRAY['off'::text, 'list'::text, 'any'::text])))
);

CREATE TABLE pilot_actions (
    id uuid NOT NULL,
    session_id uuid NOT NULL,
    call_id text NOT NULL,
    "position" integer NOT NULL,
    project_id uuid,
    item_id uuid,
    input jsonb NOT NULL,
    status text DEFAULT 'open'::text NOT NULL,
    activity bigint[] DEFAULT '{}'::bigint[] NOT NULL,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    kind text DEFAULT 'update_item'::text NOT NULL,
    request_id bigint,
    needs uuid[] DEFAULT '{}'::uuid[] NOT NULL,
    needs_approval boolean DEFAULT true NOT NULL,
    reason text DEFAULT ''::text NOT NULL,
    result jsonb,
    failure text DEFAULT ''::text NOT NULL,
    expires_at timestamp with time zone NOT NULL,
    CONSTRAINT pilot_actions_pkey PRIMARY KEY (id),
    CONSTRAINT pilot_actions_item_id_fkey FOREIGN KEY (item_id) REFERENCES work_items(id) ON DELETE CASCADE,
    CONSTRAINT pilot_actions_project_id_fkey FOREIGN KEY (project_id) REFERENCES projects(id) ON DELETE CASCADE,
    CONSTRAINT pilot_actions_request_id_fkey FOREIGN KEY (request_id) REFERENCES pilot_requests(id) ON DELETE SET NULL,
    CONSTRAINT pilot_actions_session_id_fkey FOREIGN KEY (session_id) REFERENCES pilot_sessions(id) ON DELETE CASCADE
);
CREATE INDEX pilot_actions_item ON pilot_actions (item_id);
CREATE INDEX pilot_actions_project ON pilot_actions (project_id);
CREATE INDEX pilot_actions_request ON pilot_actions (request_id) WHERE (request_id IS NOT NULL);
CREATE INDEX pilot_actions_session ON pilot_actions (session_id, created_at, call_id, "position");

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
    CONSTRAINT pilot_connections_pkey PRIMARY KEY (id),
    CONSTRAINT pilot_connections_scopes_check CHECK ((char_length(scopes) <= 1000)),
    CONSTRAINT pilot_connections_sign_in_check CHECK ((sign_in = ANY (ARRAY['none'::text, 'key'::text, 'own_key'::text, 'personal'::text, 'app'::text]))),
    CONSTRAINT pilot_connections_token_url_check CHECK ((char_length(token_url) <= 500)),
    CONSTRAINT pilot_connections_url_check CHECK ((char_length(url) <= 500))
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
    CONSTRAINT pilot_connection_tool_access_pkey PRIMARY KEY (connection_id, tool, role),
    CONSTRAINT pilot_connection_tool_access_tool_check CHECK ((char_length(tool) <= 4000)),
    CONSTRAINT pilot_connection_tool_access_connection_id_fkey FOREIGN KEY (connection_id) REFERENCES pilot_connections(id) ON DELETE CASCADE,
    CONSTRAINT pilot_connection_tool_access_role_kind_role_fkey FOREIGN KEY (role_kind, role) REFERENCES roles(kind, id) ON DELETE CASCADE
);

CREATE TABLE pilot_counts (
    day date DEFAULT ((now() AT TIME ZONE 'UTC'::text))::date NOT NULL,
    topic text NOT NULL,
    name text NOT NULL,
    count bigint DEFAULT 1 NOT NULL,
    CONSTRAINT pilot_counts_name_check CHECK ((length(name) <= 40)),
    CONSTRAINT pilot_counts_pkey PRIMARY KEY (day, topic, name),
    CONSTRAINT pilot_counts_topic_check CHECK (((topic = ANY (ARRAY['request'::text, 'suggestion'::text])) OR (topic ~~ 'conversation:_%'::text)))
);

CREATE TABLE pilot_tool_calls (
    id bigint GENERATED ALWAYS AS IDENTITY NOT NULL,
    connection_id uuid,
    connection_name text NOT NULL,
    tool text NOT NULL,
    tool_title text NOT NULL,
    person_id uuid,
    outcome text NOT NULL,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    CONSTRAINT pilot_tool_calls_connection_name_check CHECK ((char_length(connection_name) <= 40)),
    CONSTRAINT pilot_tool_calls_pkey PRIMARY KEY (id),
    CONSTRAINT pilot_tool_calls_tool_check CHECK ((char_length(tool) <= 4000)),
    CONSTRAINT pilot_tool_calls_tool_title_check CHECK ((char_length(tool_title) <= 4000)),
    CONSTRAINT pilot_tool_calls_connection_id_fkey FOREIGN KEY (connection_id) REFERENCES pilot_connections(id) ON DELETE SET NULL,
    CONSTRAINT pilot_tool_calls_person_id_fkey FOREIGN KEY (person_id) REFERENCES people(id) ON DELETE SET NULL
);
CREATE INDEX pilot_tool_calls_connection ON pilot_tool_calls (connection_id, id DESC);

CREATE TABLE pilot_memories (
    id uuid DEFAULT gen_random_uuid() NOT NULL,
    person_id uuid NOT NULL,
    text text NOT NULL,
    projects uuid[] DEFAULT '{}'::uuid[] NOT NULL,
    item_id uuid,
    surface text DEFAULT ''::text NOT NULL,
    source jsonb,
    session_id uuid,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    used_at timestamp with time zone DEFAULT now() NOT NULL,
    CONSTRAINT pilot_memories_pkey PRIMARY KEY (id),
    CONSTRAINT pilot_memories_source_check CHECK (((source IS NULL) OR (jsonb_typeof(source) = 'object'::text))),
    CONSTRAINT pilot_memories_text_check CHECK (((length(text) >= 1) AND (length(text) <= 500))),
    CONSTRAINT pilot_memories_item_id_fkey FOREIGN KEY (item_id) REFERENCES work_items(id) ON DELETE SET NULL,
    CONSTRAINT pilot_memories_person_id_fkey FOREIGN KEY (person_id) REFERENCES people(id) ON DELETE CASCADE,
    CONSTRAINT pilot_memories_session_id_fkey FOREIGN KEY (session_id) REFERENCES pilot_sessions(id) ON DELETE SET NULL
);
CREATE INDEX pilot_memories_item ON pilot_memories (item_id) WHERE (item_id IS NOT NULL);
CREATE INDEX pilot_memories_person ON pilot_memories (person_id, used_at DESC);
CREATE INDEX pilot_memories_words ON pilot_memories USING gin (to_tsvector('english'::regconfig, text));

-- migrate: down
DROP TABLE pilot_memories,
 pilot_tool_calls,
 pilot_counts,
 pilot_connection_tool_access,
 pilot_connection_states,
 pilot_connection_projects,
 pilot_connection_accounts,
 pilot_connection_access,
 pilot_connections,
 pilot_task_models,
 pilot_actions,
 pilot_settings,
 pilot_replies,
 pilot_ratings,
 pilot_project_settings,
 pilot_messages,
 pilot_request_calls,
 pilot_requests,
 pilot_session_projects,
 pilot_session_files,
 pilot_sessions;
