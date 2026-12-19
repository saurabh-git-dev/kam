# Github

GitHub: the app kam registers, its installation, accounts and deliveries.

Made from the migrations of `internal/integrations/github/migrations`. Written by
`KAM_UPDATE_SCHEMA_DOCS=1 bash scripts/test-db.sh -run TestMigrations ./internal/integration`.

```mermaid
erDiagram
    github_registered_apps }o--|| github_account_states : "one"
    github_registered_apps }o--|| github_accounts : "one"
    github_registered_apps }o--|| github_installation_deliveries : "one"
    people }o--|| github_account_states : "person_id"
    people }o--|| github_accounts : "person_id"
    people }o--|| github_app_registration_states : "actor"
```

## github_account_states

| Column | Type | Null | Default |
|---|---|---|---|
| one | boolean |  | true |
| person_id | uuid |  |  |
| state_hash | bytea |  |  |
| encrypted_verifier | bytea |  |  |
| expires_at | timestamp with time zone |  |  |

- CHECK (one)
- FOREIGN KEY (one) REFERENCES github_registered_apps(one) ON DELETE CASCADE
- FOREIGN KEY (person_id) REFERENCES people(id) ON DELETE CASCADE
- PRIMARY KEY (person_id)

## github_accounts

| Column | Type | Null | Default |
|---|---|---|---|
| one | boolean |  | true |
| person_id | uuid |  |  |
| github_user_id | bigint |  |  |
| login | text |  |  |
| encrypted_token | bytea |  |  |
| expires_at | timestamp with time zone | yes |  |

- CHECK ((github_user_id > 0))
- CHECK (one)
- FOREIGN KEY (one) REFERENCES github_registered_apps(one) ON DELETE CASCADE
- FOREIGN KEY (person_id) REFERENCES people(id) ON DELETE CASCADE
- PRIMARY KEY (person_id)

## github_app_registration_states

| Column | Type | Null | Default |
|---|---|---|---|
| one | boolean |  | true |
| actor | uuid |  |  |
| state_hash | bytea |  |  |
| organization | text |  |  |
| expires_at | timestamp with time zone |  |  |
| replace_app_id | bigint | yes |  |
| address | text |  | 'https://github.com'::text |

- CHECK (one)
- CHECK ((replace_app_id > 0))
- FOREIGN KEY (actor) REFERENCES people(id) ON DELETE CASCADE
- PRIMARY KEY (one)

## github_deliveries

| Column | Type | Null | Default |
|---|---|---|---|
| id | uuid |  |  |
| installation_id | bigint |  |  |
| repository_id | bigint | yes |  |
| project_key | text | yes |  |
| event | text |  |  |
| action | text |  |  |
| subject_id | bigint | yes |  |
| subject_number | bigint | yes |  |
| received_at | timestamp with time zone |  | now() |

- CHECK ((event ~ '^[a-z0-9_]{1,64}$'::text))
- CHECK ((subject_id > 0))
- CHECK ((subject_number > 0))
- PRIMARY KEY (id)
- CREATE INDEX github_deliveries_received ON github_deliveries (received_at DESC)

## github_installation_deliveries

| Column | Type | Null | Default |
|---|---|---|---|
| one | boolean |  | true |
| id | uuid |  |  |

- CHECK (one)
- FOREIGN KEY (one) REFERENCES github_registered_apps(one) ON DELETE CASCADE
- PRIMARY KEY (id)

## github_observed_repositories

| Column | Type | Null | Default |
|---|---|---|---|
| installation_id | bigint |  |  |
| repository_id | bigint |  |  |

- CHECK ((installation_id > 0))
- CHECK ((repository_id > 0))
- PRIMARY KEY (installation_id, repository_id)

## github_registered_apps

| Column | Type | Null | Default |
|---|---|---|---|
| one | boolean |  | true |
| app_id | bigint |  |  |
| slug | text |  |  |
| owner_id | bigint |  |  |
| owner_login | text |  |  |
| owner_type | text |  |  |
| encrypted_credentials | bytea |  |  |
| approved_permissions | jsonb | yes |  |
| active_installation_id | bigint | yes |  |
| address | text |  | 'https://github.com'::text |

- CHECK (one)
- PRIMARY KEY (one)
- UNIQUE (app_id)

## github_settings

| Column | Type | Null | Default |
|---|---|---|---|
| one | boolean |  | true |
| installation_id | bigint |  |  |
| encrypted_secret | bytea |  |  |
| revision | bigint |  | 1 |
| last_ping_at | timestamp with time zone | yes |  |
| last_rejected_at | timestamp with time zone | yes |  |
| last_rejection | text | yes |  |

- CHECK ((installation_id > 0))
- CHECK ((last_rejection = ANY (ARRAY['missing_signature'::text, 'invalid_signature'::text, 'signature_mismatch'::text])))
- CHECK (one)
- PRIMARY KEY (one)
