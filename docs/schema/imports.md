# Imports

Imports of items from other tools.

Made from the migrations of `internal/core/migrations/*_imports_*.sql`. Written by
`KAM_UPDATE_SCHEMA_DOCS=1 bash scripts/test-db.sh -run TestMigrations ./internal/integration`.

```mermaid
erDiagram
    item_activity }o--|| imported_comments : "activity_id"
    item_imports }o--|| imported_items : "import_id"
    people }o--|| item_imports : "started_by"
    projects }o--|| item_imports : "project_id"
    work_items }o--|| imported_comments : "item_id"
    work_items }o--|| imported_items : "project_id, item_id"
```

## imported_comments

| Column | Type | Null | Default |
|---|---|---|---|
| item_id | uuid |  |  |
| source_id | text |  |  |
| activity_id | bigint |  |  |

- FOREIGN KEY (activity_id) REFERENCES item_activity(id) ON DELETE CASCADE
- FOREIGN KEY (item_id) REFERENCES work_items(id) ON DELETE CASCADE
- PRIMARY KEY (item_id, source_id)

## imported_items

| Column | Type | Null | Default |
|---|---|---|---|
| project_id | uuid |  |  |
| source | text |  |  |
| site | text |  |  |
| source_key | text |  |  |
| item_id | uuid |  |  |
| source_url | text |  | ''::text |
| import_id | uuid | yes |  |

- FOREIGN KEY (import_id) REFERENCES item_imports(id) ON DELETE SET NULL
- FOREIGN KEY (project_id, item_id) REFERENCES work_items(project_id, id) ON DELETE CASCADE
- PRIMARY KEY (project_id, source, site, source_key)
- CREATE INDEX imported_items_item ON imported_items (item_id)

## item_imports

| Column | Type | Null | Default |
|---|---|---|---|
| id | uuid |  | gen_random_uuid() |
| project_id | uuid |  |  |
| started_by | uuid |  |  |
| source | text |  |  |
| label | text |  | ''::text |
| phase | text |  | 'fetching'::text |
| found | integer |  | 0 |
| done | integer |  | 0 |
| created | integer |  | 0 |
| updated | integer |  | 0 |
| statuses | jsonb |  | '[]'::jsonb |
| mapping | jsonb | yes |  |
| people_missing | text[] |  | '{}'::text[] |
| skipped | jsonb |  | '[]'::jsonb |
| columns | jsonb | yes |  |
| error | text |  | ''::text |
| stop_asked | boolean |  | false |
| started_at | timestamp with time zone |  | now() |
| alive_at | timestamp with time zone |  | now() |
| finished_at | timestamp with time zone | yes |  |
| inputs | jsonb |  | '{}'::jsonb |

- CHECK ((length(label) <= 300))
- CHECK ((phase = ANY (ARRAY['fetching'::text, 'mapping'::text, 'importing'::text, 'done'::text, 'failed'::text, 'stopped'::text])))
- CHECK ((source = ANY (ARRAY['linear'::text, 'jira'::text, 'github'::text, 'csv'::text])))
- FOREIGN KEY (project_id) REFERENCES projects(id) ON DELETE CASCADE
- FOREIGN KEY (started_by) REFERENCES people(id)
- PRIMARY KEY (id)
- CREATE INDEX item_imports_project ON item_imports (project_id, started_at DESC)
- CREATE UNIQUE INDEX item_imports_one_at_a_time ON item_imports (project_id) WHERE (phase = ANY (ARRAY['fetching'::text, 'mapping'::text, 'importing'::text]))
