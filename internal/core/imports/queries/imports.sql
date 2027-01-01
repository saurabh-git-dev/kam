-- Imports from another tracker. Only someone who manages the project may start one, see one or write with one, and
-- only while the project is open. Imported items live in that project, so they have its visibility and no wider.

-- name: ImportProject :one
SELECT p.id,p.name FROM projects p
WHERE p.key=sqlc.arg(key)::text AND project_can(p.id,sqlc.arg(actor)::uuid,'project.manage',false);

-- name: SettleStaleImports :exec
-- A run whose process stopped answering ends here, so that a new one may start.
UPDATE item_imports SET phase='stopped',finished_at=now(),error='kam restarted during the import. Start it again; items brought over already are updated, not doubled.'
WHERE project_id=sqlc.arg(project_id)::uuid AND phase IN ('fetching','mapping','importing') AND alive_at<now()-interval '2 minutes';

-- name: StartImport :one
INSERT INTO item_imports(project_id,started_by,source,label,inputs)
SELECT p.id,sqlc.arg(actor)::uuid,sqlc.arg(source)::text,sqlc.arg(label)::text,sqlc.arg(inputs)::jsonb FROM projects p
WHERE p.id=sqlc.arg(project_id)::uuid AND project_can(p.id,sqlc.arg(actor)::uuid,'project.manage',false)
RETURNING id;

-- name: ImportRuns :many
SELECT i.id,i.source,i.label,
 CASE WHEN i.phase IN ('fetching','mapping','importing') AND i.alive_at<now()-interval '2 minutes' THEN 'stopped' ELSE i.phase END::text AS phase,
 i.found,i.done,i.created,i.updated,i.preview,CASE WHEN i.phase='mapping' THEN i.mapping END::jsonb AS mapping,i.skipped,
 CASE WHEN i.phase IN ('fetching','mapping','importing') AND i.alive_at<now()-interval '2 minutes'
  THEN 'kam restarted during the import. Start it again; items brought over already are updated, not doubled.' ELSE i.error END::text AS error,
 i.stop_asked,i.started_at,i.finished_at,coalesce(nullif(u.name,''),u.email)::text AS started_by,i.inputs
FROM item_imports i JOIN projects p ON p.id=i.project_id JOIN people u ON u.id=i.started_by
WHERE p.key=sqlc.arg(key)::text AND project_can(p.id,sqlc.arg(actor)::uuid,'project.manage',true)
ORDER BY i.started_at DESC LIMIT 5;

-- name: ImportAlive :one
UPDATE item_imports SET alive_at=now(),found=sqlc.arg(found)::int,done=sqlc.arg(done)::int,created=sqlc.arg(created)::int,updated=sqlc.arg(updated)::int
WHERE id=sqlc.arg(id)::uuid
RETURNING phase,stop_asked,mapping;

-- name: SaveImportPreview :exec
-- A run reads its source again when other columns are chosen, so the preview can change while it waits.
UPDATE item_imports SET phase=CASE WHEN phase='fetching' THEN 'mapping' ELSE phase END,alive_at=now(),label=sqlc.arg(label)::text,
 found=sqlc.arg(found)::int,preview=sqlc.arg(preview)::jsonb,skipped=sqlc.arg(skipped)::jsonb
WHERE id=sqlc.arg(id)::uuid AND phase IN ('fetching','mapping','importing');

-- name: FinishItemImport :exec
UPDATE item_imports SET phase=sqlc.arg(phase)::text,error=sqlc.arg(error)::text,skipped=sqlc.arg(skipped)::jsonb,
 done=sqlc.arg(done)::int,created=sqlc.arg(created)::int,updated=sqlc.arg(updated)::int,alive_at=now(),finished_at=now()
WHERE id=sqlc.arg(id)::uuid;

-- name: SaveImportChoices :execrows
-- Saves what the admin chose while the run waits, and with confirm lets it go on. Every status must be one of the
-- project, and every person one who may open it.
UPDATE item_imports i SET mapping=sqlc.arg(mapping)::jsonb,phase=CASE WHEN sqlc.arg(confirm)::boolean THEN 'importing' ELSE i.phase END
FROM projects p
WHERE p.id=i.project_id AND i.id=sqlc.arg(id)::uuid AND i.phase='mapping' AND i.alive_at>=now()-interval '2 minutes' AND p.key=sqlc.arg(key)::text AND project_can(p.id,sqlc.arg(actor)::uuid,'project.manage',false)
 AND NOT EXISTS(SELECT 1 FROM jsonb_each_text(sqlc.arg(mapping)::jsonb->'statuses') m
  WHERE NOT EXISTS(SELECT 1 FROM project_states s WHERE s.project_id=p.id AND s.id::text=m.value))
 AND NOT EXISTS(SELECT 1 FROM jsonb_each_text(sqlc.arg(mapping)::jsonb->'people') m WHERE m.value IS NOT NULL
  AND NOT EXISTS(SELECT 1 FROM people u WHERE u.id::text=m.value AND u.active AND u.kind='person' AND NOT u.machine AND project_can(p.id,u.id,'project.read',false)));

-- name: WaitingImport :one
SELECT i.project_id,i.preview FROM item_imports i JOIN projects p ON p.id=i.project_id
WHERE i.id=sqlc.arg(id)::uuid AND i.phase='mapping' AND i.alive_at>=now()-interval '2 minutes' AND i.preview IS NOT NULL
 AND p.key=sqlc.arg(key)::text AND project_can(p.id,sqlc.arg(actor)::uuid,'project.manage',false);

-- name: StopImport :execrows
UPDATE item_imports i SET stop_asked=true FROM projects p
WHERE p.id=i.project_id AND i.id=sqlc.arg(id)::uuid AND i.phase IN ('fetching','mapping','importing') AND p.key=sqlc.arg(key)::text AND project_can(p.id,sqlc.arg(actor)::uuid,'project.manage',true);

-- name: ImportStates :many
SELECT s.id,s.name,s.state_group,s.aliases,s.icon,s.color FROM project_states s
WHERE s.project_id=sqlc.arg(project_id)::uuid AND project_can(s.project_id,sqlc.arg(actor)::uuid,'project.manage',false)
ORDER BY s.position,s.name;

-- name: ImportPeople :many
-- People who may open the project, to match the source's people by email, by login at the code host that the importer
-- names (accounts, empty for none), or by name. Nobody else is assigned.
SELECT u.id,u.email,u.name,coalesce(g.login,'')::text AS login FROM people u
JOIN projects p ON p.id=sqlc.arg(project_id)::uuid
LEFT JOIN code_host_logins g ON g.person_id=u.id AND g.site=sqlc.arg(accounts)::text
WHERE u.active AND u.kind='person' AND NOT u.machine AND project_can(p.id,u.id,'project.read',false)
 AND project_can(p.id,sqlc.arg(actor)::uuid,'project.manage',false);

-- name: ImportedItems :many
SELECT i.source_key,i.item_id FROM imported_items i
WHERE i.project_id=sqlc.arg(project_id)::uuid AND i.source=sqlc.arg(source)::text AND i.site=sqlc.arg(site)::text
 AND project_can(i.project_id,sqlc.arg(actor)::uuid,'project.manage',false);

-- name: ImportNames :many
-- The labels, modules and cycles the project has, which an import uses instead of making new ones.
SELECT n.kind::text AS kind,lower(n.name)::text AS name FROM (
 SELECT 'label' AS kind,l.name FROM labels l WHERE l.project_id=sqlc.arg(project_id)::uuid
 UNION ALL SELECT 'module',m.name FROM modules m WHERE m.project_id=sqlc.arg(project_id)::uuid
 UNION ALL SELECT 'cycle',c.name FROM cycles c WHERE c.project_id=sqlc.arg(project_id)::uuid
) n WHERE project_can(sqlc.arg(project_id)::uuid,sqlc.arg(actor)::uuid,'project.manage',false);

-- name: MarkImportSource :exec
-- History written in this transaction says it came from an import, and so tells nobody.
SELECT set_config('app.via','import',true);

-- name: EnsureImportLabel :one
WITH found AS (
 SELECT l.id FROM labels l WHERE l.project_id=sqlc.arg(project_id)::uuid AND lower(l.name)=lower(sqlc.arg(name)::text) LIMIT 1
), made AS (
 INSERT INTO labels(project_id,name,color,icon)
 SELECT sqlc.arg(project_id)::uuid,sqlc.arg(name)::text,sqlc.arg(color)::text,'tag'
 WHERE NOT EXISTS(SELECT 1 FROM found) AND project_can(sqlc.arg(project_id)::uuid,sqlc.arg(actor)::uuid,'project.manage',false)
 RETURNING id
) SELECT id FROM found UNION ALL SELECT id FROM made;

-- name: EnsureImportModule :one
WITH found AS (
 SELECT m.id FROM modules m WHERE m.project_id=sqlc.arg(project_id)::uuid AND lower(m.name)=lower(sqlc.arg(name)::text) LIMIT 1
), made AS (
 INSERT INTO modules(project_id,name)
 SELECT sqlc.arg(project_id)::uuid,sqlc.arg(name)::text
 WHERE NOT EXISTS(SELECT 1 FROM found) AND project_can(sqlc.arg(project_id)::uuid,sqlc.arg(actor)::uuid,'project.manage',false)
 RETURNING id
) SELECT id FROM found UNION ALL SELECT id FROM made;

-- name: FindImportCycle :one
SELECT c.id FROM cycles c WHERE c.project_id=sqlc.arg(project_id)::uuid AND lower(c.name)=lower(sqlc.arg(name)::text)
 AND project_can(c.project_id,sqlc.arg(actor)::uuid,'project.manage',false) LIMIT 1;

-- name: CreateImportCycle :one
INSERT INTO cycles(project_id,name,starts_on,ends_on)
SELECT sqlc.arg(project_id)::uuid,sqlc.arg(name)::text,sqlc.arg(starts_on)::date,sqlc.arg(ends_on)::date
WHERE project_can(sqlc.arg(project_id)::uuid,sqlc.arg(actor)::uuid,'project.manage',false)
RETURNING id;

-- name: CreateImportedItem :one
WITH target AS (
 SELECT p.id AS project_id,s.id AS state_id,s.state_group FROM projects p JOIN project_states s ON s.project_id=p.id
 WHERE p.id=sqlc.arg(project_id)::uuid AND s.id=sqlc.arg(state_id)::uuid AND project_can(p.id,sqlc.arg(actor)::uuid,'project.manage',false)
), counter AS (
 INSERT INTO project_counters SELECT project_id,1 FROM target ON CONFLICT(project_id) DO UPDATE SET last_number=project_counters.last_number+1 RETURNING *
), added AS (
 INSERT INTO work_items(project_id,number,title,description,state_id,priority,start_date,due_date,cycle_id,module_id,created_by,created_at,completed_at)
 SELECT t.project_id,c.last_number,sqlc.arg(title)::text,sqlc.arg(description)::text,t.state_id,sqlc.arg(priority)::text,
  sqlc.narg(start_date)::date,sqlc.narg(due_date)::date,sqlc.narg(cycle_id)::uuid,sqlc.narg(module_id)::uuid,sqlc.arg(actor)::uuid,
  coalesce(sqlc.narg(created_at)::timestamptz,now()),CASE WHEN t.state_group='completed' THEN now() END
 FROM target t JOIN counter c USING(project_id) RETURNING *
), remembered AS (
 INSERT INTO imported_items(project_id,source,site,source_key,item_id)
 SELECT project_id,sqlc.arg(source)::text,sqlc.arg(site)::text,sqlc.arg(source_key)::text,id FROM added
), activity AS (
 INSERT INTO item_activities(item_id,actor_id,field,new_value) SELECT id,created_by,'created',title FROM added
)
SELECT id FROM added;

-- name: UpdateImportedItem :execrows
-- A later run brings the item up to date with the source. History records only the change of status.
WITH target AS (
 SELECT w.id,w.state_id AS old_state,s.id AS new_state,s.state_group FROM work_items w JOIN project_states s ON s.project_id=w.project_id
 WHERE w.id=sqlc.arg(item_id)::uuid AND w.project_id=sqlc.arg(project_id)::uuid AND s.id=sqlc.arg(state_id)::uuid
  AND project_can(w.project_id,sqlc.arg(actor)::uuid,'project.manage',false)
 FOR UPDATE OF w
), changed AS (
 UPDATE work_items w SET title=sqlc.arg(title)::text,description=sqlc.arg(description)::text,state_id=t.new_state,priority=sqlc.arg(priority)::text,
  start_date=sqlc.narg(start_date)::date,due_date=sqlc.narg(due_date)::date,
  cycle_id=coalesce(sqlc.narg(cycle_id)::uuid,w.cycle_id),module_id=coalesce(sqlc.narg(module_id)::uuid,w.module_id),
  completed_at=CASE WHEN t.state_group='completed' THEN coalesce(w.completed_at,now()) END,
  updated_at=now()
 FROM target t WHERE w.id=t.id
  AND (w.title,w.description,w.state_id,w.priority,w.start_date,w.due_date,w.cycle_id,w.module_id)
   IS DISTINCT FROM (sqlc.arg(title)::text,sqlc.arg(description)::text,t.new_state,sqlc.arg(priority)::text,sqlc.narg(start_date)::date,sqlc.narg(due_date)::date,
   coalesce(sqlc.narg(cycle_id)::uuid,w.cycle_id),coalesce(sqlc.narg(module_id)::uuid,w.module_id))
 RETURNING w.id
), activity AS (
 INSERT INTO item_activities(item_id,actor_id,field,old_value,new_value)
 SELECT t.id,sqlc.arg(actor)::uuid,'state',t.old_state::text,t.new_state::text FROM target t JOIN changed USING(id) WHERE t.old_state<>t.new_state
)
SELECT id FROM changed;

-- name: AddImportedLabels :exec
INSERT INTO item_labels(project_id,item_id,label_id)
SELECT w.project_id,w.id,l.id FROM work_items w JOIN labels l ON l.project_id=w.project_id
WHERE w.id=sqlc.arg(item_id)::uuid AND l.id=ANY(sqlc.arg(label_ids)::uuid[]) AND project_can(w.project_id,sqlc.arg(actor)::uuid,'project.manage',false)
ON CONFLICT DO NOTHING;

-- name: AddImportedAssignees :exec
INSERT INTO item_assignees(item_id,person_id)
SELECT w.id,u FROM work_items w, unnest(sqlc.arg(people)::uuid[]) u
WHERE w.id=sqlc.arg(item_id)::uuid AND project_can(w.project_id,sqlc.arg(actor)::uuid,'project.manage',false) AND project_can(w.project_id,u,'project.read',false)
ON CONFLICT DO NOTHING;

-- name: AddImportedLink :exec
INSERT INTO item_links(item_id,title,url,added_by)
SELECT w.id,sqlc.arg(title)::text,sqlc.arg(url)::text,sqlc.arg(actor)::uuid FROM work_items w
WHERE w.id=sqlc.arg(item_id)::uuid AND project_can(w.project_id,sqlc.arg(actor)::uuid,'project.manage',false)
ON CONFLICT DO NOTHING;

-- name: SetImportedParent :execrows
-- The parent is set only when the item has none, so a parent chosen in kam stays.
INSERT INTO item_relations(project_id,source_id,target_id,kind)
SELECT c.project_id,c.id,p.id,'parent' FROM work_items c JOIN work_items p ON p.project_id=c.project_id
WHERE c.id=sqlc.arg(child)::uuid AND p.id=sqlc.arg(parent)::uuid AND project_can(c.project_id,sqlc.arg(actor)::uuid,'project.manage',false)
 AND NOT EXISTS(SELECT 1 FROM item_relations r WHERE r.source_id=c.id AND r.kind='parent')
ON CONFLICT DO NOTHING;

-- name: ImportedComments :many
-- A deleted comment stays known, so importing again does not bring it back.
SELECT c.source_id,c.comment_id,x.body FROM imported_comments c JOIN item_comments x ON x.id=c.comment_id
WHERE c.item_id=sqlc.arg(item_id)::uuid;

-- name: MayImportComments :one
SELECT EXISTS(SELECT 1 FROM work_items w WHERE w.id=sqlc.arg(item_id)::uuid AND project_can(w.project_id,sqlc.arg(actor)::uuid,'project.manage',false))::boolean;

-- name: RememberImportedComment :exec
INSERT INTO imported_comments(item_id,source_id,comment_id) VALUES (sqlc.arg(item_id)::uuid,sqlc.arg(source_id)::text,sqlc.arg(comment_id)::bigint);
