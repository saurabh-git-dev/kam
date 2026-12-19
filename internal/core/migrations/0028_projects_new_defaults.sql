-- description: New projects get a Parked label in place of Review, and a default view with a Working On column
-- migrate: up
-- Review is a status of new projects now, so the default labels have Parked in its place. Projects keep the labels
-- they have.
DELETE FROM workflow_label_defaults WHERE default_key = 'review';
INSERT INTO workflow_label_defaults (default_key, name, color, icon, position) VALUES ('parked', 'Parked', '#0d9488', 'moon', 4);

-- The default view of a new project: Backlog, Todo, Working On (In Progress with Review), Completed, and Cancelled
-- hidden. Columns keep the order of their first status. Projects that have their default view keep it.
CREATE OR REPLACE FUNCTION seed_project_view(pid uuid) RETURNS void
    LANGUAGE sql
    AS $$
 WITH s AS (
  SELECT id,name,icon,color,state_group,position,
   CASE lower(name) WHEN 'in review' THEN 'in progress' WHEN 'review' THEN 'in progress' ELSE lower(name) END AS k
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
   'name',CASE c.k WHEN 'done' THEN 'Completed' WHEN 'in progress' THEN 'Working On' ELSE c.name END,
   'icon',c.icon,'color',c.color,'states',to_jsonb(c.ids),'hidden',c.hide) ORDER BY c.pos) FROM c),'[]'::jsonb))
 WHERE NOT EXISTS(SELECT 1 FROM saved_views v WHERE v.project_id=pid AND v.project_default);
$$;

-- migrate: down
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

DELETE FROM workflow_label_defaults WHERE default_key = 'parked';
INSERT INTO workflow_label_defaults (default_key, name, color, icon, position) VALUES ('review', 'Review', '#9333ea', 'review', 4);
