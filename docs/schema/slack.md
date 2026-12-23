# Slack

Slack: the app, linked accounts, tracked threads and what kam posts.

Made from the migrations of `internal/integrations/slack/migrations`. Written by
`KAM_UPDATE_SCHEMA_DOCS=1 bash scripts/test-db.sh -run TestMigrations ./test/database`.

```mermaid
erDiagram
    item_activities }o--|| slack_thread_posts : "activity_id"
    item_comments }o--|| slack_comment_messages : "comment_id"
    item_comments }o--|| slack_files : "comment_id"
    members }o--|| slack_item_messages : "person_id"
    people }o--|| slack_account_challenges : "person_id"
    people }o--|| slack_account_links : "person_id"
    people }o--|| slack_files : "actor"
    people }o--|| slack_install_states : "person_id"
    people }o--|| slack_item_threads : "linked_by"
    people }o--|| slack_item_threads : "updates_by"
    people }o--|| slack_sign_in_states : "person_id"
    people }o--|| slack_thread_posts : "shared_by"
    slack_item_threads }o--|| slack_thread_posts : "thread_id"
    slack_sign_in_configs }o--|| slack_sign_in_states : "one"
    slack_workspace_connections }o--|| slack_account_challenges : "one"
    slack_workspace_connections }o--|| slack_account_links : "one"
    slack_workspace_connections }o--|| slack_comment_messages : "one"
    slack_workspace_connections }o--|| slack_files : "one"
    slack_workspace_connections }o--|| slack_item_action_receipts : "one"
    slack_workspace_connections }o--|| slack_item_threads : "one"
    slack_workspace_connections }o--|| slack_sign_in_configs : "one"
    work_items }o--|| slack_files : "item_id"
    work_items }o--|| slack_item_messages : "item_id"
    work_items }o--|| slack_item_threads : "item_id"
```

## slack_account_challenges

| Column | Type | Null | Default |
|---|---|---|---|
| one | boolean |  | true |
| person_id | uuid |  |  |
| team_id | text |  |  |
| slack_user_id | text |  |  |
| code_hash | bytea |  |  |
| expires_at | timestamp with time zone |  |  |
| requested_at | timestamp with time zone |  | now() |

- CHECK (one)
- FOREIGN KEY (one) REFERENCES slack_workspace_connections(one) ON DELETE CASCADE
- FOREIGN KEY (person_id) REFERENCES people(id) ON DELETE CASCADE
- PRIMARY KEY (person_id)

## slack_account_links

| Column | Type | Null | Default |
|---|---|---|---|
| one | boolean |  | true |
| person_id | uuid |  |  |
| team_id | text |  |  |
| slack_user_id | text |  |  |
| notify | boolean |  | true |

- CHECK (one)
- FOREIGN KEY (one) REFERENCES slack_workspace_connections(one) ON DELETE CASCADE
- FOREIGN KEY (person_id) REFERENCES people(id) ON DELETE CASCADE
- PRIMARY KEY (person_id)
- UNIQUE (team_id, slack_user_id)

## slack_app_configurations

| Column | Type | Null | Default |
|---|---|---|---|
| one | boolean |  | true |
| encrypted_access_token | bytea |  |  |
| encrypted_refresh_token | bytea |  |  |
| expires_at | timestamp with time zone |  |  |

- CHECK (one)
- PRIMARY KEY (one)

## slack_app_names

| Column | Type | Null | Default |
|---|---|---|---|
| one | boolean |  | true |
| name | text |  |  |
| command | text | yes |  |
| applied_command | text | yes |  |
| icon | bytea | yes |  |

- CHECK (one)
- PRIMARY KEY (one)

## slack_comment_messages

| Column | Type | Null | Default |
|---|---|---|---|
| comment_id | bigint |  |  |
| one | boolean |  | true |
| team_id | text |  |  |
| channel_id | text |  |  |
| message_ts | text |  |  |
| thread_ts | text |  |  |

- CHECK (one)
- FOREIGN KEY (comment_id) REFERENCES item_comments(id) ON DELETE CASCADE
- FOREIGN KEY (one) REFERENCES slack_workspace_connections(one) ON DELETE CASCADE
- PRIMARY KEY (comment_id, channel_id, message_ts)

## slack_files

| Column | Type | Null | Default |
|---|---|---|---|
| id | bigint |  | identity |
| one | boolean |  | true |
| item_id | uuid |  |  |
| comment_id | bigint | yes |  |
| actor | uuid |  |  |
| file_id | text |  |  |
| attempts | integer |  | 0 |
| due_at | timestamp with time zone |  | now() |

- CHECK ((file_id ~ '^F[A-Z0-9]{3,31}$'::text))
- CHECK (one)
- FOREIGN KEY (actor) REFERENCES people(id) ON DELETE CASCADE
- FOREIGN KEY (comment_id) REFERENCES item_comments(id) ON DELETE CASCADE
- FOREIGN KEY (item_id) REFERENCES work_items(id) ON DELETE CASCADE
- FOREIGN KEY (one) REFERENCES slack_workspace_connections(one) ON DELETE CASCADE
- PRIMARY KEY (id)
- CREATE INDEX slack_files_comment ON slack_files (comment_id) WHERE (comment_id IS NOT NULL)
- CREATE INDEX slack_files_due ON slack_files (due_at, id)

## slack_install_states

| Column | Type | Null | Default |
|---|---|---|---|
| person_id | uuid |  |  |
| config_id | uuid |  |  |
| state_hash | bytea |  |  |
| expires_at | timestamp with time zone |  |  |

- FOREIGN KEY (person_id) REFERENCES people(id) ON DELETE CASCADE
- PRIMARY KEY (person_id)

## slack_item_action_receipts

| Column | Type | Null | Default |
|---|---|---|---|
| one | boolean |  | true |
| team_id | text |  |  |
| view_id | text |  |  |
| received_at | timestamp with time zone |  | now() |

- CHECK (one)
- FOREIGN KEY (one) REFERENCES slack_workspace_connections(one) ON DELETE CASCADE
- PRIMARY KEY (team_id, view_id)

## slack_item_messages

| Column | Type | Null | Default |
|---|---|---|---|
| person_id | uuid |  |  |
| item_id | uuid |  |  |
| slack_user_id | text |  |  |
| channel | text |  |  |
| ts | text |  |  |
| posted_at | timestamp with time zone |  | now() |
| activity_ids | bigint[] |  | '{}'::bigint[] |

- FOREIGN KEY (item_id) REFERENCES work_items(id) ON DELETE CASCADE
- FOREIGN KEY (person_id) REFERENCES members(person_id) ON DELETE CASCADE
- PRIMARY KEY (person_id, item_id)

## slack_item_threads

| Column | Type | Null | Default |
|---|---|---|---|
| one | boolean |  | true |
| team_id | text |  |  |
| channel_id | text |  |  |
| thread_ts | text |  |  |
| item_id | uuid |  |  |
| linked_by | uuid | yes |  |
| linked_at | timestamp with time zone |  | now() |
| id | uuid |  | gen_random_uuid() |
| updates_by | uuid | yes |  |

- CHECK (one)
- FOREIGN KEY (item_id) REFERENCES work_items(id) ON DELETE CASCADE
- FOREIGN KEY (linked_by) REFERENCES people(id) ON DELETE SET NULL
- FOREIGN KEY (one) REFERENCES slack_workspace_connections(one) ON DELETE CASCADE
- FOREIGN KEY (updates_by) REFERENCES people(id) ON DELETE SET NULL
- PRIMARY KEY (team_id, channel_id, thread_ts, item_id)
- UNIQUE (id)
- CREATE INDEX slack_item_threads_item ON slack_item_threads (item_id)

## slack_pending_apps

| Column | Type | Null | Default |
|---|---|---|---|
| one | boolean |  | true |
| config_id | uuid |  | gen_random_uuid() |
| app_id | text |  |  |
| client_id | text |  |  |
| encrypted_client_secret | bytea |  |  |
| encrypted_signing_secret | bytea |  |  |

- CHECK (one)
- PRIMARY KEY (one)

## slack_sign_in_configs

| Column | Type | Null | Default |
|---|---|---|---|
| one | boolean |  | true |
| config_id | uuid |  | gen_random_uuid() |
| team_id | text |  |  |
| client_id | text |  |  |
| encrypted_client_secret | bytea |  |  |

- CHECK (one)
- FOREIGN KEY (one) REFERENCES slack_workspace_connections(one) ON DELETE CASCADE
- PRIMARY KEY (one)

## slack_sign_in_states

| Column | Type | Null | Default |
|---|---|---|---|
| one | boolean |  | true |
| person_id | uuid |  |  |
| config_id | uuid |  |  |
| team_id | text |  |  |
| state_hash | bytea |  |  |
| nonce | text |  |  |
| expires_at | timestamp with time zone |  |  |
| expected_slack_user_id | text |  | ''::text |

- CHECK (one)
- FOREIGN KEY (one) REFERENCES slack_sign_in_configs(one) ON DELETE CASCADE
- FOREIGN KEY (person_id) REFERENCES people(id) ON DELETE CASCADE
- PRIMARY KEY (person_id)

## slack_thread_posts

| Column | Type | Null | Default |
|---|---|---|---|
| thread_id | uuid |  |  |
| activity_id | bigint |  |  |
| shared_by | uuid | yes |  |
| due_at | timestamp with time zone |  | (now() + '00:00:20'::interval) |
| attempts | integer |  | 0 |
| sent_at | timestamp with time zone | yes |  |

- FOREIGN KEY (activity_id) REFERENCES item_activities(id) ON DELETE CASCADE
- FOREIGN KEY (shared_by) REFERENCES people(id) ON DELETE CASCADE
- FOREIGN KEY (thread_id) REFERENCES slack_item_threads(id) ON DELETE CASCADE
- PRIMARY KEY (thread_id, activity_id)
- CREATE INDEX slack_thread_posts_due ON slack_thread_posts (due_at) WHERE (sent_at IS NULL)

## slack_workspace_connections

| Column | Type | Null | Default |
|---|---|---|---|
| one | boolean |  | true |
| team_id | text |  |  |
| team_name | text |  |  |
| bot_id | text |  |  |
| encrypted_token | bytea |  |  |
| verified_at | timestamp with time zone |  | now() |
| encrypted_signing_secret | bytea | yes |  |

- CHECK (one)
- PRIMARY KEY (one)
