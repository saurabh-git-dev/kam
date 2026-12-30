# Reminders

Reminders: a person's own notes and Pilot prompts on a schedule, and each time one ran.

Made from the migrations of `internal/core/migrations/*_reminders_*.sql`. Written by
`KAM_UPDATE_SCHEMA_DOCS=1 bash scripts/test-db.sh -run TestMigrations ./test/database`.

```mermaid
erDiagram
    person_roles }o--|| reminder_runs : "person_id"
    person_roles }o--|| reminders : "person_id"
    pilot_messages }o--|| reminder_runs : "message_id"
    pilot_requests }o--|| reminder_runs : "request_id"
    pilot_sessions }o--|| reminders : "session_id"
    reminders }o--|| reminder_runs : "reminder_id"
    work_items }o--|| reminders : "item_id"
```

## reminder_runs

| Column | Type | Null | Default |
|---|---|---|---|
| id | bigint |  | identity |
| reminder_id | uuid |  |  |
| person_id | uuid |  |  |
| due_at | timestamp with time zone |  |  |
| status | text |  | 'running'::text |
| reason | text |  | ''::text |
| body | text |  | ''::text |
| message_id | bigint | yes |  |
| request_id | bigint | yes |  |
| read_at | timestamp with time zone | yes |  |
| deliver_at | timestamp with time zone | yes |  |
| pending | text[] |  | '{}'::text[] |
| attempts | integer |  | 0 |
| created_at | timestamp with time zone |  | now() |
| retry_at | timestamp with time zone | yes |  |

- FOREIGN KEY (message_id) REFERENCES pilot_messages(id) ON DELETE SET NULL
- FOREIGN KEY (person_id) REFERENCES person_roles(person_id) ON DELETE CASCADE
- FOREIGN KEY (reminder_id) REFERENCES reminders(id) ON DELETE CASCADE
- FOREIGN KEY (request_id) REFERENCES pilot_requests(id) ON DELETE SET NULL
- PRIMARY KEY (id)
- UNIQUE (reminder_id, due_at)
- CREATE INDEX reminder_runs_inbox ON reminder_runs (person_id, created_at DESC)
- CREATE INDEX reminder_runs_pending ON reminder_runs (retry_at) WHERE (pending <> '{}'::text[])

## reminders

| Column | Type | Null | Default |
|---|---|---|---|
| id | uuid |  | gen_random_uuid() |
| person_id | uuid |  |  |
| kind | text |  |  |
| title | text |  |  |
| body | text |  | ''::text |
| projects | uuid[] |  | '{}'::uuid[] |
| schedule | jsonb |  |  |
| time_zone | text |  | ''::text |
| ends_on | date | yes |  |
| channels | text[] |  | '{}'::text[] |
| paused | boolean |  | false |
| failures | integer |  | 0 |
| next_at | timestamp with time zone | yes |  |
| session_id | uuid | yes |  |
| created_via | text |  | ''::text |
| created_at | timestamp with time zone |  | now() |
| updated_at | timestamp with time zone |  | now() |
| deleted_at | timestamp with time zone | yes |  |
| places | jsonb |  | '{}'::jsonb |
| item_id | uuid | yes |  |

- CHECK ((jsonb_typeof(places) = 'object'::text))
- CHECK (((jsonb_typeof(schedule) = 'object'::text) AND ((schedule ->> 'kind'::text) = ANY (ARRAY['once'::text, 'day'::text, 'week'::text, 'month'::text]))))
- CHECK ((length(body) <= 8000))
- CHECK ((length(title) <= 120))
- FOREIGN KEY (item_id) REFERENCES work_items(id) ON DELETE SET NULL
- FOREIGN KEY (person_id) REFERENCES person_roles(person_id) ON DELETE CASCADE
- FOREIGN KEY (session_id) REFERENCES pilot_sessions(id) ON DELETE SET NULL
- PRIMARY KEY (id)
- CREATE INDEX reminders_due ON reminders (next_at) WHERE (next_at IS NOT NULL)
- CREATE INDEX reminders_item ON reminders (item_id) WHERE (item_id IS NOT NULL)
- CREATE INDEX reminders_owner ON reminders (person_id, created_at)
