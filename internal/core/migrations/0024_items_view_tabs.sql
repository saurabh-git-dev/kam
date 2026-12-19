-- description: Saved views become tabs: an icon, a place, who sees them, one default per project and each person's own default
-- migrate: up
-- A project's default view has no owner: its managers edit it. Visibility is "private" or "project".
ALTER TABLE saved_views ALTER COLUMN owner_id DROP NOT NULL;
ALTER TABLE saved_views ADD COLUMN icon text DEFAULT 'layers' NOT NULL;
ALTER TABLE saved_views ADD COLUMN "position" integer DEFAULT 0 NOT NULL;
ALTER TABLE saved_views ADD COLUMN visibility text DEFAULT 'private' NOT NULL;
ALTER TABLE saved_views ADD COLUMN project_default boolean DEFAULT false NOT NULL;
ALTER TABLE saved_views ADD COLUMN updated_at timestamp with time zone DEFAULT now() NOT NULL;
UPDATE saved_views SET visibility='project' WHERE shared;
ALTER TABLE saved_views DROP COLUMN shared;
CREATE UNIQUE INDEX saved_views_project_default ON saved_views (project_id) WHERE project_default;
ALTER TABLE saved_views ADD CONSTRAINT saved_views_default_unowned CHECK (NOT project_default OR owner_id IS NULL);
ALTER TABLE saved_views ADD CONSTRAINT saved_views_owned CHECK (project_default OR owner_id IS NOT NULL);

-- The tab that opens first for a person in a project, when they chose one.
CREATE TABLE saved_view_choices (
    project_id uuid NOT NULL REFERENCES projects(id) ON DELETE CASCADE,
    person_id uuid NOT NULL REFERENCES people(id) ON DELETE CASCADE,
    view_id uuid NOT NULL REFERENCES saved_views(id) ON DELETE CASCADE,
    PRIMARY KEY (project_id, person_id)
);

-- migrate: down
DROP TABLE IF EXISTS saved_view_choices;
DELETE FROM saved_views WHERE owner_id IS NULL;
ALTER TABLE saved_views DROP CONSTRAINT IF EXISTS saved_views_owned;
ALTER TABLE saved_views DROP CONSTRAINT IF EXISTS saved_views_default_unowned;
DROP INDEX IF EXISTS saved_views_project_default;
ALTER TABLE saved_views ADD COLUMN shared boolean DEFAULT false NOT NULL;
UPDATE saved_views SET shared=(visibility='project');
ALTER TABLE saved_views ALTER COLUMN shared DROP DEFAULT;
ALTER TABLE saved_views DROP COLUMN updated_at;
ALTER TABLE saved_views DROP COLUMN project_default;
ALTER TABLE saved_views DROP COLUMN visibility;
ALTER TABLE saved_views DROP COLUMN "position";
ALTER TABLE saved_views DROP COLUMN icon;
ALTER TABLE saved_views ALTER COLUMN owner_id SET NOT NULL;
