# Codehosts

Code hosts: accounts, repositories, deliveries and what items link to.

Made from the migrations of `internal/core/migrations/*_codehosts_*.sql`. Written by
`KAM_UPDATE_SCHEMA_DOCS=1 bash scripts/test-db.sh -run TestMigrations ./internal/integration`.

```mermaid
erDiagram
    code_host_items }o--|| item_code_activity : "host, repository_id, number"
    code_host_items }o--|| item_code_links : "host, repository_id, number"
    code_host_repositories }o--|| project_repositories : "host_id, repository_id"
    code_host_sites }o--|| code_host_people : "site"
    code_hosts }o--|| code_host_accounts : "host_id"
    code_hosts }o--|| code_host_deliveries : "host_id"
    code_hosts }o--|| code_host_repositories : "host_id"
    code_hosts }o--|| item_code_refs : "host_id"
    people }o--|| code_host_accounts : "person_id"
    people }o--|| code_host_bots : "person_id"
    people }o--|| code_host_people : "person_id"
    people }o--|| item_code_activity : "actor"
    people }o--|| item_code_links : "changed_by"
    people }o--|| project_repositories : "added_by"
    projects }o--|| project_repositories : "project_id"
    work_items }o--|| item_code_activity : "item_id"
    work_items }o--|| item_code_links : "item_id"
    work_items }o--|| item_code_refs : "item_id"
```

## code_host_accounts

| Column | Type | Null | Default |
|---|---|---|---|
| host_id | uuid |  |  |
| person_id | uuid |  |  |
| login | text |  |  |
| encrypted_token | bytea |  |  |

- FOREIGN KEY (host_id) REFERENCES code_hosts(id) ON DELETE CASCADE
- FOREIGN KEY (person_id) REFERENCES people(id) ON DELETE CASCADE
- PRIMARY KEY (host_id, person_id)

## code_host_bots

| Column | Type | Null | Default |
|---|---|---|---|
| host | text |  |  |
| kind | text |  |  |
| person_id | uuid |  |  |
| may_comment | boolean |  | false |
| mentionable | boolean |  | false |
| retired_at | timestamp with time zone | yes |  |

- CHECK (((NOT mentionable) OR may_comment))
- FOREIGN KEY (person_id) REFERENCES people(id)
- UNIQUE (person_id)
- CREATE UNIQUE INDEX code_host_bots_current ON code_host_bots (host) WHERE (retired_at IS NULL)

## code_host_deliveries

| Column | Type | Null | Default |
|---|---|---|---|
| host_id | uuid |  |  |
| delivery | text |  |  |
| received_at | timestamp with time zone |  | now() |

- CHECK ((delivery ~ '^[A-Za-z0-9._:-]{1,100}$'::text))
- FOREIGN KEY (host_id) REFERENCES code_hosts(id) ON DELETE CASCADE
- PRIMARY KEY (host_id, delivery)
- CREATE INDEX code_host_deliveries_received_at ON code_host_deliveries (received_at)

## code_host_items

| Column | Type | Null | Default |
|---|---|---|---|
| repository_id | bigint |  |  |
| number | bigint |  |  |
| kind | text |  |  |
| title | text |  |  |
| state | text |  |  |
| source_updated_at | timestamp with time zone |  |  |
| host | text |  |  |

- CHECK ((kind = ANY (ARRAY['issue'::text, 'pull_request'::text])))
- CHECK (((number > 0) OR ((number < 0) AND (kind = 'pull_request'::text) AND (host ~ '^[0-9a-f]{8}-[0-9a-f]{4}-'::text))))
- CHECK ((repository_id > 0))
- CHECK ((state = ANY (ARRAY['open'::text, 'draft'::text, 'closed'::text, 'merged'::text])))
- PRIMARY KEY (host, repository_id, number)

## code_host_people

| Column | Type | Null | Default |
|---|---|---|---|
| site | text |  |  |
| person_id | uuid |  |  |
| login | text |  |  |

- FOREIGN KEY (person_id) REFERENCES people(id) ON DELETE CASCADE
- FOREIGN KEY (site) REFERENCES code_host_sites(kind) ON DELETE CASCADE
- PRIMARY KEY (site, person_id)

## code_host_repositories

| Column | Type | Null | Default |
|---|---|---|---|
| host_id | uuid |  |  |
| repository_id | bigint |  |  |
| name | text |  |  |
| hook_id | bigint |  |  |
| last_event | text | yes |  |
| last_event_at | timestamp with time zone | yes |  |
| own_secret | boolean |  | true |

- CHECK ((repository_id > 0))
- FOREIGN KEY (host_id) REFERENCES code_hosts(id) ON DELETE CASCADE
- PRIMARY KEY (host_id, repository_id)

## code_host_sites

| Column | Type | Null | Default |
|---|---|---|---|
| kind | text |  |  |
| name | text |  |  |
| installation_id | bigint | yes |  |
| address | text |  |  |

- CHECK ((installation_id > 0))
- PRIMARY KEY (kind)

## code_hosts

| Column | Type | Null | Default |
|---|---|---|---|
| id | uuid |  |  |
| kind | text |  |  |
| name | text |  |  |
| address | text |  |  |
| login | text |  |  |
| encrypted_token | bytea |  |  |
| encrypted_secret | bytea |  |  |
| last_rejected_at | timestamp with time zone | yes |  |
| app | boolean |  | false |

- PRIMARY KEY (id)
- UNIQUE (address)
- CREATE UNIQUE INDEX code_hosts_app_kind ON code_hosts (kind) WHERE app

## item_code_activity

| Column | Type | Null | Default |
|---|---|---|---|
| id | bigint |  | identity |
| item_id | uuid |  |  |
| repository_id | bigint |  |  |
| number | bigint |  |  |
| actor | uuid | yes |  |
| automatic | boolean |  |  |
| linked | boolean |  |  |
| at | timestamp with time zone |  | clock_timestamp() |
| host | text |  |  |
| completed | boolean |  | false |

- FOREIGN KEY (actor) REFERENCES people(id) ON DELETE SET NULL
- FOREIGN KEY (host, repository_id, number) REFERENCES code_host_items(host, repository_id, number) ON UPDATE CASCADE ON DELETE CASCADE
- FOREIGN KEY (item_id) REFERENCES work_items(id) ON DELETE CASCADE
- PRIMARY KEY (id)
- CREATE INDEX item_code_activity_item ON item_code_activity (item_id, at DESC)
- CREATE INDEX item_code_activity_subject ON item_code_activity (repository_id, number)

## item_code_links

| Column | Type | Null | Default |
|---|---|---|---|
| item_id | uuid |  |  |
| repository_id | bigint |  |  |
| number | bigint |  |  |
| source | text |  |  |
| dismissed | boolean |  | false |
| changed_by | uuid | yes |  |
| host | text |  |  |

- CHECK ((source = ANY (ARRAY['mention'::text, 'manual'::text])))
- FOREIGN KEY (changed_by) REFERENCES people(id) ON DELETE SET NULL
- FOREIGN KEY (host, repository_id, number) REFERENCES code_host_items(host, repository_id, number) ON UPDATE CASCADE ON DELETE CASCADE
- FOREIGN KEY (item_id) REFERENCES work_items(id) ON DELETE CASCADE
- PRIMARY KEY (item_id, host, repository_id, number)
- CREATE INDEX item_code_links_subject ON item_code_links (repository_id, number)

## item_code_refs

| Column | Type | Null | Default |
|---|---|---|---|
| item_id | uuid |  |  |
| host_id | uuid |  |  |
| repository_id | bigint |  |  |
| kind | text |  |  |
| ref | text |  |  |
| title | text |  |  |
| at | timestamp with time zone |  | now() |
| dismissed | boolean |  | false |

- CHECK ((kind = ANY (ARRAY['branch'::text, 'commit'::text])))
- FOREIGN KEY (host_id) REFERENCES code_hosts(id) ON DELETE CASCADE
- FOREIGN KEY (item_id) REFERENCES work_items(id) ON DELETE CASCADE
- PRIMARY KEY (item_id, host_id, repository_id, kind, ref)
- CREATE INDEX item_code_refs_ref ON item_code_refs (host_id, repository_id, kind, ref)

## project_repositories

| Column | Type | Null | Default |
|---|---|---|---|
| project_id | uuid |  |  |
| host | text |  |  |
| repository_id | bigint |  |  |
| name | text |  | ''::text |
| installation_id | bigint | yes |  |
| unreachable_at | timestamp with time zone | yes |  |
| added_by | uuid | yes |  |
| added_at | timestamp with time zone |  | now() |
| host_id | uuid | yes | 
CASE
    WHEN ((installation_id IS NULL) AND (host ~ '^[0-9a-f]{8}-[0-9a-f]{4}-'::text)) THEN (host)::uuid
    ELSE NULL::uuid
END |

- CHECK (((host ~ '^[0-9a-f]{8}-[0-9a-f]{4}-'::text) AND ((installation_id IS NOT NULL) OR (unreachable_at IS NULL))))
- CHECK ((installation_id > 0))
- CHECK ((repository_id > 0))
- FOREIGN KEY (added_by) REFERENCES people(id) ON DELETE SET NULL
- FOREIGN KEY (host_id, repository_id) REFERENCES code_host_repositories(host_id, repository_id) ON DELETE CASCADE
- FOREIGN KEY (project_id) REFERENCES projects(id) ON DELETE CASCADE
- PRIMARY KEY (project_id, host, repository_id)
- CREATE INDEX project_repositories_source_idx ON project_repositories (host, repository_id)
