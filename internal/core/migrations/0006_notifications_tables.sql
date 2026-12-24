-- description: The tables of the inbox, notification rules and deliveries
-- migrate: up
-- What tells people about changes: the inbox, deliveries, rules and quiet hours.

CREATE TABLE browser_notification_windows (
    person_id uuid NOT NULL,
    next_at timestamp with time zone NOT NULL,
    CONSTRAINT browser_notification_windows_pkey PRIMARY KEY (person_id),
    CONSTRAINT browser_notification_windows_person_id_fkey FOREIGN KEY (person_id) REFERENCES members(person_id) ON DELETE CASCADE
);

CREATE TABLE delivery_settings (
    one boolean DEFAULT true NOT NULL,
    contact text DEFAULT ''::text NOT NULL,
    public_key text DEFAULT ''::text NOT NULL,
    sealed_key bytea DEFAULT '\x'::bytea NOT NULL,
    CONSTRAINT delivery_settings_one_check CHECK (one),
    CONSTRAINT delivery_settings_pkey PRIMARY KEY (one)
);

CREATE TABLE inbox_entries (
    activity_id bigint NOT NULL,
    recipient uuid NOT NULL,
    read_at timestamp with time zone,
    first_activity_id bigint,
    alerted boolean DEFAULT false NOT NULL,
    shown_at timestamp with time zone,
    reaction text,
    reacted_by uuid,
    reacted_at timestamp with time zone,
    CONSTRAINT inbox_entries_pkey PRIMARY KEY (recipient, activity_id),
    CONSTRAINT inbox_entries_activity_id_fkey FOREIGN KEY (activity_id) REFERENCES item_activities(id) ON DELETE CASCADE,
    CONSTRAINT inbox_entries_first_activity_id_fkey FOREIGN KEY (first_activity_id) REFERENCES item_activities(id) ON DELETE SET NULL,
    CONSTRAINT inbox_entries_reacted_by_fkey FOREIGN KEY (reacted_by) REFERENCES people(id) ON DELETE CASCADE,
    CONSTRAINT inbox_entries_recipient_fkey FOREIGN KEY (recipient) REFERENCES people(id)
);
CREATE INDEX inbox_entries_activity ON inbox_entries (activity_id);
CREATE INDEX inbox_entries_first_activity ON inbox_entries (first_activity_id) WHERE (first_activity_id IS NOT NULL);

CREATE TABLE inbox_queue (
    recipient uuid NOT NULL,
    activity_id bigint NOT NULL,
    first_activity_id bigint,
    started_at timestamp with time zone DEFAULT now() NOT NULL,
    ready_at timestamp with time zone NOT NULL,
    CONSTRAINT inbox_queue_pkey PRIMARY KEY (recipient, activity_id),
    CONSTRAINT inbox_queue_activity_id_fkey FOREIGN KEY (activity_id) REFERENCES item_activities(id) ON DELETE CASCADE,
    CONSTRAINT inbox_queue_first_activity_id_fkey FOREIGN KEY (first_activity_id) REFERENCES item_activities(id) ON DELETE SET NULL,
    CONSTRAINT inbox_queue_recipient_fkey FOREIGN KEY (recipient) REFERENCES people(id) ON DELETE CASCADE
);
CREATE INDEX inbox_queue_ready ON inbox_queue (ready_at);

CREATE TABLE notification_accounts (
    person_id uuid NOT NULL,
    provider text NOT NULL,
    CONSTRAINT notification_accounts_pkey PRIMARY KEY (person_id, provider),
    CONSTRAINT notification_accounts_person_id_fkey FOREIGN KEY (person_id) REFERENCES people(id) ON DELETE CASCADE
);

-- What a channel declares in code, copied here at start-up for the functions to read, and Root's switch.
CREATE TABLE notification_providers (
    provider text NOT NULL,
    enabled boolean DEFAULT true NOT NULL,
    hidden boolean DEFAULT false NOT NULL,
    keeps boolean DEFAULT false NOT NULL,
    needs_account boolean DEFAULT false NOT NULL,
    least_minutes integer DEFAULT 0 NOT NULL,
    gather_seconds integer DEFAULT 0 NOT NULL,
    bundle text DEFAULT ''::text NOT NULL,
    digests text[] DEFAULT '{}'::text[] NOT NULL,
    CONSTRAINT notification_providers_pkey PRIMARY KEY (provider)
);
INSERT INTO notification_providers (provider, gather_seconds, bundle) VALUES ('web', 10, 'all');
INSERT INTO notification_providers (provider, least_minutes, bundle, digests) VALUES ('email', 15, 'all', '{every_day,every_week,every_month}');
INSERT INTO notification_providers (provider, keeps) VALUES ('inbox', true);

CREATE TABLE notification_places (
    id bigint GENERATED ALWAYS AS IDENTITY,
    person_id uuid,
    provider text NOT NULL,
    CONSTRAINT notification_places_person_id_provider_key UNIQUE NULLS NOT DISTINCT (person_id, provider),
    CONSTRAINT notification_places_pkey PRIMARY KEY (id),
    CONSTRAINT notification_places_person_id_fkey FOREIGN KEY (person_id) REFERENCES members(person_id) ON DELETE CASCADE,
    CONSTRAINT notification_places_provider_fkey FOREIGN KEY (provider) REFERENCES notification_providers(provider)
);
-- Place 2 was Slack's, which Slack's own migration makes now.
INSERT INTO notification_places (id, person_id, provider) OVERRIDING SYSTEM VALUE VALUES (1, NULL, 'inbox');
INSERT INTO notification_places (id, person_id, provider) OVERRIDING SYSTEM VALUE VALUES (3, NULL, 'email');
INSERT INTO notification_places (id, person_id, provider) OVERRIDING SYSTEM VALUE VALUES (4, NULL, 'web');
SELECT setval('notification_places_id_seq', 4, true);

CREATE TABLE notification_deliveries (
    person_id uuid NOT NULL,
    activity_id bigint NOT NULL,
    due_at timestamp with time zone DEFAULT (now() + '00:00:20'::interval) NOT NULL,
    attempts integer DEFAULT 0 NOT NULL,
    provider text NOT NULL,
    batch_started timestamp with time zone DEFAULT now() NOT NULL,
    minutes integer DEFAULT 0,
    schedule text DEFAULT 'every_minute'::text NOT NULL,
    day smallint,
    at time without time zone,
    CONSTRAINT notification_deliveries_pkey PRIMARY KEY (person_id, provider, activity_id),
    CONSTRAINT chat_notifications_person_id_activity_id_fkey FOREIGN KEY (person_id, activity_id) REFERENCES inbox_entries(recipient, activity_id) ON DELETE CASCADE,
    CONSTRAINT notification_deliveries_person_id_fkey FOREIGN KEY (person_id) REFERENCES members(person_id) ON DELETE CASCADE,
    CONSTRAINT notification_deliveries_provider_fkey FOREIGN KEY (provider) REFERENCES notification_providers(provider)
);
CREATE INDEX chat_notifications_due ON notification_deliveries (due_at);
CREATE INDEX notification_deliveries_entry ON notification_deliveries (person_id, activity_id);
CREATE INDEX notification_due ON notification_deliveries (provider, due_at);

CREATE TABLE notification_rules (
    place_id bigint NOT NULL,
    "position" integer NOT NULL,
    minutes integer,
    events text[] DEFAULT '{}'::text[] NOT NULL,
    priorities text[] DEFAULT '{}'::text[] NOT NULL,
    relations text[] DEFAULT '{}'::text[] NOT NULL,
    projects uuid[] DEFAULT '{}'::uuid[] NOT NULL,
    scope text DEFAULT 'all'::text NOT NULL,
    enabled boolean DEFAULT true NOT NULL,
    schedule text DEFAULT 'every_minute'::text NOT NULL,
    day smallint,
    at time without time zone,
    CONSTRAINT notification_rules_events CHECK ((events <> '{}'::text[])),
    CONSTRAINT notification_rules_pkey PRIMARY KEY (place_id, "position"),
    CONSTRAINT notification_rules_place_id_fkey FOREIGN KEY (place_id) REFERENCES notification_places(id) ON DELETE CASCADE
);
INSERT INTO notification_rules (place_id, "position", minutes, events, relations) VALUES (1, 0, 0, '{assignee,assignment,comment,"due date","mention unwatched","mention watched",reminder,state,unblocked,reply,reaction,other}', '{}');
INSERT INTO notification_rules (place_id, "position", minutes, events, relations) VALUES (3, 0, 60, '{"mention watched","mention unwatched",assignment,unblocked,comment,state,"due date",priority}', '{assigned}');
INSERT INTO notification_rules (place_id, "position", minutes, events, relations) VALUES (3, 1, 15, '{reminder}', '{}');
INSERT INTO notification_rules (place_id, "position", minutes, events, relations) VALUES (4, 0, 0, '{"mention watched",reminder,"due date"}', '{}');

CREATE TABLE notification_types (
    kind text NOT NULL,
    slack_default boolean DEFAULT false NOT NULL,
    inbox_default boolean DEFAULT false NOT NULL,
    CONSTRAINT notification_types_pkey PRIMARY KEY (kind)
);
INSERT INTO notification_types (kind, slack_default, inbox_default) VALUES ('priority', false, false);
INSERT INTO notification_types (kind, slack_default, inbox_default) VALUES ('start date', false, false);
INSERT INTO notification_types (kind, slack_default, inbox_default) VALUES ('label', false, false);
INSERT INTO notification_types (kind, slack_default, inbox_default) VALUES ('title', false, false);
INSERT INTO notification_types (kind, slack_default, inbox_default) VALUES ('description', false, false);
INSERT INTO notification_types (kind, slack_default, inbox_default) VALUES ('cycle', false, false);
INSERT INTO notification_types (kind, slack_default, inbox_default) VALUES ('module', false, false);
INSERT INTO notification_types (kind, slack_default, inbox_default) VALUES ('archive', false, false);
INSERT INTO notification_types (kind, slack_default, inbox_default) VALUES ('snooze', false, false);
INSERT INTO notification_types (kind, slack_default, inbox_default) VALUES ('assignment', true, true);
INSERT INTO notification_types (kind, slack_default, inbox_default) VALUES ('comment', true, true);
INSERT INTO notification_types (kind, slack_default, inbox_default) VALUES ('state', true, true);
INSERT INTO notification_types (kind, slack_default, inbox_default) VALUES ('assignee', false, true);
INSERT INTO notification_types (kind, slack_default, inbox_default) VALUES ('due date', false, true);
INSERT INTO notification_types (kind, slack_default, inbox_default) VALUES ('other', false, true);
INSERT INTO notification_types (kind, slack_default, inbox_default) VALUES ('mention', true, true);
INSERT INTO notification_types (kind, slack_default, inbox_default) VALUES ('unblocked', true, true);
INSERT INTO notification_types (kind, slack_default, inbox_default) VALUES ('reminder', true, true);
INSERT INTO notification_types (kind, slack_default, inbox_default) VALUES ('reaction', false, true);

CREATE TABLE notification_preferences (
    person_id uuid NOT NULL,
    provider text NOT NULL,
    kind text NOT NULL,
    enabled boolean NOT NULL,
    CONSTRAINT notification_preferences_pkey PRIMARY KEY (person_id, provider, kind),
    CONSTRAINT notification_preferences_kind_fkey FOREIGN KEY (kind) REFERENCES notification_types(kind),
    CONSTRAINT notification_preferences_person_id_fkey FOREIGN KEY (person_id) REFERENCES members(person_id) ON DELETE CASCADE,
    CONSTRAINT notification_preferences_provider_fkey FOREIGN KEY (provider) REFERENCES notification_providers(provider)
);

CREATE TABLE push_devices (
    person_id uuid NOT NULL,
    endpoint_hash bytea NOT NULL,
    subscription bytea NOT NULL,
    grant_id uuid NOT NULL,
    CONSTRAINT push_devices_endpoint_hash_key UNIQUE (endpoint_hash),
    CONSTRAINT push_devices_pkey PRIMARY KEY (grant_id),
    CONSTRAINT push_devices_grant_id_fkey FOREIGN KEY (grant_id) REFERENCES oauth_grants(id) ON DELETE CASCADE,
    CONSTRAINT push_devices_person_id_fkey FOREIGN KEY (person_id) REFERENCES members(person_id) ON DELETE CASCADE
);
CREATE INDEX push_recipient ON push_devices (person_id);

CREATE TABLE quiet_hours (
    person_id uuid NOT NULL,
    enabled boolean DEFAULT false NOT NULL,
    days integer[] DEFAULT '{0,1,2,3,4,5,6}'::integer[] NOT NULL,
    start_time time without time zone DEFAULT '22:00:00'::time without time zone NOT NULL,
    end_time time without time zone DEFAULT '08:00:00'::time without time zone NOT NULL,
    urgent_through boolean DEFAULT true NOT NULL,
    snoozed_until timestamp with time zone,
    CONSTRAINT quiet_hours_days_check CHECK ((days <@ '{0,1,2,3,4,5,6}'::integer[])),
    CONSTRAINT quiet_hours_pkey PRIMARY KEY (person_id),
    CONSTRAINT quiet_hours_person_id_fkey FOREIGN KEY (person_id) REFERENCES members(person_id) ON DELETE CASCADE
);

CREATE VIEW chat_notifications AS
 SELECT person_id,
    activity_id,
    due_at,
    attempts
   FROM notification_deliveries
  WHERE (provider = 'slack'::text)
  WITH LOCAL CHECK OPTION;

-- Each change waits here until the notification job decides who hears of it. Recipients NULL is everyone the rules
-- find; a list is only those people, such as whom an edit newly mentions.
CREATE TABLE notification_queue (
    id bigint GENERATED ALWAYS AS IDENTITY,
    activity_id bigint NOT NULL,
    recipients uuid[],
    queued_at timestamp with time zone DEFAULT now() NOT NULL,
    CONSTRAINT notification_queue_pkey PRIMARY KEY (id),
    CONSTRAINT notification_queue_activity_id_fkey FOREIGN KEY (activity_id) REFERENCES item_activities(id) ON DELETE CASCADE
);
CREATE INDEX notification_queue_activity ON notification_queue (activity_id);

-- migrate: down
DROP VIEW chat_notifications;
DROP TABLE notification_queue,
 quiet_hours,
 push_devices,
 notification_preferences,
 notification_types,
 notification_rules,
 notification_deliveries,
 notification_places,
 notification_providers,
 notification_accounts,
 inbox_queue,
 inbox_entries,
 delivery_settings,
 browser_notification_windows;
