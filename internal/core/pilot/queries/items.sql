-- name: People :many
-- Only people this person already sees elsewhere: in their projects, or in the list for wiki comments.
SELECT x.id,x.name FROM people x WHERE x.active AND NOT x.machine AND x.name<>'' AND (
 EXISTS(SELECT 1 FROM projects p WHERE project_can(p.id,sqlc.arg(actor)::uuid,'project.read',false)
  AND (EXISTS(SELECT 1 FROM project_members pm WHERE pm.project_id=p.id AND pm.person_id=x.id)
   OR EXISTS(SELECT 1 FROM item_assignees a JOIN work_items w ON w.id=a.item_id WHERE w.project_id=p.id AND a.person_id=x.id)))
 OR EXISTS(SELECT 1 FROM person_roles m WHERE m.person_id=x.id) AND can(sqlc.arg(actor)::uuid,'wiki.write'))
ORDER BY lower(x.name),x.id;

-- name: Item :one
SELECT w.id,p.key AS project_key,w.number,w.title,w.description,w.priority,st.name AS state,st.icon AS state_icon,st.state_group,
 coalesce(w.start_date::text,'')::text AS start_date,coalesce(w.due_date::text,'')::text AS due_date,assignee_names(w.id)::text AS assignees,
 coalesce((SELECT string_agg(l.name,', ' ORDER BY l.position,l.name) FROM item_labels il JOIN labels l ON l.id=il.label_id WHERE il.item_id=w.id),'')::text AS labels,
 coalesce(m.name,'')::text AS module,coalesce(c.name,'')::text AS cycle,w.created_at,(w.archived_at IS NOT NULL)::boolean AS archived
FROM work_items w JOIN projects p ON p.id=w.project_id JOIN project_states st ON st.id=w.state_id
LEFT JOIN modules m ON m.id=w.module_id LEFT JOIN cycles c ON c.id=w.cycle_id
WHERE (p.key=sqlc.arg(key)::text AND w.id=sqlc.narg(item_id)::uuid OR w.id=item_by_key(sqlc.arg(key)::text,sqlc.narg(number)::bigint))
 AND project_can(p.id,sqlc.arg(actor)::uuid,'project.read',false);

-- name: ItemRelations :many
-- Only parent and blocking links to a hidden project are listed, by key alone, as on the board.
SELECT r.kind,(coalesce(r.duplicate_item_id,r.source_id)=anchor.id)::boolean AS outgoing,(r.duplicate_item_id IS NOT NULL)::boolean AS directed,other.key AS project_key,w.number,seen.readable::boolean AS readable,
 (other.id=home.id)::boolean AS same_project,
 (CASE WHEN seen.readable THEN w.title ELSE '' END)::text AS title,(CASE WHEN seen.readable THEN st.name ELSE '' END)::text AS state
FROM work_items anchor JOIN projects home ON home.id=anchor.project_id
JOIN item_relations r ON anchor.id IN (r.source_id,r.target_id)
JOIN work_items w ON w.id=CASE WHEN r.source_id=anchor.id THEN r.target_id ELSE r.source_id END
JOIN project_states st ON st.id=w.state_id JOIN projects other ON other.id=w.project_id
CROSS JOIN LATERAL (SELECT project_can(other.id,sqlc.arg(actor)::uuid,'project.read',false) AS readable) seen
WHERE home.key=sqlc.arg(key)::text AND anchor.id=sqlc.arg(item_id)::uuid
 AND (seen.readable OR r.kind IN ('parent','blocks'))
 AND project_can(home.id,sqlc.arg(actor)::uuid,'project.read',false)
ORDER BY r.kind,other.key,w.number;

-- name: ListItems :many
SELECT p.key AS project_key,w.number,w.title,st.name AS state,st.icon AS state_icon,w.priority,coalesce(w.due_date::text,'')::text AS due_date,
 assignee_names(w.id)::text AS assignees,count(*) OVER()::bigint AS total
FROM work_items w JOIN projects p ON p.id=w.project_id JOIN project_states st ON st.id=w.state_id
WHERE p.key=ANY(sqlc.arg(keys)::text[]) AND w.archived_at IS NULL
 AND project_can(p.id,sqlc.arg(actor)::uuid,'project.read',false)
 AND (sqlc.arg(state_group)::text='any' OR st.state_group=sqlc.arg(state_group)::text
  OR sqlc.arg(state_group)::text='open' AND st.state_group NOT IN ('completed','cancelled'))
 AND (sqlc.arg(due)::text='any' OR sqlc.arg(due)::text='overdue' AND w.due_date<today(sqlc.arg(actor)::uuid)
  OR sqlc.arg(due)::text='next_7_days' AND w.due_date BETWEEN today(sqlc.arg(actor)::uuid) AND today(sqlc.arg(actor)::uuid)+7)
 AND (NOT sqlc.arg(unassigned)::boolean OR NOT EXISTS(SELECT 1 FROM item_assignees a WHERE a.item_id=w.id))
 AND (NOT sqlc.arg(mine)::boolean OR EXISTS(SELECT 1 FROM item_assignees a WHERE a.item_id=w.id AND a.person_id=sqlc.arg(actor)::uuid))
 AND (sqlc.arg(assignee)::text='' OR EXISTS(SELECT 1 FROM item_assignees a JOIN people x ON x.id=a.person_id
  WHERE a.item_id=w.id AND (x.id::text=lower(sqlc.arg(assignee)::text) OR lower(x.name)=lower(sqlc.arg(assignee)::text))))
 AND (sqlc.arg(module)::text='' OR EXISTS(SELECT 1 FROM modules m WHERE m.id=w.module_id AND lower(m.name)=lower(sqlc.arg(module)::text)))
 AND (sqlc.arg(cycle)::text='' OR EXISTS(SELECT 1 FROM cycles c WHERE c.id=w.cycle_id
  AND (lower(c.name)=lower(sqlc.arg(cycle)::text) OR sqlc.arg(cycle)::text='current' AND today(sqlc.arg(actor)::uuid) BETWEEN c.starts_on AND c.ends_on)))
 AND (NOT sqlc.arg(blocked)::boolean
  OR EXISTS(SELECT 1 FROM item_labels il JOIN labels l ON l.id=il.label_id WHERE il.item_id=w.id AND l.default_key='blocked')
  OR EXISTS(SELECT 1 FROM item_relations r JOIN work_items b ON b.id=r.source_id JOIN project_states bs ON bs.id=b.state_id
   WHERE r.target_id=w.id AND r.kind='blocks' AND b.archived_at IS NULL AND bs.state_group NOT IN ('completed','cancelled')))
 AND (sqlc.narg(changed_since)::timestamptz IS NULL OR w.updated_at>sqlc.narg(changed_since)::timestamptz)
ORDER BY w.due_date NULLS LAST,array_position(ARRAY['urgent','high','medium','low','none'],w.priority),p.key,w.number
LIMIT sqlc.arg(max_rows)::int;

-- name: Modules :many
SELECT m.name,count(w.id) FILTER (WHERE st.state_group NOT IN ('completed','cancelled'))::bigint AS open,
 count(w.id) FILTER (WHERE st.state_group='completed')::bigint AS completed
FROM modules m JOIN projects p ON p.id=m.project_id
LEFT JOIN work_items w ON w.module_id=m.id AND w.archived_at IS NULL LEFT JOIN project_states st ON st.id=w.state_id
WHERE p.key=sqlc.arg(key)::text
 AND project_can(p.id,sqlc.arg(actor)::uuid,'project.read',false)
GROUP BY m.id,m.name ORDER BY m.name;

-- name: ProjectCounts :one
SELECT p.name,
 count(w.id) FILTER (WHERE st.state_group='backlog')::bigint AS backlog,count(w.id) FILTER (WHERE st.state_group='unstarted')::bigint AS unstarted,
 count(w.id) FILTER (WHERE st.state_group='started')::bigint AS started,count(w.id) FILTER (WHERE st.state_group='completed')::bigint AS completed,
 count(w.id) FILTER (WHERE st.state_group='cancelled')::bigint AS cancelled,
 count(w.id) FILTER (WHERE w.created_at>now()-interval '7 days')::bigint AS created_this_week,
 count(w.id) FILTER (WHERE st.state_group='completed' AND EXISTS(SELECT 1 FROM item_activities a WHERE a.item_id=w.id AND a.field='state'
  AND a.new_value=w.state_id::text AND a.created_at>now()-interval '7 days'))::bigint AS completed_this_week
FROM projects p LEFT JOIN work_items w ON w.project_id=p.id AND w.archived_at IS NULL LEFT JOIN project_states st ON st.id=w.state_id
WHERE p.key=sqlc.arg(key)::text
 AND project_can(p.id,sqlc.arg(actor)::uuid,'project.read',false)
GROUP BY p.id,p.name;

-- name: ProjectChanges :many
SELECT w.number,w.title,u.name AS actor,s.name AS state,a.created_at AS at
FROM item_activities a JOIN work_items w ON w.id=a.item_id JOIN projects p ON p.id=w.project_id JOIN people u ON u.id=a.actor_id
JOIN project_states s ON s.project_id=p.id AND s.id::text=a.new_value
WHERE a.field='state' AND a.created_at>now()-interval '7 days' AND w.archived_at IS NULL AND p.key=sqlc.arg(key)::text
 AND project_can(p.id,sqlc.arg(actor)::uuid,'project.read',false)
ORDER BY a.created_at DESC,a.id DESC LIMIT 40;

-- name: ItemToChange :one
SELECT w.id,w.number,p.key AS project_key,p.id AS project_id,w.title,w.description,w.priority,w.state_id,st.name AS state,
 coalesce(w.start_date::text,'')::text AS start_date,coalesce(w.due_date::text,'')::text AS due_date,
 w.module_id,coalesce(m.name,'')::text AS module,w.cycle_id,coalesce(c.name,'')::text AS cycle,(w.archived_at IS NOT NULL)::boolean AS archived,
 ARRAY(SELECT a.person_id FROM item_assignees a WHERE a.item_id=w.id ORDER BY a.person_id)::uuid[] AS assignees,
 ARRAY(SELECT l.label_id FROM item_labels l WHERE l.item_id=w.id ORDER BY l.label_id)::uuid[] AS labels,
 h.target_id AS parent_id,coalesce(p.key||'-'||pw.number,'')::text AS parent_key
FROM work_items w JOIN projects p ON p.id=w.project_id JOIN project_states st ON st.id=w.state_id
LEFT JOIN modules m ON m.id=w.module_id LEFT JOIN cycles c ON c.id=w.cycle_id LEFT JOIN pilot_project_settings a ON a.project_id=p.id
LEFT JOIN item_relations h ON h.source_id=w.id AND h.kind='parent' LEFT JOIN work_items pw ON pw.id=h.target_id
WHERE (p.key=sqlc.arg(key)::text AND w.id=sqlc.narg(item_id)::uuid OR w.id=item_by_key(sqlc.arg(key)::text,sqlc.narg(number)::bigint))
 AND coalesce(a.mode,'propose') IN ('propose','act') AND coalesce((SELECT t.highest_mode FROM pilot_settings t),'act')<>'read'
 AND project_can(p.id,sqlc.arg(actor)::uuid,'items.write',false)
FOR UPDATE OF w;

-- name: Members :many
-- The people who can be assigned and mentioned in a project, as in ChangeChoices, for everyone who can open it.
SELECT u.id,u.name FROM projects p JOIN project_members pm ON pm.project_id=p.id JOIN people u ON u.id=pm.person_id AND u.active AND NOT u.machine
WHERE p.key=sqlc.arg(key)::text AND project_can(p.id,sqlc.arg(actor)::uuid,'project.read',false) ORDER BY lower(u.name),u.id;

-- name: ChangeChoices :many
WITH target AS (
 SELECT p.id FROM projects p WHERE p.key=sqlc.arg(key)::text
 AND project_can(p.id,sqlc.arg(actor)::uuid,'items.write',false)
)
SELECT x.field::text AS field,x.id::uuid AS id,x.name::text AS name,x.state_group::text AS state_group FROM (
 SELECT 'state' AS field,s.id,s.name,CASE s.state_group WHEN 'backlog' THEN 0 WHEN 'unstarted' THEN 1 ELSE 3 END AS grp,s.position::bigint AS pos,s.state_group FROM project_states s JOIN target t ON t.id=s.project_id
 UNION ALL SELECT 'assignee',u.id,u.name,0,0,'' FROM target t JOIN project_members pm ON pm.project_id=t.id JOIN people u ON u.id=pm.person_id AND u.active AND NOT u.machine
 UNION ALL SELECT 'module',m.id,m.name,0,0,'' FROM modules m JOIN target t ON t.id=m.project_id
 UNION ALL SELECT 'cycle',c.id,c.name,0,-EXTRACT(EPOCH FROM c.starts_on)::bigint,'' FROM cycles c JOIN target t ON t.id=c.project_id
 UNION ALL SELECT 'label',l.id,l.name,0,l.position::bigint,'' FROM labels l JOIN target t ON t.id=l.project_id
) x ORDER BY x.field,x.grp,x.pos,x.name,x.id;

-- name: SimilarOpen :one
-- An open work item whose title is much like a new one, so that creating it asks first.
SELECT w.number,w.title FROM work_items w JOIN projects p ON p.id=w.project_id JOIN project_states st ON st.id=w.state_id
WHERE p.key=sqlc.arg(key)::text AND w.archived_at IS NULL AND st.state_group NOT IN ('completed','cancelled')
 AND similarity(lower(w.title),lower(sqlc.arg(title)::text))>=0.6
ORDER BY similarity(lower(w.title),lower(sqlc.arg(title)::text)) DESC,w.number LIMIT 1;

-- name: ChangesSince :many
-- What others did to a work item after the person's own entries, for an undo that asks first. A reaction changes nothing.
SELECT h.field,coalesce(pe.name,'')::text AS name FROM item_activities h LEFT JOIN people pe ON pe.id=h.actor_id
WHERE h.item_id=sqlc.arg(item_id)::uuid AND h.actor_id<>sqlc.arg(actor)::uuid AND h.id>sqlc.arg(after)::bigint AND h.field<>'reaction' ORDER BY h.id LIMIT 20;

-- name: ChangedBy :one
-- Who last changed a field of a work item, other than the person.
SELECT coalesce(pe.name,'')::text AS name FROM item_activities h LEFT JOIN people pe ON pe.id=h.actor_id
WHERE h.item_id=sqlc.arg(item_id)::uuid AND h.field=sqlc.arg(field)::text AND h.actor_id<>sqlc.arg(actor)::uuid ORDER BY h.id DESC LIMIT 1;

-- name: ActivityJustAdded :many
SELECT id FROM item_activities WHERE item_id=sqlc.arg(item_id)::uuid AND actor_id=sqlc.arg(actor)::uuid AND created_at=now() ORDER BY id;

-- name: OthersWorkedOn :one
SELECT EXISTS(SELECT 1 FROM item_activities WHERE item_id=sqlc.arg(item_id)::uuid AND actor_id<>sqlc.arg(actor)::uuid AND field<>'reaction')::boolean AS others;

-- name: MarkPilotSource :exec
SELECT set_config('app.via','pilot',true);

-- name: MarkAppSource :exec
SELECT set_config('app.via','app:'||sqlc.arg(app)::text,true);

-- name: PilotWikiOpen :one
SELECT (NOT EXISTS(SELECT 1 FROM projects p JOIN people u ON u.active AND u.kind<>'bot' AND project_can(p.id,u.id,'project.read',false)
 WHERE p.key=sqlc.arg(key)::text AND NOT can(u.id,'wiki.read')))::boolean AS open;

-- name: ItemFile :one
-- A file can be linked to several items; any one the person can read will do.
SELECT f.file_name,f.size_bytes,f.media_type,p.key AS project_key,w.number FROM item_attachments a JOIN files f ON f.id=a.id JOIN work_items w ON w.id=a.item_id JOIN projects p ON p.id=w.project_id
WHERE a.id=sqlc.arg(id)::uuid AND a.deleted_at IS NULL AND NOT a.draft AND project_can(p.id,sqlc.arg(actor)::uuid,'project.read',false)
ORDER BY w.number LIMIT 1;

-- name: ProjectRepositories :many
-- The connected repositories of these projects, where this person can read the project. The caller must still check each
-- one with the account of the person. One at a host reached through an app counts only under the app's active
-- installation, while it can reach it.
SELECT h.id AS host_id,r.repository_id,p.key FROM project_repositories r JOIN projects p ON p.id=r.project_id
 JOIN code_hosts h ON h.id::text=r.host LEFT JOIN code_host_apps a ON h.app AND a.kind=h.kind
WHERE p.key=ANY(sqlc.arg(keys)::text[]) AND project_can(p.id,sqlc.arg(actor)::uuid,'project.read',false)
 AND (NOT h.app OR (a.installation_id=r.installation_id AND r.unreachable_at IS NULL))
ORDER BY h.app DESC,h.id,r.repository_id,p.key LIMIT 100;

-- name: ClosedRepositories :many
-- Repositories of projects where Pilot may not read code. A private chat that reads beyond its projects leaves them
-- out, so a project's choice holds everywhere.
SELECT DISTINCT r.host::uuid AS host_id,r.repository_id FROM project_repositories r JOIN projects p ON p.id=r.project_id
 LEFT JOIN pilot_project_settings a ON a.project_id=p.id
WHERE NOT (coalesce(a.mode,'propose')<>'off' AND coalesce(a.read_source,false));

-- name: PilotOffered :one
SELECT (can(sqlc.arg(actor)::uuid,'pilot.use') AND pilot_on(p.id))::boolean FROM projects p WHERE p.key=sqlc.arg(key)::text;

-- name: Asker :one
SELECT p.id,p.email,p.name,m.role,coalesce((SELECT array_agg(r.permission) FROM role_permissions r WHERE r.kind=m.role_kind AND r.role=m.role),'{}')::text[] AS permissions
FROM people p JOIN person_roles m ON m.person_id=p.id
WHERE p.id=sqlc.arg(person_id)::uuid AND p.active;
