# Backups

Backups, where they go, and notices to admins.

Made from the migrations of `internal/core/migrations/*_backups_*.sql`. Written by
`KAM_UPDATE_SCHEMA_DOCS=1 bash scripts/test-db.sh -run TestMigrations ./internal/integration`.

## admin_notices

| Column | Type | Null | Default |
|---|---|---|---|
| id | bigint |  | identity |
| kind | text |  |  |
| title | text |  |  |
| body | text |  | ''::text |
| link | text |  | ''::text |
| at | timestamp with time zone |  | now() |
| dismissed_at | timestamp with time zone | yes |  |

- CHECK ((length(body) <= 2000))
- CHECK (((length(kind) >= 1) AND (length(kind) <= 40)))
- CHECK (((length(title) >= 1) AND (length(title) <= 200)))
- PRIMARY KEY (id)
- CREATE UNIQUE INDEX admin_notices_open ON admin_notices (kind) WHERE (dismissed_at IS NULL)

## backup_runs

| Column | Type | Null | Default |
|---|---|---|---|
| kind | text |  |  |
| started_at | timestamp with time zone | yes |  |
| finished_at | timestamp with time zone | yes |  |
| ok_at | timestamp with time zone | yes |  |
| error | text |  | ''::text |
| detail | text |  | ''::text |
| requested_at | timestamp with time zone | yes |  |
| notified_at | timestamp with time zone | yes |  |

- CHECK ((kind = ANY (ARRAY['database'::text, 'files'::text])))
- PRIMARY KEY (kind)

## backup_settings

| Column | Type | Null | Default |
|---|---|---|---|
| one | boolean |  | true |
| database_on | boolean |  | false |
| database_every_hours | integer |  | 12 |
| keep_by | text |  | 'days'::text |
| keep_days | integer |  | 14 |
| keep_count | integer |  | 14 |
| files_on | boolean |  | false |
| files_every_hours | integer |  | 12 |
| files_same_storage | boolean |  | true |
| sealed_passphrase | bytea | yes |  |
| changed_at | timestamp with time zone |  | now() |

- CHECK (((database_every_hours >= 1) AND (database_every_hours <= 168)))
- CHECK (((files_every_hours >= 1) AND (files_every_hours <= 168)))
- CHECK ((keep_by = ANY (ARRAY['days'::text, 'count'::text])))
- CHECK (((keep_count >= 1) AND (keep_count <= 1000)))
- CHECK (((keep_days >= 1) AND (keep_days <= 3650)))
- CHECK (one)
- PRIMARY KEY (one)

## backup_storages

| Column | Type | Null | Default |
|---|---|---|---|
| purpose | text |  |  |
| endpoint | text |  |  |
| bucket | text |  |  |
| region | text |  | ''::text |
| prefix | text |  | ''::text |
| addressing | text |  | 'path'::text |
| access_key | text |  |  |
| sealed_secret | bytea |  |  |

- CHECK ((addressing = ANY (ARRAY['path'::text, 'virtual'::text])))
- CHECK ((length(prefix) <= 200))
- CHECK ((purpose = ANY (ARRAY['database'::text, 'files'::text])))
- PRIMARY KEY (purpose)

## missing_backup_files

| Column | Type | Null | Default |
|---|---|---|---|
| key | text |  |  |
| gone_at | timestamp with time zone |  | now() |

- PRIMARY KEY (key)
