-- description: The tables of work items, their activity, links, files and reminders
-- migrate: up
-- Work items, their activity, people, values and links.

CREATE TABLE discarded_files (
    id uuid PRIMARY KEY,
    due_at timestamp with time zone DEFAULT now() NOT NULL
);

CREATE TABLE item_templates (
    id uuid DEFAULT gen_random_uuid() PRIMARY KEY,
    project_id uuid NOT NULL REFERENCES projects(id) ON DELETE CASCADE,
    name text NOT NULL,
    title text DEFAULT '' NOT NULL,
    priority text NOT NULL,
    description text DEFAULT '' NOT NULL,
    label_ids uuid[] DEFAULT '{}'::uuid[] NOT NULL,
    CHECK ((length(name) >= 1) AND (length(name) <= 120)),
    CHECK (priority IN ('urgent', 'high', 'medium', 'low', 'none')),
    CHECK (length(title) <= 250),
    UNIQUE (project_id, name)
);

CREATE TABLE missing_files (
    id uuid PRIMARY KEY,
    found_at timestamp with time zone DEFAULT now() NOT NULL
);

CREATE TABLE saved_views (
    id uuid DEFAULT gen_random_uuid() PRIMARY KEY,
    project_id uuid NOT NULL REFERENCES projects(id) ON DELETE CASCADE,
    owner_id uuid NOT NULL REFERENCES people(id),
    name text NOT NULL,
    layout text NOT NULL,
    search text NOT NULL,
    priority text NOT NULL,
    only_mine boolean NOT NULL,
    shared boolean NOT NULL,
    display jsonb DEFAULT '{}'::jsonb NOT NULL,
    CHECK (layout IN ('board', 'list', 'table', 'calendar', 'timeline')),
    UNIQUE (project_id, owner_id, name)
);

CREATE TABLE work_items (
    id uuid DEFAULT gen_random_uuid() PRIMARY KEY,
    project_id uuid NOT NULL REFERENCES projects(id) ON DELETE CASCADE,
    number bigint NOT NULL,
    title text NOT NULL,
    state_id uuid NOT NULL,
    created_by uuid NOT NULL REFERENCES people(id),
    completed_at timestamp with time zone,
    module_id uuid,
    cycle_id uuid,
    description text DEFAULT '' NOT NULL,
    priority text DEFAULT 'none' NOT NULL,
    snoozed_until timestamp with time zone,
    start_date date,
    due_date date,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    updated_at timestamp with time zone DEFAULT now() NOT NULL,
    archived_at timestamp with time zone,
    rank numeric NOT NULL,
    blocked boolean DEFAULT false NOT NULL,
    closed_at timestamp with time zone,
    CONSTRAINT work_item_dates CHECK (start_date <= due_date),
    CHECK (priority IN ('urgent', 'high', 'medium', 'low', 'none')),
    CHECK ((length(title) >= 1) AND (length(title) <= 250)),
    CONSTRAINT project_item_identity UNIQUE (project_id, id),
    UNIQUE (project_id, number),
    FOREIGN KEY (project_id, cycle_id) REFERENCES cycles(project_id, id),
    FOREIGN KEY (project_id, module_id) REFERENCES modules(project_id, id),
    FOREIGN KEY (project_id, state_id) REFERENCES project_states(project_id, id)
);
CREATE INDEX work_items_board ON work_items (project_id, closed_at, state_id) WHERE (archived_at IS NULL);
CREATE INDEX work_items_closed_page ON work_items (state_id, closed_at DESC, number DESC) WHERE ((archived_at IS NULL) AND (closed_at IS NOT NULL));
CREATE INDEX work_items_rank ON work_items (project_id, rank);
CREATE INDEX work_items_words ON work_items USING gin (to_tsvector('english'::regconfig, ((title || ' '::text) || description)));

CREATE TABLE item_activity (
    id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    item_id uuid NOT NULL REFERENCES work_items(id) ON DELETE CASCADE,
    actor uuid NOT NULL REFERENCES people(id),
    field text NOT NULL,
    old_value text,
    new_value text NOT NULL,
    at timestamp with time zone DEFAULT now() NOT NULL,
    via text DEFAULT COALESCE(current_setting('app.via', true), '') NOT NULL,
    edited_at timestamp with time zone,
    mentions uuid[] DEFAULT '{}'::uuid[] NOT NULL,
    reply_to bigint,
    answers bigint,
    on_behalf_of uuid REFERENCES people(id) ON DELETE SET NULL,
    CHECK ((reply_to IS NULL) OR (field = 'comment')),
    CHECK ((answers IS NULL) OR (reply_to IS NOT NULL)),
    CHECK ((via IN ('', 'slack', 'pilot', 'merge', 'import')) OR (via ~~ 'app:_%'))
);
CREATE INDEX item_activity_at ON item_activity (at);
CREATE INDEX item_activity_comments ON item_activity (item_id) WHERE (field = 'comment'::text);
CREATE INDEX item_activity_latest ON item_activity (item_id, at DESC, id DESC);
CREATE INDEX item_activity_replies ON item_activity (reply_to) WHERE (reply_to IS NOT NULL);
CREATE INDEX item_comment_words ON item_activity USING gin (to_tsvector('english'::regconfig, new_value)) WHERE (field = 'comment'::text);

CREATE TABLE item_assignees (
    item_id uuid NOT NULL REFERENCES work_items(id) ON DELETE CASCADE,
    person_id uuid NOT NULL REFERENCES people(id) ON DELETE CASCADE,
    PRIMARY KEY (item_id, person_id)
);
CREATE INDEX item_assignees_person ON item_assignees (person_id);

CREATE TABLE item_attachments (
    id uuid PRIMARY KEY,
    item_id uuid NOT NULL REFERENCES work_items(id) ON DELETE CASCADE,
    file_name text NOT NULL,
    size_bytes bigint NOT NULL,
    uploaded_by uuid NOT NULL REFERENCES people(id),
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    removed boolean DEFAULT false NOT NULL,
    media_type text DEFAULT '' NOT NULL,
    sha256 text DEFAULT '' NOT NULL,
    modified_ms bigint,
    comment_id bigint REFERENCES item_activity(id) ON DELETE SET NULL,
    draft boolean DEFAULT false NOT NULL,
    CHECK ((length(file_name) >= 1) AND (length(file_name) <= 200)),
    CHECK (size_bytes >= 0)
);
CREATE INDEX item_attachments_comment ON item_attachments (comment_id) WHERE (comment_id IS NOT NULL);
CREATE INDEX item_attachments_draft ON item_attachments (created_at) WHERE draft;
CREATE INDEX item_attachments_item ON item_attachments (item_id);

CREATE TABLE item_field_values (
    project_id uuid NOT NULL,
    item_id uuid NOT NULL,
    field_id uuid NOT NULL,
    value text[] NOT NULL,
    CHECK (cardinality(value) > 0),
    PRIMARY KEY (item_id, field_id),
    FOREIGN KEY (project_id, field_id) REFERENCES project_fields(project_id, id) ON DELETE CASCADE,
    FOREIGN KEY (project_id, item_id) REFERENCES work_items(project_id, id) ON DELETE CASCADE
);
CREATE INDEX item_field_values_field ON item_field_values (project_id, field_id);

CREATE TABLE item_labels (
    project_id uuid NOT NULL,
    item_id uuid NOT NULL,
    label_id uuid NOT NULL,
    PRIMARY KEY (item_id, label_id),
    FOREIGN KEY (project_id, item_id) REFERENCES work_items(project_id, id) ON DELETE CASCADE,
    FOREIGN KEY (project_id, label_id) REFERENCES labels(project_id, id) ON DELETE CASCADE
);
CREATE INDEX item_labels_label ON item_labels (label_id);

CREATE TABLE item_watchers (
    item_id uuid NOT NULL REFERENCES work_items(id) ON DELETE CASCADE,
    person_id uuid NOT NULL REFERENCES people(id) ON DELETE CASCADE,
    watching boolean NOT NULL,
    PRIMARY KEY (item_id, person_id)
);

CREATE TABLE work_item_links (
    id uuid DEFAULT gen_random_uuid() PRIMARY KEY,
    item_id uuid NOT NULL REFERENCES work_items(id) ON DELETE CASCADE,
    title text NOT NULL,
    url text NOT NULL,
    CHECK ((length(title) >= 1) AND (length(title) <= 200)),
    CHECK ((octet_length(url) >= 1) AND (octet_length(url) <= 2048)),
    UNIQUE (item_id, url)
);

CREATE TABLE work_item_relations (
    id uuid DEFAULT gen_random_uuid() PRIMARY KEY,
    project_id uuid NOT NULL REFERENCES projects(id) ON DELETE CASCADE,
    source_id uuid NOT NULL,
    target_id uuid NOT NULL,
    kind text NOT NULL,
    duplicate_item_id uuid,
    target_project_id uuid NOT NULL REFERENCES projects(id) ON DELETE CASCADE,
    CHECK (source_id <> target_id),
    CHECK ((kind <> ALL (ARRAY['related', 'duplicate'])) OR (source_id < target_id)),
    CHECK ((duplicate_item_id IS NULL) OR ((kind = 'duplicate') AND ((duplicate_item_id = source_id) OR (duplicate_item_id = target_id)))),
    CHECK (kind IN ('blocks', 'implements', 'related', 'duplicate', 'parent')),
    UNIQUE (source_id, target_id, kind),
    FOREIGN KEY (project_id, source_id) REFERENCES work_items(project_id, id) ON DELETE CASCADE,
    FOREIGN KEY (target_project_id, target_id) REFERENCES work_items(project_id, id) ON DELETE CASCADE
);
CREATE INDEX work_item_relations_target ON work_item_relations (target_id);
CREATE UNIQUE INDEX work_item_single_parent ON work_item_relations (source_id) WHERE (kind = 'parent'::text);

CREATE TABLE item_merge_rules (
    item_id uuid PRIMARY KEY REFERENCES work_items(id) ON DELETE CASCADE,
    set_by uuid NOT NULL REFERENCES people(id) ON DELETE CASCADE
);
CREATE INDEX item_merge_rules_set_by ON item_merge_rules (set_by);

CREATE TABLE item_reminders (
    item_id uuid NOT NULL REFERENCES work_items(id) ON DELETE CASCADE,
    kind text NOT NULL,
    due_on date NOT NULL,
    sent_at timestamp with time zone DEFAULT now() NOT NULL,
    person_id uuid NOT NULL REFERENCES people(id) ON DELETE CASCADE,
    CHECK (kind IN ('due soon', 'overdue')),
    PRIMARY KEY (item_id, person_id, kind, due_on)
);

ALTER TABLE seen_changes ADD FOREIGN KEY (activity_id) REFERENCES item_activity(id) ON DELETE CASCADE;

-- migrate: down
DROP TABLE IF EXISTS item_reminders CASCADE;
DROP TABLE IF EXISTS item_merge_rules CASCADE;
DROP TABLE IF EXISTS work_item_relations CASCADE;
DROP TABLE IF EXISTS work_item_links CASCADE;
DROP TABLE IF EXISTS item_watchers CASCADE;
DROP TABLE IF EXISTS item_labels CASCADE;
DROP TABLE IF EXISTS item_field_values CASCADE;
DROP TABLE IF EXISTS item_attachments CASCADE;
DROP TABLE IF EXISTS item_assignees CASCADE;
DROP TABLE IF EXISTS item_activity CASCADE;
DROP TABLE IF EXISTS work_items CASCADE;
DROP TABLE IF EXISTS saved_views CASCADE;
DROP TABLE IF EXISTS missing_files CASCADE;
DROP TABLE IF EXISTS item_templates CASCADE;
DROP TABLE IF EXISTS discarded_files CASCADE;
