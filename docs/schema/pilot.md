# Pilot

Pilot: AI providers, chats, suggestions, replies, usage and outside connections.

Made from the migrations of `internal/core/migrations/*_pilot_*.sql`. Written by
`KAM_UPDATE_SCHEMA_DOCS=1 bash scripts/test-db.sh -run TestMigrations ./test/database`.

```mermaid
erDiagram
    ai_models }o--|| pilot_task_models : "model_id"
    ai_usage }o--|| pilot_request_calls : "usage_id"
    files }o--|| pilot_chat_files : "id"
    item_comments }o--|| pilot_replies : "answer_id"
    item_comments }o--|| pilot_replies : "question_id"
    people }o--|| pilot_chats : "person_id"
    people }o--|| pilot_connection_access : "person_id"
    people }o--|| pilot_connection_accounts : "person_id"
    people }o--|| pilot_connection_states : "person_id"
    people }o--|| pilot_replies : "person_id"
    people }o--|| pilot_requests : "person_id"
    people }o--|| pilot_tool_calls : "person_id"
    pilot_chats }o--|| pilot_chat_files : "chat_id"
    pilot_chats }o--|| pilot_chat_projects : "chat_id"
    pilot_chats }o--|| pilot_messages : "chat_id"
    pilot_chats }o--|| pilot_replies : "chat_id"
    pilot_chats }o--|| pilot_requests : "chat_id"
    pilot_chats }o--|| pilot_suggestions : "chat_id"
    pilot_connections }o--|| pilot_connection_access : "connection_id"
    pilot_connections }o--|| pilot_connection_accounts : "connection_id"
    pilot_connections }o--|| pilot_connection_projects : "connection_id"
    pilot_connections }o--|| pilot_connection_states : "connection_id"
    pilot_connections }o--|| pilot_connection_tool_access : "connection_id"
    pilot_connections }o--|| pilot_tool_calls : "connection_id"
    pilot_messages }o--|| pilot_ratings : "message_id"
    pilot_requests }o--|| pilot_messages : "request_id"
    pilot_requests }o--|| pilot_request_calls : "request_id"
    projects }o--|| pilot_connection_projects : "project_id"
    projects }o--|| pilot_project_settings : "project_id"
    projects }o--|| pilot_requests : "project_id"
    projects }o--|| pilot_suggestions : "project_id"
    roles }o--|| pilot_connection_access : "role_kind, role"
    roles }o--|| pilot_connection_tool_access : "role_kind, role"
    wiki_pages }o--|| pilot_chats : "page_id"
    work_items }o--|| pilot_chats : "item_id"
    work_items }o--|| pilot_replies : "item_id"
    work_items }o--|| pilot_suggestions : "item_id"
```

## pilot_chat_files

| Column | Type | Null | Default |
|---|---|---|---|
| id | uuid |  |  |
| chat_id | uuid |  |  |
| created_at | timestamp with time zone |  | now() |

- FOREIGN KEY (chat_id) REFERENCES pilot_chats(id) ON DELETE CASCADE
- FOREIGN KEY (id) REFERENCES files(id)
- PRIMARY KEY (chat_id, id)
- CREATE INDEX pilot_chat_files_chat ON pilot_chat_files (chat_id)
- CREATE INDEX pilot_chat_files_file ON pilot_chat_files (id)

## pilot_chat_projects

| Column | Type | Null | Default |
|---|---|---|---|
| chat_id | uuid |  |  |
| project_id | uuid |  |  |

- FOREIGN KEY (chat_id) REFERENCES pilot_chats(id) ON DELETE CASCADE
- PRIMARY KEY (chat_id, project_id)

## pilot_chats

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
| research | text |  | ''::text |
| working_until | timestamp with time zone | yes |  |
| working_on | bigint | yes |  |
| category | text |  | ''::text |
| archived_at | timestamp with time zone | yes |  |
| seen_at | timestamp with time zone |  | now() |

- CHECK ((length(category) <= 60))
- CHECK ((length(title) <= 120))
- CHECK ((research = ANY (ARRAY[''::text, 'cause'::text, 'plan'::text])))
- FOREIGN KEY (item_id) REFERENCES work_items(id) ON DELETE SET NULL
- FOREIGN KEY (page_id) REFERENCES wiki_pages(id) ON DELETE SET NULL
- FOREIGN KEY (person_id) REFERENCES people(id) ON DELETE CASCADE
- PRIMARY KEY (id)
- CREATE INDEX pilot_chats_archived ON pilot_chats (used_at) WHERE ((archived_at IS NOT NULL) AND (category <> ''::text))
- CREATE INDEX pilot_chats_item ON pilot_chats (item_id) WHERE (item_id IS NOT NULL)
- CREATE INDEX pilot_chats_owner ON pilot_chats (person_id, used_at DESC)
- CREATE INDEX pilot_chats_used ON pilot_chats (used_at)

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
| header | text |  | 'Authorization'::text |
| sealed_key | bytea | yes |  |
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
- CHECK ((topic = ANY (ARRAY['slack'::text, 'request'::text, 'suggestion'::text])))
- PRIMARY KEY (day, topic, name)

## pilot_messages

| Column | Type | Null | Default |
|---|---|---|---|
| id | bigint |  | identity |
| chat_id | uuid |  |  |
| role | text |  |  |
| content | json |  |  |
| ending | text |  | ''::text |
| created_at | timestamp with time zone |  | now() |
| summary | jsonb | yes |  |
| source_hash | bytea | yes |  |
| request_id | bigint | yes |  |

- CHECK ((ending = ANY (ARRAY[''::text, 'stopped'::text, 'cut_off'::text, 'declined'::text, 'limit'::text, 'failed'::text])))
- CHECK ((role = ANY (ARRAY['user'::text, 'assistant'::text])))
- FOREIGN KEY (chat_id) REFERENCES pilot_chats(id) ON DELETE CASCADE
- FOREIGN KEY (request_id) REFERENCES pilot_requests(id) ON DELETE SET NULL
- PRIMARY KEY (id)
- CREATE INDEX pilot_messages_chat ON pilot_messages (chat_id, id)

## pilot_project_settings

| Column | Type | Null | Default |
|---|---|---|---|
| project_id | uuid |  |  |
| mode | text |  |  |
| read_files | boolean |  | false |
| read_code | boolean |  | false |
| read_source | boolean |  | false |
| in_comments | boolean |  | true |

- CHECK ((mode = ANY (ARRAY['off'::text, 'read'::text, 'propose'::text])))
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
| item_id | uuid |  |  |
| person_id | uuid |  |  |
| chat_id | uuid | yes |  |
| answer_id | bigint | yes |  |
| status | text |  | 'running'::text |
| message | text |  | ''::text |
| created_at | timestamp with time zone |  | now() |
| private_answer | text | yes |  |

- CHECK ((status = ANY (ARRAY['running'::text, 'done'::text, 'failed'::text])))
- FOREIGN KEY (answer_id) REFERENCES item_comments(id) ON DELETE SET NULL
- FOREIGN KEY (chat_id) REFERENCES pilot_chats(id) ON DELETE SET NULL
- FOREIGN KEY (item_id) REFERENCES work_items(id) ON DELETE CASCADE
- FOREIGN KEY (person_id) REFERENCES people(id) ON DELETE CASCADE
- FOREIGN KEY (question_id) REFERENCES item_comments(id) ON DELETE CASCADE
- PRIMARY KEY (question_id)
- UNIQUE (answer_id)
- CREATE INDEX pilot_replies_chat ON pilot_replies (chat_id)
- CREATE INDEX pilot_replies_item ON pilot_replies (item_id)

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
| chat_id | uuid | yes |  |
| feature | text |  |  |
| task | text |  |  |
| status | text |  | 'running'::text |
| created_at | timestamp with time zone |  | now() |
| ended_at | timestamp with time zone | yes |  |

- FOREIGN KEY (chat_id) REFERENCES pilot_chats(id) ON DELETE SET NULL
- FOREIGN KEY (person_id) REFERENCES people(id) ON DELETE CASCADE
- FOREIGN KEY (project_id) REFERENCES projects(id) ON DELETE SET NULL
- PRIMARY KEY (id)
- CREATE INDEX pilot_requests_period ON pilot_requests (created_at)
- CREATE INDEX pilot_requests_running ON pilot_requests (person_id) WHERE (status = 'running'::text)

## pilot_settings

| Column | Type | Null | Default |
|---|---|---|---|
| one | boolean |  | true |
| enabled | boolean |  | false |
| web_mode | text |  | 'off'::text |
| web_sites | text[] |  | '{}'::text[] |
| keep_unclear | boolean |  | false |
| chat_instructions | text |  | ''::text |
| summary_instructions | text |  | ''::text |
| archived_days | integer |  | 90 |
| person_daily_allowance | double precision | yes | 2 |
| person_monthly_allowance | double precision | yes |  |
| team_monthly_allowance | double precision | yes | 50 |

- CHECK (((archived_days >= 1) AND (archived_days <= 3650)))
- CHECK (((COALESCE(person_daily_allowance, (0)::double precision) >= (0)::double precision) AND (COALESCE(person_monthly_allowance, (0)::double precision) >= (0)::double precision) AND (COALESCE(team_monthly_allowance, (0)::double precision) >= (0)::double precision)))
- CHECK ((length(chat_instructions) <= 4000))
- CHECK ((length(summary_instructions) <= 4000))
- CHECK (one)
- CHECK ((web_mode = ANY (ARRAY['off'::text, 'list'::text, 'any'::text])))
- PRIMARY KEY (one)

## pilot_suggestions

| Column | Type | Null | Default |
|---|---|---|---|
| id | uuid |  |  |
| chat_id | uuid |  |  |
| call_id | text |  |  |
| position | integer |  |  |
| project_id | uuid |  |  |
| item_id | uuid | yes |  |
| is_new | boolean |  |  |
| fields | jsonb |  |  |
| status | text |  | 'open'::text |
| activity | bigint[] |  | '{}'::bigint[] |
| created_at | timestamp with time zone |  | now() |

- CHECK ((is_new OR (item_id IS NOT NULL)))
- CHECK ((status = ANY (ARRAY['open'::text, 'applied'::text, 'dismissed'::text, 'undone'::text])))
- FOREIGN KEY (chat_id) REFERENCES pilot_chats(id) ON DELETE CASCADE
- FOREIGN KEY (item_id) REFERENCES work_items(id) ON DELETE CASCADE
- FOREIGN KEY (project_id) REFERENCES projects(id) ON DELETE CASCADE
- PRIMARY KEY (id)
- CREATE INDEX pilot_suggestions_chat ON pilot_suggestions (chat_id, created_at, call_id, "position")
- CREATE INDEX pilot_suggestions_item ON pilot_suggestions (item_id)
- CREATE INDEX pilot_suggestions_project ON pilot_suggestions (project_id)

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
| at | timestamp with time zone |  | now() |

- CHECK ((char_length(connection_name) <= 40))
- CHECK ((char_length(tool) <= 4000))
- CHECK ((char_length(tool_title) <= 4000))
- FOREIGN KEY (connection_id) REFERENCES pilot_connections(id) ON DELETE SET NULL
- FOREIGN KEY (person_id) REFERENCES people(id) ON DELETE SET NULL
- PRIMARY KEY (id)
- CREATE INDEX pilot_tool_calls_connection ON pilot_tool_calls (connection_id, id DESC)

## pilot_unclear_questions

| Column | Type | Null | Default |
|---|---|---|---|
| id | bigint |  | identity |
| body | text |  |  |
| created_at | timestamp with time zone |  | now() |

- CHECK ((length(body) <= 1000))
- PRIMARY KEY (id)
- CREATE INDEX pilot_unclear_questions_time ON pilot_unclear_questions (created_at)
