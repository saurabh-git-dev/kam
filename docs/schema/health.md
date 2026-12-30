# Health

What Settings shows about background work and integrations that failed.

Made from the migrations of `internal/core/migrations/*_health_*.sql`. Written by
`KAM_UPDATE_SCHEMA_DOCS=1 bash scripts/test-db.sh -run TestMigrations ./test/database`.

## background_work

| Column | Type | Null | Default |
|---|---|---|---|
| name | text |  |  |
| ran_at | timestamp with time zone |  | now() |
| ok_at | timestamp with time zone | yes |  |
| failures | integer |  | 0 |
| doing | text |  | ''::text |
| error | text |  | ''::text |
| error_at | timestamp with time zone | yes |  |

- CHECK (((length(name) >= 1) AND (length(name) <= 40)))
- PRIMARY KEY (name)

## integration_errors

| Column | Type | Null | Default |
|---|---|---|---|
| integration | text |  |  |
| doing | text |  |  |
| message | text |  |  |
| created_at | timestamp with time zone |  | now() |

- CHECK (((length(integration) >= 1) AND (length(integration) <= 80)))
- PRIMARY KEY (integration)
