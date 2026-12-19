-- description: The tables of the inbox, notification rules and deliveries
-- migrate: up
-- What tells people about changes: the inbox, deliveries, rules and quiet hours.

CREATE TABLE browser_notification_windows (
    person_id uuid PRIMARY KEY REFERENCES members(person_id) ON DELETE CASCADE,
    next_at timestamp with time zone NOT NULL
);

CREATE TABLE delivery_settings (
    one boolean DEFAULT true PRIMARY KEY,
    push_enabled boolean DEFAULT false NOT NULL,
    contact text DEFAULT '' NOT NULL,
    public_key text DEFAULT '' NOT NULL,
    sealed_key bytea DEFAULT '\x'::bytea NOT NULL,
    CHECK (one)
);

CREATE TABLE inbox_entries (
    activity_id bigint NOT NULL REFERENCES item_activity(id) ON DELETE CASCADE,
    recipient uuid NOT NULL REFERENCES people(id),
    read_at timestamp with time zone,
    first_activity_id bigint REFERENCES item_activity(id) ON DELETE SET NULL,
    alerted boolean DEFAULT false NOT NULL,
    shown_at timestamp with time zone,
    PRIMARY KEY (recipient, activity_id)
);
CREATE INDEX inbox_entries_activity ON inbox_entries (activity_id);
CREATE INDEX inbox_entries_first_activity ON inbox_entries (first_activity_id) WHERE (first_activity_id IS NOT NULL);

CREATE TABLE inbox_queue (
    recipient uuid NOT NULL REFERENCES people(id) ON DELETE CASCADE,
    activity_id bigint NOT NULL REFERENCES item_activity(id) ON DELETE CASCADE,
    first_activity_id bigint REFERENCES item_activity(id) ON DELETE SET NULL,
    started_at timestamp with time zone DEFAULT now() NOT NULL,
    ready_at timestamp with time zone NOT NULL,
    PRIMARY KEY (recipient, activity_id)
);
CREATE INDEX inbox_queue_ready ON inbox_queue (ready_at);

CREATE TABLE notification_providers (
    provider text PRIMARY KEY
);

CREATE TABLE notification_deliveries (
    person_id uuid NOT NULL REFERENCES members(person_id) ON DELETE CASCADE,
    activity_id bigint NOT NULL,
    due_at timestamp with time zone DEFAULT (now() + '00:00:20'::interval) NOT NULL,
    attempts integer DEFAULT 0 NOT NULL,
    provider text DEFAULT 'slack' NOT NULL REFERENCES notification_providers(provider),
    batch_started timestamp with time zone DEFAULT now() NOT NULL,
    every_minutes integer DEFAULT 0 NOT NULL,
    PRIMARY KEY (person_id, provider, activity_id),
    CONSTRAINT chat_notifications_person_id_activity_id_fkey FOREIGN KEY (person_id, activity_id) REFERENCES inbox_entries(recipient, activity_id) ON DELETE CASCADE
);
CREATE INDEX notification_deliveries_entry ON notification_deliveries (person_id, activity_id);
CREATE INDEX notification_due ON notification_deliveries (provider, due_at);
CREATE INDEX chat_notifications_due ON notification_deliveries (due_at);

CREATE TABLE notification_types (
    kind text PRIMARY KEY,
    slack_default boolean DEFAULT false NOT NULL,
    inbox_default boolean DEFAULT false NOT NULL
);

CREATE TABLE notification_preferences (
    person_id uuid NOT NULL REFERENCES members(person_id) ON DELETE CASCADE,
    provider text NOT NULL REFERENCES notification_providers(provider),
    kind text NOT NULL REFERENCES notification_types(kind),
    enabled boolean NOT NULL,
    PRIMARY KEY (person_id, provider, kind)
);

CREATE TABLE push_devices (
    person_id uuid NOT NULL REFERENCES members(person_id) ON DELETE CASCADE,
    endpoint_hash bytea NOT NULL UNIQUE,
    subscription bytea NOT NULL,
    grant_id uuid PRIMARY KEY REFERENCES oauth_grants(id) ON DELETE CASCADE
);
CREATE INDEX push_recipient ON push_devices (person_id);

CREATE TABLE notification_places (
    id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    person_id uuid REFERENCES members(person_id) ON DELETE CASCADE,
    provider text NOT NULL REFERENCES notification_providers(provider),
    CONSTRAINT notification_places_person_id_provider_key UNIQUE NULLS NOT DISTINCT (person_id, provider)
);

CREATE TABLE notification_rules (
    place_id bigint NOT NULL REFERENCES notification_places(id) ON DELETE CASCADE,
    "position" integer NOT NULL,
    every_minutes integer NOT NULL,
    events text[] DEFAULT '{}'::text[] NOT NULL,
    priorities text[] DEFAULT '{}'::text[] NOT NULL,
    relations text[] DEFAULT '{}'::text[] NOT NULL,
    projects uuid[] DEFAULT '{}'::uuid[] NOT NULL,
    CONSTRAINT notification_rules_events CHECK (events <> '{}'::text[]),
    CHECK (every_minutes IN (0, 15, 30, 60, 180, 1440)),
    PRIMARY KEY (place_id, "position")
);

CREATE TABLE quiet_hours (
    person_id uuid PRIMARY KEY REFERENCES members(person_id) ON DELETE CASCADE,
    enabled boolean DEFAULT false NOT NULL,
    days integer[] DEFAULT '{0,1,2,3,4,5,6}'::integer[] NOT NULL,
    start_time time without time zone DEFAULT '22:00:00'::time without time zone NOT NULL,
    end_time time without time zone DEFAULT '08:00:00'::time without time zone NOT NULL,
    urgent_through boolean DEFAULT true NOT NULL,
    snoozed_until timestamp with time zone,
    CHECK (days <@ '{0,1,2,3,4,5,6}'::integer[])
);

CREATE VIEW chat_notifications AS
 SELECT person_id,
    activity_id,
    due_at,
    attempts
   FROM notification_deliveries
  WHERE (provider = 'slack'::text)
  WITH LOCAL CHECK OPTION;

INSERT INTO notification_providers (provider) VALUES
    ('slack'),
    ('web'),
    ('email'),
    ('inbox');
INSERT INTO notification_types (kind, slack_default, inbox_default) VALUES
    ('priority', false, false),
    ('start date', false, false),
    ('label', false, false),
    ('title', false, false),
    ('description', false, false),
    ('cycle', false, false),
    ('module', false, false),
    ('archive', false, false),
    ('snooze', false, false),
    ('assignment', true, true),
    ('comment', true, true),
    ('state', true, true),
    ('assignee', false, true),
    ('due date', false, true),
    ('other', false, true),
    ('mention', true, true),
    ('unblocked', true, true),
    ('reminder', true, true);
INSERT INTO notification_places (provider) VALUES
    ('inbox'),
    ('slack'),
    ('email'),
    ('web');
INSERT INTO notification_rules (place_id, position, every_minutes, events, priorities, relations) VALUES
    (1, 0, 0, '{"mention watched","mention unwatched",assignment,reminder,unblocked,state,comment,assignee,"due date",other}', '{}', '{}'),
    (2, 0, 0, '{"mention watched","mention unwatched",assignment,reminder,unblocked,state,comment}', '{}', '{}'),
    (3, 0, 60, '{"mention watched","mention unwatched",assignment,reminder,unblocked,state,comment,assignee,"due date",archive,other,priority}', '{}', '{}'),
    (4, 0, 0, '{"mention watched","mention unwatched",reminder}', '{}', '{}'),
    (4, 1, 0, '{"mention watched","mention unwatched",assignment,reminder,unblocked,state,comment,assignee,"due date",archive,other}', '{}', '{watching}'),
    (4, 2, 0, '{"mention watched","mention unwatched",assignment,reminder,unblocked,state,comment,assignee,"due date",archive,other,priority}', '{urgent}', '{}');

-- Who can be reached through a chat service: the integration of that service keeps these rows, so core never reads
-- its tables to know whether to deliver there.
CREATE TABLE notification_accounts (
    person_id uuid NOT NULL REFERENCES people(id) ON DELETE CASCADE,
    provider text NOT NULL,
    PRIMARY KEY (person_id, provider)
);

-- migrate: down
DROP TABLE IF EXISTS notification_accounts CASCADE;
DROP VIEW IF EXISTS chat_notifications CASCADE;
DROP TABLE IF EXISTS quiet_hours CASCADE;
DROP TABLE IF EXISTS notification_rules CASCADE;
DROP TABLE IF EXISTS notification_places CASCADE;
DROP TABLE IF EXISTS push_devices CASCADE;
DROP TABLE IF EXISTS notification_preferences CASCADE;
DROP TABLE IF EXISTS notification_types CASCADE;
DROP TABLE IF EXISTS notification_deliveries CASCADE;
DROP TABLE IF EXISTS notification_providers CASCADE;
DROP TABLE IF EXISTS inbox_queue CASCADE;
DROP TABLE IF EXISTS inbox_entries CASCADE;
DROP TABLE IF EXISTS delivery_settings CASCADE;
DROP TABLE IF EXISTS browser_notification_windows CASCADE;
