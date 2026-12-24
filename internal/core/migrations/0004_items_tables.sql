-- description: The tables of work items, their activity, links, files and reminders
-- migrate: up
-- Trigrams find a title with a misspelled word.
CREATE EXTENSION IF NOT EXISTS pg_trgm;

-- Work items, their activity, people, values and links.

CREATE TABLE discarded_files (
    id uuid NOT NULL,
    due_at timestamp with time zone DEFAULT now() NOT NULL,
    CONSTRAINT discarded_files_pkey PRIMARY KEY (id)
);

-- A file is stored once, as a row of files with the id of its stored object, and every place that shows it has a link
-- to it. A file with no link is its uploader's draft; a job deletes one that no save linked within a day, and the bytes
-- of one whose last link went.
CREATE TABLE files (
    id uuid NOT NULL,
    file_name text NOT NULL,
    size_bytes bigint NOT NULL,
    media_type text DEFAULT ''::text NOT NULL,
    sha256 text DEFAULT ''::text NOT NULL,
    modified_ms bigint,
    uploaded_by uuid NOT NULL,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    CONSTRAINT files_file_name_check CHECK (((length(file_name) >= 1) AND (length(file_name) <= 200))),
    CONSTRAINT files_size_bytes_check CHECK ((size_bytes >= 0)),
    CONSTRAINT files_pkey PRIMARY KEY (id),
    CONSTRAINT files_uploaded_by_fkey FOREIGN KEY (uploaded_by) REFERENCES people(id)
);
CREATE INDEX files_created ON files (created_at);

CREATE TABLE item_templates (
    id uuid DEFAULT gen_random_uuid() NOT NULL,
    project_id uuid NOT NULL,
    name text NOT NULL,
    title text DEFAULT ''::text NOT NULL,
    priority text NOT NULL,
    description text DEFAULT ''::text NOT NULL,
    label_ids uuid[] DEFAULT '{}'::uuid[] NOT NULL,
    CONSTRAINT item_templates_name_check CHECK (((length(name) >= 1) AND (length(name) <= 120))),
    CONSTRAINT item_templates_priority_check CHECK ((priority = ANY (ARRAY['urgent'::text, 'high'::text, 'medium'::text, 'low'::text, 'none'::text]))),
    CONSTRAINT item_templates_title_check CHECK ((length(title) <= 250)),
    CONSTRAINT item_templates_pkey PRIMARY KEY (id),
    CONSTRAINT item_templates_project_id_name_key UNIQUE (project_id, name),
    CONSTRAINT item_templates_project_id_fkey FOREIGN KEY (project_id) REFERENCES projects(id) ON DELETE CASCADE
);

CREATE TABLE missing_files (
    id uuid NOT NULL,
    found_at timestamp with time zone DEFAULT now() NOT NULL,
    CONSTRAINT missing_files_pkey PRIMARY KEY (id)
);

CREATE TABLE saved_views (
    id uuid DEFAULT gen_random_uuid() NOT NULL,
    project_id uuid NOT NULL,
    owner_id uuid,
    name text NOT NULL,
    layout text NOT NULL,
    search text NOT NULL,
    priority text NOT NULL,
    only_mine boolean NOT NULL,
    display jsonb DEFAULT '{}'::jsonb NOT NULL,
    icon text DEFAULT 'layers'::text NOT NULL,
    "position" integer DEFAULT 0 NOT NULL,
    visibility text DEFAULT 'private'::text NOT NULL,
    project_default boolean DEFAULT false NOT NULL,
    updated_at timestamp with time zone DEFAULT now() NOT NULL,
    slug text NOT NULL,
    CONSTRAINT saved_views_default_unowned CHECK (((NOT project_default) OR (owner_id IS NULL))),
    CONSTRAINT saved_views_layout_check CHECK ((layout = ANY (ARRAY['board'::text, 'list'::text, 'table'::text, 'calendar'::text, 'timeline'::text]))),
    CONSTRAINT saved_views_owned CHECK ((project_default OR (owner_id IS NOT NULL))),
    CONSTRAINT saved_views_pkey PRIMARY KEY (id),
    CONSTRAINT saved_views_project_id_owner_id_name_key UNIQUE (project_id, owner_id, name),
    CONSTRAINT saved_views_owner_id_fkey FOREIGN KEY (owner_id) REFERENCES people(id),
    CONSTRAINT saved_views_project_id_fkey FOREIGN KEY (project_id) REFERENCES projects(id) ON DELETE CASCADE
);
CREATE UNIQUE INDEX saved_views_project_default ON saved_views (project_id) WHERE project_default;
CREATE UNIQUE INDEX saved_views_slug ON saved_views (project_id, slug);

CREATE TABLE saved_view_choices (
    project_id uuid NOT NULL,
    person_id uuid NOT NULL,
    view_id uuid NOT NULL,
    CONSTRAINT saved_view_choices_pkey PRIMARY KEY (project_id, person_id),
    CONSTRAINT saved_view_choices_person_id_fkey FOREIGN KEY (person_id) REFERENCES people(id) ON DELETE CASCADE,
    CONSTRAINT saved_view_choices_project_id_fkey FOREIGN KEY (project_id) REFERENCES projects(id) ON DELETE CASCADE,
    CONSTRAINT saved_view_choices_view_id_fkey FOREIGN KEY (view_id) REFERENCES saved_views(id) ON DELETE CASCADE
);

CREATE TABLE work_items (
    id uuid DEFAULT gen_random_uuid() NOT NULL,
    project_id uuid NOT NULL,
    number bigint NOT NULL,
    title text NOT NULL,
    state_id uuid NOT NULL,
    created_by uuid NOT NULL,
    completed_at timestamp with time zone,
    module_id uuid,
    cycle_id uuid,
    description text DEFAULT ''::text NOT NULL,
    priority text DEFAULT 'none'::text NOT NULL,
    snoozed_until timestamp with time zone,
    start_date date,
    due_date date,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    updated_at timestamp with time zone DEFAULT now() NOT NULL,
    archived_at timestamp with time zone,
    rank numeric NOT NULL,
    blocked boolean DEFAULT false NOT NULL,
    closed_at timestamp with time zone,
    CONSTRAINT work_item_dates CHECK ((start_date <= due_date)),
    CONSTRAINT work_items_priority_check CHECK ((priority = ANY (ARRAY['urgent'::text, 'high'::text, 'medium'::text, 'low'::text, 'none'::text]))),
    CONSTRAINT work_items_title_check CHECK (((length(title) >= 1) AND (length(title) <= 250))),
    CONSTRAINT project_item_identity UNIQUE (project_id, id),
    CONSTRAINT work_items_pkey PRIMARY KEY (id),
    CONSTRAINT work_items_project_id_number_key UNIQUE (project_id, number),
    CONSTRAINT work_items_created_by_fkey FOREIGN KEY (created_by) REFERENCES people(id),
    CONSTRAINT work_items_project_id_cycle_id_fkey FOREIGN KEY (project_id, cycle_id) REFERENCES cycles(project_id, id),
    CONSTRAINT work_items_project_id_fkey FOREIGN KEY (project_id) REFERENCES projects(id) ON DELETE CASCADE,
    CONSTRAINT work_items_project_id_module_id_fkey FOREIGN KEY (project_id, module_id) REFERENCES modules(project_id, id),
    CONSTRAINT work_items_project_id_state_id_fkey FOREIGN KEY (project_id, state_id) REFERENCES project_states(project_id, id)
);
CREATE INDEX work_items_board ON work_items (project_id, closed_at, state_id) WHERE (archived_at IS NULL);
CREATE INDEX work_items_closed_page ON work_items (state_id, closed_at DESC, number DESC) WHERE ((archived_at IS NULL) AND (closed_at IS NOT NULL));
CREATE INDEX work_items_rank ON work_items (project_id, rank);
CREATE INDEX work_items_title_trigrams ON work_items USING gin (lower(title) gin_trgm_ops);
CREATE INDEX work_items_words ON work_items USING gin (to_tsvector('english'::regconfig, ((title || ' '::text) || description)));

CREATE TABLE item_assignees (
    item_id uuid NOT NULL,
    person_id uuid NOT NULL,
    CONSTRAINT item_assignees_pkey PRIMARY KEY (item_id, person_id),
    CONSTRAINT item_assignees_item_id_fkey FOREIGN KEY (item_id) REFERENCES work_items(id) ON DELETE CASCADE,
    CONSTRAINT item_assignees_person_id_fkey FOREIGN KEY (person_id) REFERENCES people(id) ON DELETE CASCADE
);
CREATE INDEX item_assignees_person ON item_assignees (person_id);

CREATE TABLE item_comments (
    id bigint NOT NULL,
    item_id uuid NOT NULL,
    author uuid NOT NULL,
    body text NOT NULL,
    reply_to bigint,
    answers bigint,
    via text DEFAULT ''::text NOT NULL,
    mentions uuid[] DEFAULT '{}'::uuid[] NOT NULL,
    on_behalf_of uuid,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    edited_at timestamp with time zone,
    deleted_at timestamp with time zone,
    deleted_by uuid,
    CONSTRAINT item_comments_check CHECK (((answers IS NULL) OR (reply_to IS NOT NULL))),
    CONSTRAINT item_comments_pkey PRIMARY KEY (id),
    CONSTRAINT item_comments_answers_fkey FOREIGN KEY (answers) REFERENCES item_comments(id) ON DELETE SET NULL,
    CONSTRAINT item_comments_author_fkey FOREIGN KEY (author) REFERENCES people(id),
    CONSTRAINT item_comments_deleted_by_fkey FOREIGN KEY (deleted_by) REFERENCES people(id) ON DELETE SET NULL,
    CONSTRAINT item_comments_item_id_fkey FOREIGN KEY (item_id) REFERENCES work_items(id) ON DELETE CASCADE,
    CONSTRAINT item_comments_on_behalf_of_fkey FOREIGN KEY (on_behalf_of) REFERENCES people(id) ON DELETE SET NULL,
    CONSTRAINT item_comments_reply_to_fkey FOREIGN KEY (reply_to) REFERENCES item_comments(id) ON DELETE CASCADE
);
CREATE INDEX item_comments_item ON item_comments (item_id) WHERE (deleted_at IS NULL);
CREATE INDEX item_comments_replies ON item_comments (reply_to) WHERE (reply_to IS NOT NULL);
CREATE INDEX item_comments_words ON item_comments USING gin (to_tsvector('english'::regconfig, body)) WHERE (deleted_at IS NULL);

CREATE TABLE comment_reactions (
    comment_id bigint NOT NULL,
    person_id uuid NOT NULL,
    emoji text NOT NULL,
    via text DEFAULT ''::text NOT NULL,
    at timestamp with time zone DEFAULT now() NOT NULL,
    CONSTRAINT comment_reactions_pkey PRIMARY KEY (comment_id, person_id, emoji),
    CONSTRAINT comment_reactions_comment_id_fkey FOREIGN KEY (comment_id) REFERENCES item_comments(id) ON DELETE CASCADE,
    CONSTRAINT comment_reactions_person_id_fkey FOREIGN KEY (person_id) REFERENCES people(id) ON DELETE CASCADE
);

CREATE TABLE item_attachments (
    id uuid NOT NULL,
    item_id uuid NOT NULL,
    uploaded_by uuid NOT NULL,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    comment_id bigint,
    draft boolean DEFAULT false NOT NULL,
    deleted_at timestamp with time zone,
    deleted_by uuid,
    CONSTRAINT item_attachments_pkey PRIMARY KEY (item_id, id),
    CONSTRAINT item_attachments_comment_id_fkey FOREIGN KEY (comment_id) REFERENCES item_comments(id) ON DELETE SET NULL,
    CONSTRAINT item_attachments_deleted_by_fkey FOREIGN KEY (deleted_by) REFERENCES people(id) ON DELETE SET NULL,
    CONSTRAINT item_attachments_item_id_fkey FOREIGN KEY (item_id) REFERENCES work_items(id) ON DELETE CASCADE,
    CONSTRAINT item_attachments_uploaded_by_fkey FOREIGN KEY (uploaded_by) REFERENCES people(id),
    CONSTRAINT item_attachments_id_fkey FOREIGN KEY (id) REFERENCES files(id)
);
CREATE INDEX item_attachments_comment ON item_attachments (comment_id) WHERE (comment_id IS NOT NULL);
CREATE INDEX item_attachments_draft ON item_attachments (created_at) WHERE draft;
CREATE INDEX item_attachments_item ON item_attachments (item_id);
CREATE INDEX item_attachments_file ON item_attachments (id);

CREATE TABLE item_field_values (
    project_id uuid NOT NULL,
    item_id uuid NOT NULL,
    field_id uuid NOT NULL,
    value text[] NOT NULL,
    CONSTRAINT item_field_values_value_check CHECK ((cardinality(value) > 0)),
    CONSTRAINT item_field_values_pkey PRIMARY KEY (item_id, field_id),
    CONSTRAINT item_field_values_project_id_field_id_fkey FOREIGN KEY (project_id, field_id) REFERENCES project_fields(project_id, id) ON DELETE CASCADE,
    CONSTRAINT item_field_values_project_id_item_id_fkey FOREIGN KEY (project_id, item_id) REFERENCES work_items(project_id, id) ON DELETE CASCADE
);
CREATE INDEX item_field_values_field ON item_field_values (project_id, field_id);

CREATE TABLE item_former_keys (
    project_id uuid NOT NULL,
    number bigint NOT NULL,
    item_id uuid NOT NULL,
    moved_at timestamp with time zone DEFAULT now() NOT NULL,
    CONSTRAINT item_former_keys_pkey PRIMARY KEY (project_id, number),
    CONSTRAINT item_former_keys_item_id_fkey FOREIGN KEY (item_id) REFERENCES work_items(id) ON DELETE CASCADE,
    CONSTRAINT item_former_keys_project_id_fkey FOREIGN KEY (project_id) REFERENCES projects(id) ON DELETE CASCADE
);
CREATE INDEX item_former_keys_item ON item_former_keys (item_id);

CREATE TABLE item_labels (
    project_id uuid NOT NULL,
    item_id uuid NOT NULL,
    label_id uuid NOT NULL,
    CONSTRAINT item_labels_pkey PRIMARY KEY (item_id, label_id),
    CONSTRAINT item_labels_project_id_item_id_fkey FOREIGN KEY (project_id, item_id) REFERENCES work_items(project_id, id) ON DELETE CASCADE,
    CONSTRAINT item_labels_project_id_label_id_fkey FOREIGN KEY (project_id, label_id) REFERENCES labels(project_id, id) ON DELETE CASCADE
);
CREATE INDEX item_labels_label ON item_labels (label_id);

CREATE TABLE item_links (
    id uuid DEFAULT gen_random_uuid() NOT NULL,
    item_id uuid NOT NULL,
    title text,
    url text NOT NULL,
    added_by uuid NOT NULL,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    CONSTRAINT item_links_title_check CHECK (((length(title) >= 1) AND (length(title) <= 200))),
    CONSTRAINT item_links_url_check CHECK (((octet_length(url) >= 1) AND (octet_length(url) <= 2048))),
    CONSTRAINT item_links_item_id_url_key UNIQUE (item_id, url),
    CONSTRAINT item_links_pkey PRIMARY KEY (id),
    CONSTRAINT item_links_added_by_fkey FOREIGN KEY (added_by) REFERENCES people(id),
    CONSTRAINT item_links_item_id_fkey FOREIGN KEY (item_id) REFERENCES work_items(id) ON DELETE CASCADE
);

CREATE TABLE item_merge_rules (
    item_id uuid NOT NULL,
    set_by uuid NOT NULL,
    CONSTRAINT item_merge_rules_pkey PRIMARY KEY (item_id),
    CONSTRAINT item_merge_rules_item_id_fkey FOREIGN KEY (item_id) REFERENCES work_items(id) ON DELETE CASCADE,
    CONSTRAINT item_merge_rules_set_by_fkey FOREIGN KEY (set_by) REFERENCES people(id) ON DELETE CASCADE
);
CREATE INDEX item_merge_rules_set_by ON item_merge_rules (set_by);

CREATE TABLE item_relations (
    id uuid DEFAULT gen_random_uuid() NOT NULL,
    project_id uuid NOT NULL,
    source_id uuid NOT NULL,
    target_id uuid NOT NULL,
    kind text NOT NULL,
    duplicate_item_id uuid,
    target_project_id uuid NOT NULL,
    CONSTRAINT item_relations_check CHECK ((source_id <> target_id)),
    CONSTRAINT item_relations_check1 CHECK (((kind <> ALL (ARRAY['related'::text, 'duplicate'::text])) OR (source_id < target_id))),
    CONSTRAINT item_relations_check2 CHECK (((duplicate_item_id IS NULL) OR ((kind = 'duplicate'::text) AND ((duplicate_item_id = source_id) OR (duplicate_item_id = target_id))))),
    CONSTRAINT item_relations_kind_check CHECK ((kind = ANY (ARRAY['blocks'::text, 'implements'::text, 'related'::text, 'duplicate'::text, 'parent'::text]))),
    CONSTRAINT item_relations_pkey PRIMARY KEY (id),
    CONSTRAINT item_relations_source_id_target_id_kind_key UNIQUE (source_id, target_id, kind),
    CONSTRAINT item_relations_project_id_fkey FOREIGN KEY (project_id) REFERENCES projects(id) ON DELETE CASCADE,
    CONSTRAINT item_relations_project_id_source_id_fkey FOREIGN KEY (project_id, source_id) REFERENCES work_items(project_id, id) ON DELETE CASCADE,
    CONSTRAINT item_relations_target_project_id_fkey FOREIGN KEY (target_project_id) REFERENCES projects(id) ON DELETE CASCADE,
    CONSTRAINT item_relations_target_project_id_target_id_fkey FOREIGN KEY (target_project_id, target_id) REFERENCES work_items(project_id, id) ON DELETE CASCADE
);
CREATE INDEX item_relations_target ON item_relations (target_id);
CREATE UNIQUE INDEX work_item_single_parent ON item_relations (source_id) WHERE (kind = 'parent'::text);

CREATE TABLE item_reminders (
    item_id uuid NOT NULL,
    kind text NOT NULL,
    due_on date NOT NULL,
    sent_at timestamp with time zone DEFAULT now() NOT NULL,
    person_id uuid NOT NULL,
    CONSTRAINT item_reminders_kind_check CHECK ((kind = ANY (ARRAY['due soon'::text, 'overdue'::text]))),
    CONSTRAINT item_reminders_pkey PRIMARY KEY (item_id, person_id, kind, due_on),
    CONSTRAINT item_reminders_item_id_fkey FOREIGN KEY (item_id) REFERENCES work_items(id) ON DELETE CASCADE,
    CONSTRAINT item_reminders_person_id_fkey FOREIGN KEY (person_id) REFERENCES people(id) ON DELETE CASCADE
);

CREATE TABLE item_text_versions (
    id bigint GENERATED ALWAYS AS IDENTITY,
    item_id uuid NOT NULL,
    comment_id bigint,
    version integer NOT NULL,
    body text NOT NULL,
    edited_by uuid NOT NULL,
    edited_at timestamp with time zone DEFAULT now() NOT NULL,
    CONSTRAINT item_text_versions_version_check CHECK ((version >= 1)),
    CONSTRAINT item_text_versions_pkey PRIMARY KEY (id),
    CONSTRAINT item_text_versions_comment_id_fkey FOREIGN KEY (comment_id) REFERENCES item_comments(id) ON DELETE CASCADE,
    CONSTRAINT item_text_versions_edited_by_fkey FOREIGN KEY (edited_by) REFERENCES people(id),
    CONSTRAINT item_text_versions_item_id_fkey FOREIGN KEY (item_id) REFERENCES work_items(id) ON DELETE CASCADE
);
CREATE INDEX item_text_versions_comment ON item_text_versions (comment_id) WHERE (comment_id IS NOT NULL);
CREATE UNIQUE INDEX item_text_versions_text ON item_text_versions (item_id, comment_id, version) NULLS NOT DISTINCT;

CREATE TABLE item_text_version_files (
    version_id bigint NOT NULL,
    file_id uuid NOT NULL,
    placement text NOT NULL,
    CONSTRAINT item_text_version_files_pkey PRIMARY KEY (version_id, file_id),
    CONSTRAINT item_text_version_files_file_id_fkey FOREIGN KEY (file_id) REFERENCES files(id),
    CONSTRAINT item_text_version_files_version_id_fkey FOREIGN KEY (version_id) REFERENCES item_text_versions(id) ON DELETE CASCADE
);
CREATE INDEX item_text_version_files_file ON item_text_version_files (file_id);

CREATE TABLE item_watchers (
    item_id uuid NOT NULL,
    person_id uuid NOT NULL,
    watching boolean NOT NULL,
    CONSTRAINT item_watchers_pkey PRIMARY KEY (item_id, person_id),
    CONSTRAINT item_watchers_item_id_fkey FOREIGN KEY (item_id) REFERENCES work_items(id) ON DELETE CASCADE,
    CONSTRAINT item_watchers_person_id_fkey FOREIGN KEY (person_id) REFERENCES people(id) ON DELETE CASCADE
);

-- area: codehosts
CREATE TABLE code_host_objects (
    id bigint GENERATED ALWAYS AS IDENTITY,
    host text NOT NULL,
    repository_id bigint NOT NULL,
    kind text NOT NULL,
    ref text NOT NULL,
    number bigint GENERATED ALWAYS AS (
CASE
    WHEN (kind = ANY (ARRAY['issue'::text, 'pull_request'::text])) THEN (ref)::bigint
    ELSE NULL::bigint
END) STORED,
    title text DEFAULT ''::text NOT NULL,
    state text DEFAULT ''::text NOT NULL,
    source_updated_at timestamp with time zone,
    CONSTRAINT code_host_objects_repository_id_check CHECK ((repository_id > 0)),
    CONSTRAINT code_host_objects_host_repository_id_kind_ref_key UNIQUE (host, repository_id, kind, ref),
    CONSTRAINT code_host_objects_pkey PRIMARY KEY (id)
);
CREATE UNIQUE INDEX code_host_objects_number ON code_host_objects (host, repository_id, number) WHERE (number IS NOT NULL);

CREATE TABLE item_activities (
    id bigint GENERATED ALWAYS AS IDENTITY,
    item_id uuid NOT NULL,
    actor uuid NOT NULL,
    field text NOT NULL,
    old_value text,
    new_value text NOT NULL,
    at timestamp with time zone DEFAULT now() NOT NULL,
    via text DEFAULT COALESCE(current_setting('app.via'::text, true), ''::text) NOT NULL,
    mentions uuid[] DEFAULT '{}'::uuid[] NOT NULL,
    on_behalf_of uuid,
    comment_id bigint,
    code_object_id bigint,
    CONSTRAINT item_activities_comment_row CHECK (((field <> 'comment'::text) OR (comment_id IS NOT NULL))),
    CONSTRAINT item_activities_via_check CHECK (((via = ANY (ARRAY[''::text, 'slack'::text, 'pilot'::text, 'merge'::text, 'import'::text, 'mention'::text, 'restore'::text])) OR (via ~~ 'app:_%'::text))),
    CONSTRAINT item_activities_pkey PRIMARY KEY (id),
    CONSTRAINT item_activities_actor_fkey FOREIGN KEY (actor) REFERENCES people(id),
    CONSTRAINT item_activities_code_object_id_fkey FOREIGN KEY (code_object_id) REFERENCES code_host_objects(id) ON DELETE SET NULL,
    CONSTRAINT item_activities_comment_id_fkey FOREIGN KEY (comment_id) REFERENCES item_comments(id) ON DELETE CASCADE,
    CONSTRAINT item_activities_item_id_fkey FOREIGN KEY (item_id) REFERENCES work_items(id) ON DELETE CASCADE,
    CONSTRAINT item_activities_on_behalf_of_fkey FOREIGN KEY (on_behalf_of) REFERENCES people(id) ON DELETE SET NULL
);
CREATE INDEX item_activities_at ON item_activities (at);
CREATE INDEX item_activities_code_object ON item_activities (code_object_id) WHERE (code_object_id IS NOT NULL);
CREATE INDEX item_activities_comment ON item_activities (comment_id) WHERE (comment_id IS NOT NULL);
CREATE INDEX item_activities_comments ON item_activities (item_id) WHERE (field = 'comment'::text);
CREATE INDEX item_activities_latest ON item_activities (item_id, at DESC, id DESC);

-- area: projects
CREATE TABLE seen_changes (
    person_id uuid NOT NULL,
    activity_id bigint NOT NULL,
    place text NOT NULL,
    at timestamp with time zone DEFAULT now() NOT NULL,
    CONSTRAINT seen_changes_place_check CHECK ((place = ANY (ARRAY['item'::text, 'read'::text]))),
    CONSTRAINT seen_changes_pkey PRIMARY KEY (person_id, activity_id),
    CONSTRAINT seen_changes_activity_id_fkey FOREIGN KEY (activity_id) REFERENCES item_activities(id) ON DELETE CASCADE,
    CONSTRAINT seen_changes_person_id_fkey FOREIGN KEY (person_id) REFERENCES people(id) ON DELETE CASCADE
);
CREATE INDEX seen_changes_at ON seen_changes (at);

-- migrate: down
DROP TABLE seen_changes,
 item_activities,
 code_host_objects,
 item_watchers,
 item_text_version_files,
 item_text_versions,
 item_reminders,
 item_relations,
 item_merge_rules,
 item_links,
 item_labels,
 item_former_keys,
 item_field_values,
 item_attachments,
 comment_reactions,
 item_comments,
 item_assignees,
 work_items,
 saved_view_choices,
 saved_views,
 missing_files,
 item_templates,
 files,
 discarded_files;
DROP EXTENSION pg_trgm;
