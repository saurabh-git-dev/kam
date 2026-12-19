-- description: The functions and triggers of projects with their states, labels, fields, modules and cycles
-- migrate: up
CREATE OR REPLACE FUNCTION announce_project(project uuid) RETURNS void
    LANGUAGE sql
    AS $$
 SELECT pg_notify('project_changes',p.key) FROM projects p WHERE p.id=project
$$;

CREATE OR REPLACE FUNCTION default_state_aliases(state_group text) RETURNS text[]
    LANGUAGE sql IMMUTABLE
    AS $$
 SELECT CASE WHEN state_group='started' THEN ARRAY['in progress','open','inprogress','in-progress','progress']::text[]
 ELSE ARRAY[]::text[] END
$$;

CREATE OR REPLACE FUNCTION project_allows(project uuid, actor uuid, wanted text) RETURNS boolean
    LANGUAGE sql STABLE
    AS $$
 SELECT EXISTS(SELECT 1 FROM projects p JOIN members m ON m.person_id=actor
  WHERE p.id=project AND (
   EXISTS(SELECT 1 FROM role_permissions r WHERE r.kind='instance' AND r.role=m.role AND r.permission IN ('*',wanted))
   OR EXISTS(SELECT 1 FROM project_members pm JOIN role_permissions r ON r.kind='project' AND r.role=pm.role AND r.permission=wanted
    WHERE pm.project_id=p.id AND pm.person_id=actor)))
$$;

CREATE OR REPLACE FUNCTION project_can(project uuid, actor uuid, wanted text) RETURNS boolean
    LANGUAGE sql STABLE
    AS $$
 SELECT EXISTS(SELECT 1 FROM projects p JOIN members m ON m.person_id=actor
  WHERE p.id=project AND (p.archived_at IS NULL OR wanted='project.read') AND (
   EXISTS(SELECT 1 FROM role_permissions r WHERE r.kind='instance' AND r.role=m.role AND r.permission IN ('*',wanted))
   OR EXISTS(SELECT 1 FROM project_members pm JOIN role_permissions r ON r.kind='project' AND r.role=pm.role AND r.permission=wanted
    WHERE pm.project_id=p.id AND pm.person_id=actor)))
$$;

CREATE OR REPLACE FUNCTION project_changed() RETURNS trigger
    LANGUAGE plpgsql
    AS $$
BEGIN
 PERFORM announce_project(CASE WHEN TG_OP='DELETE' THEN OLD.project_id ELSE NEW.project_id END);
 RETURN NULL;
END $$;

CREATE OR REPLACE FUNCTION projects_changed() RETURNS trigger
    LANGUAGE plpgsql
    AS $$
BEGIN
 PERFORM announce_project(x.project_id) FROM (SELECT DISTINCT c.project_id FROM changed c) x;
 RETURN NULL;
END $$;

CREATE OR REPLACE TRIGGER announce_delete AFTER DELETE ON cycles REFERENCING OLD TABLE AS changed FOR EACH STATEMENT EXECUTE FUNCTION projects_changed();
CREATE OR REPLACE TRIGGER announce_delete AFTER DELETE ON labels REFERENCING OLD TABLE AS changed FOR EACH STATEMENT EXECUTE FUNCTION projects_changed();
CREATE OR REPLACE TRIGGER announce_delete AFTER DELETE ON modules REFERENCING OLD TABLE AS changed FOR EACH STATEMENT EXECUTE FUNCTION projects_changed();
CREATE OR REPLACE TRIGGER announce_delete AFTER DELETE ON project_fields REFERENCING OLD TABLE AS changed FOR EACH STATEMENT EXECUTE FUNCTION projects_changed();
CREATE OR REPLACE TRIGGER announce_delete AFTER DELETE ON project_members REFERENCING OLD TABLE AS changed FOR EACH STATEMENT EXECUTE FUNCTION projects_changed();
CREATE OR REPLACE TRIGGER announce_delete AFTER DELETE ON project_states REFERENCING OLD TABLE AS changed FOR EACH STATEMENT EXECUTE FUNCTION projects_changed();
CREATE OR REPLACE TRIGGER announce_delete AFTER DELETE ON work_item_relations REFERENCING OLD TABLE AS changed FOR EACH STATEMENT EXECUTE FUNCTION projects_changed();
CREATE OR REPLACE TRIGGER announce_delete AFTER DELETE ON work_items REFERENCING OLD TABLE AS changed FOR EACH STATEMENT EXECUTE FUNCTION projects_changed();
CREATE OR REPLACE TRIGGER announce_insert AFTER INSERT ON cycles REFERENCING NEW TABLE AS changed FOR EACH STATEMENT EXECUTE FUNCTION projects_changed();
CREATE OR REPLACE TRIGGER announce_insert AFTER INSERT ON labels REFERENCING NEW TABLE AS changed FOR EACH STATEMENT EXECUTE FUNCTION projects_changed();
CREATE OR REPLACE TRIGGER announce_insert AFTER INSERT ON modules REFERENCING NEW TABLE AS changed FOR EACH STATEMENT EXECUTE FUNCTION projects_changed();
CREATE OR REPLACE TRIGGER announce_insert AFTER INSERT ON project_fields REFERENCING NEW TABLE AS changed FOR EACH STATEMENT EXECUTE FUNCTION projects_changed();
CREATE OR REPLACE TRIGGER announce_insert AFTER INSERT ON project_members REFERENCING NEW TABLE AS changed FOR EACH STATEMENT EXECUTE FUNCTION projects_changed();
CREATE OR REPLACE TRIGGER announce_insert AFTER INSERT ON project_states REFERENCING NEW TABLE AS changed FOR EACH STATEMENT EXECUTE FUNCTION projects_changed();
CREATE OR REPLACE TRIGGER announce_insert AFTER INSERT ON work_item_relations REFERENCING NEW TABLE AS changed FOR EACH STATEMENT EXECUTE FUNCTION projects_changed();
CREATE OR REPLACE TRIGGER announce_insert AFTER INSERT ON work_items REFERENCING NEW TABLE AS changed FOR EACH STATEMENT EXECUTE FUNCTION projects_changed();
CREATE OR REPLACE TRIGGER announce_update AFTER UPDATE ON cycles REFERENCING NEW TABLE AS changed FOR EACH STATEMENT EXECUTE FUNCTION projects_changed();
CREATE OR REPLACE TRIGGER announce_update AFTER UPDATE ON labels REFERENCING NEW TABLE AS changed FOR EACH STATEMENT EXECUTE FUNCTION projects_changed();
CREATE OR REPLACE TRIGGER announce_update AFTER UPDATE ON modules REFERENCING NEW TABLE AS changed FOR EACH STATEMENT EXECUTE FUNCTION projects_changed();
CREATE OR REPLACE TRIGGER announce_update AFTER UPDATE ON project_fields REFERENCING NEW TABLE AS changed FOR EACH STATEMENT EXECUTE FUNCTION projects_changed();
CREATE OR REPLACE TRIGGER announce_update AFTER UPDATE ON project_members REFERENCING NEW TABLE AS changed FOR EACH STATEMENT EXECUTE FUNCTION projects_changed();
CREATE OR REPLACE TRIGGER announce_update AFTER UPDATE ON project_states REFERENCING NEW TABLE AS changed FOR EACH STATEMENT EXECUTE FUNCTION projects_changed();
CREATE OR REPLACE TRIGGER announce_update AFTER UPDATE ON work_item_relations REFERENCING NEW TABLE AS changed FOR EACH STATEMENT EXECUTE FUNCTION projects_changed();
CREATE OR REPLACE TRIGGER announce_update AFTER UPDATE ON work_items REFERENCING NEW TABLE AS changed FOR EACH STATEMENT EXECUTE FUNCTION projects_changed();

CREATE OR REPLACE FUNCTION seed_labels(pid uuid) RETURNS integer
    LANGUAGE plpgsql
    AS $$
DECLARE d workflow_label_defaults; candidate text; i integer; added integer := 0;
BEGIN
 FOR d IN SELECT * FROM workflow_label_defaults ORDER BY position LOOP
   IF EXISTS(SELECT 1 FROM labels WHERE project_id=pid AND default_key=d.default_key) THEN CONTINUE; END IF;
   candidate := d.name; i := 0;
   WHILE EXISTS(SELECT 1 FROM labels WHERE project_id=pid AND lower(name)=lower(candidate)) LOOP
     i := i+1; candidate := d.name || ' (' || i || ')';
   END LOOP;
   INSERT INTO labels(project_id,name,color,icon,position,default_key)
   VALUES(pid,candidate,d.color,d.icon,d.position,d.default_key);
   added := added+1;
 END LOOP;
 RETURN added;
END $$;

CREATE OR REPLACE FUNCTION seed_state_aliases() RETURNS trigger
    LANGUAGE plpgsql
    AS $$
BEGIN
 IF NEW.aliases IS NULL THEN NEW.aliases=default_state_aliases(NEW.state_group); END IF;
 RETURN NEW;
END $$;

CREATE OR REPLACE TRIGGER default_state_aliases BEFORE INSERT ON project_states FOR EACH ROW EXECUTE FUNCTION seed_state_aliases();

-- migrate: down
DROP TRIGGER IF EXISTS announce_delete ON cycles;
DROP TRIGGER IF EXISTS announce_delete ON labels;
DROP TRIGGER IF EXISTS announce_delete ON modules;
DROP TRIGGER IF EXISTS announce_delete ON project_fields;
DROP TRIGGER IF EXISTS announce_delete ON project_members;
DROP TRIGGER IF EXISTS announce_delete ON project_states;
DROP TRIGGER IF EXISTS announce_delete ON work_item_relations;
DROP TRIGGER IF EXISTS announce_delete ON work_items;
DROP TRIGGER IF EXISTS announce_insert ON cycles;
DROP TRIGGER IF EXISTS announce_insert ON labels;
DROP TRIGGER IF EXISTS announce_insert ON modules;
DROP TRIGGER IF EXISTS announce_insert ON project_fields;
DROP TRIGGER IF EXISTS announce_insert ON project_members;
DROP TRIGGER IF EXISTS announce_insert ON project_states;
DROP TRIGGER IF EXISTS announce_insert ON work_item_relations;
DROP TRIGGER IF EXISTS announce_insert ON work_items;
DROP TRIGGER IF EXISTS announce_update ON cycles;
DROP TRIGGER IF EXISTS announce_update ON labels;
DROP TRIGGER IF EXISTS announce_update ON modules;
DROP TRIGGER IF EXISTS announce_update ON project_fields;
DROP TRIGGER IF EXISTS announce_update ON project_members;
DROP TRIGGER IF EXISTS announce_update ON project_states;
DROP TRIGGER IF EXISTS announce_update ON work_item_relations;
DROP TRIGGER IF EXISTS announce_update ON work_items;
DROP TRIGGER IF EXISTS default_state_aliases ON project_states;
DROP FUNCTION IF EXISTS announce_project;
DROP FUNCTION IF EXISTS default_state_aliases;
DROP FUNCTION IF EXISTS project_allows;
DROP FUNCTION IF EXISTS project_can;
DROP FUNCTION IF EXISTS project_changed;
DROP FUNCTION IF EXISTS projects_changed;
DROP FUNCTION IF EXISTS seed_labels;
DROP FUNCTION IF EXISTS seed_state_aliases;
