-- description: Every project has a default view, made with the project and for each project there is
-- migrate: up
-- The default view puts In Progress and In Review in one column, names Done "Completed", hides cancelled statuses,
-- and gives every other status a column of its own. Columns keep the order of their first status.
CREATE OR REPLACE FUNCTION seed_project_view(pid uuid) RETURNS void
    LANGUAGE sql
    AS $$
 WITH s AS (
  SELECT id,name,icon,color,state_group,position,
   CASE lower(name) WHEN 'in review' THEN 'in progress' ELSE lower(name) END AS k
  FROM project_states WHERE project_id=pid
 ), c AS (
  SELECT k,min(position) AS pos,array_agg(id::text ORDER BY position) AS ids,bool_and(state_group='cancelled') AS hide,
   (array_agg(id::text ORDER BY (lower(name)=k) DESC,position))[1] AS id,
   (array_agg(name ORDER BY (lower(name)=k) DESC,position))[1] AS name,
   (array_agg(icon ORDER BY (lower(name)=k) DESC,position))[1] AS icon,
   (array_agg(color ORDER BY (lower(name)=k) DESC,position))[1] AS color
  FROM s GROUP BY k
 )
 INSERT INTO saved_views(project_id,owner_id,name,icon,layout,search,priority,only_mine,visibility,project_default,display)
 SELECT pid,NULL,'All work','layers','board','','',false,'project',true,
  jsonb_build_object('columns',coalesce((SELECT jsonb_agg(jsonb_build_object(
   'id',c.id,
   'name',CASE c.k WHEN 'done' THEN 'Completed' WHEN 'in progress' THEN 'In Progress' ELSE c.name END,
   'icon',c.icon,'color',c.color,'states',to_jsonb(c.ids),'hidden',c.hide) ORDER BY c.pos) FROM c),'[]'::jsonb))
 WHERE NOT EXISTS(SELECT 1 FROM saved_views v WHERE v.project_id=pid AND v.project_default);
$$;

-- A project gets its default view once its first statuses are in, at the end of the statement that adds them.
CREATE OR REPLACE FUNCTION seed_project_views() RETURNS trigger
    LANGUAGE plpgsql
    AS $$
BEGIN
 PERFORM seed_project_view(p) FROM (SELECT DISTINCT project_id AS p FROM added) n;
 RETURN NULL;
END $$;

CREATE OR REPLACE TRIGGER seed_project_view AFTER INSERT ON project_states REFERENCING NEW TABLE AS added
 FOR EACH STATEMENT EXECUTE FUNCTION seed_project_views();

SELECT seed_project_view(p.id) FROM projects p WHERE EXISTS(SELECT 1 FROM project_states s WHERE s.project_id=p.id);

-- migrate: down
DROP TRIGGER IF EXISTS seed_project_view ON project_states;
DROP FUNCTION IF EXISTS seed_project_views();
DROP FUNCTION IF EXISTS seed_project_view(uuid);
DELETE FROM saved_views WHERE project_default;
