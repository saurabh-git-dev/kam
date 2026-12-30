-- Moving a work item to another project. It keeps its id, gets the next number there, and its old key
-- stays in item_former_keys, so that links to it still lead to it.

-- name: MoveTargets :many
SELECT p.key,p.name FROM projects p
WHERE p.key<>sqlc.arg(key)::text AND p.archived_at IS NULL AND project_can(p.id,sqlc.arg(actor)::uuid,'items.write',false)
ORDER BY lower(p.name),p.key;

-- name: MoveSource :one
-- The item to move and where it goes, locked. Both projects need the right to change work.
SELECT w.id,w.number,p.id AS from_project,p.key AS from_key,t.id AS to_project,t.key AS to_key,
 EXISTS(SELECT 1 FROM project_states s WHERE s.id=sqlc.arg(state_id)::uuid AND s.project_id=t.id)::boolean AS state_fits
FROM work_items w JOIN projects p ON p.id=w.project_id JOIN projects t ON t.key=sqlc.arg(target)::text
WHERE p.key=sqlc.arg(key)::text AND w.id=sqlc.arg(item_id)::uuid AND w.archived_at IS NULL AND t.id<>p.id AND t.archived_at IS NULL
 AND project_can(p.id,sqlc.arg(actor)::uuid,'items.write',false) AND project_can(t.id,sqlc.arg(actor)::uuid,'items.write',false)
FOR UPDATE OF w;

-- name: MoveChoices :many
-- What the dialog offers in the target, with what fits the item now picked, and what does not carry over. Look is
-- the colour and icon of a status or label, and detail a status's group, for the pickers.
WITH item AS (
 SELECT w.* FROM work_items w JOIN projects p ON p.id=w.project_id
 WHERE p.key=sqlc.arg(key)::text AND w.id=sqlc.arg(item_id)::uuid AND project_can(p.id,sqlc.arg(actor)::uuid,'items.write',false)
), target AS (
 SELECT t.id FROM projects t WHERE t.key=sqlc.arg(target)::text AND t.archived_at IS NULL AND project_can(t.id,sqlc.arg(actor)::uuid,'items.write',false)
), state AS (
 SELECT moved_state(i.state_id,t.id) AS id FROM item i,target t
)
SELECT 'state'::text AS kind,s.id,s.name,(s.id=(SELECT id FROM state))::boolean AS picked,s.position::int AS position,
 s.color::text AS color,s.icon::text AS icon,s.state_group::text AS detail
FROM project_states s JOIN target t ON t.id=s.project_id WHERE EXISTS(SELECT 1 FROM item)
UNION ALL
SELECT 'label',l.id,l.name,EXISTS(SELECT 1 FROM item i JOIN item_labels x ON x.item_id=i.id JOIN labels o ON o.id=x.label_id WHERE lower(o.name)=lower(l.name)),l.position,l.color,l.icon,''
FROM labels l JOIN target t ON t.id=l.project_id WHERE EXISTS(SELECT 1 FROM item)
UNION ALL
SELECT 'person',u.id,u.name,EXISTS(SELECT 1 FROM item i JOIN item_assignees a ON a.item_id=i.id WHERE a.person_id=u.id),0,'','',''
FROM people u,target t WHERE u.active AND u.kind='person' AND NOT u.machine AND project_can(t.id,u.id,'project.read',false) AND EXISTS(SELECT 1 FROM item)
UNION ALL
SELECT 'cycle',c.id,c.name,false,0,'','','' FROM cycles c JOIN target t ON t.id=c.project_id WHERE c.ends_on>=current_date AND EXISTS(SELECT 1 FROM item)
UNION ALL
SELECT 'module',m.id,m.name,false,0,'','','' FROM modules m JOIN target t ON t.id=m.project_id WHERE EXISTS(SELECT 1 FROM item)
UNION ALL
SELECT 'dropped',o.id,'Label "'||o.name||'"',false,0,'','','' FROM item i JOIN item_labels x ON x.item_id=i.id JOIN labels o ON o.id=x.label_id
WHERE NOT EXISTS(SELECT 1 FROM labels l JOIN target t ON t.id=l.project_id WHERE lower(l.name)=lower(o.name))
UNION ALL
SELECT 'dropped',f.id,'Field "'||f.name||'"',false,0,'','','' FROM item i JOIN item_field_values v ON v.item_id=i.id JOIN project_fields f ON f.id=v.field_id
WHERE NOT EXISTS(SELECT 1 FROM project_fields g JOIN target t ON t.id=g.project_id WHERE lower(g.name)=lower(f.name) AND g.kind=f.kind AND g.archived_at IS NULL)
UNION ALL
SELECT 'dropped',c.id,'Cycle "'||c.name||'"',false,0,'','','' FROM item i JOIN cycles c ON c.id=i.cycle_id WHERE EXISTS(SELECT 1 FROM target)
UNION ALL
SELECT 'dropped',m.id,'Module "'||m.name||'"',false,0,'','','' FROM item i JOIN modules m ON m.id=i.module_id WHERE EXISTS(SELECT 1 FROM target)
UNION ALL
SELECT 'dropped',r.id,'Parent'||CASE WHEN project_can(o.id,sqlc.arg(actor)::uuid,'project.read',false) THEN ' '||o.key||'-'||w.number ELSE '' END,false,0,'','',''
FROM item i JOIN item_relations r ON r.source_id=i.id AND r.kind='parent' JOIN work_items w ON w.id=r.target_id JOIN projects o ON o.id=w.project_id JOIN target t ON t.id<>o.id
UNION ALL
SELECT 'unwatched',u.id,u.name,false,0,'','','' FROM item i CROSS JOIN LATERAL item_followers(i.id) f JOIN people u ON u.id=f.person_id,target t
WHERE NOT project_can(t.id,u.id,'project.read',false)
UNION ALL
SELECT 'children','00000000-0000-0000-0000-000000000000'::uuid,count(*)::text,false,0,'','','' FROM item i JOIN item_relations r ON r.target_id=i.id AND r.kind='parent' JOIN work_items c ON c.id=r.source_id AND c.project_id=i.project_id
UNION ALL
SELECT 'relations','00000000-0000-0000-0000-000000000000'::uuid,count(*)::text,false,0,'','','' FROM item i JOIN item_relations r ON i.id IN (r.source_id,r.target_id)
WHERE r.kind<>'parent'
ORDER BY 1,5,3;

-- name: MovingItems :many
WITH RECURSIVE tree(id) AS (
 SELECT sqlc.arg(item_id)::uuid
 UNION
 SELECT r.source_id FROM tree t JOIN item_relations r ON r.target_id=t.id AND r.kind='parent'
 JOIN work_items c ON c.id=r.source_id AND c.project_id=sqlc.arg(from_project)::uuid
 WHERE sqlc.arg(with_children)::boolean
)
SELECT id FROM tree;

-- name: UnlinkFamily :exec
-- A parent and its sub-items are in one project, so the parent links go whose other end neither moves nor is there already.
DELETE FROM item_relations r USING work_items w
WHERE r.kind='parent' AND (r.source_id=ANY(sqlc.arg(item_ids)::uuid[]) OR r.target_id=ANY(sqlc.arg(item_ids)::uuid[]))
 AND w.id IN (r.source_id,r.target_id) AND w.id<>ALL(sqlc.arg(item_ids)::uuid[]) AND w.project_id<>sqlc.arg(to_project)::uuid;

-- name: DropRelations :exec
-- Skip relations: every link of the moving items goes, except the parent links among them.
DELETE FROM item_relations r
WHERE (r.source_id=ANY(sqlc.arg(item_ids)::uuid[]) OR r.target_id=ANY(sqlc.arg(item_ids)::uuid[]))
 AND NOT (r.kind='parent' AND r.source_id=ANY(sqlc.arg(item_ids)::uuid[]) AND r.target_id=ANY(sqlc.arg(item_ids)::uuid[]));

-- name: MoveItemsTo :many
-- One statement, because labels, fields and relations point at the item's project and are checked at its end.
-- The chosen item takes the status, labels, cycle and module given; its sub-items take what has the same name.
WITH moving AS (
 SELECT w.id,w.number,w.state_id,w.rank,(w.id=sqlc.arg(item_id)::uuid) AS chosen FROM work_items w
 WHERE w.id=ANY(sqlc.arg(item_ids)::uuid[]) AND w.project_id=sqlc.arg(from_project)::uuid
), counter AS (
 INSERT INTO project_counters(project_id,last_number) SELECT sqlc.arg(to_project)::uuid,count(*) FROM moving
 ON CONFLICT(project_id) DO UPDATE SET last_number=project_counters.last_number+excluded.last_number RETURNING last_number
), numbered AS (
 SELECT m.id,m.number AS old_number,m.chosen,
  (SELECT last_number FROM counter)-(SELECT count(*) FROM moving)+row_number() OVER (ORDER BY m.chosen DESC,m.number) AS new_number,
  CASE WHEN m.chosen THEN sqlc.arg(state_id)::uuid ELSE moved_state(m.state_id,sqlc.arg(to_project)::uuid) END AS state_id,
  CASE WHEN m.chosen THEN sqlc.narg(cycle_id)::uuid END AS cycle_id,
  CASE WHEN m.chosen THEN sqlc.narg(module_id)::uuid END AS module_id
 FROM moving m
), moved AS (
 UPDATE work_items w SET project_id=sqlc.arg(to_project)::uuid,number=n.new_number,state_id=n.state_id,cycle_id=n.cycle_id,module_id=n.module_id,
  completed_at=CASE WHEN s.state_group='completed' THEN coalesce(w.completed_at,now()) END,
  snoozed_until=CASE WHEN s.state_group NOT IN ('completed','cancelled') THEN w.snoozed_until END,
  rank=floor(coalesce((SELECT max(o.rank) FROM work_items o WHERE o.project_id=sqlc.arg(to_project)::uuid),0))+n.new_number-(SELECT min(x.new_number) FROM numbered x)+1,
  updated_at=now()
 FROM numbered n JOIN project_states s ON s.id=n.state_id AND s.project_id=sqlc.arg(to_project)::uuid WHERE w.id=n.id RETURNING w.id
), relations AS (
 UPDATE item_relations r SET
  project_id=CASE WHEN r.source_id IN (SELECT id FROM numbered) THEN sqlc.arg(to_project)::uuid ELSE r.project_id END,
  target_project_id=CASE WHEN r.target_id IN (SELECT id FROM numbered) THEN sqlc.arg(to_project)::uuid ELSE r.target_project_id END
 WHERE r.source_id IN (SELECT id FROM numbered) OR r.target_id IN (SELECT id FROM numbered)
), old_labels AS (
 DELETE FROM item_labels l USING numbered n WHERE l.item_id=n.id RETURNING l.item_id,l.label_id
), new_labels AS (
 INSERT INTO item_labels(project_id,item_id,label_id)
 SELECT sqlc.arg(to_project)::uuid,n.id,l.id FROM numbered n JOIN labels l ON l.project_id=sqlc.arg(to_project)::uuid
 WHERE CASE WHEN n.chosen THEN l.id=ANY(sqlc.arg(label_ids)::uuid[])
  ELSE EXISTS(SELECT 1 FROM old_labels o JOIN labels x ON x.id=o.label_id WHERE o.item_id=n.id AND lower(x.name)=lower(l.name)) END
), old_fields AS (
 DELETE FROM item_field_values v USING numbered n WHERE v.item_id=n.id RETURNING v.item_id,v.field_id,v.value
), new_fields AS (
 INSERT INTO item_field_values(project_id,item_id,field_id,value)
 SELECT sqlc.arg(to_project)::uuid,o.item_id,g.id,x.value FROM old_fields o JOIN project_fields f ON f.id=o.field_id
 JOIN project_fields g ON g.project_id=sqlc.arg(to_project)::uuid AND lower(g.name)=lower(f.name) AND g.kind=f.kind AND g.archived_at IS NULL
 -- A choice is stored as the id of an option, so it becomes the option of the same name there.
 CROSS JOIN LATERAL (SELECT CASE WHEN f.kind IN ('choice','choices') THEN ARRAY(
   SELECT b.id::text FROM unnest(o.value) v JOIN project_field_options a ON a.id::text=v JOIN project_field_options b ON b.field_id=g.id AND lower(b.name)=lower(a.name))
  ELSE o.value END AS value) x
 WHERE cardinality(x.value)>0
), imported AS (
 UPDATE imported_items i SET project_id=sqlc.arg(to_project)::uuid FROM numbered n WHERE i.item_id=n.id
), former AS (
 INSERT INTO item_former_keys(project_id,number,item_id) SELECT sqlc.arg(from_project)::uuid,n.old_number,n.id FROM numbered n
), logged AS (
 INSERT INTO item_activities(item_id,actor_id,field,old_value,new_value)
 SELECT n.id,sqlc.arg(actor)::uuid,'moved',sqlc.arg(from_key)::text||'-'||n.old_number::text,sqlc.arg(to_key)::text||'-'||n.new_number::text FROM numbered n
)
SELECT n.id,n.old_number,n.new_number::bigint AS new_number FROM numbered n JOIN moved USING(id) ORDER BY n.new_number;

-- name: ChooseAssignees :exec
-- The chosen item gets the people given who can see the target; sub-items keep those who can.
WITH gone AS (
 DELETE FROM item_assignees a WHERE a.item_id=ANY(sqlc.arg(item_ids)::uuid[])
  AND (a.item_id=sqlc.arg(item_id)::uuid AND NOT a.person_id=ANY(sqlc.arg(assignee_ids)::uuid[])
   OR NOT project_can(sqlc.arg(to_project)::uuid,a.person_id,'project.read',false))
)
INSERT INTO item_assignees(item_id,person_id)
SELECT sqlc.arg(item_id)::uuid,u.id FROM people u
WHERE u.id=ANY(sqlc.arg(assignee_ids)::uuid[]) AND u.active AND project_can(sqlc.arg(to_project)::uuid,u.id,'project.read',false)
ON CONFLICT DO NOTHING;

-- name: DropWatchers :many
WITH gone AS (
 DELETE FROM item_watchers o
 WHERE o.item_id=ANY(sqlc.arg(item_ids)::uuid[]) AND NOT project_can(sqlc.arg(to_project)::uuid,o.person_id,'project.read',false)
 RETURNING o.person_id
)
SELECT DISTINCT u.name FROM gone g JOIN people u ON u.id=g.person_id ORDER BY u.name;

-- name: MovedItemKey :one
SELECT p.key,w.number,w.id FROM work_items w JOIN projects p ON p.id=w.project_id
WHERE w.id=item_by_key(sqlc.arg(key)::text,sqlc.arg(number)::bigint) AND project_can(p.id,sqlc.arg(actor)::uuid,'project.read',false);
