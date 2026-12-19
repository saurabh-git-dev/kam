-- description: The tables of projects with their states, labels, fields, modules and cycles
-- migrate: up
-- Projects, their states, labels, fields, cycles and modules, and who saw which changes.

CREATE TABLE projects (
    id uuid DEFAULT gen_random_uuid() PRIMARY KEY,
    key text NOT NULL UNIQUE,
    name text NOT NULL,
    blocked_rule text DEFAULT 'warn' NOT NULL,
    archived_at timestamp with time zone,
    description text DEFAULT '' NOT NULL,
    CHECK (blocked_rule IN ('inform', 'warn', 'strict'))
);

CREATE TABLE cycles (
    id uuid DEFAULT gen_random_uuid() PRIMARY KEY,
    project_id uuid NOT NULL REFERENCES projects(id) ON DELETE CASCADE,
    name text NOT NULL,
    starts_on date NOT NULL,
    ends_on date NOT NULL,
    CHECK (ends_on >= starts_on),
    UNIQUE (project_id, id),
    UNIQUE (project_id, name)
);

CREATE TABLE labels (
    id uuid DEFAULT gen_random_uuid() PRIMARY KEY,
    project_id uuid NOT NULL REFERENCES projects(id) ON DELETE CASCADE,
    name text NOT NULL,
    color text NOT NULL,
    "position" integer DEFAULT 0 NOT NULL,
    default_key text,
    icon text DEFAULT 'tag' NOT NULL,
    UNIQUE (project_id, default_key),
    UNIQUE (project_id, id),
    UNIQUE (project_id, name)
);

CREATE TABLE modules (
    id uuid DEFAULT gen_random_uuid() PRIMARY KEY,
    project_id uuid NOT NULL REFERENCES projects(id) ON DELETE CASCADE,
    name text NOT NULL,
    UNIQUE (project_id, id),
    UNIQUE (project_id, name)
);

CREATE TABLE project_counters (
    project_id uuid PRIMARY KEY REFERENCES projects(id) ON DELETE CASCADE,
    last_number bigint NOT NULL
);

CREATE TABLE project_fields (
    id uuid DEFAULT gen_random_uuid() PRIMARY KEY,
    project_id uuid NOT NULL REFERENCES projects(id) ON DELETE CASCADE,
    name text NOT NULL,
    kind text NOT NULL,
    hint text DEFAULT '' NOT NULL,
    "position" integer DEFAULT 0 NOT NULL,
    archived_at timestamp with time zone,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    CHECK (char_length(hint) <= 200),
    CHECK (kind IN ('text', 'number', 'date', 'choice', 'choices', 'person', 'checkbox', 'link')),
    CHECK ((char_length(name) >= 1) AND (char_length(name) <= 40)),
    UNIQUE (project_id, id)
);
CREATE UNIQUE INDEX project_fields_name ON project_fields (project_id, lower(name));

CREATE TABLE project_field_options (
    id uuid DEFAULT gen_random_uuid() PRIMARY KEY,
    field_id uuid NOT NULL REFERENCES project_fields(id) ON DELETE CASCADE,
    name text NOT NULL,
    "position" integer DEFAULT 0 NOT NULL,
    archived boolean DEFAULT false NOT NULL,
    CHECK ((char_length(name) >= 1) AND (char_length(name) <= 60))
);
CREATE UNIQUE INDEX project_field_options_name ON project_field_options (field_id, lower(name));

CREATE TABLE project_members (
    project_id uuid NOT NULL REFERENCES projects(id) ON DELETE CASCADE,
    person_id uuid NOT NULL REFERENCES people(id),
    role text NOT NULL,
    role_kind text GENERATED ALWAYS AS ('project') STORED NOT NULL,
    PRIMARY KEY (project_id, person_id),
    CONSTRAINT project_members_role FOREIGN KEY (role_kind, role) REFERENCES roles(kind, id)
);

CREATE TABLE project_states (
    id uuid DEFAULT gen_random_uuid() PRIMARY KEY,
    project_id uuid NOT NULL REFERENCES projects(id) ON DELETE CASCADE,
    name text NOT NULL,
    state_group text NOT NULL,
    "position" integer NOT NULL,
    aliases text[] NOT NULL,
    icon text DEFAULT 'circle' NOT NULL,
    color text DEFAULT '#64748b' NOT NULL,
    CHECK (state_group IN ('backlog', 'unstarted', 'started', 'completed', 'cancelled')),
    CONSTRAINT project_state_identity UNIQUE (project_id, id),
    UNIQUE (project_id, name)
);

CREATE TABLE retired_triage_states (
    id uuid PRIMARY KEY,
    project_id uuid REFERENCES projects(id) ON DELETE CASCADE,
    name text NOT NULL,
    "position" integer NOT NULL,
    aliases text[]
);

CREATE TABLE retired_workflow_states (
    id uuid PRIMARY KEY,
    project_id uuid REFERENCES projects(id) ON DELETE CASCADE,
    name text,
    state_group text,
    "position" integer,
    aliases text[],
    is_duplicate boolean,
    icon text,
    color text
);

CREATE TABLE workflow_label_defaults (
    default_key text PRIMARY KEY,
    name text NOT NULL,
    color text NOT NULL,
    icon text NOT NULL,
    "position" integer NOT NULL
);

CREATE TABLE live_change_settings (
    person_id uuid PRIMARY KEY REFERENCES members(person_id) ON DELETE CASCADE,
    show_on_board boolean DEFAULT true NOT NULL,
    sound boolean DEFAULT false NOT NULL,
    sound_minutes integer DEFAULT 5 NOT NULL,
    CHECK (sound_minutes IN (1, 5, 15))
);

CREATE TABLE seen_changes (
    person_id uuid NOT NULL REFERENCES people(id) ON DELETE CASCADE,
    activity_id bigint NOT NULL,
    place text NOT NULL,
    at timestamp with time zone DEFAULT now() NOT NULL,
    CHECK (place IN ('item', 'read')),
    PRIMARY KEY (person_id, activity_id)
);
CREATE INDEX seen_changes_at ON seen_changes (at);

CREATE TABLE unread_changes_start (
    at timestamp with time zone DEFAULT now() NOT NULL
);

INSERT INTO workflow_label_defaults (default_key, name, color, icon, position) VALUES
    ('triage', 'Triage', '#9333ea', 'inbox', 0),
    ('blocked', 'Blocked', '#dc2626', 'ban', 1),
    ('on_hold', 'On Hold', '#ea580c', 'pause', 2),
    ('needs_information', 'Needs Information', '#2563eb', 'question', 3),
    ('review', 'Review', '#9333ea', 'review', 4),
    ('duplicate', 'Duplicate', '#64748b', 'copy', 5),
    ('features', 'Features', '#2563eb', 'star', 6),
    ('bug', 'Bug', '#dc2626', 'bug', 7),
    ('improvements', 'Improvements', '#16a34a', 'flag', 8);
INSERT INTO unread_changes_start DEFAULT VALUES;

-- migrate: down
DROP TABLE IF EXISTS unread_changes_start CASCADE;
DROP TABLE IF EXISTS seen_changes CASCADE;
DROP TABLE IF EXISTS live_change_settings CASCADE;
DROP TABLE IF EXISTS workflow_label_defaults CASCADE;
DROP TABLE IF EXISTS retired_workflow_states CASCADE;
DROP TABLE IF EXISTS retired_triage_states CASCADE;
DROP TABLE IF EXISTS project_states CASCADE;
DROP TABLE IF EXISTS project_members CASCADE;
DROP TABLE IF EXISTS project_field_options CASCADE;
DROP TABLE IF EXISTS project_fields CASCADE;
DROP TABLE IF EXISTS project_counters CASCADE;
DROP TABLE IF EXISTS modules CASCADE;
DROP TABLE IF EXISTS labels CASCADE;
DROP TABLE IF EXISTS cycles CASCADE;
DROP TABLE IF EXISTS projects CASCADE;
