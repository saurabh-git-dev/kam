# Pilot

Pilot: chats, requests, the models for each task, suggestions, replies and outside connections.

Made from the migrations of `internal/core/migrations/*_pilot_*.sql`. Written by
`KAM_UPDATE_SCHEMA_DOCS=1 bash scripts/test-db.sh -run TestMigrations ./test/database`.

```mermaid
erDiagram
    ai_models }o--|| pilot_sessions : "model_id"
    ai_models }o--|| pilot_task_models : "model_id"
    ai_usage }o--|| pilot_request_calls : "usage_id"
    files }o--|| pilot_session_files : "id"
    item_comments }o--|| pilot_replies : "answer_id"
    item_comments }o--|| pilot_replies : "question_id"
    people }o--|| pilot_connection_access : "person_id"
    people }o--|| pilot_connection_accounts : "person_id"
    people }o--|| pilot_connection_states : "person_id"
    people }o--|| pilot_memories : "person_id"
    people }o--|| pilot_requests : "person_id"
    people }o--|| pilot_sessions : "person_id"
    people }o--|| pilot_tool_calls : "person_id"
    pilot_connections }o--|| pilot_connection_access : "connection_id"
    pilot_connections }o--|| pilot_connection_accounts : "connection_id"
    pilot_connections }o--|| pilot_connection_projects : "connection_id"
    pilot_connections }o--|| pilot_connection_states : "connection_id"
    pilot_connections }o--|| pilot_connection_tool_access : "connection_id"
    pilot_connections }o--|| pilot_tool_calls : "connection_id"
    pilot_messages }o--|| pilot_ratings : "message_id"
    pilot_requests }o--|| pilot_actions : "request_id"
    pilot_requests }o--|| pilot_messages : "request_id"
    pilot_requests }o--|| pilot_replies : "request_id"
    pilot_requests }o--|| pilot_request_calls : "request_id"
    pilot_sessions }o--|| pilot_actions : "session_id"
    pilot_sessions }o--|| pilot_memories : "session_id"
    pilot_sessions }o--|| pilot_messages : "refers_session_id"
    pilot_sessions }o--|| pilot_messages : "session_id"
    pilot_sessions }o--|| pilot_requests : "session_id"
    pilot_sessions }o--|| pilot_session_files : "session_id"
    pilot_sessions }o--|| pilot_session_projects : "session_id"
    projects }o--|| pilot_actions : "project_id"
    projects }o--|| pilot_connection_projects : "project_id"
    projects }o--|| pilot_project_settings : "project_id"
    projects }o--|| pilot_requests : "project_id"
    roles }o--|| pilot_connection_access : "role_kind, role"
    roles }o--|| pilot_connection_tool_access : "role_kind, role"
    wiki_pages }o--|| pilot_sessions : "page_id"
    work_items }o--|| pilot_actions : "item_id"
    work_items }o--|| pilot_memories : "item_id"
    work_items }o--|| pilot_sessions : "item_id"
```

## pilot_actions

| Column | Type | Null | Default |
|---|---|---|---|
| id | uuid |  |  |
| session_id | uuid |  |  |
| call_id | text |  |  |
| position | integer |  |  |
| project_id | uuid | yes |  |
| item_id | uuid | yes |  |
| input | jsonb |  |  |
| status | text |  | 'open'::text |
| activity | bigint[] |  | '{}'::bigint[] |
| created_at | timestamp with time zone |  | now() |
| kind | text |  | 'update_item'::text |
| request_id | bigint | yes |  |
| needs | uuid[] |  | '{}'::uuid[] |
| needs_approval | boolean |  | true |
| reason | text |  | ''::text |
| result | jsonb | yes |  |
| failure | text |  | ''::text |
| expires_at | timestamp with time zone |  |  |

- FOREIGN KEY (item_id) REFERENCES work_items(id) ON DELETE CASCADE
- FOREIGN KEY (project_id) REFERENCES projects(id) ON DELETE CASCADE
- FOREIGN KEY (request_id) REFERENCES pilot_requests(id) ON DELETE SET NULL
- FOREIGN KEY (session_id) REFERENCES pilot_sessions(id) ON DELETE CASCADE
- PRIMARY KEY (id)
- CREATE INDEX pilot_actions_item ON pilot_actions (item_id)
- CREATE INDEX pilot_actions_project ON pilot_actions (project_id)
- CREATE INDEX pilot_actions_request ON pilot_actions (request_id) WHERE (request_id IS NOT NULL)
- CREATE INDEX pilot_actions_session ON pilot_actions (session_id, created_at, call_id, "position")

## pilot_connection_access

| Column | Type | Null | Default |
|---|---|---|---|
| connection_id | uuid |  |  |
| role_kind | text |  | 'instance'::text |
| role | text | yes |  |
| person_id | uuid | yes |  |

- CHECK ((num_nonnulls(role, person_id) = 1))
- FOREIGN KEY (connection_id) REFERENCES pilot_connections(id) ON DELETE CASCADE
- FOREIGN KEY (person_id) REFERENCES people(id) ON DELETE CASCADE
- FOREIGN KEY (role_kind, role) REFERENCES roles(kind, id) ON DELETE CASCADE
- UNIQUE NULLS NOT DISTINCT (connection_id, role, person_id)

## pilot_connection_accounts

| Column | Type | Null | Default |
|---|---|---|---|
| connection_id | uuid |  |  |
| person_id | uuid |  |  |
| sealed_token | bytea |  |  |
| created_at | timestamp with time zone |  | now() |

- FOREIGN KEY (connection_id) REFERENCES pilot_connections(id) ON DELETE CASCADE
- FOREIGN KEY (person_id) REFERENCES people(id) ON DELETE CASCADE
- PRIMARY KEY (connection_id, person_id)

## pilot_connection_projects

| Column | Type | Null | Default |
|---|---|---|---|
| connection_id | uuid |  |  |
| project_id | uuid |  |  |

- FOREIGN KEY (connection_id) REFERENCES pilot_connections(id) ON DELETE CASCADE
- FOREIGN KEY (project_id) REFERENCES projects(id) ON DELETE CASCADE
- PRIMARY KEY (connection_id, project_id)

## pilot_connection_states

| Column | Type | Null | Default |
|---|---|---|---|
| state_hash | bytea |  |  |
| connection_id | uuid |  |  |
| person_id | uuid |  |  |
| sealed | bytea |  |  |
| expires_at | timestamp with time zone |  | (now() + '00:10:00'::interval) |

- FOREIGN KEY (connection_id) REFERENCES pilot_connections(id) ON DELETE CASCADE
- FOREIGN KEY (person_id) REFERENCES people(id) ON DELETE CASCADE
- PRIMARY KEY (state_hash)

## pilot_connection_tool_access

| Column | Type | Null | Default |
|---|---|---|---|
| connection_id | uuid |  |  |
| tool | text |  |  |
| role_kind | text |  | 'instance'::text |
| role | text |  |  |

- CHECK ((char_length(tool) <= 4000))
- FOREIGN KEY (connection_id) REFERENCES pilot_connections(id) ON DELETE CASCADE
- FOREIGN KEY (role_kind, role) REFERENCES roles(kind, id) ON DELETE CASCADE
- PRIMARY KEY (connection_id, tool, role)

## pilot_connections

| Column | Type | Null | Default |
|---|---|---|---|
| id | uuid |  | gen_random_uuid() |
| name | text |  |  |
| url | text |  |  |
| sign_in | text |  |  |
| sealed_app | bytea | yes |  |
| enabled | boolean |  | true |
| for_everyone | boolean |  | false |
| all_projects | boolean |  | true |
| tools | jsonb |  | '[]'::jsonb |
| loaded_at | timestamp with time zone | yes |  |
| created_at | timestamp with time zone |  | now() |
| sealed_headers | bytea | yes |  |
| own_form | jsonb |  | '{}'::jsonb |
| scopes | text |  | ''::text |
| authorize_url | text |  | ''::text |
| token_url | text |  | ''::text |

- CHECK ((char_length(authorize_url) <= 500))
- CHECK (((char_length(name) >= 1) AND (char_length(name) <= 40)))
- CHECK ((char_length(scopes) <= 1000))
- CHECK ((char_length(token_url) <= 500))
- CHECK ((char_length(url) <= 500))
- CHECK (((NOT for_everyone) OR (sign_in <> ALL (ARRAY['personal'::text, 'own_key'::text]))))
- CHECK ((sign_in = ANY (ARRAY['none'::text, 'key'::text, 'own_key'::text, 'personal'::text, 'app'::text])))
- PRIMARY KEY (id)
- CREATE UNIQUE INDEX pilot_connections_name ON pilot_connections (lower(name))

## pilot_counts

| Column | Type | Null | Default |
|---|---|---|---|
| day | date |  | ((now() AT TIME ZONE 'UTC'::text))::date |
| topic | text |  |  |
| name | text |  |  |
| count | bigint |  | 1 |

- CHECK ((length(name) <= 40))
- CHECK (((topic = ANY (ARRAY['request'::text, 'suggestion'::text])) OR (topic ~~ 'conversation:_%'::text)))
- PRIMARY KEY (day, topic, name)

## pilot_memories

| Column | Type | Null | Default |
|---|---|---|---|
| id | uuid |  | gen_random_uuid() |
| person_id | uuid |  |  |
| text | text |  |  |
| projects | uuid[] |  | '{}'::uuid[] |
| item_id | uuid | yes |  |
| surface | text |  | ''::text |
| source | jsonb | yes |  |
| session_id | uuid | yes |  |
| created_at | timestamp with time zone |  | now() |
| used_at | timestamp with time zone |  | now() |

- CHECK (((length(text) >= 1) AND (length(text) <= 500)))
- CHECK (((source IS NULL) OR (jsonb_typeof(source) = 'object'::text)))
- FOREIGN KEY (item_id) REFERENCES work_items(id) ON DELETE SET NULL
- FOREIGN KEY (person_id) REFERENCES people(id) ON DELETE CASCADE
- FOREIGN KEY (session_id) REFERENCES pilot_sessions(id) ON DELETE SET NULL
- PRIMARY KEY (id)
- CREATE INDEX pilot_memories_item ON pilot_memories (item_id) WHERE (item_id IS NOT NULL)
- CREATE INDEX pilot_memories_person ON pilot_memories (person_id, used_at DESC)
- CREATE INDEX pilot_memories_words ON pilot_memories USING gin (to_tsvector('english'::regconfig, text))

## pilot_messages

| Column | Type | Null | Default |
|---|---|---|---|
| id | bigint |  | identity |
| session_id | uuid |  |  |
| role | text |  |  |
| content | json |  |  |
| ending | text |  | ''::text |
| created_at | timestamp with time zone |  | now() |
| summary | jsonb | yes |  |
| source_hash | bytea | yes |  |
| request_id | bigint | yes |  |
| covers_id | bigint | yes |  |
| origin | jsonb | yes |  |
| state | text |  | ''::text |
| text | text |  | ''::text |
| audience | text |  | 'private'::text |
| refers_session_id | uuid | yes |  |
| refers_until_id | bigint | yes |  |
| files | jsonb | yes |  |

- CHECK (((origin IS NULL) OR (jsonb_typeof(origin) = 'object'::text)))
- FOREIGN KEY (refers_session_id) REFERENCES pilot_sessions(id) ON DELETE SET NULL
- FOREIGN KEY (request_id) REFERENCES pilot_requests(id) ON DELETE SET NULL
- FOREIGN KEY (session_id) REFERENCES pilot_sessions(id) ON DELETE CASCADE
- PRIMARY KEY (id)
- CREATE INDEX pilot_messages_session ON pilot_messages (session_id, id)
- CREATE INDEX pilot_messages_waiting ON pilot_messages (session_id, id) WHERE (state <> ''::text)
- CREATE INDEX pilot_messages_words ON pilot_messages USING gin (to_tsvector('english'::regconfig, text)) WHERE (text <> ''::text)

## pilot_project_settings

| Column | Type | Null | Default |
|---|---|---|---|
| project_id | uuid |  |  |
| mode | text |  |  |
| read_files | boolean |  | false |
| read_code | boolean |  | false |
| read_source | boolean |  | false |
| in_comments | boolean |  | true |

- CHECK ((mode = ANY (ARRAY['off'::text, 'read'::text, 'propose'::text, 'act'::text])))
- FOREIGN KEY (project_id) REFERENCES projects(id) ON DELETE CASCADE
- PRIMARY KEY (project_id)

## pilot_ratings

| Column | Type | Null | Default |
|---|---|---|---|
| id | bigint |  | identity |
| message_id | bigint | yes |  |
| good | boolean |  |  |
| reason | text |  | ''::text |
| note | text |  | ''::text |
| created_at | timestamp with time zone |  | now() |

- CHECK ((length(note) <= 500))
- CHECK ((reason = ANY (ARRAY[''::text, 'wrong'::text, 'missing'::text, 'long'::text, 'other'::text])))
- FOREIGN KEY (message_id) REFERENCES pilot_messages(id) ON DELETE SET NULL
- PRIMARY KEY (id)
- UNIQUE (message_id)
- CREATE INDEX pilot_ratings_created ON pilot_ratings (created_at)

## pilot_replies

| Column | Type | Null | Default |
|---|---|---|---|
| question_id | bigint |  |  |
| answer_id | bigint | yes |  |
| request_id | bigint | yes |  |

- FOREIGN KEY (answer_id) REFERENCES item_comments(id) ON DELETE SET NULL
- FOREIGN KEY (question_id) REFERENCES item_comments(id) ON DELETE CASCADE
- FOREIGN KEY (request_id) REFERENCES pilot_requests(id) ON DELETE SET NULL
- PRIMARY KEY (question_id)
- UNIQUE (answer_id)
- UNIQUE (request_id)

## pilot_request_calls

| Column | Type | Null | Default |
|---|---|---|---|
| usage_id | bigint |  |  |
| request_id | bigint |  |  |

- FOREIGN KEY (request_id) REFERENCES pilot_requests(id) ON DELETE CASCADE
- FOREIGN KEY (usage_id) REFERENCES ai_usage(id) ON DELETE CASCADE
- PRIMARY KEY (usage_id)
- CREATE INDEX pilot_request_calls_request ON pilot_request_calls (request_id)

## pilot_requests

| Column | Type | Null | Default |
|---|---|---|---|
| id | bigint |  | identity |
| person_id | uuid |  |  |
| project_id | uuid | yes |  |
| session_id | uuid | yes |  |
| status | text |  | 'running'::text |
| created_at | timestamp with time zone |  | now() |
| ended_at | timestamp with time zone | yes |  |
| surface | text |  |  |
| kind | text |  |  |
| research | boolean |  | false |
| delivered | jsonb | yes |  |
| trigger | text |  | 'message'::text |
| failure | text |  | ''::text |
| model_list | text |  | 'chat'::text |
| sub | boolean |  | false |
| private_context | boolean |  | false |
| question_kind | text | yes |  |

- CHECK (((delivered IS NULL) OR (jsonb_typeof(delivered) = 'object'::text)))
- FOREIGN KEY (person_id) REFERENCES people(id) ON DELETE CASCADE
- FOREIGN KEY (project_id) REFERENCES projects(id) ON DELETE SET NULL
- FOREIGN KEY (session_id) REFERENCES pilot_sessions(id) ON DELETE SET NULL
- PRIMARY KEY (id)
- CREATE INDEX pilot_requests_period ON pilot_requests (created_at)
- CREATE INDEX pilot_requests_running ON pilot_requests (person_id) WHERE (status = 'running'::text)

## pilot_session_files

| Column | Type | Null | Default |
|---|---|---|---|
| id | uuid |  |  |
| session_id | uuid |  |  |

- FOREIGN KEY (id) REFERENCES files(id)
- FOREIGN KEY (session_id) REFERENCES pilot_sessions(id) ON DELETE CASCADE
- PRIMARY KEY (session_id, id)
- CREATE INDEX pilot_session_files_file ON pilot_session_files (id)

## pilot_session_projects

| Column | Type | Null | Default |
|---|---|---|---|
| session_id | uuid |  |  |
| project_id | uuid |  |  |

- FOREIGN KEY (session_id) REFERENCES pilot_sessions(id) ON DELETE CASCADE
- PRIMARY KEY (session_id, project_id)

## pilot_sessions

| Column | Type | Null | Default |
|---|---|---|---|
| id | uuid |  | gen_random_uuid() |
| person_id | uuid |  |  |
| title | text |  | ''::text |
| scope | uuid[] | yes |  |
| item_id | uuid | yes |  |
| created_at | timestamp with time zone |  | now() |
| used_at | timestamp with time zone |  | now() |
| read_only | boolean |  | false |
| page_id | uuid | yes |  |
| research | boolean |  | false |
| working_until | timestamp with time zone | yes |  |
| working_on | bigint | yes |  |
| surface | text |  | 'chat'::text |
| archived_at | timestamp with time zone | yes |  |
| seen_at | timestamp with time zone |  | now() |
| model_id | uuid | yes |  |
| effort | text |  | ''::text |
| context_tokens | integer | yes |  |
| context_estimated | boolean |  | true |
| web | boolean |  | false |
| place_key | text |  | ''::text |
| place | jsonb | yes |  |
| parent_id | uuid | yes |  |

- CHECK ((length(place_key) <= 300))
- CHECK ((length(surface) <= 60))
- CHECK ((length(title) <= 120))
- CHECK (((place IS NULL) OR (jsonb_typeof(place) = 'object'::text)))
- FOREIGN KEY (item_id) REFERENCES work_items(id) ON DELETE SET NULL
- FOREIGN KEY (model_id) REFERENCES ai_models(id) ON DELETE SET NULL
- FOREIGN KEY (page_id) REFERENCES wiki_pages(id) ON DELETE SET NULL
- FOREIGN KEY (parent_id) REFERENCES pilot_sessions(id) ON DELETE CASCADE
- FOREIGN KEY (person_id) REFERENCES people(id) ON DELETE CASCADE
- PRIMARY KEY (id)
- CREATE INDEX pilot_sessions_archived ON pilot_sessions (used_at) WHERE (archived_at IS NOT NULL)
- CREATE INDEX pilot_sessions_item ON pilot_sessions (item_id) WHERE (item_id IS NOT NULL)
- CREATE INDEX pilot_sessions_owner ON pilot_sessions (person_id, used_at DESC)
- CREATE INDEX pilot_sessions_parent ON pilot_sessions (parent_id) WHERE (parent_id IS NOT NULL)
- CREATE INDEX pilot_sessions_place ON pilot_sessions (person_id, surface, place_key, used_at DESC) WHERE (place_key <> ''::text)
- CREATE INDEX pilot_sessions_used ON pilot_sessions (used_at)

## pilot_settings

| Column | Type | Null | Default |
|---|---|---|---|
| one | boolean |  | true |
| enabled | boolean |  | false |
| web_mode | text |  | 'off'::text |
| web_sites | text[] |  | '{}'::text[] |
| chat_instructions | text |  | ''::text |
| summary_instructions | text |  | ''::text |
| archived_days | integer |  | 90 |
| person_daily_allowance | double precision | yes | 2 |
| person_monthly_allowance | double precision | yes |  |
| team_monthly_allowance | double precision | yes | 50 |
| session_gap_hours | integer |  | 12 |
| waiting_messages | integer |  | 10 |
| sessions_at_once | integer |  | 15 |
| restart_resume_minutes | integer |  | 5 |
| create_card_hours | integer |  | 6 |
| card_hours | integer |  | 24 |
| card_refresh_minutes | integer |  | 15 |
| highest_mode | text |  | 'act'::text |
| post_retry_minutes | integer |  | 5 |
| sub_sessions | integer |  | 5 |
| advisor_at_once | integer |  | 3 |
| answer_minutes | integer |  | 10 |
| collector_minutes | integer |  | 15 |
| progress_minutes | integer |  | 5 |
| memory | boolean |  | true |
| memory_limit | integer |  | 200 |
| surfaces_off | text[] |  | '{}'::text[] |
| nearby_exchanges | integer |  | 3 |
| nearby_hours | integer |  | 24 |
| helper_tokens | bigint |  | 2000000 |
| answer_lookups | integer |  | 15 |
| sub_session_lookups | integer |  | 150 |
| answer_tokens | bigint |  | 4000000 |
| sub_session_minutes | integer |  | 30 |

- CHECK (((advisor_at_once >= 0) AND (advisor_at_once <= 20)))
- CHECK (((answer_lookups >= 1) AND (answer_lookups <= 200)))
- CHECK (((answer_minutes >= 1) AND (answer_minutes <= 60)))
- CHECK (((answer_tokens >= 100000) AND (answer_tokens <= 100000000)))
- CHECK (((archived_days >= 1) AND (archived_days <= 3650)))
- CHECK (((card_hours >= 1) AND (card_hours <= 720)))
- CHECK (((card_refresh_minutes >= 1) AND (card_refresh_minutes <= 1440)))
- CHECK (((COALESCE(person_daily_allowance, (0)::double precision) >= (0)::double precision) AND (COALESCE(person_monthly_allowance, (0)::double precision) >= (0)::double precision) AND (COALESCE(team_monthly_allowance, (0)::double precision) >= (0)::double precision)))
- CHECK (((collector_minutes >= 1) AND (collector_minutes <= 120)))
- CHECK (((create_card_hours >= 1) AND (create_card_hours <= 720)))
- CHECK (((helper_tokens >= 0) AND (helper_tokens <= 100000000)))
- CHECK ((highest_mode = ANY (ARRAY['read'::text, 'propose'::text, 'act'::text])))
- CHECK ((length(chat_instructions) <= 4000))
- CHECK ((length(summary_instructions) <= 4000))
- CHECK (((memory_limit >= 1) AND (memory_limit <= 2000)))
- CHECK (((nearby_exchanges >= 0) AND (nearby_exchanges <= 10)))
- CHECK (((nearby_hours >= 1) AND (nearby_hours <= 720)))
- CHECK (one)
- CHECK (((post_retry_minutes >= 0) AND (post_retry_minutes <= 60)))
- CHECK (((progress_minutes >= 0) AND (progress_minutes <= 60)))
- CHECK (((restart_resume_minutes >= 0) AND (restart_resume_minutes <= 60)))
- CHECK (((session_gap_hours >= 1) AND (session_gap_hours <= 720)))
- CHECK (((sessions_at_once >= 1) AND (sessions_at_once <= 100)))
- CHECK (((sub_session_lookups >= 1) AND (sub_session_lookups <= 1000)))
- CHECK (((sub_session_minutes >= 1) AND (sub_session_minutes <= 240)))
- CHECK (((sub_sessions >= 0) AND (sub_sessions <= 20)))
- CHECK (((waiting_messages >= 1) AND (waiting_messages <= 100)))
- CHECK ((web_mode = ANY (ARRAY['off'::text, 'list'::text, 'any'::text])))
- PRIMARY KEY (one)

## pilot_task_models

| Column | Type | Null | Default |
|---|---|---|---|
| task | text |  |  |
| model_id | uuid |  |  |
| effort | text |  | ''::text |
| rank | integer |  |  |

- CHECK ((length(effort) <= 20))
- FOREIGN KEY (model_id) REFERENCES ai_models(id) ON DELETE CASCADE
- PRIMARY KEY (task, model_id)
- UNIQUE (task, rank)

## pilot_tool_calls

| Column | Type | Null | Default |
|---|---|---|---|
| id | bigint |  | identity |
| connection_id | uuid | yes |  |
| connection_name | text |  |  |
| tool | text |  |  |
| tool_title | text |  |  |
| person_id | uuid | yes |  |
| outcome | text |  |  |
| created_at | timestamp with time zone |  | now() |

- CHECK ((char_length(connection_name) <= 40))
- CHECK ((char_length(tool) <= 4000))
- CHECK ((char_length(tool_title) <= 4000))
- FOREIGN KEY (connection_id) REFERENCES pilot_connections(id) ON DELETE SET NULL
- FOREIGN KEY (person_id) REFERENCES people(id) ON DELETE SET NULL
- PRIMARY KEY (id)
- CREATE INDEX pilot_tool_calls_connection ON pilot_tool_calls (connection_id, id DESC)
