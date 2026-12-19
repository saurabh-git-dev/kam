-- description: Keys that work items had before they moved to another project, so the old key still leads to them
-- migrate: up
CREATE TABLE item_former_keys (
 project_id uuid NOT NULL REFERENCES projects(id) ON DELETE CASCADE,
 number bigint NOT NULL,
 item_id uuid NOT NULL REFERENCES work_items(id) ON DELETE CASCADE,
 moved_at timestamptz NOT NULL DEFAULT now(),
 PRIMARY KEY (project_id, number)
);
CREATE INDEX item_former_keys_item ON item_former_keys (item_id);

-- The item a key such as ATL-12 stands for: the one with that key now, else the one that had it before it moved.
CREATE OR REPLACE FUNCTION item_by_key(project_key text, item_number bigint) RETURNS uuid
    LANGUAGE sql STABLE
    AS $$
 SELECT coalesce(
  (SELECT w.id FROM work_items w JOIN projects p ON p.id=w.project_id WHERE p.key=project_key AND w.number=item_number),
  (SELECT f.item_id FROM item_former_keys f JOIN projects p ON p.id=f.project_id WHERE p.key=project_key AND f.number=item_number))
$$;
-- The status a moved item takes in another project: the one of the same name, else the first of the same group, else
-- the first.
CREATE OR REPLACE FUNCTION moved_state(state uuid, project uuid) RETURNS uuid
    LANGUAGE sql STABLE
    AS $$
 SELECT t.id FROM project_states t LEFT JOIN project_states s ON s.id=state
 WHERE t.project_id=project
 ORDER BY lower(t.name)=lower(s.name) DESC NULLS LAST,t.state_group=s.state_group DESC NULLS LAST,t.position,t.id LIMIT 1
$$;
-- migrate: down
DROP FUNCTION IF EXISTS moved_state;
DROP FUNCTION IF EXISTS item_by_key;
DROP TABLE IF EXISTS item_former_keys;
