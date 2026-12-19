# Projects

Projects, their states, labels, fields, cycles and modules, and who saw which changes.

Made from the migrations of `internal/core/migrations/*_projects_*.sql`. Written by
`KAM_UPDATE_SCHEMA_DOCS=1 bash scripts/test-db.sh -run TestMigrations ./internal/integration`.

```mermaid
erDiagram
    item_activity }o--|| seen_changes : "activity_id"
    members }o--|| live_change_settings : "person_id"
    people }o--|| project_members : "person_id"
    people }o--|| seen_changes : "person_id"
    project_fields }o--|| project_field_options : "field_id"
    projects }o--|| cycles : "project_id"
    projects }o--|| labels : "project_id"
    projects }o--|| modules : "project_id"
    projects }o--|| project_counters : "project_id"
    projects }o--|| project_fields : "project_id"
    projects }o--|| project_members : "project_id"
    projects }o--|| project_states : "project_id"
    projects }o--|| retired_triage_states : "project_id"
    projects }o--|| retired_workflow_states : "project_id"
    roles }o--|| project_members : "role_kind, role"
```

## cycles

| Column | Type | Null | Default |
|---|---|---|---|
| id | uuid |  | gen_random_uuid() |
| project_id | uuid |  |  |
| name | text |  |  |
| starts_on | date |  |  |
| ends_on | date |  |  |

- CHECK ((ends_on >= starts_on))
- FOREIGN KEY (project_id) REFERENCES projects(id) ON DELETE CASCADE
- PRIMARY KEY (id)
- UNIQUE (project_id, id)
- UNIQUE (project_id, name)

## labels

| Column | Type | Null | Default |
|---|---|---|---|
| id | uuid |  | gen_random_uuid() |
| project_id | uuid |  |  |
| name | text |  |  |
| color | text |  |  |
| position | integer |  | 0 |
| default_key | text | yes |  |
| icon | text |  | 'tag'::text |

- FOREIGN KEY (project_id) REFERENCES projects(id) ON DELETE CASCADE
- PRIMARY KEY (id)
- UNIQUE (project_id, default_key)
- UNIQUE (project_id, id)
- UNIQUE (project_id, name)

## live_change_settings

| Column | Type | Null | Default |
|---|---|---|---|
| person_id | uuid |  |  |
| show_on_board | boolean |  | true |
| sound | boolean |  | false |
| sound_minutes | integer |  | 5 |

- CHECK ((sound_minutes = ANY (ARRAY[1, 5, 15])))
- FOREIGN KEY (person_id) REFERENCES members(person_id) ON DELETE CASCADE
- PRIMARY KEY (person_id)

## modules

| Column | Type | Null | Default |
|---|---|---|---|
| id | uuid |  | gen_random_uuid() |
| project_id | uuid |  |  |
| name | text |  |  |

- FOREIGN KEY (project_id) REFERENCES projects(id) ON DELETE CASCADE
- PRIMARY KEY (id)
- UNIQUE (project_id, id)
- UNIQUE (project_id, name)

## project_counters

| Column | Type | Null | Default |
|---|---|---|---|
| project_id | uuid |  |  |
| last_number | bigint |  |  |

- FOREIGN KEY (project_id) REFERENCES projects(id) ON DELETE CASCADE
- PRIMARY KEY (project_id)

## project_field_options

| Column | Type | Null | Default |
|---|---|---|---|
| id | uuid |  | gen_random_uuid() |
| field_id | uuid |  |  |
| name | text |  |  |
| position | integer |  | 0 |
| archived | boolean |  | false |

- CHECK (((char_length(name) >= 1) AND (char_length(name) <= 60)))
- FOREIGN KEY (field_id) REFERENCES project_fields(id) ON DELETE CASCADE
- PRIMARY KEY (id)
- CREATE UNIQUE INDEX project_field_options_name ON project_field_options (field_id, lower(name))

## project_fields

| Column | Type | Null | Default |
|---|---|---|---|
| id | uuid |  | gen_random_uuid() |
| project_id | uuid |  |  |
| name | text |  |  |
| kind | text |  |  |
| hint | text |  | ''::text |
| position | integer |  | 0 |
| archived_at | timestamp with time zone | yes |  |
| created_at | timestamp with time zone |  | now() |

- CHECK ((char_length(hint) <= 200))
- CHECK (((char_length(name) >= 1) AND (char_length(name) <= 40)))
- CHECK ((kind = ANY (ARRAY['text'::text, 'number'::text, 'date'::text, 'choice'::text, 'choices'::text, 'person'::text, 'checkbox'::text, 'link'::text])))
- FOREIGN KEY (project_id) REFERENCES projects(id) ON DELETE CASCADE
- PRIMARY KEY (id)
- UNIQUE (project_id, id)
- CREATE UNIQUE INDEX project_fields_name ON project_fields (project_id, lower(name))

## project_members

| Column | Type | Null | Default |
|---|---|---|---|
| project_id | uuid |  |  |
| person_id | uuid |  |  |
| role | text |  |  |
| role_kind | text |  | 'project'::text |

- FOREIGN KEY (person_id) REFERENCES people(id)
- FOREIGN KEY (project_id) REFERENCES projects(id) ON DELETE CASCADE
- FOREIGN KEY (role_kind, role) REFERENCES roles(kind, id)
- PRIMARY KEY (project_id, person_id)

## project_states

| Column | Type | Null | Default |
|---|---|---|---|
| id | uuid |  | gen_random_uuid() |
| project_id | uuid |  |  |
| name | text |  |  |
| state_group | text |  |  |
| position | integer |  |  |
| aliases | text[] |  |  |
| icon | text |  | 'circle'::text |
| color | text |  | '#64748b'::text |

- CHECK ((state_group = ANY (ARRAY['backlog'::text, 'unstarted'::text, 'started'::text, 'completed'::text, 'cancelled'::text])))
- FOREIGN KEY (project_id) REFERENCES projects(id) ON DELETE CASCADE
- PRIMARY KEY (id)
- UNIQUE (project_id, id)
- UNIQUE (project_id, name)

## projects

| Column | Type | Null | Default |
|---|---|---|---|
| id | uuid |  | gen_random_uuid() |
| key | text |  |  |
| name | text |  |  |
| blocked_rule | text |  | 'warn'::text |
| archived_at | timestamp with time zone | yes |  |
| description | text |  | ''::text |

- CHECK ((blocked_rule = ANY (ARRAY['inform'::text, 'warn'::text, 'strict'::text])))
- PRIMARY KEY (id)
- UNIQUE (key)

## retired_triage_states

| Column | Type | Null | Default |
|---|---|---|---|
| id | uuid |  |  |
| project_id | uuid | yes |  |
| name | text |  |  |
| position | integer |  |  |
| aliases | text[] | yes |  |

- FOREIGN KEY (project_id) REFERENCES projects(id) ON DELETE CASCADE
- PRIMARY KEY (id)

## retired_workflow_states

| Column | Type | Null | Default |
|---|---|---|---|
| id | uuid |  |  |
| project_id | uuid | yes |  |
| name | text | yes |  |
| state_group | text | yes |  |
| position | integer | yes |  |
| aliases | text[] | yes |  |
| is_duplicate | boolean | yes |  |
| icon | text | yes |  |
| color | text | yes |  |

- FOREIGN KEY (project_id) REFERENCES projects(id) ON DELETE CASCADE
- PRIMARY KEY (id)

## seen_changes

| Column | Type | Null | Default |
|---|---|---|---|
| person_id | uuid |  |  |
| activity_id | bigint |  |  |
| place | text |  |  |
| at | timestamp with time zone |  | now() |

- CHECK ((place = ANY (ARRAY['item'::text, 'read'::text])))
- FOREIGN KEY (activity_id) REFERENCES item_activity(id) ON DELETE CASCADE
- FOREIGN KEY (person_id) REFERENCES people(id) ON DELETE CASCADE
- PRIMARY KEY (person_id, activity_id)
- CREATE INDEX seen_changes_at ON seen_changes (at)

## unread_changes_start

| Column | Type | Null | Default |
|---|---|---|---|
| at | timestamp with time zone |  | now() |

## workflow_label_defaults

| Column | Type | Null | Default |
|---|---|---|---|
| default_key | text |  |  |
| name | text |  |  |
| color | text |  |  |
| icon | text |  |  |
| position | integer |  |  |

- PRIMARY KEY (default_key)
