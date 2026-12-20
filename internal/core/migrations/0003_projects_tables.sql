-- description: The tables of projects with their states, labels, fields, modules and cycles
-- migrate: up
-- Projects, their states, labels, fields, cycles and modules, and who saw which changes.

CREATE TABLE live_change_settings (
    person_id uuid NOT NULL,
    show_on_board boolean DEFAULT true NOT NULL,
    sound boolean DEFAULT false NOT NULL,
    sound_minutes integer DEFAULT 5 NOT NULL,
    CONSTRAINT live_change_settings_sound_minutes_check CHECK ((sound_minutes = ANY (ARRAY[1, 5, 15]))),
    CONSTRAINT live_change_settings_pkey PRIMARY KEY (person_id),
    CONSTRAINT live_change_settings_person_id_fkey FOREIGN KEY (person_id) REFERENCES members(person_id) ON DELETE CASCADE
);

CREATE TABLE projects (
    id uuid DEFAULT gen_random_uuid() NOT NULL,
    key text NOT NULL,
    name text NOT NULL,
    blocked_rule text DEFAULT 'warn'::text NOT NULL,
    archived_at timestamp with time zone,
    description text DEFAULT ''::text NOT NULL,
    CONSTRAINT projects_blocked_rule_check CHECK ((blocked_rule = ANY (ARRAY['inform'::text, 'warn'::text, 'strict'::text]))),
    CONSTRAINT projects_key_key UNIQUE (key),
    CONSTRAINT projects_pkey PRIMARY KEY (id)
);

CREATE TABLE cycles (
    id uuid DEFAULT gen_random_uuid() NOT NULL,
    project_id uuid NOT NULL,
    name text NOT NULL,
    starts_on date NOT NULL,
    ends_on date NOT NULL,
    CONSTRAINT cycles_check CHECK ((ends_on >= starts_on)),
    CONSTRAINT cycles_pkey PRIMARY KEY (id),
    CONSTRAINT cycles_project_id_id_key UNIQUE (project_id, id),
    CONSTRAINT cycles_project_id_name_key UNIQUE (project_id, name),
    CONSTRAINT cycles_project_id_fkey FOREIGN KEY (project_id) REFERENCES projects(id) ON DELETE CASCADE
);

CREATE TABLE labels (
    id uuid DEFAULT gen_random_uuid() NOT NULL,
    project_id uuid NOT NULL,
    name text NOT NULL,
    color text NOT NULL,
    "position" integer DEFAULT 0 NOT NULL,
    default_key text,
    icon text DEFAULT 'tag'::text NOT NULL,
    CONSTRAINT labels_pkey PRIMARY KEY (id),
    CONSTRAINT labels_project_id_default_key_key UNIQUE (project_id, default_key),
    CONSTRAINT labels_project_id_id_key UNIQUE (project_id, id),
    CONSTRAINT labels_project_id_name_key UNIQUE (project_id, name),
    CONSTRAINT labels_project_id_fkey FOREIGN KEY (project_id) REFERENCES projects(id) ON DELETE CASCADE
);

CREATE TABLE modules (
    id uuid DEFAULT gen_random_uuid() NOT NULL,
    project_id uuid NOT NULL,
    name text NOT NULL,
    CONSTRAINT modules_pkey PRIMARY KEY (id),
    CONSTRAINT modules_project_id_id_key UNIQUE (project_id, id),
    CONSTRAINT modules_project_id_name_key UNIQUE (project_id, name),
    CONSTRAINT modules_project_id_fkey FOREIGN KEY (project_id) REFERENCES projects(id) ON DELETE CASCADE
);

CREATE TABLE project_counters (
    project_id uuid NOT NULL,
    last_number bigint NOT NULL,
    CONSTRAINT project_counters_pkey PRIMARY KEY (project_id),
    CONSTRAINT project_counters_project_id_fkey FOREIGN KEY (project_id) REFERENCES projects(id) ON DELETE CASCADE
);

CREATE TABLE project_fields (
    id uuid DEFAULT gen_random_uuid() NOT NULL,
    project_id uuid NOT NULL,
    name text NOT NULL,
    kind text NOT NULL,
    hint text DEFAULT ''::text NOT NULL,
    "position" integer DEFAULT 0 NOT NULL,
    archived_at timestamp with time zone,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    CONSTRAINT project_fields_hint_check CHECK ((char_length(hint) <= 200)),
    CONSTRAINT project_fields_kind_check CHECK ((kind = ANY (ARRAY['text'::text, 'number'::text, 'date'::text, 'choice'::text, 'choices'::text, 'person'::text, 'checkbox'::text, 'link'::text]))),
    CONSTRAINT project_fields_name_check CHECK (((char_length(name) >= 1) AND (char_length(name) <= 40))),
    CONSTRAINT project_fields_pkey PRIMARY KEY (id),
    CONSTRAINT project_fields_project_id_id_key UNIQUE (project_id, id),
    CONSTRAINT project_fields_project_id_fkey FOREIGN KEY (project_id) REFERENCES projects(id) ON DELETE CASCADE
);
CREATE UNIQUE INDEX project_fields_name ON project_fields (project_id, lower(name));

CREATE TABLE project_field_options (
    id uuid DEFAULT gen_random_uuid() NOT NULL,
    field_id uuid NOT NULL,
    name text NOT NULL,
    "position" integer DEFAULT 0 NOT NULL,
    archived boolean DEFAULT false NOT NULL,
    CONSTRAINT project_field_options_name_check CHECK (((char_length(name) >= 1) AND (char_length(name) <= 60))),
    CONSTRAINT project_field_options_pkey PRIMARY KEY (id),
    CONSTRAINT project_field_options_field_id_fkey FOREIGN KEY (field_id) REFERENCES project_fields(id) ON DELETE CASCADE
);
CREATE UNIQUE INDEX project_field_options_name ON project_field_options (field_id, lower(name));

CREATE TABLE project_members (
    project_id uuid NOT NULL,
    person_id uuid NOT NULL,
    role text NOT NULL,
    role_kind text GENERATED ALWAYS AS ('project'::text) STORED NOT NULL,
    CONSTRAINT project_members_pkey PRIMARY KEY (project_id, person_id),
    CONSTRAINT project_members_person_id_fkey FOREIGN KEY (person_id) REFERENCES people(id),
    CONSTRAINT project_members_project_id_fkey FOREIGN KEY (project_id) REFERENCES projects(id) ON DELETE CASCADE,
    CONSTRAINT project_members_role FOREIGN KEY (role_kind, role) REFERENCES roles(kind, id)
);

CREATE TABLE project_states (
    id uuid DEFAULT gen_random_uuid() NOT NULL,
    project_id uuid NOT NULL,
    name text NOT NULL,
    state_group text NOT NULL,
    "position" integer NOT NULL,
    aliases text[] NOT NULL,
    icon text DEFAULT 'circle'::text NOT NULL,
    color text DEFAULT '#64748b'::text NOT NULL,
    CONSTRAINT project_states_state_group_check CHECK ((state_group = ANY (ARRAY['backlog'::text, 'unstarted'::text, 'started'::text, 'completed'::text, 'cancelled'::text]))),
    CONSTRAINT project_state_identity UNIQUE (project_id, id),
    CONSTRAINT project_states_pkey PRIMARY KEY (id),
    CONSTRAINT project_states_project_id_name_key UNIQUE (project_id, name),
    CONSTRAINT project_states_project_id_fkey FOREIGN KEY (project_id) REFERENCES projects(id) ON DELETE CASCADE
);

CREATE TABLE retired_triage_states (
    id uuid NOT NULL,
    project_id uuid,
    name text NOT NULL,
    "position" integer NOT NULL,
    aliases text[],
    CONSTRAINT retired_triage_states_pkey PRIMARY KEY (id),
    CONSTRAINT retired_triage_states_project_id_fkey FOREIGN KEY (project_id) REFERENCES projects(id) ON DELETE CASCADE
);

CREATE TABLE retired_workflow_states (
    id uuid NOT NULL,
    project_id uuid,
    name text,
    state_group text,
    "position" integer,
    aliases text[],
    is_duplicate boolean,
    icon text,
    color text,
    CONSTRAINT retired_workflow_states_pkey PRIMARY KEY (id),
    CONSTRAINT retired_workflow_states_project_id_fkey FOREIGN KEY (project_id) REFERENCES projects(id) ON DELETE CASCADE
);

CREATE TABLE unread_starts (
    at timestamp with time zone DEFAULT now() NOT NULL
);
INSERT INTO unread_starts (at) VALUES (now());

CREATE TABLE workflow_label_defaults (
    default_key text NOT NULL,
    name text NOT NULL,
    color text NOT NULL,
    icon text NOT NULL,
    "position" integer NOT NULL,
    CONSTRAINT workflow_label_defaults_pkey PRIMARY KEY (default_key)
);
INSERT INTO workflow_label_defaults (default_key, name, color, icon, "position") VALUES ('triage', 'Triage', '#9333ea', 'inbox', 0);
INSERT INTO workflow_label_defaults (default_key, name, color, icon, "position") VALUES ('blocked', 'Blocked', '#dc2626', 'ban', 1);
INSERT INTO workflow_label_defaults (default_key, name, color, icon, "position") VALUES ('on_hold', 'On Hold', '#ea580c', 'pause', 2);
INSERT INTO workflow_label_defaults (default_key, name, color, icon, "position") VALUES ('needs_information', 'Needs Information', '#2563eb', 'question', 3);
INSERT INTO workflow_label_defaults (default_key, name, color, icon, "position") VALUES ('duplicate', 'Duplicate', '#64748b', 'copy', 5);
INSERT INTO workflow_label_defaults (default_key, name, color, icon, "position") VALUES ('features', 'Features', '#2563eb', 'star', 6);
INSERT INTO workflow_label_defaults (default_key, name, color, icon, "position") VALUES ('bug', 'Bug', '#dc2626', 'bug', 7);
INSERT INTO workflow_label_defaults (default_key, name, color, icon, "position") VALUES ('improvements', 'Improvements', '#16a34a', 'flag', 8);
INSERT INTO workflow_label_defaults (default_key, name, color, icon, "position") VALUES ('parked', 'Parked', '#0d9488', 'moon', 4);

-- migrate: down
DROP TABLE workflow_label_defaults,
 unread_starts,
 retired_workflow_states,
 retired_triage_states,
 project_states,
 project_members,
 project_field_options,
 project_fields,
 project_counters,
 modules,
 labels,
 cycles,
 projects,
 live_change_settings;
