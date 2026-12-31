# Notifications

What tells people about changes: the inbox, deliveries, rules and quiet hours.

Made from the migrations of `internal/core/migrations/*_notifications_*.sql`. Written by
`KAM_UPDATE_SCHEMA_DOCS=1 bash scripts/test-db.sh -run TestMigrations ./test/database`.

```mermaid
erDiagram
    inbox_entries }o--|| notification_deliveries : "person_id, activity_id"
    item_activities }o--|| inbox_entries : "item_activity_id"
    item_activities }o--|| item_change_queue : "activity_id"
    item_activities }o--|| notification_queue : "item_activity_id"
    notification_channel_settings }o--|| notification_rules : "place_id"
    notification_channels }o--|| notification_channel_settings : "provider"
    notification_channels }o--|| notification_deliveries : "provider"
    oauth_grants }o--|| push_devices : "grant_id"
    people }o--|| inbox_entries : "recipient_id"
    people }o--|| notification_accounts : "person_id"
    people }o--|| notification_queue : "recipient_id"
    person_roles }o--|| browser_notification_windows : "person_id"
    person_roles }o--|| notification_channel_settings : "person_id"
    person_roles }o--|| notification_deliveries : "person_id"
    person_roles }o--|| push_devices : "person_id"
    person_roles }o--|| quiet_hours : "person_id"
    reminder_runs }o--|| inbox_entries : "reminder_run_id"
```

## browser_notification_windows

| Column | Type | Null | Default |
|---|---|---|---|
| person_id | uuid |  |  |
| next_at | timestamp with time zone |  |  |

- FOREIGN KEY (person_id) REFERENCES person_roles(person_id) ON DELETE CASCADE
- PRIMARY KEY (person_id)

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
| item_activity_id | bigint | yes |  |
| recipient_id | uuid |  |  |
| read_at | timestamp with time zone | yes |  |
| alerted | boolean |  | false |
| at | timestamp with time zone | yes |  |
| id | bigint |  | identity |
| kind | text |  | 'item'::text |
| reminder_run_id | bigint | yes |  |

- CHECK ((((kind = 'item'::text) = (item_activity_id IS NOT NULL)) AND ((kind = 'reminder'::text) = (reminder_run_id IS NOT NULL))))
- CHECK ((num_nonnulls(item_activity_id, reminder_run_id) = 1))
- FOREIGN KEY (item_activity_id) REFERENCES item_activities(id) ON DELETE CASCADE
- FOREIGN KEY (recipient_id) REFERENCES people(id)
- FOREIGN KEY (reminder_run_id) REFERENCES reminder_runs(id) ON DELETE CASCADE
- PRIMARY KEY (id)
- UNIQUE (recipient_id, item_activity_id)
- CREATE INDEX inbox_entries_feed ON inbox_entries (recipient_id, at DESC, id DESC) WHERE (at IS NOT NULL)
- CREATE INDEX inbox_entries_item_activity ON inbox_entries (item_activity_id)
- CREATE INDEX inbox_entries_unread ON inbox_entries (recipient_id, at DESC, id DESC) WHERE ((at IS NOT NULL) AND (read_at IS NULL))
- CREATE UNIQUE INDEX inbox_entries_reminder_run ON inbox_entries (reminder_run_id) WHERE (reminder_run_id IS NOT NULL)

## item_change_queue

| Column | Type | Null | Default |
|---|---|---|---|
| id | bigint |  | identity |
| activity_id | bigint |  |  |
| recipients | uuid[] | yes |  |

- FOREIGN KEY (activity_id) REFERENCES item_activities(id) ON DELETE CASCADE
- PRIMARY KEY (id)
- CREATE INDEX item_change_queue_activity ON item_change_queue (activity_id)

## notification_accounts

| Column | Type | Null | Default |
|---|---|---|---|
| person_id | uuid |  |  |
| provider | text |  |  |

- FOREIGN KEY (person_id) REFERENCES people(id) ON DELETE CASCADE
- PRIMARY KEY (person_id, provider)

## notification_channel_settings

| Column | Type | Null | Default |
|---|---|---|---|
| id | bigint |  | identity |
| person_id | uuid | yes |  |
| provider | text |  |  |
| reminders | boolean |  | false |

- FOREIGN KEY (person_id) REFERENCES person_roles(person_id) ON DELETE CASCADE
- FOREIGN KEY (provider) REFERENCES notification_channels(provider)
- PRIMARY KEY (id)
- UNIQUE NULLS NOT DISTINCT (person_id, provider)

## notification_channels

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
| ready | boolean |  | true |

- PRIMARY KEY (provider)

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

- FOREIGN KEY (person_id, activity_id) REFERENCES inbox_entries(recipient_id, item_activity_id) ON DELETE CASCADE
- FOREIGN KEY (person_id) REFERENCES person_roles(person_id) ON DELETE CASCADE
- FOREIGN KEY (provider) REFERENCES notification_channels(provider)
- PRIMARY KEY (person_id, provider, activity_id)
- CREATE INDEX notification_deliveries_due ON notification_deliveries (due_at)
- CREATE INDEX notification_deliveries_entry ON notification_deliveries (person_id, activity_id)
- CREATE INDEX notification_due ON notification_deliveries (provider, due_at)

## notification_queue

| Column | Type | Null | Default |
|---|---|---|---|
| recipient_id | uuid |  |  |
| item_activity_id | bigint |  |  |
| started_at | timestamp with time zone |  | now() |
| ready_at | timestamp with time zone |  |  |

- FOREIGN KEY (item_activity_id) REFERENCES item_activities(id) ON DELETE CASCADE
- FOREIGN KEY (recipient_id) REFERENCES people(id) ON DELETE CASCADE
- PRIMARY KEY (recipient_id, item_activity_id)
- CREATE INDEX notification_queue_ready ON notification_queue (ready_at)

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
- FOREIGN KEY (place_id) REFERENCES notification_channel_settings(id) ON DELETE CASCADE
- PRIMARY KEY (place_id, "position")

## push_devices

| Column | Type | Null | Default |
|---|---|---|---|
| person_id | uuid |  |  |
| endpoint_hash | bytea |  |  |
| subscription | bytea |  |  |
| grant_id | uuid |  |  |

- FOREIGN KEY (grant_id) REFERENCES oauth_grants(id) ON DELETE CASCADE
- FOREIGN KEY (person_id) REFERENCES person_roles(person_id) ON DELETE CASCADE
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
- FOREIGN KEY (person_id) REFERENCES person_roles(person_id) ON DELETE CASCADE
- PRIMARY KEY (person_id)
