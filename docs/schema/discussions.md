# Discussions

A channel kam knows of: a provider's (external) or kam's own (default, reserved).

Made from the migrations of `internal/core/migrations/*_discussions_*.sql`. Written by
`KAM_UPDATE_SCHEMA_DOCS=1 bash scripts/test-db.sh -run TestMigrations ./test/database`.

```mermaid
erDiagram
    discussion_channels }o--|| discussion_members : "channel_id"
    discussion_channels }o--|| discussion_messages : "channel_id"
    discussion_channels }o--|| discussion_posts : "channel_id"
    discussion_channels }o--|| item_discussion_links : "channel_id"
    discussion_channels }o--|| item_subscriptions : "channel_id"
    discussion_messages }o--|| discussion_message_files : "message_id"
    discussion_people }o--|| discussion_members : "discussion_person_id"
    discussion_people }o--|| discussion_messages : "author_id"
    files }o--|| discussion_message_files : "file_id"
    item_activities }o--|| discussion_posts : "activity_id"
    item_subscriptions }o--|| discussion_posts : "subscription_id"
    people }o--|| discussion_channels : "created_by"
    people }o--|| discussion_members : "added_by"
    people }o--|| discussion_members : "person_id"
    people }o--|| discussion_people : "person_id"
    people }o--|| discussion_posts : "shared_by"
    people }o--|| item_discussion_links : "linked_by"
    people }o--|| item_subscriptions : "subscribed_by"
    work_items }o--|| discussion_messages : "item_id"
    work_items }o--|| discussion_posts : "item_id"
    work_items }o--|| item_discussion_links : "item_id"
    work_items }o--|| item_subscriptions : "item_id"
```

## discussion_channels

| Column | Type | Null | Default |
|---|---|---|---|
| id | uuid |  | gen_random_uuid() |
| kind | text |  |  |
| source | text |  | ''::text |
| workspace | text |  | ''::text |
| key | text |  | ''::text |
| name | text |  | ''::text |
| sync | text |  | 'off'::text |
| keep_days | integer | yes |  |
| import_days | integer |  | 0 |
| import_cursor | text | yes |  |
| import_due_at | timestamp with time zone | yes |  |
| members_synced_at | timestamp with time zone | yes |  |
| unreachable_at | timestamp with time zone | yes |  |
| archived_at | timestamp with time zone | yes |  |
| created_by | uuid | yes |  |
| created_at | timestamp with time zone |  | now() |
| keep_files | boolean |  | true |

- CHECK ((import_days >= 0))
- CHECK (((keep_days IS NULL) OR (keep_days >= 1)))
- FOREIGN KEY (created_by) REFERENCES people(id) ON DELETE SET NULL
- PRIMARY KEY (id)
- CREATE INDEX discussion_channels_import ON discussion_channels (import_due_at) WHERE (import_due_at IS NOT NULL)
- CREATE UNIQUE INDEX discussion_channels_place ON discussion_channels (source, workspace, key) WHERE (source <> ''::text)

## discussion_members

| Column | Type | Null | Default |
|---|---|---|---|
| id | bigint |  | identity |
| channel_id | uuid |  |  |
| discussion_person_id | uuid | yes |  |
| person_id | uuid | yes |  |
| added_by | uuid | yes |  |
| added_at | timestamp with time zone |  | now() |

- CHECK (((discussion_person_id IS NULL) <> (person_id IS NULL)))
- FOREIGN KEY (added_by) REFERENCES people(id) ON DELETE SET NULL
- FOREIGN KEY (channel_id) REFERENCES discussion_channels(id) ON DELETE CASCADE
- FOREIGN KEY (discussion_person_id) REFERENCES discussion_people(id) ON DELETE CASCADE
- FOREIGN KEY (person_id) REFERENCES people(id) ON DELETE CASCADE
- PRIMARY KEY (id)
- CREATE INDEX discussion_members_of_person ON discussion_members (person_id) WHERE (person_id IS NOT NULL)
- CREATE INDEX discussion_members_of_provider ON discussion_members (discussion_person_id) WHERE (discussion_person_id IS NOT NULL)
- CREATE UNIQUE INDEX discussion_members_added ON discussion_members (channel_id, person_id) WHERE (person_id IS NOT NULL)
- CREATE UNIQUE INDEX discussion_members_provider ON discussion_members (channel_id, discussion_person_id) WHERE (discussion_person_id IS NOT NULL)

## discussion_message_files

| Column | Type | Null | Default |
|---|---|---|---|
| id | bigint |  | identity |
| message_id | bigint |  |  |
| key | text |  |  |
| position | integer |  | 0 |
| name | text |  |  |
| size_bytes | bigint |  | 0 |
| media_type | text |  | ''::text |
| file_id | uuid | yes |  |
| skipped | text |  | ''::text |
| attempts | integer |  | 0 |
| due_at | timestamp with time zone | yes | now() |
| created_at | timestamp with time zone |  | now() |

- CHECK (((length(name) >= 1) AND (length(name) <= 200)))
- CHECK ((size_bytes >= 0))
- FOREIGN KEY (file_id) REFERENCES files(id)
- FOREIGN KEY (message_id) REFERENCES discussion_messages(id) ON DELETE CASCADE
- PRIMARY KEY (id)
- UNIQUE (message_id, key)
- CREATE INDEX discussion_message_files_due ON discussion_message_files (due_at, id) WHERE (due_at IS NOT NULL)
- CREATE INDEX discussion_message_files_file ON discussion_message_files (file_id) WHERE (file_id IS NOT NULL)

## discussion_messages

| Column | Type | Null | Default |
|---|---|---|---|
| id | bigint |  | identity |
| channel_id | uuid |  |  |
| key | text | yes |  |
| thread_key | text | yes |  |
| author_id | uuid | yes |  |
| item_id | uuid | yes |  |
| text | text |  |  |
| sent_at | timestamp with time zone |  |  |
| edited_at | timestamp with time zone | yes |  |

- FOREIGN KEY (author_id) REFERENCES discussion_people(id) ON DELETE SET NULL
- FOREIGN KEY (channel_id) REFERENCES discussion_channels(id) ON DELETE CASCADE
- FOREIGN KEY (item_id) REFERENCES work_items(id) ON DELETE SET NULL
- PRIMARY KEY (id)
- UNIQUE (channel_id, key)
- CREATE INDEX discussion_messages_thread ON discussion_messages (channel_id, thread_key, sent_at)
- CREATE INDEX discussion_messages_time ON discussion_messages (channel_id, sent_at DESC)
- CREATE INDEX discussion_messages_words ON discussion_messages USING gin (to_tsvector('english'::regconfig, text))

## discussion_people

| Column | Type | Null | Default |
|---|---|---|---|
| id | uuid |  | gen_random_uuid() |
| source | text |  | ''::text |
| workspace | text |  | ''::text |
| key | text |  |  |
| kind | text |  | 'person'::text |
| name | text |  |  |
| person_name | text | yes |  |
| person_id | uuid | yes |  |

- FOREIGN KEY (person_id) REFERENCES people(id) ON DELETE SET NULL
- PRIMARY KEY (id)
- UNIQUE (source, workspace, key)
- CREATE INDEX discussion_people_person ON discussion_people (person_id) WHERE (person_id IS NOT NULL)

## discussion_posts

| Column | Type | Null | Default |
|---|---|---|---|
| id | bigint |  | identity |
| item_id | uuid |  |  |
| channel_id | uuid |  |  |
| thread_key | text |  | ''::text |
| activity_id | bigint |  |  |
| subscription_id | bigint | yes |  |
| shared_by | uuid | yes |  |
| due_at | timestamp with time zone |  | (now() + '00:00:20'::interval) |
| attempts | integer |  | 0 |
| sent_at | timestamp with time zone | yes |  |

- FOREIGN KEY (activity_id) REFERENCES item_activities(id) ON DELETE CASCADE
- FOREIGN KEY (channel_id) REFERENCES discussion_channels(id) ON DELETE CASCADE
- FOREIGN KEY (item_id) REFERENCES work_items(id) ON DELETE CASCADE
- FOREIGN KEY (shared_by) REFERENCES people(id) ON DELETE CASCADE
- FOREIGN KEY (subscription_id) REFERENCES item_subscriptions(id) ON DELETE CASCADE
- PRIMARY KEY (id)
- UNIQUE (item_id, channel_id, thread_key, activity_id)
- CREATE INDEX discussion_posts_due ON discussion_posts (due_at) WHERE (sent_at IS NULL)

## item_discussion_links

| Column | Type | Null | Default |
|---|---|---|---|
| id | bigint |  | identity |
| item_id | uuid |  |  |
| channel_id | uuid |  |  |
| thread_key | text |  | ''::text |
| message_key | text |  | ''::text |
| linked_by | uuid | yes |  |
| linked_at | timestamp with time zone |  | now() |
| import_cursor | text | yes |  |
| import_due_at | timestamp with time zone | yes |  |

- FOREIGN KEY (channel_id) REFERENCES discussion_channels(id) ON DELETE CASCADE
- FOREIGN KEY (item_id) REFERENCES work_items(id) ON DELETE CASCADE
- FOREIGN KEY (linked_by) REFERENCES people(id) ON DELETE SET NULL
- PRIMARY KEY (id)
- UNIQUE (item_id, channel_id, thread_key, message_key)
- CREATE INDEX item_discussion_links_channel ON item_discussion_links (channel_id, thread_key)
- CREATE INDEX item_discussion_links_import ON item_discussion_links (import_due_at) WHERE (import_due_at IS NOT NULL)

## item_subscriptions

| Column | Type | Null | Default |
|---|---|---|---|
| id | bigint |  | identity |
| item_id | uuid |  |  |
| channel_id | uuid |  |  |
| thread_key | text |  | ''::text |
| comments | boolean |  | true |
| subscribed_by | uuid |  |  |
| card_key | text | yes |  |
| stopped_at | timestamp with time zone | yes |  |
| created_at | timestamp with time zone |  | now() |

- FOREIGN KEY (channel_id) REFERENCES discussion_channels(id) ON DELETE CASCADE
- FOREIGN KEY (item_id) REFERENCES work_items(id) ON DELETE CASCADE
- FOREIGN KEY (subscribed_by) REFERENCES people(id) ON DELETE CASCADE
- PRIMARY KEY (id)
- UNIQUE (item_id, channel_id, thread_key)
- CREATE INDEX item_subscriptions_channel ON item_subscriptions (channel_id)
