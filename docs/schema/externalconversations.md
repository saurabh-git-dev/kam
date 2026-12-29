# Externalconversations

External conversations: conversations of chat services linked to work items, and the changes that wait for them.

Made from the migrations of `internal/core/migrations/*_externalconversations_*.sql`. Written by
`KAM_UPDATE_SCHEMA_DOCS=1 bash scripts/test-db.sh -run TestMigrations ./test/database`.

```mermaid
erDiagram
    external_conversation_objects }o--|| item_external_conversation_links : "object_id"
    item_activities }o--|| external_conversation_posts : "activity_id"
    item_external_conversation_links }o--|| external_conversation_posts : "item_id, object_id"
    people }o--|| external_conversation_posts : "shared_by"
    people }o--|| item_external_conversation_links : "linked_by"
    people }o--|| item_external_conversation_links : "updates_by"
    work_items }o--|| item_external_conversation_links : "item_id"
```

## external_conversation_objects

| Column | Type | Null | Default |
|---|---|---|---|
| id | bigint |  | identity |
| provider | text |  |  |
| channel | text |  |  |
| thread | text |  |  |
| message | text |  | ''::text |

- PRIMARY KEY (id)
- UNIQUE (provider, channel, thread, message)

## external_conversation_posts

| Column | Type | Null | Default |
|---|---|---|---|
| item_id | uuid |  |  |
| object_id | bigint |  |  |
| activity_id | bigint |  |  |
| shared_by | uuid | yes |  |
| due_at | timestamp with time zone |  | (now() + '00:00:20'::interval) |
| attempts | integer |  | 0 |
| sent_at | timestamp with time zone | yes |  |

- FOREIGN KEY (activity_id) REFERENCES item_activities(id) ON DELETE CASCADE
- FOREIGN KEY (item_id, object_id) REFERENCES item_external_conversation_links(item_id, object_id) ON DELETE CASCADE
- FOREIGN KEY (shared_by) REFERENCES people(id) ON DELETE CASCADE
- PRIMARY KEY (item_id, object_id, activity_id)
- CREATE INDEX external_conversation_posts_due ON external_conversation_posts (due_at) WHERE (sent_at IS NULL)

## item_external_conversation_links

| Column | Type | Null | Default |
|---|---|---|---|
| item_id | uuid |  |  |
| object_id | bigint |  |  |
| linked_by | uuid | yes |  |
| linked_at | timestamp with time zone |  | now() |
| updates_by | uuid | yes |  |

- FOREIGN KEY (item_id) REFERENCES work_items(id) ON DELETE CASCADE
- FOREIGN KEY (linked_by) REFERENCES people(id) ON DELETE SET NULL
- FOREIGN KEY (object_id) REFERENCES external_conversation_objects(id) ON DELETE CASCADE
- FOREIGN KEY (updates_by) REFERENCES people(id) ON DELETE SET NULL
- PRIMARY KEY (item_id, object_id)
- CREATE INDEX item_external_conversation_links_object ON item_external_conversation_links (object_id)
