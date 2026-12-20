# Apps

Apps that act for people over OAuth, and their grants.

Made from the migrations of `internal/core/migrations/*_apps_*.sql`. Written by
`KAM_UPDATE_SCHEMA_DOCS=1 bash scripts/test-db.sh -run TestMigrations ./internal/integration`.

```mermaid
erDiagram
    oauth_apps }o--|| oauth_codes : "app_id"
    oauth_apps }o--|| oauth_grants : "app_id"
    oauth_apps }o--|| oauth_secrets : "app_id"
    oauth_grants }o--|| oauth_codes : "grant_id"
    oauth_grants }o--|| oauth_tokens : "grant_id"
    people }o--|| oauth_apps : "machine_id"
    people }o--|| oauth_apps : "owner"
    people }o--|| oauth_codes : "person_id"
    people }o--|| oauth_grants : "person_id"
    sign_in_providers }o--|| oauth_grants : "provider_id"
```

## oauth_apps

| Column | Type | Null | Default |
|---|---|---|---|
| id | text |  |  |
| kind | text |  |  |
| name | text |  |  |
| redirects | text[] |  | '{}'::text[] |
| machine_id | uuid | yes |  |
| ends_at | timestamp with time zone | yes |  |
| created_by | text |  | ''::text |
| created_at | timestamp with time zone |  | now() |
| rights | text[] |  | '{}'::text[] |
| owner | uuid | yes |  |

- CHECK ((kind = ANY (ARRAY['web'::text, 'registered'::text, 'address'::text, 'machine'::text])))
- CHECK (((kind = 'machine'::text) = (machine_id IS NOT NULL)))
- FOREIGN KEY (machine_id) REFERENCES people(id) ON DELETE CASCADE
- FOREIGN KEY (owner) REFERENCES people(id) ON DELETE CASCADE
- PRIMARY KEY (id)
- UNIQUE (machine_id)
- CREATE INDEX oauth_apps_owner ON oauth_apps (owner)

## oauth_codes

| Column | Type | Null | Default |
|---|---|---|---|
| code_hash | bytea |  |  |
| app_id | text |  |  |
| person_id | uuid |  |  |
| redirect | text |  |  |
| challenge | text |  |  |
| used | boolean |  | false |
| grant_id | uuid | yes |  |
| expires_at | timestamp with time zone |  | (now() + '00:01:00'::interval) |
| only_mcp | boolean |  | false |
| rights | text[] |  | '{}'::text[] |

- FOREIGN KEY (app_id) REFERENCES oauth_apps(id) ON DELETE CASCADE
- FOREIGN KEY (grant_id) REFERENCES oauth_grants(id) ON DELETE CASCADE
- FOREIGN KEY (person_id) REFERENCES people(id) ON DELETE CASCADE
- PRIMARY KEY (code_hash)

## oauth_grants

| Column | Type | Null | Default |
|---|---|---|---|
| id | uuid |  | gen_random_uuid() |
| app_id | text |  |  |
| person_id | uuid |  |  |
| created_at | timestamp with time zone |  | now() |
| idle_until | timestamp with time zone |  | (now() + '4 days'::interval) |
| expires_at | timestamp with time zone |  | (now() + '30 days'::interval) |
| proved_at | timestamp with time zone | yes |  |
| only_mcp | boolean |  | false |
| rights | text[] |  | '{}'::text[] |
| provider_id | uuid | yes |  |
| provider_session | text | yes |  |
| sealed_id_token | bytea | yes |  |
| sealed_refresh_token | bytea | yes |  |
| provider_checked_at | timestamp with time zone | yes |  |
| device | text | yes |  |

- FOREIGN KEY (app_id) REFERENCES oauth_apps(id) ON DELETE CASCADE
- FOREIGN KEY (person_id) REFERENCES people(id) ON DELETE CASCADE
- FOREIGN KEY (provider_id) REFERENCES sign_in_providers(id) ON DELETE SET NULL
- PRIMARY KEY (id)
- CREATE INDEX oauth_grants_app ON oauth_grants (app_id)
- CREATE INDEX oauth_grants_person ON oauth_grants (person_id)
- CREATE INDEX oauth_grants_provider ON oauth_grants (provider_id, provider_session) WHERE (provider_id IS NOT NULL)

## oauth_secrets

| Column | Type | Null | Default |
|---|---|---|---|
| hash | bytea |  |  |
| app_id | text |  |  |
| created_at | timestamp with time zone |  | now() |
| expires_at | timestamp with time zone | yes |  |

- FOREIGN KEY (app_id) REFERENCES oauth_apps(id) ON DELETE CASCADE
- PRIMARY KEY (hash)
- CREATE INDEX oauth_secrets_app ON oauth_secrets (app_id)

## oauth_tokens

| Column | Type | Null | Default |
|---|---|---|---|
| token_hash | bytea |  |  |
| grant_id | uuid |  |  |
| refresh | boolean |  |  |
| replaced_at | timestamp with time zone | yes |  |
| expires_at | timestamp with time zone |  |  |

- FOREIGN KEY (grant_id) REFERENCES oauth_grants(id) ON DELETE CASCADE
- PRIMARY KEY (token_hash)
- CREATE INDEX oauth_tokens_grant ON oauth_tokens (grant_id)
