-- description: The tables of imports from other tools
-- migrate: up
-- Imports of items from other tools.

CREATE TABLE imported_comments (
    item_id uuid NOT NULL,
    source_id text NOT NULL,
    comment_id bigint NOT NULL,
    CONSTRAINT imported_comments_pkey PRIMARY KEY (item_id, source_id),
    CONSTRAINT imported_comments_comment_id_fkey FOREIGN KEY (comment_id) REFERENCES item_comments(id) ON DELETE CASCADE,
    CONSTRAINT imported_comments_item_id_fkey FOREIGN KEY (item_id) REFERENCES work_items(id) ON DELETE CASCADE
);

CREATE TABLE item_imports (
    id uuid DEFAULT gen_random_uuid() NOT NULL,
    project_id uuid NOT NULL,
    started_by uuid NOT NULL,
    source text NOT NULL,
    label text DEFAULT ''::text NOT NULL,
    phase text DEFAULT 'fetching'::text NOT NULL,
    found integer DEFAULT 0 NOT NULL,
    done integer DEFAULT 0 NOT NULL,
    created integer DEFAULT 0 NOT NULL,
    updated integer DEFAULT 0 NOT NULL,
    statuses jsonb DEFAULT '[]'::jsonb NOT NULL,
    mapping jsonb,
    people_missing text[] DEFAULT '{}'::text[] NOT NULL,
    skipped jsonb DEFAULT '[]'::jsonb NOT NULL,
    columns jsonb,
    error text DEFAULT ''::text NOT NULL,
    stop_asked boolean DEFAULT false NOT NULL,
    started_at timestamp with time zone DEFAULT now() NOT NULL,
    alive_at timestamp with time zone DEFAULT now() NOT NULL,
    finished_at timestamp with time zone,
    inputs jsonb DEFAULT '{}'::jsonb NOT NULL,
    CONSTRAINT item_imports_label_check CHECK ((length(label) <= 300)),
    CONSTRAINT item_imports_phase_check CHECK ((phase = ANY (ARRAY['fetching'::text, 'mapping'::text, 'importing'::text, 'done'::text, 'failed'::text, 'stopped'::text]))),
    CONSTRAINT item_imports_source_check CHECK ((source = ANY (ARRAY['linear'::text, 'jira'::text, 'github'::text, 'csv'::text]))),
    CONSTRAINT item_imports_pkey PRIMARY KEY (id),
    CONSTRAINT item_imports_project_id_fkey FOREIGN KEY (project_id) REFERENCES projects(id) ON DELETE CASCADE,
    CONSTRAINT item_imports_started_by_fkey FOREIGN KEY (started_by) REFERENCES people(id)
);
CREATE UNIQUE INDEX item_imports_one_at_a_time ON item_imports (project_id) WHERE (phase = ANY (ARRAY['fetching'::text, 'mapping'::text, 'importing'::text]));
CREATE INDEX item_imports_project ON item_imports (project_id, started_at DESC);

CREATE TABLE imported_items (
    project_id uuid NOT NULL,
    source text NOT NULL,
    site text NOT NULL,
    source_key text NOT NULL,
    item_id uuid NOT NULL,
    source_url text DEFAULT ''::text NOT NULL,
    import_id uuid,
    CONSTRAINT imported_items_pkey PRIMARY KEY (project_id, source, site, source_key),
    CONSTRAINT imported_items_import_id_fkey FOREIGN KEY (import_id) REFERENCES item_imports(id) ON DELETE SET NULL,
    CONSTRAINT imported_items_project_id_item_id_fkey FOREIGN KEY (project_id, item_id) REFERENCES work_items(project_id, id) ON DELETE CASCADE
);
CREATE INDEX imported_items_item ON imported_items (item_id);

-- migrate: down
DROP TABLE imported_items,
 item_imports,
 imported_comments;
