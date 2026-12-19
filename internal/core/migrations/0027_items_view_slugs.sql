-- description: A view has a slug made from its name, unique in its project, so a link names it
-- migrate: up
ALTER TABLE saved_views ADD COLUMN slug text;

-- The slug is the name in lowercase letters and digits joined by dashes, or "view" when nothing is left, and a
-- number after it when another view of the project has it. It follows the name when the name changes.
CREATE FUNCTION saved_view_slug() RETURNS trigger
    LANGUAGE plpgsql
    AS $$
DECLARE
 base text;
 candidate text;
 n int := 1;
BEGIN
 IF TG_OP = 'UPDATE' AND NEW.name IS NOT DISTINCT FROM OLD.name AND NEW.slug IS NOT NULL THEN
  RETURN NEW;
 END IF;
 base := trim(both '-' FROM left(trim(both '-' FROM regexp_replace(lower(NEW.name), '[^a-z0-9]+', '-', 'g')), 60));
 base := coalesce(nullif(base, ''), 'view');
 candidate := base;
 WHILE EXISTS (SELECT 1 FROM saved_views WHERE project_id = NEW.project_id AND slug = candidate AND id <> NEW.id) LOOP
  n := n + 1;
  candidate := base || '-' || n;
 END LOOP;
 NEW.slug := candidate;
 RETURN NEW;
END $$;

CREATE TRIGGER saved_view_slug BEFORE INSERT OR UPDATE ON saved_views FOR EACH ROW EXECUTE FUNCTION saved_view_slug();

-- One row at a time, so each slug sees the ones before it. The default view of a project takes the plain name.
DO $$
DECLARE
 v record;
BEGIN
 FOR v IN SELECT id FROM saved_views ORDER BY project_default DESC, (visibility = 'project') DESC, position, id LOOP
  UPDATE saved_views SET slug = NULL WHERE id = v.id;
 END LOOP;
END $$;

ALTER TABLE saved_views ALTER COLUMN slug SET NOT NULL;
CREATE UNIQUE INDEX saved_views_slug ON saved_views (project_id, slug);

-- migrate: down
DROP INDEX IF EXISTS saved_views_slug;
DROP TRIGGER IF EXISTS saved_view_slug ON saved_views;
DROP FUNCTION IF EXISTS saved_view_slug();
ALTER TABLE saved_views DROP COLUMN IF EXISTS slug;
