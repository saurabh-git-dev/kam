-- description: Drop notification_preferences and notification_types: no preference is ever written or read
-- migrate: up
DROP TABLE notification_preferences, notification_types;

-- migrate: down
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
