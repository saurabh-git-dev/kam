-- description: The tables of imports from other tools
-- migrate: up
-- Imports of items from other tools.

CREATE TABLE item_imports (
    id uuid DEFAULT gen_random_uuid() PRIMARY KEY,
    project_id uuid NOT NULL REFERENCES projects(id) ON DELETE CASCADE,
    started_by uuid NOT NULL REFERENCES people(id),
    source text NOT NULL,
    label text DEFAULT '' NOT NULL,
    phase text DEFAULT 'fetching' NOT NULL,
    found integer DEFAULT 0 NOT NULL,
    done integer DEFAULT 0 NOT NULL,
    created integer DEFAULT 0 NOT NULL,
    updated integer DEFAULT 0 NOT NULL,
    statuses jsonb DEFAULT '[]'::jsonb NOT NULL,
    mapping jsonb,
    people_missing text[] DEFAULT '{}'::text[] NOT NULL,
    skipped jsonb DEFAULT '[]'::jsonb NOT NULL,
    columns jsonb,
    error text DEFAULT '' NOT NULL,
    stop_asked boolean DEFAULT false NOT NULL,
    started_at timestamp with time zone DEFAULT now() NOT NULL,
    alive_at timestamp with time zone DEFAULT now() NOT NULL,
    finished_at timestamp with time zone,
    inputs jsonb DEFAULT '{}'::jsonb NOT NULL,
    CHECK (length(label) <= 300),
    CHECK (phase IN ('fetching', 'mapping', 'importing', 'done', 'failed', 'stopped')),
    CHECK (source IN ('linear', 'jira', 'github', 'csv'))
);
CREATE UNIQUE INDEX item_imports_one_at_a_time ON item_imports (project_id) WHERE (phase = ANY (ARRAY['fetching'::text, 'mapping'::text, 'importing'::text]));
CREATE INDEX item_imports_project ON item_imports (project_id, started_at DESC);

CREATE TABLE imported_items (
    project_id uuid NOT NULL,
    source text NOT NULL,
    site text NOT NULL,
    source_key text NOT NULL,
    item_id uuid NOT NULL,
    source_url text DEFAULT '' NOT NULL,
    import_id uuid REFERENCES item_imports(id) ON DELETE SET NULL,
    PRIMARY KEY (project_id, source, site, source_key),
    FOREIGN KEY (project_id, item_id) REFERENCES work_items(project_id, id) ON DELETE CASCADE
);
CREATE INDEX imported_items_item ON imported_items (item_id);

CREATE TABLE imported_comments (
    item_id uuid NOT NULL REFERENCES work_items(id) ON DELETE CASCADE,
    source_id text NOT NULL,
    activity_id bigint NOT NULL REFERENCES item_activity(id) ON DELETE CASCADE,
    PRIMARY KEY (item_id, source_id)
);

-- migrate: down
DROP TABLE IF EXISTS imported_comments CASCADE;
DROP TABLE IF EXISTS imported_items CASCADE;
DROP TABLE IF EXISTS item_imports CASCADE;
