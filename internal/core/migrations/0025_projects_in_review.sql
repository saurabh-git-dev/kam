-- description: Every project gets an In Review status, started, right after In Progress
-- migrate: up
-- A project that already has a status by that name keeps it. The new one follows the project's In Progress, or its
-- last started status.
WITH target AS (
 SELECT p.id AS project_id,
  coalesce((SELECT s.position FROM project_states s WHERE s.project_id=p.id AND lower(s.name)='in progress' LIMIT 1),
   (SELECT max(s.position) FROM project_states s WHERE s.project_id=p.id AND s.state_group='started'),
   (SELECT max(s.position) FROM project_states s WHERE s.project_id=p.id AND s.state_group IN ('backlog','unstarted')),
   -1) AS after
 FROM projects p
 WHERE NOT EXISTS(SELECT 1 FROM project_states s WHERE s.project_id=p.id AND lower(s.name)='in review')
), moved AS (
 UPDATE project_states s SET position=s.position+1 FROM target t WHERE s.project_id=t.project_id AND s.position>t.after
)
INSERT INTO project_states(project_id,name,state_group,position,icon,color)
SELECT t.project_id,'In Review','started',t.after+1,'review','#7c3aed' FROM target t;

-- migrate: down
-- Items in a status that goes away move to the status before it, so nothing is lost.
WITH added AS (
 SELECT s.id,s.project_id,s.position FROM project_states s
 WHERE s.name='In Review' AND s.icon='review' AND s.color='#7c3aed' AND s.state_group='started'
), back AS (
 SELECT a.id,(SELECT b.id FROM project_states b WHERE b.project_id=a.project_id AND b.id<>a.id
  ORDER BY (b.position<a.position) DESC,abs(b.position-a.position) LIMIT 1) AS to_id FROM added a
), moved AS (
 UPDATE work_items w SET state_id=b.to_id FROM back b WHERE w.state_id=b.id AND b.to_id IS NOT NULL
)
DELETE FROM project_states s USING back b WHERE s.id=b.id AND b.to_id IS NOT NULL;
