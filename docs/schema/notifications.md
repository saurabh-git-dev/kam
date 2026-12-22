# Notifications

What tells people about changes: the inbox, deliveries, rules and quiet hours.

Made from the migrations of `internal/core/migrations/*_notifications_*.sql`. Written by
`KAM_UPDATE_SCHEMA_DOCS=1 bash scripts/test-db.sh -run TestMigrations ./test/database`.

```mermaid
erDiagram
    inbox_entries }o--|| notification_deliveries : "person_id, activity_id"
    item_activities }o--|| inbox_entries : "activity_id"
    item_activities }o--|| inbox_entries : "first_activity_id"
    item_activities }o--|| inbox_queue : "activity_id"
    item_activities }o--|| inbox_queue : "first_activity_id"
    item_activities }o--|| notification_queue : "activity_id"
    members }o--|| browser_notification_windows : "person_id"
    members }o--|| notification_deliveries : "person_id"
    members }o--|| notification_places : "person_id"
    members }o--|| notification_preferences : "person_id"
    members }o--|| push_devices : "person_id"
    members }o--|| quiet_hours : "person_id"
    notification_places }o--|| notification_rules : "place_id"
    notification_providers }o--|| notification_deliveries : "provider"
    notification_providers }o--|| notification_places : "provider"
    notification_providers }o--|| notification_preferences : "provider"
    notification_types }o--|| notification_preferences : "kind"
    oauth_grants }o--|| push_devices : "grant_id"
    people }o--|| inbox_entries : "reacted_by"
    people }o--|| inbox_entries : "recipient"
    people }o--|| inbox_queue : "recipient"
    people }o--|| notification_accounts : "person_id"
```

## browser_notification_windows

| Column | Type | Null | Default |
|---|---|---|---|
| person_id | uuid |  |  |
| next_at | timestamp with time zone |  |  |

- FOREIGN KEY (person_id) REFERENCES members(person_id) ON DELETE CASCADE
- PRIMARY KEY (person_id)

## chat_notifications

| Column | Type | Null | Default |
|---|---|---|---|
| person_id | uuid | yes |  |
| activity_id | bigint | yes |  |
| due_at | timestamp with time zone | yes |  |
| attempts | integer | yes |  |

## delivery_settings

| Column | Type | Null | Default |
|---|---|---|---|
| one | boolean |  | true |
| contact | text |  | ''::text |
| public_key | text |  | ''::text |
| sealed_key | bytea |  | '\x'::bytea |

- CHECK (one)
- PRIMARY KEY (one)

## inbox_entries

| Column | Type | Null | Default |
|---|---|---|---|
| activity_id | bigint |  |  |
| recipient | uuid |  |  |
| read_at | timestamp with time zone | yes |  |
| first_activity_id | bigint | yes |  |
| alerted | boolean |  | false |
| shown_at | timestamp with time zone | yes |  |
| reaction | text | yes |  |
| reacted_by | uuid | yes |  |
| reacted_at | timestamp with time zone | yes |  |

- FOREIGN KEY (activity_id) REFERENCES item_activities(id) ON DELETE CASCADE
- FOREIGN KEY (first_activity_id) REFERENCES item_activities(id) ON DELETE SET NULL
- FOREIGN KEY (reacted_by) REFERENCES people(id) ON DELETE CASCADE
- FOREIGN KEY (recipient) REFERENCES people(id)
- PRIMARY KEY (recipient, activity_id)
- CREATE INDEX inbox_entries_activity ON inbox_entries (activity_id)
- CREATE INDEX inbox_entries_first_activity ON inbox_entries (first_activity_id) WHERE (first_activity_id IS NOT NULL)

## inbox_queue

| Column | Type | Null | Default |
|---|---|---|---|
| recipient | uuid |  |  |
| activity_id | bigint |  |  |
| first_activity_id | bigint | yes |  |
| started_at | timestamp with time zone |  | now() |
| ready_at | timestamp with time zone |  |  |

- FOREIGN KEY (activity_id) REFERENCES item_activities(id) ON DELETE CASCADE
- FOREIGN KEY (first_activity_id) REFERENCES item_activities(id) ON DELETE SET NULL
- FOREIGN KEY (recipient) REFERENCES people(id) ON DELETE CASCADE
- PRIMARY KEY (recipient, activity_id)
- CREATE INDEX inbox_queue_ready ON inbox_queue (ready_at)

## notification_accounts

| Column | Type | Null | Default |
|---|---|---|---|
| person_id | uuid |  |  |
| provider | text |  |  |

- FOREIGN KEY (person_id) REFERENCES people(id) ON DELETE CASCADE
- PRIMARY KEY (person_id, provider)

## notification_deliveries

| Column | Type | Null | Default |
|---|---|---|---|
| person_id | uuid |  |  |
| activity_id | bigint |  |  |
| due_at | timestamp with time zone |  | (now() + '00:00:20'::interval) |
| attempts | integer |  | 0 |
| provider | text |  |  |
| batch_started | timestamp with time zone |  | now() |
| minutes | integer | yes | 0 |
| schedule | text |  | 'every_minute'::text |
| day | smallint | yes |  |
| at | time without time zone | yes |  |

- FOREIGN KEY (person_id, activity_id) REFERENCES inbox_entries(recipient, activity_id) ON DELETE CASCADE
- FOREIGN KEY (person_id) REFERENCES members(person_id) ON DELETE CASCADE
- FOREIGN KEY (provider) REFERENCES notification_providers(provider)
- PRIMARY KEY (person_id, provider, activity_id)
- CREATE INDEX chat_notifications_due ON notification_deliveries (due_at)
- CREATE INDEX notification_deliveries_entry ON notification_deliveries (person_id, activity_id)
- CREATE INDEX notification_due ON notification_deliveries (provider, due_at)

## notification_places

| Column | Type | Null | Default |
|---|---|---|---|
| id | bigint |  | identity |
| person_id | uuid | yes |  |
| provider | text |  |  |

- FOREIGN KEY (person_id) REFERENCES members(person_id) ON DELETE CASCADE
- FOREIGN KEY (provider) REFERENCES notification_providers(provider)
- PRIMARY KEY (id)
- UNIQUE NULLS NOT DISTINCT (person_id, provider)

## notification_preferences

| Column | Type | Null | Default |
|---|---|---|---|
| person_id | uuid |  |  |
| provider | text |  |  |
| kind | text |  |  |
| enabled | boolean |  |  |

- FOREIGN KEY (kind) REFERENCES notification_types(kind)
- FOREIGN KEY (person_id) REFERENCES members(person_id) ON DELETE CASCADE
- FOREIGN KEY (provider) REFERENCES notification_providers(provider)
- PRIMARY KEY (person_id, provider, kind)

## notification_providers

| Column | Type | Null | Default |
|---|---|---|---|
| provider | text |  |  |
| enabled | boolean |  | true |
| hidden | boolean |  | false |
| keeps | boolean |  | false |
| needs_account | boolean |  | false |
| least_minutes | integer |  | 0 |
| gather_seconds | integer |  | 0 |
| bundle | text |  | ''::text |
| digests | text[] |  | '{}'::text[] |

- PRIMARY KEY (provider)

## notification_queue

| Column | Type | Null | Default |
|---|---|---|---|
| id | bigint |  | identity |
| activity_id | bigint |  |  |
| recipients | uuid[] | yes |  |
| queued_at | timestamp with time zone |  | now() |

- FOREIGN KEY (activity_id) REFERENCES item_activities(id) ON DELETE CASCADE
- PRIMARY KEY (id)
- CREATE INDEX notification_queue_activity ON notification_queue (activity_id)

## notification_rules

| Column | Type | Null | Default |
|---|---|---|---|
| place_id | bigint |  |  |
| position | integer |  |  |
| minutes | integer | yes |  |
| events | text[] |  | '{}'::text[] |
| priorities | text[] |  | '{}'::text[] |
| relations | text[] |  | '{}'::text[] |
| projects | uuid[] |  | '{}'::uuid[] |
| scope | text |  | 'all'::text |
| enabled | boolean |  | true |
| schedule | text |  | 'every_minute'::text |
| day | smallint | yes |  |
| at | time without time zone | yes |  |

- CHECK ((events <> '{}'::text[]))
- FOREIGN KEY (place_id) REFERENCES notification_places(id) ON DELETE CASCADE
- PRIMARY KEY (place_id, "position")

## notification_types

| Column | Type | Null | Default |
|---|---|---|---|
| kind | text |  |  |
| slack_default | boolean |  | false |
| inbox_default | boolean |  | false |

- PRIMARY KEY (kind)

## push_devices

| Column | Type | Null | Default |
|---|---|---|---|
| person_id | uuid |  |  |
| endpoint_hash | bytea |  |  |
| subscription | bytea |  |  |
| grant_id | uuid |  |  |

- FOREIGN KEY (grant_id) REFERENCES oauth_grants(id) ON DELETE CASCADE
- FOREIGN KEY (person_id) REFERENCES members(person_id) ON DELETE CASCADE
- PRIMARY KEY (grant_id)
- UNIQUE (endpoint_hash)
- CREATE INDEX push_recipient ON push_devices (person_id)

## quiet_hours

| Column | Type | Null | Default |
|---|---|---|---|
| person_id | uuid |  |  |
| enabled | boolean |  | false |
| days | integer[] |  | '{0,1,2,3,4,5,6}'::integer[] |
| start_time | time without time zone |  | '22:00:00'::time without time zone |
| end_time | time without time zone |  | '08:00:00'::time without time zone |
| urgent_through | boolean |  | true |
| snoozed_until | timestamp with time zone | yes |  |

- CHECK ((days <@ '{0,1,2,3,4,5,6}'::integer[]))
- FOREIGN KEY (person_id) REFERENCES members(person_id) ON DELETE CASCADE
- PRIMARY KEY (person_id)
