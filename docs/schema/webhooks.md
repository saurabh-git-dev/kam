# Webhooks

Outgoing webhooks and their deliveries.

Made from the migrations of `internal/core/migrations/*_webhooks_*.sql`. Written by
`KAM_UPDATE_SCHEMA_DOCS=1 bash scripts/test-db.sh -run TestMigrations ./test/database`.

```mermaid
erDiagram
    item_activities }o--|| webhook_deliveries : "activity_id"
    people }o--|| webhooks : "owner_id"
    projects }o--|| webhook_projects : "project_id"
    webhooks }o--|| webhook_deliveries : "webhook_id"
    webhooks }o--|| webhook_projects : "webhook_id"
```

## webhook_deliveries

| Column | Type | Null | Default |
|---|---|---|---|
| id | uuid |  | gen_random_uuid() |
| webhook_id | uuid |  |  |
| activity_id | bigint | yes |  |
| event | text |  |  |
| created_at | timestamp with time zone |  | now() |
| due_at | timestamp with time zone | yes | now() |
| attempts | integer |  | 0 |
| status | integer |  | 0 |
| problem | text |  | ''::text |
| sent_at | timestamp with time zone | yes |  |

- FOREIGN KEY (activity_id) REFERENCES item_activities(id) ON DELETE CASCADE
- FOREIGN KEY (webhook_id) REFERENCES webhooks(id) ON DELETE CASCADE
- PRIMARY KEY (id)
- CREATE INDEX webhook_deliveries_activity ON webhook_deliveries (activity_id)
- CREATE INDEX webhook_deliveries_due ON webhook_deliveries (due_at) WHERE (due_at IS NOT NULL)
- CREATE INDEX webhook_deliveries_latest ON webhook_deliveries (webhook_id, created_at DESC)

## webhook_projects

| Column | Type | Null | Default |
|---|---|---|---|
| webhook_id | uuid |  |  |
| project_id | uuid |  |  |

- FOREIGN KEY (project_id) REFERENCES projects(id) ON DELETE CASCADE
- FOREIGN KEY (webhook_id) REFERENCES webhooks(id) ON DELETE CASCADE
- PRIMARY KEY (webhook_id, project_id)

## webhooks

| Column | Type | Null | Default |
|---|---|---|---|
| id | uuid |  | gen_random_uuid() |
| owner_id | uuid |  |  |
| name | text |  |  |
| url | text |  |  |
| sealed_secret | bytea |  |  |
| events | text[] |  |  |
| texts | boolean |  | false |
| enabled | boolean |  | true |
| all_projects | boolean |  | false |
| stopped | text |  | ''::text |
| failing_since | timestamp with time zone | yes |  |
| created_at | timestamp with time zone |  | now() |

- CHECK (((char_length(name) >= 1) AND (char_length(name) <= 40)))
- CHECK ((char_length(url) <= 500))
- CHECK (((events <@ ARRAY['item.created'::text, 'item.changed'::text, 'comment.created'::text]) AND (cardinality(events) > 0)))
- CHECK ((stopped = ANY (ARRAY[''::text, 'gone'::text, 'failing'::text])))
- FOREIGN KEY (owner_id) REFERENCES people(id) ON DELETE CASCADE
- PRIMARY KEY (id)
