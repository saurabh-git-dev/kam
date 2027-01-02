# Accounts

People, their roles and how they sign in.

Made from the migrations of `internal/core/migrations/*_accounts_*.sql`. Written by
`KAM_UPDATE_SCHEMA_DOCS=1 bash scripts/test-db.sh -run TestMigrations ./test/database`.

```mermaid
erDiagram
    people }o--|| account_keys : "person_id"
    people }o--|| bots : "person_id"
    people }o--|| calendar_links : "person_id"
    people }o--|| instance_history : "actor_id"
    people }o--|| instance_history : "subject_id"
    people }o--|| passkeys : "person_id"
    people }o--|| password_links : "person_id"
    people }o--|| pending_sign_in_links : "person_id"
    people }o--|| person_roles : "person_id"
    people }o--|| sign_in_identities : "person_id"
    people }o--|| sign_in_pauses : "person_id"
    people }o--|| sign_in_steps : "person_id"
    people }o--|| two_step_challenges : "person_id"
    people }o--|| two_steps : "person_id"
    person_roles }o--|| person_preferences : "person_id"
    roles }o--|| person_roles : "role_kind, role"
    roles }o--|| role_permissions : "kind, role"
    roles }o--|| sign_in_roles : "role_kind, role"
    sign_in_providers }o--|| pending_sign_in_links : "provider_id"
    sign_in_providers }o--|| person_roles : "provider_id"
    sign_in_providers }o--|| sign_in_pauses : "provider_id"
    sign_in_providers }o--|| sign_in_roles : "provider_id"
```

## account_keys

| Column | Type | Null | Default |
|---|---|---|---|
| id | text |  |  |
| person_id | uuid |  |  |
| secret_hash | bytea |  |  |
| created_by | text |  |  |
| created_at | timestamp with time zone |  | now() |
| expires_at | timestamp with time zone | yes |  |
| last_used_at | timestamp with time zone | yes |  |

- CHECK ((char_length(id) <= 40))
- FOREIGN KEY (person_id) REFERENCES people(id) ON DELETE CASCADE
- PRIMARY KEY (id)
- UNIQUE (person_id)

## bots

| Column | Type | Null | Default |
|---|---|---|---|
| id | uuid |  | gen_random_uuid() |
| key | text |  |  |
| connection | text | yes |  |
| person_id | uuid |  |  |
| enabled | boolean |  | true |
| retired_at | timestamp with time zone | yes |  |

- FOREIGN KEY (person_id) REFERENCES people(id)
- PRIMARY KEY (id)
- UNIQUE (person_id)
- CREATE UNIQUE INDEX bots_current ON bots (key, COALESCE(connection, ''::text)) WHERE (retired_at IS NULL)

## calendar_links

| Column | Type | Null | Default |
|---|---|---|---|
| person_id | uuid |  |  |
| token_hash | bytea |  |  |
| created_at | timestamp with time zone |  | now() |
| used_at | timestamp with time zone | yes |  |

- FOREIGN KEY (person_id) REFERENCES people(id) ON DELETE CASCADE
- PRIMARY KEY (person_id)
- UNIQUE (token_hash)

## instance_history

| Column | Type | Null | Default |
|---|---|---|---|
| id | bigint |  | identity |
| created_at | timestamp with time zone |  | now() |
| actor | text |  |  |
| action | text |  |  |
| detail | text |  | ''::text |
| actor_id | uuid | yes |  |
| subject_id | uuid | yes |  |

- FOREIGN KEY (actor_id) REFERENCES people(id)
- FOREIGN KEY (subject_id) REFERENCES people(id)
- PRIMARY KEY (id)

## instance_settings

| Column | Type | Null | Default |
|---|---|---|---|
| one | boolean |  | true |
| password_login | boolean |  | true |
| setup_code | bytea | yes |  |
| two_step_required | boolean |  | false |
| email_failure | text |  | ''::text |
| email_failed_at | timestamp with time zone | yes |  |
| root_two_step | boolean |  | false |
| step_app | boolean |  | true |
| step_passkey | boolean |  | false |
| step_email | boolean |  | false |
| mcp | boolean |  | true |
| own_apps | boolean |  | true |
| calendar_links | boolean |  | true |
| name | text |  | ''::text |
| setup_open_until | timestamp with time zone | yes |  |
| onboarding | text |  | 'done'::text |
| secret_key_fingerprint | text |  | ''::text |
| email_settings | jsonb |  | '{}'::jsonb |
| sealed_email_secrets | bytea | yes |  |
| cycles | boolean |  | true |
| modules | boolean |  | true |
| wiki | boolean |  | true |
| schedule_views | boolean |  | true |
| templates | boolean |  | true |
| custom_fields | boolean |  | true |
| decisions | boolean |  | true |
| brand_color | text |  | ''::text |
| person_defaults | jsonb |  | '{}'::jsonb |
| project_defaults | jsonb |  | '{}'::jsonb |

- CHECK (one)
- PRIMARY KEY (one)

## passkeys

| Column | Type | Null | Default |
|---|---|---|---|
| id | uuid |  | gen_random_uuid() |
| person_id | uuid |  |  |
| name | text |  |  |
| credential_id | bytea |  |  |
| credential | jsonb |  |  |
| created_at | timestamp with time zone |  | now() |
| used_at | timestamp with time zone | yes |  |

- CHECK (((length(name) >= 1) AND (length(name) <= 60)))
- FOREIGN KEY (person_id) REFERENCES people(id) ON DELETE CASCADE
- PRIMARY KEY (id)
- UNIQUE (credential_id)
- CREATE INDEX passkeys_person ON passkeys (person_id)

## password_links

| Column | Type | Null | Default |
|---|---|---|---|
| token_hash | bytea |  |  |
| person_id | uuid |  |  |
| expires_at | timestamp with time zone |  |  |
| by_email | boolean |  | false |
| created_at | timestamp with time zone |  | now() |

- FOREIGN KEY (person_id) REFERENCES people(id) ON DELETE CASCADE
- PRIMARY KEY (token_hash)

## pending_sign_in_links

| Column | Type | Null | Default |
|---|---|---|---|
| token_hash | bytea |  |  |
| provider_id | uuid |  |  |
| person_id | uuid |  |  |
| issuer | text |  |  |
| subject | text |  |  |
| account | text |  | ''::text |
| expires_at | timestamp with time zone |  | (now() + '00:10:00'::interval) |

- FOREIGN KEY (person_id) REFERENCES people(id) ON DELETE CASCADE
- FOREIGN KEY (provider_id) REFERENCES sign_in_providers(id) ON DELETE CASCADE
- PRIMARY KEY (token_hash)
- CREATE INDEX pending_sign_in_links_expires ON pending_sign_in_links (expires_at)

## people

| Column | Type | Null | Default |
|---|---|---|---|
| id | uuid |  | gen_random_uuid() |
| email | text |  |  |
| name | text |  |  |
| password_hash | text | yes |  |
| active | boolean |  | true |
| username | text | yes |  |
| machine | boolean |  | false |
| deleted_at | timestamp with time zone | yes |  |
| kind | text |  | 'person'::text |
| password_allowed | boolean |  | true |
| time_zone | text |  | ''::text |
| created_at | timestamp with time zone |  | now() |
| welcomed_at | timestamp with time zone | yes |  |
| pilot_memory | boolean |  | true |

- CHECK (((deleted_at IS NULL) OR (NOT active)))
- CHECK ((email = lower(email)))
- CHECK ((kind = ANY (ARRAY['person'::text, 'machine'::text, 'bot'::text, 'system'::text])))
- CHECK (((kind <> 'person'::text) = machine))
- CHECK (((NOT machine) OR (password_hash IS NULL)))
- CHECK ((username ~ '^[a-z0-9][a-z0-9._-]{1,39}$'::text))
- PRIMARY KEY (id)
- UNIQUE (email)
- UNIQUE (username)

## person_preferences

| Column | Type | Null | Default |
|---|---|---|---|
| person_id | uuid |  |  |
| preferences | jsonb |  | '{}'::jsonb |
| updated_at | timestamp with time zone |  | now() |

- FOREIGN KEY (person_id) REFERENCES person_roles(person_id) ON DELETE CASCADE
- PRIMARY KEY (person_id)

## person_roles

| Column | Type | Null | Default |
|---|---|---|---|
| person_id | uuid |  |  |
| role | text |  |  |
| provider_id | uuid | yes |  |
| role_kind | text |  |  |

- FOREIGN KEY (person_id) REFERENCES people(id)
- FOREIGN KEY (provider_id) REFERENCES sign_in_providers(id) ON DELETE SET NULL
- FOREIGN KEY (role_kind, role) REFERENCES roles(kind, id)
- PRIMARY KEY (person_id)
- CREATE UNIQUE INDEX person_roles_machine_role ON person_roles (role) WHERE (role_kind = 'machine'::text)

## role_permissions

| Column | Type | Null | Default |
|---|---|---|---|
| kind | text |  |  |
| role | text |  |  |
| permission | text |  |  |

- CHECK (((permission = '*'::text) = ((kind = 'instance'::text) AND (role = 'root'::text))))
- FOREIGN KEY (kind, role) REFERENCES roles(kind, id) ON DELETE CASCADE
- PRIMARY KEY (kind, role, permission)

## roles

| Column | Type | Null | Default |
|---|---|---|---|
| kind | text |  |  |
| id | text |  |  |
| name | text |  |  |
| about | text |  | ''::text |
| fixed | boolean |  | false |
| position | integer |  | 100 |

- CHECK ((kind = ANY (ARRAY['instance'::text, 'project'::text, 'machine'::text])))
- CHECK ((length(about) <= 200))
- CHECK (((length(name) >= 1) AND (length(name) <= 60)))
- PRIMARY KEY (kind, id)
- CREATE UNIQUE INDEX roles_name ON roles (kind, lower(name))

## sign_in_attempts

| Column | Type | Null | Default |
|---|---|---|---|
| key | text |  |  |
| count | integer |  |  |
| until | timestamp with time zone |  |  |

- PRIMARY KEY (key)

## sign_in_identities

| Column | Type | Null | Default |
|---|---|---|---|
| issuer | text |  |  |
| subject | text |  |  |
| person_id | uuid |  |  |
| account | text |  | ''::text |

- FOREIGN KEY (person_id) REFERENCES people(id) ON DELETE CASCADE
- PRIMARY KEY (issuer, subject)
- UNIQUE (issuer, person_id)

## sign_in_pauses

| Column | Type | Null | Default |
|---|---|---|---|
| id | bigint |  | identity |
| kind | text |  |  |
| person_id | uuid | yes |  |
| provider_id | uuid | yes |  |
| data | jsonb |  | '{}'::jsonb |
| paused_at | timestamp with time zone |  | now() |

- CHECK ((kind = ANY (ARRAY['provider'::text, 'passkey'::text, 'two_step'::text, 'rules'::text])))
- FOREIGN KEY (person_id) REFERENCES people(id) ON DELETE CASCADE
- FOREIGN KEY (provider_id) REFERENCES sign_in_providers(id) ON DELETE CASCADE
- PRIMARY KEY (id)

## sign_in_providers

| Column | Type | Null | Default |
|---|---|---|---|
| id | uuid |  | gen_random_uuid() |
| kind | text |  | 'oidc'::text |
| name | text |  |  |
| issuer | text |  |  |
| client_id | text |  |  |
| sealed_secret | bytea | yes |  |
| scopes | text |  | 'openid profile email'::text |
| roles_path | text |  | ''::text |
| enabled | boolean |  | false |
| create_people | boolean |  | false |
| only_from | text |  | ''::text |
| sync_roles | boolean |  | true |
| sync_name | boolean |  | false |
| required_roles | text[] |  | '{}'::text[] |
| sign_out_there | boolean |  | false |
| follow_session | boolean |  | false |

- CHECK (((length(name) >= 1) AND (length(name) <= 60)))
- PRIMARY KEY (id)
- UNIQUE (issuer)

## sign_in_roles

| Column | Type | Null | Default |
|---|---|---|---|
| provider_id | uuid |  |  |
| value | text |  |  |
| role | text |  |  |
| position | integer |  | 0 |
| role_kind | text |  | 'instance'::text |

- CHECK ((role <> 'root'::text))
- FOREIGN KEY (provider_id) REFERENCES sign_in_providers(id) ON DELETE CASCADE
- FOREIGN KEY (role_kind, role) REFERENCES roles(kind, id)
- PRIMARY KEY (provider_id, value)

## sign_in_steps

| Column | Type | Null | Default |
|---|---|---|---|
| token_hash | bytea |  |  |
| person_id | uuid |  |  |
| expires_at | timestamp with time zone |  | (now() + '00:10:00'::interval) |

- FOREIGN KEY (person_id) REFERENCES people(id) ON DELETE CASCADE
- PRIMARY KEY (token_hash)

## two_step_challenges

| Column | Type | Null | Default |
|---|---|---|---|
| person_id | uuid |  |  |
| kind | text |  |  |
| data | bytea |  |  |
| created_at | timestamp with time zone |  | now() |
| expires_at | timestamp with time zone |  | (now() + '00:10:00'::interval) |

- CHECK ((kind = ANY (ARRAY['email'::text, 'passkey-use'::text, 'passkey-add'::text])))
- FOREIGN KEY (person_id) REFERENCES people(id) ON DELETE CASCADE
- PRIMARY KEY (person_id, kind)

## two_steps

| Column | Type | Null | Default |
|---|---|---|---|
| person_id | uuid |  |  |
| sealed_secret | bytea | yes |  |
| confirmed | boolean |  | false |
| last_step | bigint |  | 0 |
| recovery | bytea[] |  | '{}'::bytea[] |
| email | boolean |  | false |
| prefer | text |  | ''::text |

- CHECK (((NOT confirmed) OR (sealed_secret IS NOT NULL)))
- CHECK ((prefer = ANY (ARRAY[''::text, 'app'::text, 'passkey'::text, 'email'::text])))
- FOREIGN KEY (person_id) REFERENCES people(id) ON DELETE CASCADE
- UNIQUE (person_id)

## workspace_logos

| Column | Type | Null | Default |
|---|---|---|---|
| name | text |  |  |
| image | bytea |  |  |
| type | text |  |  |
| uploaded_at | timestamp with time zone |  | now() |

- PRIMARY KEY (name)
