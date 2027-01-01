-- name: BoardStates :many
SELECT s.id,s.name,s.position,s.state_group,s.aliases,s.icon,s.color,
 project_can(p.id,sqlc.arg(actor)::uuid,'items.write',false)::boolean AS can_edit,
 project_can(p.id,sqlc.arg(actor)::uuid,'project.manage',false)::boolean AS can_manage,
 project_can(p.id,sqlc.arg(actor)::uuid,'comments.write',false)::boolean AS can_comment,
 project_can(p.id,sqlc.arg(actor)::uuid,'members.manage',false)::boolean AS can_manage_members,
 project_can(p.id,sqlc.arg(actor)::uuid,'repositories.manage',false)::boolean AS can_manage_repositories
 FROM project_states s JOIN projects p ON p.id=s.project_id
WHERE p.key=$1 AND project_can(p.id, sqlc.arg(actor)::uuid,'project.read',false)
ORDER BY s.position,s.id;

-- name: BoardItems :many
-- What the board loads: open work and work closed in the last 14 days, plus the pages of older closed work
-- asked for in older ({"<status id>": how many}), all matching the filters. Archived work stays on the Archive page.
-- With a date range (Calendar, Timeline) it loads the dated work in that range instead of the recent closed work.
-- planned adds every item of a cycle or module, archived too, unread every item the caller has unread inbox entries
-- about, and include_number or include_id one item.
-- Rows with context=true are not on the board: they are parents, sub-items and open blockers of work that is,
-- so its cards stay right. allowed decides each project once, not once for each row.
WITH allowed AS MATERIALIZED (
 SELECT p.id,project_can(p.id,sqlc.arg(actor)::uuid,'project.read',false) AS can_read,
  project_can(p.id,sqlc.arg(actor)::uuid,'items.write',false) AS can_write
 FROM projects p
), project AS (
 SELECT p.id,p.key FROM projects p
 WHERE p.key=sqlc.arg(key)::text AND project_can(p.id,sqlc.arg(actor)::uuid,'project.read',false)
), matching AS NOT MATERIALIZED (
 SELECT w.id,w.state_id,w.closed_at,w.number,w.start_date,w.due_date FROM project p JOIN work_items w ON w.project_id=p.id
 WHERE w.archived_at IS NULL
 AND (sqlc.arg(search)::text='' OR strpos(lower(p.key||'-'||w.number::text||' '||w.title),lower(sqlc.arg(search)::text))>0)
 AND (sqlc.arg(state)::text='' OR w.state_id::text=sqlc.arg(state)::text)
 AND (sqlc.arg(priority)::text='' OR w.priority=sqlc.arg(priority)::text)
 AND (sqlc.arg(cycle)::text='' OR (sqlc.arg(cycle)::text='none' AND w.cycle_id IS NULL) OR w.cycle_id::text=sqlc.arg(cycle)::text)
 AND (sqlc.arg(module)::text='' OR (sqlc.arg(module)::text='none' AND w.module_id IS NULL) OR w.module_id::text=sqlc.arg(module)::text)
 AND (sqlc.arg(label)::text='' OR EXISTS(SELECT 1 FROM item_labels l WHERE l.item_id=w.id AND l.label_id::text=sqlc.arg(label)::text))
 AND (sqlc.arg(assignee)::text=''
  OR (sqlc.arg(assignee)::text='none' AND NOT EXISTS(SELECT 1 FROM item_assignees a WHERE a.item_id=w.id))
  OR EXISTS(SELECT 1 FROM item_assignees a WHERE a.item_id=w.id AND a.person_id::text=sqlc.arg(assignee)::text))
 AND (NOT sqlc.arg(mine)::boolean OR EXISTS(SELECT 1 FROM item_assignees a WHERE a.item_id=w.id AND a.person_id=sqlc.arg(actor)::uuid))
 AND (sqlc.arg(snooze)::text NOT IN ('active','snoozed') OR coalesce(w.snoozed_until>now(),false)=(sqlc.arg(snooze)::text='snoozed'))
), chosen AS (
 SELECT m.id FROM matching m WHERE sqlc.arg(range_from)::text='' AND (m.closed_at IS NULL OR m.closed_at>=now()-interval '14 days')
 UNION
 SELECT m.id FROM matching m WHERE sqlc.arg(range_from)::text<>'' AND CASE WHEN m.start_date IS NULL AND m.due_date IS NULL
  THEN (m.closed_at IS NULL OR m.closed_at>=now()-interval '14 days')
  ELSE coalesce(m.start_date,m.due_date)<=nullif(sqlc.arg(range_to)::text,'')::date
   AND coalesce(m.due_date,m.start_date)>=nullif(sqlc.arg(range_from)::text,'')::date END
 UNION
 SELECT page.id FROM project p JOIN project_states s ON s.project_id=p.id
 CROSS JOIN LATERAL (SELECT m.id FROM matching m WHERE m.state_id=s.id AND m.closed_at<now()-interval '14 days'
  ORDER BY m.closed_at DESC,m.number DESC LIMIT least(coalesce((sqlc.arg(older)::jsonb->>s.id::text)::int,0),5000)) page
 WHERE sqlc.arg(range_from)::text='' AND (sqlc.arg(older)::jsonb->>s.id::text) IS NOT NULL
 UNION
 SELECT w.id FROM project p JOIN work_items w ON w.project_id=p.id
 WHERE sqlc.arg(planned)::boolean AND (w.cycle_id IS NOT NULL OR w.module_id IS NOT NULL)
 UNION
 SELECT w.id FROM project p JOIN work_items w ON w.project_id=p.id
 WHERE sqlc.arg(unread)::boolean AND EXISTS(SELECT 1 FROM item_activities a JOIN inbox_entries e ON e.item_activity_id=a.id
  WHERE a.item_id=w.id AND e.recipient_id=sqlc.arg(actor)::uuid AND e.read_at IS NULL AND e.at<=now() AND a.field<>'reaction'
   AND NOT EXISTS(SELECT 1 FROM item_comments c WHERE c.id=a.comment_id AND c.deleted_at IS NOT NULL))
 UNION
 SELECT w.id FROM project p JOIN work_items w ON w.project_id=p.id WHERE w.number=sqlc.arg(include_number)::bigint
 UNION
 SELECT w.id FROM project p JOIN work_items w ON w.project_id=p.id WHERE w.id=sqlc.narg(include_id)::uuid
), related AS (
 SELECT r.target_id AS id FROM item_relations r JOIN chosen c ON c.id=r.source_id WHERE r.kind='parent'
 UNION
 SELECT r.source_id FROM item_relations r JOIN chosen c ON c.id=r.target_id WHERE r.kind='parent'
 UNION
 SELECT r.source_id FROM item_relations r JOIN chosen c ON c.id=r.target_id
 JOIN work_items b ON b.id=r.source_id JOIN project_states st ON st.id=b.state_id
 WHERE r.kind='blocks' AND b.archived_at IS NULL AND st.state_group NOT IN ('completed','cancelled')
), shown AS (
 SELECT c.id,false AS context FROM chosen c
 UNION ALL
 SELECT r.id,true FROM related r JOIN work_items w ON w.id=r.id JOIN project p ON p.id=w.project_id
 WHERE NOT EXISTS(SELECT 1 FROM chosen c WHERE c.id=r.id)
), attachments AS (
 -- Only files added to the item by themselves, as its attachment list shows them.
 SELECT a.item_id,count(*)::int AS n FROM item_attachments a JOIN shown s ON s.id=a.item_id
 WHERE a.deleted_at IS NULL AND NOT a.draft AND standalone_file(a.id,a.item_id,a.comment_id) GROUP BY a.item_id
), links AS (
 SELECT l.item_id,count(*)::int AS n FROM item_links l JOIN shown s ON s.id=l.item_id GROUP BY l.item_id
), comments AS (
 SELECT c.item_id,count(*)::int AS n FROM item_comments c JOIN shown s ON s.id=c.item_id WHERE c.deleted_at IS NULL GROUP BY c.item_id
), assigned AS (
 SELECT a.item_id,array_agg(a.person_id ORDER BY a.person_id) AS ids,bool_or(a.person_id=sqlc.arg(actor)::uuid) AS mine
 FROM item_assignees a JOIN shown s ON s.id=a.item_id GROUP BY a.item_id
), labelled AS (
 SELECT l.item_id,array_agg(l.label_id ORDER BY l.label_id) AS ids FROM item_labels l JOIN shown s ON s.id=l.item_id GROUP BY l.item_id
), blockers AS (
 SELECT r.target_id AS item_id,array_agg(r.source_id ORDER BY b.number) AS ids
 FROM item_relations r JOIN shown s ON s.id=r.target_id
 JOIN work_items b ON b.id=r.source_id JOIN project_states st ON st.id=b.state_id
 WHERE r.kind='blocks' AND b.archived_at IS NULL AND st.state_group NOT IN ('completed','cancelled')
  AND b.project_id IN (SELECT id FROM allowed WHERE can_read)
 GROUP BY r.target_id
)
SELECT w.id,s.context,w.snoozed_until,hierarchy.target_id AS parent_id,
 (parent.id IS NOT NULL AND parent.target_project_id NOT IN (SELECT id FROM allowed WHERE can_write))::boolean AS parent_restricted,
 coalesce(attachments.n,0)::int AS attachment_count,coalesce(links.n,0)::int AS link_count,coalesce(comments.n,0)::int AS comment_count,
 coalesce(blockers.ids,'{}')::uuid[] AS blocker_ids,
 w.number,w.title,w.state_id,w.module_id,w.cycle_id,w.priority,
 coalesce(w.start_date::text,'')::text AS start_date,coalesce(w.due_date::text,'')::text AS due_date,w.created_at,w.updated_at,w.archived_at,w.closed_at,
 coalesce(assigned.ids,'{}')::uuid[] AS assignee_ids,coalesce(labelled.ids,'{}')::uuid[] AS label_ids,
 coalesce(assigned.mine,false)::boolean AS assigned_to_me
FROM shown s JOIN work_items w ON w.id=s.id
LEFT JOIN item_relations parent ON parent.source_id=w.id AND parent.kind='parent'
LEFT JOIN item_relations hierarchy ON hierarchy.id=parent.id
 AND hierarchy.target_project_id IN (SELECT id FROM allowed WHERE can_read)
LEFT JOIN attachments ON attachments.item_id=w.id
LEFT JOIN links ON links.item_id=w.id
LEFT JOIN comments ON comments.item_id=w.id
LEFT JOIN assigned ON assigned.item_id=w.id
LEFT JOIN labelled ON labelled.item_id=w.id
LEFT JOIN blockers ON blockers.item_id=w.id
ORDER BY w.rank,w.number;

-- name: BoardOlderCounts :many
SELECT w.state_id,count(*)::int AS older FROM projects p JOIN work_items w ON w.project_id=p.id
WHERE p.key=sqlc.arg(key)::text AND project_can(p.id,sqlc.arg(actor)::uuid,'project.read',false)
 AND w.archived_at IS NULL AND w.closed_at<now()-interval '14 days'
 AND (sqlc.arg(search)::text='' OR strpos(lower(p.key||'-'||w.number::text||' '||w.title),lower(sqlc.arg(search)::text))>0)
 AND (sqlc.arg(state)::text='' OR w.state_id::text=sqlc.arg(state)::text)
 AND (sqlc.arg(priority)::text='' OR w.priority=sqlc.arg(priority)::text)
 AND (sqlc.arg(cycle)::text='' OR (sqlc.arg(cycle)::text='none' AND w.cycle_id IS NULL) OR w.cycle_id::text=sqlc.arg(cycle)::text)
 AND (sqlc.arg(module)::text='' OR (sqlc.arg(module)::text='none' AND w.module_id IS NULL) OR w.module_id::text=sqlc.arg(module)::text)
 AND (sqlc.arg(label)::text='' OR EXISTS(SELECT 1 FROM item_labels l WHERE l.item_id=w.id AND l.label_id::text=sqlc.arg(label)::text))
 AND (sqlc.arg(assignee)::text=''
  OR (sqlc.arg(assignee)::text='none' AND NOT EXISTS(SELECT 1 FROM item_assignees a WHERE a.item_id=w.id))
  OR EXISTS(SELECT 1 FROM item_assignees a WHERE a.item_id=w.id AND a.person_id::text=sqlc.arg(assignee)::text))
 AND (NOT sqlc.arg(mine)::boolean OR EXISTS(SELECT 1 FROM item_assignees a WHERE a.item_id=w.id AND a.person_id=sqlc.arg(actor)::uuid))
 AND (sqlc.arg(snooze)::text NOT IN ('active','snoozed') OR coalesce(w.snoozed_until>now(),false)=(sqlc.arg(snooze)::text='snoozed'))
GROUP BY w.state_id;

-- name: BoardUsage :many
SELECT 'state'::text AS kind,w.state_id AS id,count(*)::int AS used FROM projects p JOIN work_items w ON w.project_id=p.id
WHERE p.key=sqlc.arg(key)::text AND project_can(p.id,sqlc.arg(actor)::uuid,'project.read',false)
GROUP BY w.state_id
UNION ALL
SELECT 'label'::text,l.label_id,count(*)::int FROM projects p JOIN item_labels l ON l.project_id=p.id
WHERE p.key=sqlc.arg(key)::text AND project_can(p.id,sqlc.arg(actor)::uuid,'project.read',false)
GROUP BY l.label_id;

-- name: StateItemIDs :many
-- Every item in one status, archived ones too, for a project manager who removes the status and moves them first.
SELECT w.id FROM projects p JOIN work_items w ON w.project_id=p.id
WHERE p.key=sqlc.arg(key)::text AND project_can(p.id,sqlc.arg(actor)::uuid,'project.manage',false)
 AND w.state_id=sqlc.arg(state_id)::uuid
ORDER BY w.number;

-- name: ProjectLabels :many
SELECT l.id,l.name,l.color,l.position,l.icon,coalesce(l.default_key,'')::text AS default_key FROM labels l JOIN projects p ON p.id=l.project_id WHERE p.key=sqlc.arg(key)::text AND project_can(p.id,sqlc.arg(actor)::uuid,'project.read',false) ORDER BY l.position,l.name;

-- name: CreateLabel :one
INSERT INTO labels(project_id,name,color,icon) SELECT p.id,sqlc.arg(name)::text,sqlc.arg(color)::text,sqlc.arg(icon)::text FROM projects p WHERE p.key=sqlc.arg(key)::text AND project_can(p.id,sqlc.arg(actor)::uuid,'project.manage',false) RETURNING id;

-- name: CreateState :one
INSERT INTO project_states(project_id,name,state_group,position,aliases,color,icon)
SELECT p.id,sqlc.arg(name)::text,sqlc.arg(grp)::text,(SELECT coalesce(max(position),0)+1 FROM project_states WHERE project_id=p.id),sqlc.narg(aliases)::text[],sqlc.arg(color)::text,sqlc.arg(icon)::text FROM projects p WHERE p.key=sqlc.arg(key)::text AND project_can(p.id,sqlc.arg(actor)::uuid,'project.manage',false) RETURNING id;

-- name: EditState :one
UPDATE project_states a SET name=sqlc.arg(name)::text,color=coalesce(nullif(sqlc.arg(color)::text,''),a.color),icon=coalesce(nullif(sqlc.arg(icon)::text,''),a.icon),position=sqlc.arg(position)::int,aliases=coalesce(sqlc.narg(aliases)::text[],a.aliases) FROM projects p WHERE p.id=a.project_id AND a.id=sqlc.arg(id)::uuid AND p.key=sqlc.arg(key)::text AND project_can(p.id,sqlc.arg(actor)::uuid,'project.manage',false) RETURNING a.id;

-- name: RemoveState :one
WITH target AS (
 SELECT a.id,
 EXISTS(SELECT 1 FROM work_items w WHERE w.project_id=p.id AND w.state_id=a.id) AS in_use,
 (a.state_group='backlog' AND NOT EXISTS (
   SELECT 1 FROM project_states other WHERE other.project_id=p.id AND other.state_group='backlog' AND other.id<>a.id
 ))::boolean AS last_backlog
 FROM project_states a JOIN projects p ON p.id=a.project_id
 WHERE a.id=sqlc.arg(id)::uuid AND p.key=sqlc.arg(key)::text
 AND project_can(p.id,sqlc.arg(actor)::uuid,'project.manage',false)
), removed AS (
 DELETE FROM project_states a USING target t WHERE a.id=t.id AND NOT t.in_use AND NOT t.last_backlog RETURNING a.id
)
SELECT t.in_use,t.last_backlog,(removed.id IS NOT NULL)::boolean AS removed FROM target t LEFT JOIN removed USING(id);

-- name: EditLabel :one
UPDATE labels a SET name=sqlc.arg(name)::text,color=coalesce(nullif(sqlc.arg(color)::text,''),a.color),icon=coalesce(nullif(sqlc.arg(icon)::text,''),a.icon),position=sqlc.arg(position)::int FROM projects p WHERE p.id=a.project_id AND a.id=sqlc.arg(id)::uuid AND p.key=sqlc.arg(key)::text AND project_can(p.id,sqlc.arg(actor)::uuid,'project.manage',false) RETURNING a.id;

-- name: RemoveLabel :one
WITH target AS (
 SELECT a.id,a.default_key FROM labels a JOIN projects p ON p.id=a.project_id
 WHERE a.id=sqlc.arg(id)::uuid AND p.key=sqlc.arg(key)::text
 AND project_can(p.id,sqlc.arg(actor)::uuid,'project.manage',false)
), removed AS (
 DELETE FROM labels l USING target t WHERE l.id=t.id AND t.default_key IS DISTINCT FROM 'triage'
 RETURNING l.id
)
SELECT (removed.id IS NOT NULL)::boolean AS removed FROM target t LEFT JOIN removed USING(id);

-- name: RestoreLabels :one
SELECT seed_labels(p.id)::int AS restored FROM projects p WHERE p.key=sqlc.arg(key)::text
 AND project_can(p.id,sqlc.arg(actor)::uuid,'project.manage',false);

-- name: ListViews :many
-- The project's default view, then those shared with the project, then the reader's own.
-- A view is edited by its owner, and a shared or default one also by the project's managers.
SELECT v.id,v.slug,v.name,v.icon,v.layout,v.search,v.priority,v.only_mine,v.visibility,v.project_default,v.position,v.updated_at,
 v.display::text AS display,(v.owner_id IS NOT DISTINCT FROM sqlc.arg(actor)::uuid)::boolean AS owned,
 (p.archived_at IS NULL AND (v.owner_id IS NOT DISTINCT FROM sqlc.arg(actor)::uuid OR ((v.project_default OR v.visibility='project') AND project_can(p.id,sqlc.arg(actor)::uuid,'project.manage',false))))::boolean AS can_edit,
 EXISTS(SELECT 1 FROM saved_view_choices c WHERE c.view_id=v.id AND c.person_id=sqlc.arg(actor)::uuid)::boolean AS chosen
FROM saved_views v JOIN projects p ON p.id=v.project_id WHERE p.key=sqlc.arg(key)::text AND project_can(p.id,sqlc.arg(actor)::uuid,'project.read',false)
AND (v.project_default OR v.visibility='project' OR v.owner_id=sqlc.arg(actor)::uuid)
ORDER BY v.project_default DESC,(v.visibility='project') DESC,v.position,lower(v.name),v.id;

-- name: CreateView :one
-- Anyone who can read the project may share a view with it: a view shows nobody more than they can read.
INSERT INTO saved_views(project_id,owner_id,name,icon,layout,search,priority,only_mine,visibility,display,position)
SELECT p.id,sqlc.arg(actor)::uuid,sqlc.arg(name)::text,sqlc.arg(icon)::text,sqlc.arg(layout)::text,sqlc.arg(search)::text,sqlc.arg(priority)::text,sqlc.arg(only_mine)::boolean,sqlc.arg(visibility)::text,sqlc.arg(display)::text::jsonb,
 coalesce((SELECT max(o.position)+1 FROM saved_views o WHERE o.project_id=p.id AND o.owner_id=sqlc.arg(actor)::uuid),0)
FROM projects p WHERE p.key=sqlc.arg(key)::text AND p.archived_at IS NULL AND project_can(p.id,sqlc.arg(actor)::uuid,'project.read',false)
RETURNING id;

-- name: UpdateView :one
UPDATE saved_views v SET name=sqlc.arg(name)::text,icon=sqlc.arg(icon)::text,layout=sqlc.arg(layout)::text,search=sqlc.arg(search)::text,
 priority=sqlc.arg(priority)::text,only_mine=sqlc.arg(only_mine)::boolean,display=sqlc.arg(display)::text::jsonb,
 visibility=CASE WHEN v.project_default THEN 'project' ELSE sqlc.arg(visibility)::text END,
 position=coalesce(sqlc.narg(position)::int,v.position),updated_at=now()
FROM projects p WHERE p.id=v.project_id AND p.key=sqlc.arg(key)::text AND p.archived_at IS NULL AND v.id=sqlc.arg(id)::uuid
 AND project_can(p.id,sqlc.arg(actor)::uuid,'project.read',false)
 AND (v.owner_id=sqlc.arg(actor)::uuid OR ((v.project_default OR v.visibility='project') AND project_can(p.id,sqlc.arg(actor)::uuid,'project.manage',false)))
RETURNING v.id;

-- name: DeleteView :one
DELETE FROM saved_views v USING projects p WHERE p.id=v.project_id AND p.key=sqlc.arg(key)::text AND p.archived_at IS NULL
 AND project_can(p.id,sqlc.arg(actor)::uuid,'project.read',false) AND v.id=sqlc.arg(id)::uuid AND NOT v.project_default
 AND (v.owner_id=sqlc.arg(actor)::uuid OR (v.visibility='project' AND project_can(p.id,sqlc.arg(actor)::uuid,'project.manage',false)))
RETURNING v.id;

-- name: ChooseView :one
WITH p AS (SELECT p.id FROM projects p WHERE p.key=sqlc.arg(key)::text AND project_can(p.id,sqlc.arg(actor)::uuid,'project.read',false)),
cleared AS (DELETE FROM saved_view_choices c USING p WHERE c.project_id=p.id AND c.person_id=sqlc.arg(actor)::uuid AND sqlc.narg(id)::uuid IS NULL),
chosen AS (
 INSERT INTO saved_view_choices(project_id,person_id,view_id)
 SELECT p.id,sqlc.arg(actor)::uuid,v.id FROM p JOIN saved_views v ON v.project_id=p.id AND v.id=sqlc.narg(id)::uuid
 AND (v.project_default OR v.visibility='project' OR v.owner_id=sqlc.arg(actor)::uuid)
 ON CONFLICT(project_id,person_id) DO UPDATE SET view_id=excluded.view_id RETURNING view_id
)
SELECT (SELECT count(*) FROM p)::int AS found,(SELECT count(*) FROM chosen)::int AS chosen;

-- name: ProjectFields :many
SELECT f.id,f.name,f.kind,f.hint,f.position,(f.archived_at IS NOT NULL)::boolean AS archived,
 (SELECT count(*) FROM item_field_values v WHERE v.field_id=f.id)::int AS used
FROM project_fields f JOIN projects p ON p.id=f.project_id
WHERE p.key=sqlc.arg(key)::text AND project_can(p.id,sqlc.arg(actor)::uuid,'project.read',false)
ORDER BY f.position,f.created_at,f.id;

-- name: ProjectFieldOptions :many
SELECT o.id,o.field_id,o.name,o.archived FROM project_field_options o JOIN project_fields f ON f.id=o.field_id JOIN projects p ON p.id=f.project_id
WHERE p.key=sqlc.arg(key)::text AND project_can(p.id,sqlc.arg(actor)::uuid,'project.read',false)
ORDER BY o.field_id,o.position,o.name;

-- name: ProjectFieldValues :many
SELECT v.item_id,v.field_id,v.value FROM item_field_values v JOIN projects p ON p.id=v.project_id JOIN project_fields f ON f.id=v.field_id AND f.archived_at IS NULL
WHERE p.key=sqlc.arg(key)::text AND project_can(p.id,sqlc.arg(actor)::uuid,'project.read',false);

-- name: AddProjectField :one
INSERT INTO project_fields(project_id,name,kind,hint,position)
SELECT p.id,sqlc.arg(name)::text,sqlc.arg(kind)::text,sqlc.arg(hint)::text,(SELECT coalesce(max(position)+1,0) FROM project_fields WHERE project_id=p.id)
FROM projects p WHERE p.key=sqlc.arg(key)::text AND project_can(p.id,sqlc.arg(actor)::uuid,'project.manage',false)
 AND (SELECT count(*) FROM project_fields f WHERE f.project_id=p.id AND f.archived_at IS NULL)<30 RETURNING id;

-- name: EditProjectField :one
UPDATE project_fields f SET name=sqlc.arg(name)::text,hint=sqlc.arg(hint)::text,position=sqlc.arg(position)::int,
 archived_at=CASE WHEN sqlc.arg(archived)::boolean THEN coalesce(f.archived_at,now()) END
FROM projects p WHERE p.id=f.project_id AND p.key=sqlc.arg(key)::text AND f.id=sqlc.arg(id)::uuid
 AND project_can(p.id,sqlc.arg(actor)::uuid,'project.manage',false)
 AND (sqlc.arg(archived)::boolean OR f.archived_at IS NULL OR (SELECT count(*) FROM project_fields x WHERE x.project_id=p.id AND x.archived_at IS NULL)<30) RETURNING f.kind;

-- name: SaveFieldOptions :exec
-- Choices that are gone from the list can no longer be chosen. Those that no item has are removed.
WITH typed AS (
 -- Adding the name of an archived choice brings that one back.
 SELECT coalesce(nullif(x->>'id',''),(SELECT o.id::text FROM project_field_options o WHERE o.field_id=sqlc.arg(field_id)::uuid AND o.archived AND lower(o.name)=lower(x->>'name')))::text AS id,(x->>'name')::text AS name,(n-1)::int AS position FROM jsonb_array_elements(sqlc.arg(options)::jsonb) WITH ORDINALITY AS t(x,n)
), kept AS (
 UPDATE project_field_options o SET name=t.name,position=t.position,archived=false FROM typed t WHERE o.field_id=sqlc.arg(field_id)::uuid AND o.id::text=t.id RETURNING o.id
), added AS (
 INSERT INTO project_field_options(field_id,name,position) SELECT sqlc.arg(field_id)::uuid,t.name,t.position FROM typed t WHERE coalesce(t.id,'')='' RETURNING id
), gone AS (
 DELETE FROM project_field_options o WHERE o.field_id=sqlc.arg(field_id)::uuid AND o.id::text NOT IN (SELECT t.id FROM typed t WHERE t.id IS NOT NULL)
  AND NOT EXISTS(SELECT 1 FROM item_field_values v WHERE v.field_id=o.field_id AND o.id::text=ANY(v.value)) RETURNING o.id
)
UPDATE project_field_options o SET archived=true WHERE o.field_id=sqlc.arg(field_id)::uuid AND o.id::text NOT IN (SELECT t.id FROM typed t WHERE t.id IS NOT NULL) AND o.id NOT IN (SELECT id FROM gone);

-- name: ListModules :many
SELECT m.id,m.name FROM modules m JOIN projects p ON p.id=m.project_id WHERE p.key=$1
 AND project_can(p.id,sqlc.arg(actor)::uuid,'project.read',false) ORDER BY m.name;

-- name: ListCycles :many
SELECT c.id,c.name,c.starts_on::text AS starts_on,c.ends_on::text AS ends_on FROM cycles c JOIN projects p ON p.id=c.project_id WHERE p.key=$1
 AND project_can(p.id,sqlc.arg(actor)::uuid,'project.read',false) ORDER BY c.starts_on,c.name;

-- name: NewModule :one
INSERT INTO modules(project_id,name) SELECT p.id,sqlc.arg(name)::text FROM projects p WHERE p.key=$1 AND project_can(p.id,sqlc.arg(actor)::uuid,'items.write',false) RETURNING id;

-- name: NewCycle :one
INSERT INTO cycles(project_id,name,starts_on,ends_on) SELECT p.id,sqlc.arg(name)::text,sqlc.arg(start_date)::text::date,sqlc.arg(end_date)::text::date FROM projects p WHERE p.key=$1 AND project_can(p.id,sqlc.arg(actor)::uuid,'items.write',false) RETURNING id;

-- name: MoveCycleItems :one
WITH prior AS (
 SELECT w.id,w.cycle_id
 FROM work_items w JOIN projects p ON p.id=w.project_id
 WHERE p.key=sqlc.arg(key)::text
   AND w.id=ANY(sqlc.arg(item_ids)::uuid[])
   AND w.cycle_id IS NOT DISTINCT FROM sqlc.narg(source_id)::uuid
   AND (sqlc.narg(destination_id)::uuid IS NULL OR EXISTS (
     SELECT 1 FROM cycles c WHERE c.project_id=p.id AND c.id=sqlc.narg(destination_id)::uuid
   ))
   AND project_can(p.id,sqlc.arg(actor)::uuid,'items.write',false)
 ORDER BY w.id FOR UPDATE OF w
), changed AS (
 UPDATE work_items w SET cycle_id=sqlc.narg(destination_id)::uuid
 FROM prior WHERE w.id=prior.id AND (SELECT count(*) FROM prior)=cardinality(sqlc.arg(item_ids)::uuid[])
 RETURNING w.id,w.cycle_id
), history AS (
 INSERT INTO item_activities(item_id,actor_id,field,old_value,new_value)
 SELECT c.id,sqlc.arg(actor)::uuid,'cycle',p.cycle_id::text,coalesce(c.cycle_id::text,'')
 FROM changed c JOIN prior p USING(id)
 WHERE p.cycle_id IS DISTINCT FROM c.cycle_id
)
SELECT count(*)::int FROM changed;

-- name: UpdateCycle :one
UPDATE cycles c
SET name=sqlc.arg(name)::text,starts_on=sqlc.arg(start_date)::text::date,ends_on=sqlc.arg(end_date)::text::date
FROM projects p
WHERE c.project_id=p.id AND c.id=sqlc.arg(cycle_id)::uuid AND p.key=sqlc.arg(key)::text
 AND project_can(p.id,sqlc.arg(actor)::uuid,'items.write',false)
RETURNING c.id;

-- name: UpdateModule :one
UPDATE modules m SET name=sqlc.arg(name)::text
FROM projects p
WHERE p.id=m.project_id AND m.id=sqlc.arg(module_id)::uuid AND p.key=$1
 AND project_can(p.id,sqlc.arg(actor)::uuid,'items.write',false)
RETURNING m.id;

-- name: SetModuleItems :one
WITH prior AS (
 SELECT w.id,w.module_id
 FROM work_items w JOIN projects p ON p.id=w.project_id JOIN modules m ON m.project_id=p.id
 WHERE p.key=$1 AND m.id=sqlc.arg(module_id)::uuid
   AND w.id=ANY(sqlc.arg(item_ids)::uuid[])
   AND CASE WHEN sqlc.arg(linked)::boolean THEN w.module_id IS NULL OR w.module_id=m.id ELSE w.module_id=m.id END
   AND project_can(p.id,sqlc.arg(actor)::uuid,'items.write',false)
 ORDER BY w.id FOR UPDATE OF w
), changed AS (
 UPDATE work_items w SET module_id=CASE WHEN sqlc.arg(linked)::boolean THEN sqlc.arg(module_id)::uuid END
 FROM prior WHERE w.id=prior.id AND (SELECT count(*) FROM prior)=cardinality(sqlc.arg(item_ids)::uuid[])
 RETURNING w.id,w.module_id
), history AS (
 INSERT INTO item_activities(item_id,actor_id,field,old_value,new_value)
 SELECT c.id,sqlc.arg(actor)::uuid,'module',p.module_id::text,coalesce(c.module_id::text,'')
 FROM changed c JOIN prior p USING(id)
 WHERE p.module_id IS DISTINCT FROM c.module_id
)
SELECT count(*)::int FROM changed;

-- name: DeleteCycle :one
WITH target AS (
 SELECT x.id,x.project_id FROM cycles x JOIN projects p ON p.id=x.project_id
 WHERE x.id=sqlc.arg(cycle_id)::uuid AND p.key=sqlc.arg(key)::text
  AND project_can(p.id,sqlc.arg(actor)::uuid,'items.write',false) FOR UPDATE OF x
), released AS (
 UPDATE work_items w SET cycle_id=NULL FROM target t WHERE w.project_id=t.project_id AND w.cycle_id=t.id RETURNING w.id,t.id AS cycle_id
), history AS (
 INSERT INTO item_activities(item_id,actor_id,field,old_value,new_value)
 SELECT r.id,sqlc.arg(actor)::uuid,'cycle',r.cycle_id::text,'' FROM released r
)
DELETE FROM cycles x USING target t WHERE x.id=t.id AND (SELECT count(*) FROM released)>=0 RETURNING x.id;

-- name: DeleteModule :one
WITH target AS (
 SELECT x.id,x.project_id FROM modules x JOIN projects p ON p.id=x.project_id
 WHERE x.id=sqlc.arg(module_id)::uuid AND p.key=sqlc.arg(key)::text
  AND project_can(p.id,sqlc.arg(actor)::uuid,'items.write',false) FOR UPDATE OF x
), released AS (
 UPDATE work_items w SET module_id=NULL FROM target t WHERE w.project_id=t.project_id AND w.module_id=t.id RETURNING w.id,t.id AS module_id
), history AS (
 INSERT INTO item_activities(item_id,actor_id,field,old_value,new_value)
 SELECT r.id,sqlc.arg(actor)::uuid,'module',r.module_id::text,'' FROM released r
)
DELETE FROM modules x USING target t WHERE x.id=t.id AND (SELECT count(*) FROM released)>=0 RETURNING x.id;

-- name: BlockedRule :one
SELECT p.blocked_rule FROM projects p WHERE p.key=sqlc.arg(key)::text AND project_can(p.id,sqlc.arg(actor)::uuid,'project.read',false);

-- name: SetBlockedRule :one
UPDATE projects p SET blocked_rule=sqlc.arg(rule)::text WHERE p.key=sqlc.arg(key)::text
 AND project_can(p.id,sqlc.arg(actor)::uuid,'project.manage',false) RETURNING p.id;

-- name: BoardPeople :many
-- Project members, anyone who still has work here after leaving, and the bots that can be mentioned here: those that act
-- for whoever asks, to people who may comment, and those with their own role where they are members. bot_key is the
-- kind of a bot, so the caller can ask its description too.
-- busy lists who has work here once, instead of a lookup for every person.
WITH busy AS MATERIALIZED (
 SELECT DISTINCT a.person_id FROM projects bp JOIN work_items w ON w.project_id=bp.id JOIN item_assignees a ON a.item_id=w.id
 WHERE bp.key=sqlc.arg(key)::text
)
SELECT u.id,u.name,(m.person_id IS NOT NULL AND u.active AND NOT u.machine)::boolean AS assignable,
 (u.kind='bot' AND u.active)::boolean AS bot,
 -- The name of their role when it only reads here, so pickers can say so; empty when it may change items (also while
 -- the project is archived, when nobody changes anything).
 (CASE WHEN m.person_id IS NOT NULL AND NOT u.machine AND NOT project_can(p.id,u.id,'items.write',true)
  THEN COALESCE(r.name,'') ELSE '' END)::text AS read_only,
 coalesce(b.key,'')::text AS bot_key
FROM projects p CROSS JOIN people u LEFT JOIN project_members m ON m.project_id=p.id AND m.person_id=u.id
 LEFT JOIN roles r ON r.kind='project' AND r.id=m.role
 LEFT JOIN bots b ON b.person_id=u.id AND b.enabled AND b.retired_at IS NULL AND b.key=ANY(sqlc.arg(mentionable)::text[])
WHERE p.key=sqlc.arg(key)::text
 AND project_can(p.id,sqlc.arg(actor)::uuid,'project.read',false)
 AND (m.person_id IS NOT NULL AND u.kind<>'bot'
  OR u.id IN (SELECT person_id FROM busy)
  OR u.active AND b.key IS NOT NULL AND (CASE WHEN b.key=ANY(sqlc.arg(delegated)::text[])
   THEN project_can(p.id,sqlc.arg(actor)::uuid,'comments.write',false) ELSE m.person_id IS NOT NULL END))
ORDER BY u.name,u.id;

-- name: ListTemplates :many
SELECT t.id,t.name,t.title,t.priority,t.description,t.label_ids
FROM item_templates t JOIN projects p ON p.id=t.project_id
WHERE p.key=sqlc.arg(key)::text AND project_can(p.id,sqlc.arg(actor)::uuid,'project.read',false)
ORDER BY t.name;

-- name: CreateTemplate :one
INSERT INTO item_templates(project_id,name,title,priority,description,label_ids)
SELECT p.id,sqlc.arg(name)::text,sqlc.arg(title)::text,sqlc.arg(priority)::text,sqlc.arg(description)::text,sqlc.arg(label_ids)::uuid[]
FROM projects p WHERE p.key=sqlc.arg(key)::text AND project_can(p.id,sqlc.arg(actor)::uuid,'project.manage',false)
RETURNING id;

-- name: EditTemplate :one
UPDATE item_templates t SET name=sqlc.arg(name)::text,title=sqlc.arg(title)::text,priority=sqlc.arg(priority)::text,
 description=sqlc.arg(description)::text,label_ids=sqlc.arg(label_ids)::uuid[]
FROM projects p WHERE p.id=t.project_id AND t.id=sqlc.arg(id)::uuid AND p.key=sqlc.arg(key)::text
 AND project_can(p.id,sqlc.arg(actor)::uuid,'project.manage',false)
RETURNING t.id;

-- name: DeleteTemplate :one
DELETE FROM item_templates t USING projects p WHERE p.id=t.project_id AND t.id=sqlc.arg(id)::uuid AND p.key=sqlc.arg(key)::text
 AND project_can(p.id,sqlc.arg(actor)::uuid,'project.manage',false)
RETURNING t.id;

-- name: BoardRelationItems :many
-- The items of other readable projects that this project's items are linked to, for the board. It starts from this
-- project's relations, and allowed decides each project once.
WITH allowed AS MATERIALIZED (
 SELECT p.id,project_can(p.id,sqlc.arg(actor)::uuid,'project.read',false) AS can_read,
  project_can(p.id,sqlc.arg(actor)::uuid,'items.write',false) AS can_write
 FROM projects p
), home AS (
 SELECT p.id FROM projects p JOIN allowed a ON a.id=p.id AND a.can_read WHERE p.key=sqlc.arg(key)::text
), linked AS (
 SELECT r.source_id AS id FROM item_relations r JOIN home ON r.target_project_id=home.id
 UNION
 SELECT r.target_id FROM item_relations r JOIN home ON r.project_id=home.id
)
SELECT w.id,w.number,w.title,w.archived_at,w.state_id,w.priority,p.key AS project_key,
 st.name AS status_name,st.state_group,st.icon,st.color,h.target_id AS parent_id,
 EXISTS(SELECT 1 FROM item_relations r WHERE r.source_id=w.id AND r.kind='parent'
   AND r.target_project_id NOT IN (SELECT id FROM allowed WHERE can_write)) AS parent_restricted,
 coalesce(w.start_date::text,'')::text AS start_date,coalesce(w.due_date::text,'')::text AS due_date,
 (p.id IN (SELECT id FROM allowed WHERE can_write))::boolean AS writable,
 ARRAY(SELECT u.name FROM item_assignees a JOIN people u ON u.id=a.person_id WHERE a.item_id=w.id ORDER BY u.name)::text[] AS assignees
FROM linked l JOIN work_items w ON w.id=l.id JOIN projects p ON p.id=w.project_id
JOIN allowed a ON a.id=p.id AND a.can_read JOIN project_states st ON st.id=w.state_id
LEFT JOIN item_relations h ON h.source_id=w.id AND h.kind='parent' AND h.target_project_id IN (SELECT id FROM allowed WHERE can_read)
WHERE p.id NOT IN (SELECT id FROM home)
ORDER BY p.key,w.number;

-- name: RestrictedRelationKeys :many
-- Only direct references on a readable item carry a display key and the other item's status. Never
-- return the other endpoint's UUID, title or project details here. It starts from this project's
-- relations, and allowed decides each project once.
WITH allowed AS MATERIALIZED (
 SELECT p.id,p.key,project_can(p.id,sqlc.arg(actor)::uuid,'project.read',false) AS can_read
 FROM projects p
), home AS (
 SELECT a.id FROM allowed a JOIN projects p ON p.id=a.id WHERE a.can_read AND p.key=sqlc.arg(key)::text
), edges AS (
 SELECT r.source_id AS local_id,r.target_id AS other_id,r.kind,r.source_id AS src FROM item_relations r JOIN home ON r.project_id=home.id
 WHERE r.kind IN ('parent','blocks') AND r.target_project_id IN (SELECT id FROM allowed WHERE NOT can_read)
 UNION ALL
 SELECT r.target_id,r.source_id,r.kind,r.source_id FROM item_relations r JOIN home ON r.target_project_id=home.id
 WHERE r.kind IN ('parent','blocks') AND r.project_id IN (SELECT id FROM allowed WHERE NOT can_read)
)
SELECT e.local_id AS item_id,(remote.key || '-' || other.number::text)::text AS display_key,st.name AS state,st.icon,st.color,
 (CASE WHEN e.kind='parent' THEN CASE WHEN e.src=e.local_id THEN 'Parent' ELSE 'Sub-item' END
       WHEN e.src=e.local_id THEN 'Blocks' ELSE 'Blocked by' END)::text AS direction
FROM edges e JOIN work_items other ON other.id=e.other_id JOIN allowed remote ON remote.id=other.project_id
JOIN project_states st ON st.id=other.state_id
ORDER BY e.local_id,remote.key,other.number,e.kind;

-- name: MovedItemKey :one
SELECT (p.key||'-'||w.number::text)::text FROM work_items w JOIN projects p ON p.id=w.project_id
WHERE w.id=item_by_key(sqlc.arg(key)::text,sqlc.arg(number)::bigint) AND p.key<>sqlc.arg(key)::text AND project_can(p.id,sqlc.arg(actor)::uuid,'project.read',false);

-- name: CopyStates :exec
-- In one statement, because the default view is made from the statuses that the first statement adds.
INSERT INTO project_states(project_id,name,state_group,position,aliases,icon,color)
SELECT sqlc.arg(target)::uuid,s.name,s.state_group,s.position,s.aliases,s.icon,s.color FROM project_states s
WHERE s.project_id=sqlc.arg(source)::uuid AND project_can(sqlc.arg(source)::uuid,sqlc.arg(actor)::uuid,'project.manage',true)
 AND project_can(sqlc.arg(target)::uuid,sqlc.arg(actor)::uuid,'project.manage',false);

-- name: CopyLabels :exec
INSERT INTO labels(project_id,name,color,icon,position,default_key)
SELECT sqlc.arg(target)::uuid,l.name,l.color,l.icon,l.position,l.default_key FROM labels l
WHERE l.project_id=sqlc.arg(source)::uuid AND project_can(sqlc.arg(source)::uuid,sqlc.arg(actor)::uuid,'project.manage',true)
 AND project_can(sqlc.arg(target)::uuid,sqlc.arg(actor)::uuid,'project.manage',false);

-- name: CopyFields :exec
-- Without archived fields and options. The positions are counted again, because fields with the same one are in the order they were added.
WITH kept AS (
 SELECT f.id,f.name,f.kind,f.hint,(row_number() OVER (ORDER BY f.position,f.created_at,f.id)-1)::int AS position FROM project_fields f
 WHERE f.project_id=sqlc.arg(source)::uuid AND f.archived_at IS NULL AND project_can(sqlc.arg(source)::uuid,sqlc.arg(actor)::uuid,'project.manage',true)
 AND project_can(sqlc.arg(target)::uuid,sqlc.arg(actor)::uuid,'project.manage',false)
), added AS (
 INSERT INTO project_fields(project_id,name,kind,hint,position)
 SELECT sqlc.arg(target)::uuid,name,kind,hint,position FROM kept RETURNING id,name
)
INSERT INTO project_field_options(field_id,name,position)
SELECT added.id,o.name,o.position FROM added JOIN kept USING(name) JOIN project_field_options o ON o.field_id=kept.id AND NOT o.archived;

-- name: CopyTemplates :exec
-- A template keeps the labels that the new project has by the same name.
INSERT INTO item_templates(project_id,name,title,priority,description,label_ids)
SELECT sqlc.arg(target)::uuid,t.name,t.title,t.priority,t.description,
 coalesce((SELECT array_agg(own.id ORDER BY given.position) FROM unnest(t.label_ids) WITH ORDINALITY given(id,position)
  JOIN labels l ON l.id=given.id AND l.project_id=t.project_id JOIN labels own ON own.project_id=sqlc.arg(target)::uuid AND own.name=l.name),'{}')
FROM item_templates t
WHERE t.project_id=sqlc.arg(source)::uuid AND project_can(sqlc.arg(source)::uuid,sqlc.arg(actor)::uuid,'project.manage',true)
 AND project_can(sqlc.arg(target)::uuid,sqlc.arg(actor)::uuid,'project.manage',false);

-- name: CopyBlockedRule :exec
UPDATE projects p SET blocked_rule=s.blocked_rule FROM projects s
WHERE p.id=sqlc.arg(target)::uuid AND s.id=sqlc.arg(source)::uuid AND project_can(sqlc.arg(source)::uuid,sqlc.arg(actor)::uuid,'project.manage',true)
 AND project_can(sqlc.arg(target)::uuid,sqlc.arg(actor)::uuid,'project.manage',false);
