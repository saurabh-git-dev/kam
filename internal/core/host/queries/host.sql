-- name: WritableProjects :many
SELECT p.key,p.name,s.id AS state_id
FROM projects p
JOIN LATERAL (
 SELECT id FROM project_states WHERE project_id=p.id
 ORDER BY CASE state_group WHEN 'backlog' THEN 0 WHEN 'unstarted' THEN 1 ELSE 3 END,position,id LIMIT 1
) s ON true
WHERE (sqlc.arg(project_key)::text='' OR p.key=sqlc.arg(project_key)::text)
 AND project_can(p.id,sqlc.arg(actor)::uuid,'items.write',false)
ORDER BY p.name,p.key;

-- name: CreateChoices :many
WITH target AS (
 SELECT p.id,p.key FROM projects p WHERE p.key=sqlc.arg(project_key)::text
 AND project_can(p.id,sqlc.arg(actor)::uuid,'items.write',false)
), choices AS (
 SELECT 'status'::text AS field,s.id AS id,s.name AS name,s.position::bigint AS rank FROM project_states s JOIN target t ON t.id=s.project_id
 UNION ALL
 SELECT 'assignee',u.id,u.name,0 FROM target t JOIN project_members pm ON pm.project_id=t.id
 JOIN people u ON u.id=pm.person_id AND u.active AND NOT u.machine
 UNION ALL
 SELECT 'module',m.id,m.name,0 FROM modules m JOIN target t ON t.id=m.project_id
 UNION ALL
 SELECT 'cycle',c.id,c.name,-EXTRACT(EPOCH FROM c.starts_on)::bigint FROM cycles c JOIN target t ON t.id=c.project_id
 UNION ALL
 SELECT 'labels',l.id,l.name,l.position FROM labels l JOIN target t ON t.id=l.project_id
 UNION ALL
 SELECT 'parent',w.id,(t.key || '-' || w.number::text || ' · ' || w.title)::text,-w.number FROM work_items w JOIN target t ON t.id=w.project_id WHERE w.archived_at IS NULL
), ranked AS (
 SELECT field,id,name,row_number() OVER (PARTITION BY field ORDER BY rank,name,id) AS position
 FROM choices
 WHERE (sqlc.arg(field)::text='' OR field=sqlc.arg(field)::text) AND strpos(lower(name),lower(sqlc.arg(search)::text))>0
)
SELECT field,id,name FROM ranked WHERE position<=sqlc.arg(max_options)::int ORDER BY field,position;

-- name: CreateAssignable :one
-- The person, when they may be given work in the project by the actor.
SELECT u.id FROM projects p JOIN project_members pm ON pm.project_id=p.id
JOIN people u ON u.id=pm.person_id AND u.active AND NOT u.machine
WHERE p.key=sqlc.arg(project_key)::text AND u.id=sqlc.arg(assignee)::uuid
 AND project_can(p.id,sqlc.arg(actor)::uuid,'items.write',false);

-- name: WritableItem :one
SELECT w.id FROM work_items w JOIN projects p ON p.id=w.project_id
WHERE w.id=item_by_key(sqlc.arg(project_key)::text,sqlc.arg(item_number)::bigint)
 AND project_can(p.id,sqlc.arg(actor)::uuid,'items.write',false)
FOR UPDATE OF w;

-- name: ItemContext :one
SELECT w.id,w.created_at,w.title,w.description,ARRAY(SELECT l.icon||':'||l.name FROM labels l JOIN item_labels il ON il.label_id=l.id
 WHERE il.item_id=w.id ORDER BY l.position,l.name)::text[] AS labels,w.priority,w.state_id,w.module_id,w.cycle_id,
 s.name AS state,s.state_group,s.icon AS state_icon,assignee_names(w.id)::text AS assignee,coalesce(w.due_date::text,'')::text AS due_date,(w.archived_at IS NOT NULL)::boolean AS archived,coalesce(m.name,'')::text AS module,coalesce(c.name,'')::text AS cycle,
 coalesce(parent.number,0)::bigint AS parent_number,parent.id AS parent_id,
 project_can(p.id,sqlc.arg(actor)::uuid,'items.write',false)::boolean AS can_edit
FROM projects p JOIN work_items w ON w.project_id=p.id JOIN project_states s ON s.project_id=p.id AND s.id=w.state_id
LEFT JOIN modules m ON m.id=w.module_id LEFT JOIN cycles c ON c.id=w.cycle_id
LEFT JOIN item_relations hierarchy ON hierarchy.source_id=w.id AND hierarchy.kind='parent'
LEFT JOIN work_items parent ON parent.id=hierarchy.target_id AND parent.project_id=p.id
WHERE w.id=item_by_key(sqlc.arg(project_key)::text,sqlc.arg(item_number)::bigint)
 AND project_can(p.id,sqlc.arg(actor)::uuid,'project.read',false);

-- name: ChildItems :many
SELECT child.id,child.number,child.title,st.name AS state,st.state_group,st.icon AS state_icon,count(*) OVER ()::int AS total
FROM work_items parent JOIN projects p ON p.id=parent.project_id
JOIN item_relations hierarchy ON hierarchy.target_id=parent.id AND hierarchy.kind='parent'
JOIN work_items child ON child.id=hierarchy.source_id AND child.project_id=p.id
JOIN project_states st ON st.id=child.state_id AND st.project_id=p.id
WHERE parent.id=sqlc.arg(item_id)::uuid AND p.key=sqlc.arg(project_key)::text
 AND project_can(p.id,sqlc.arg(actor)::uuid,'project.read',false)
ORDER BY child.number LIMIT 10;

-- name: RecentItemActivity :many
SELECT h.field,h.created_at AS at,u.name,
 CASE WHEN h.field='comment' AND c.deleted_at IS NULL THEN left(plain_mentions(coalesce(c.body,'')),361) ELSE '' END::text AS comment,
 coalesce(st.name,'')::text AS changed_state,coalesce(st.icon,'')::text AS changed_icon,
 count(*) OVER ()::int AS total
FROM item_activities h JOIN work_items w ON w.id=h.item_id JOIN projects p ON p.id=w.project_id
LEFT JOIN item_comments c ON c.id=h.comment_id
JOIN people u ON u.id=h.actor_id
LEFT JOIN project_states st ON h.field='state' AND st.project_id=p.id AND st.id::text=h.new_value
WHERE p.key=sqlc.arg(project_key)::text AND w.id=sqlc.arg(item_id)::uuid AND h.field<>'reaction'
 AND project_can(p.id,sqlc.arg(actor)::uuid,'project.read',false)
ORDER BY h.created_at DESC,h.id DESC LIMIT 5;

-- name: SearchWritableItems :many
SELECT p.key AS project_key,w.number,w.title,s.name AS state
FROM projects p JOIN work_items w ON w.project_id=p.id
JOIN project_states s ON s.project_id=p.id AND s.id=w.state_id
CROSS JOIN LATERAL (SELECT lower(p.key || '-' || w.number::text) AS item_key,lower(w.title) AS title) labels
WHERE project_can(p.id,sqlc.arg(actor)::uuid,'items.write',false)
 AND w.archived_at IS NULL AND (NOT sqlc.arg(filter)::boolean OR starts_with(labels.item_key,lower(sqlc.arg(search)::text))
      OR strpos(labels.title,lower(sqlc.arg(search)::text))>0)
ORDER BY CASE
 WHEN sqlc.arg(search)::text='' THEN 3
 WHEN labels.item_key=lower(sqlc.arg(search)::text) THEN 0
 WHEN starts_with(labels.item_key,lower(sqlc.arg(search)::text)) THEN 1
 WHEN strpos(labels.title,lower(sqlc.arg(search)::text))>0 THEN 2
 ELSE 3 END,
 p.key,w.number DESC
LIMIT sqlc.arg(max_items)::int;

-- name: MarkProviderSource :exec
SELECT set_config('app.via','conversation:'||sqlc.arg(kind)::text,true);

-- name: ItemsByNumber :many
SELECT p.key AS project_key,w.number,w.id,w.title,s.name AS state,s.icon AS state_icon
FROM projects p JOIN work_items w ON w.project_id=p.id JOIN project_states s ON s.project_id=p.id AND s.id=w.state_id
WHERE w.number=sqlc.arg(item_number)::bigint AND w.archived_at IS NULL
 AND project_can(p.id,sqlc.arg(actor)::uuid,'project.read',false)
ORDER BY w.updated_at DESC,p.key LIMIT 6;
-- name: SearchItems :many
SELECT w.id,p.key AS project_key,w.number,w.title,w.description,st.name AS state,st.state_group,st.icon AS state_icon,w.priority,ARRAY(SELECT l.icon||':'||l.name FROM labels l JOIN item_labels il ON il.label_id=l.id
 WHERE il.item_id=w.id ORDER BY l.position,l.name)::text[] AS labels,
 project_can(p.id,actor.id,'items.write',false)::boolean AS can_edit,
 assignee_names(w.id)::text AS assignee,coalesce(w.due_date::text,'')::text AS due_date,(w.archived_at IS NOT NULL)::boolean AS archived,
 coalesce(m.name,'')::text AS module,coalesce(cycle.name,'')::text AS cycle,
 coalesce(latest.field,'')::text AS activity_field,
 coalesce(author.name,'')::text AS activity_author,
 latest.at AS activity_at,
 CASE WHEN latest.field='comment' THEN left(plain_mentions(coalesce((SELECT c.body FROM item_comments c WHERE c.id=latest.comment_id AND c.deleted_at IS NULL),'')),361) ELSE '' END::text AS activity_excerpt
FROM people actor
JOIN person_roles wm ON wm.person_id=actor.id
CROSS JOIN projects p
JOIN work_items w ON w.project_id=p.id
JOIN project_states st ON st.project_id=p.id AND st.id=w.state_id
LEFT JOIN modules m ON m.project_id=p.id AND m.id=w.module_id
LEFT JOIN cycles cycle ON cycle.project_id=p.id AND cycle.id=w.cycle_id
-- A reminder or a reaction is not work on the item, so it never counts as its latest activity.
LEFT JOIN LATERAL (
 SELECT a.actor_id,a.field,a.comment_id,a.created_at AS at FROM item_activities a WHERE a.item_id=w.id AND a.field NOT IN ('reminder','code','reaction') ORDER BY a.created_at DESC,a.id DESC LIMIT 1
) latest ON true
LEFT JOIN people author ON author.id=latest.actor_id
WHERE actor.id=sqlc.arg(actor)::uuid AND actor.active
 AND project_can(p.id,actor.id,'project.read',false)
 AND (upper(p.key || '-' || w.number::text)=upper(sqlc.arg(search)::text)
      OR (sqlc.arg(search)::text !~* '^[a-z]{2,6}-[0-9]+$' AND w.archived_at IS NULL AND strpos(lower(w.title),lower(sqlc.arg(search)::text))>0))
ORDER BY (upper(p.key || '-' || w.number::text)=upper(sqlc.arg(search)::text)) DESC,p.key,w.number DESC
LIMIT 5;
-- name: ItemWritable :one
SELECT project_can(p.id,sqlc.arg(actor)::uuid,'items.write',false)::boolean
FROM work_items w JOIN projects p ON p.id=w.project_id WHERE w.id=sqlc.arg(item_id)::uuid;

-- name: ReadableItems :many
SELECT w.id,p.key AS project_key,w.number FROM work_items w JOIN projects p ON p.id=w.project_id
WHERE w.id=ANY(sqlc.arg(item_ids)::uuid[]) AND project_can(p.id,sqlc.arg(actor)::uuid,'project.read',false)
ORDER BY w.number;

-- name: ActivePeople :many
SELECT u.id,u.name FROM people u WHERE u.id=ANY(sqlc.arg(ids)::uuid[]) AND u.active;

-- name: Mentionable :many
-- Whom a comment or description in the project may mention: those whom the mention would also tell.
SELECT u.id,u.name FROM people u JOIN projects p ON p.key=sqlc.arg(project_key)::text
WHERE u.id=ANY(sqlc.arg(ids)::uuid[]) AND u.active AND NOT u.machine AND project_can(p.id,u.id,'project.read',false);

-- name: Sender :one
-- A person while they are active, with whether their role includes Pilot AI. The provider knows whose account in the
-- service it is.
SELECT actor.id,can(actor.id,'pilot.use')::boolean AS may_ask
FROM people actor JOIN person_roles wm ON wm.person_id=actor.id
WHERE actor.id=sqlc.arg(person_id)::uuid AND actor.active;

-- name: LockSender :one
-- Sender, with the person kept as they are until the transaction ends.
SELECT actor.id,can(actor.id,'pilot.use')::boolean AS may_ask
FROM people actor JOIN person_roles wm ON wm.person_id=actor.id
WHERE actor.id=sqlc.arg(person_id)::uuid AND actor.active
FOR SHARE OF actor,wm;

-- name: PeopleNames :many
SELECT u.id,u.name FROM people u WHERE u.id=ANY(sqlc.arg(ids)::uuid[]);

-- name: ItemActivities :many
SELECT h.id FROM item_activities h JOIN work_items w ON w.id=h.item_id JOIN projects p ON p.id=w.project_id
WHERE p.key=sqlc.arg(project_key)::text AND w.id=sqlc.arg(item_id)::uuid AND project_can(p.id,sqlc.arg(actor)::uuid,'project.read',false);

-- name: ListFilterNames :many
WITH readable_projects AS (
 SELECT id FROM projects WHERE project_can(id,sqlc.arg(actor)::uuid,'project.read',false)
), names AS (
 SELECT 'status'::text AS kind,lower(btrim(s.name))::text AS name FROM project_states s JOIN readable_projects p ON p.id=s.project_id
 UNION ALL
 SELECT 'status',alias FROM project_states s JOIN readable_projects p ON p.id=s.project_id CROSS JOIN unnest(s.aliases) alias
 UNION ALL
 SELECT 'module',lower(btrim(m.name)) FROM modules m JOIN readable_projects p ON p.id=m.project_id
 UNION ALL
 SELECT 'cycle',lower(btrim(c.name)) FROM cycles c JOIN readable_projects p ON p.id=c.project_id
)
SELECT DISTINCT kind,name FROM names WHERE name=ANY(sqlc.arg(candidates)::text[]);

-- name: ListWorkItems :many
SELECT w.id,p.key AS project_key,w.number,w.title,st.name AS status,st.state_group,st.icon AS state_icon,
 coalesce(m.name,'')::text AS module,coalesce(c.name,'')::text AS cycle,
 project_can(p.id,sqlc.arg(actor)::uuid,'items.write',false)::boolean AS can_edit
FROM projects p JOIN work_items w ON w.project_id=p.id JOIN project_states st ON st.project_id=p.id AND st.id=w.state_id
LEFT JOIN modules m ON m.project_id=p.id AND m.id=w.module_id
LEFT JOIN cycles c ON c.project_id=p.id AND c.id=w.cycle_id
-- A reminder or a reaction is not work on the item, so it never counts as its latest activity.
LEFT JOIN LATERAL (
 SELECT h.created_at AS at FROM item_activities h WHERE h.item_id=w.id AND h.field NOT IN ('reminder','code','reaction') ORDER BY h.created_at DESC,h.id DESC LIMIT 1
) latest ON true
CROSS JOIN LATERAL (SELECT lower(btrim(coalesce(m.name,''))) AS module,lower(btrim(coalesce(c.name,''))) AS cycle) names
WHERE project_can(p.id,sqlc.arg(actor)::uuid,'project.read',false)
 AND w.archived_at IS NULL AND (sqlc.arg(status)::text='' OR sqlc.arg(status)::text=ANY(st.aliases)
      OR (lower(btrim(st.name))=sqlc.arg(status)::text AND NOT EXISTS (
        SELECT 1 FROM project_states alternate WHERE alternate.project_id=p.id AND sqlc.arg(status)::text=ANY(alternate.aliases)
      )))
ORDER BY (
 CASE WHEN sqlc.arg(module)::text='' THEN 0 WHEN names.module=sqlc.arg(module)::text THEN 8 WHEN strpos(names.module,sqlc.arg(module)::text)>0 THEN 4 ELSE 0 END
 + CASE WHEN sqlc.arg(cycle)::text='' THEN 0 WHEN names.cycle=sqlc.arg(cycle)::text THEN 8 WHEN strpos(names.cycle,sqlc.arg(cycle)::text)>0 THEN 4 ELSE 0 END
 + coalesce((SELECT sum(CASE WHEN term=names.module OR term=names.cycle THEN 8
        WHEN strpos(names.module,term)>0 OR strpos(names.cycle,term)>0 THEN 4 ELSE 0 END)
      FROM unnest(sqlc.arg(hints)::text[]) term WHERE term<>''),0)
) DESC,latest.at DESC NULLS LAST,p.key,w.number DESC
LIMIT 6 OFFSET sqlc.arg(page_offset)::int;
-- name: SimilarWorkItems :many
-- Two shared words are needed, or all of them when the message has fewer. Comments count too. With recent,
-- the most recently changed item comes first among those that match the title as well.
WITH words AS (
 SELECT tsvector_to_array(to_tsvector('english'::regconfig,sqlc.arg(search)::text)) AS list,
  replace(plainto_tsquery('english'::regconfig,sqlc.arg(search)::text)::text,'&','|')::tsquery AS query
)
SELECT w.id,p.key AS project_key,w.number,w.title,st.name AS state,st.icon AS state_icon,
 project_can(p.id,sqlc.arg(actor)::uuid,'items.write',false)::boolean AS can_edit
FROM words CROSS JOIN work_items w JOIN projects p ON p.id=w.project_id JOIN project_states st ON st.id=w.state_id AND st.project_id=p.id
CROSS JOIN LATERAL (
 SELECT w.title || ' ' || w.description || ' ' || coalesce((SELECT string_agg(c.body,' ') FROM (SELECT a.body FROM item_comments a
  WHERE a.item_id=w.id AND a.deleted_at IS NULL ORDER BY a.id DESC LIMIT 20) c),'') AS body
) said
CROSS JOIN LATERAL (
 SELECT (SELECT count(*) FROM unnest(words.list) word WHERE word=ANY(tsvector_to_array(to_tsvector('english'::regconfig,said.body)))) AS total,
  (SELECT count(*) FROM unnest(words.list) word WHERE word=ANY(tsvector_to_array(to_tsvector('english'::regconfig,w.title)))) AS title
) hits
WHERE to_tsvector('english'::regconfig,said.body) @@ words.query AND project_can(p.id,sqlc.arg(actor)::uuid,'project.read',false)
 AND w.archived_at IS NULL AND hits.total>=least(2,cardinality(words.list))
ORDER BY hits.title DESC,CASE WHEN sqlc.arg(recent)::boolean THEN w.updated_at END DESC NULLS LAST,hits.total DESC,w.number DESC
LIMIT sqlc.arg(max_items)::int;

-- name: OwnItemActivity :many
-- What the current transaction just recorded.
SELECT h.id,h.field,coalesce(h.old_value,'')::text AS old_value,h.new_value,
 coalesce(old_state.name,old_person.name,h.old_value,'')::text AS old_label,coalesce(new_state.name,new_person.name,h.new_value)::text AS new_label,
 (h.new_value=CASE h.field WHEN 'state' THEN w.state_id::text WHEN 'priority' THEN w.priority WHEN 'label' THEN
   CASE WHEN EXISTS (SELECT 1 FROM item_labels il JOIN labels l ON l.id=il.label_id
    WHERE il.item_id=w.id AND l.name=h.new_value) THEN h.new_value ELSE '' END
  WHEN 'assignee' THEN CASE WHEN EXISTS (
   SELECT 1 FROM item_assignees a WHERE a.item_id=w.id AND a.person_id::text=coalesce(nullif(h.new_value,''),h.old_value)
  ) THEN coalesce(nullif(h.new_value,''),h.old_value) ELSE '' END WHEN 'due date' THEN coalesce(w.due_date::text,'') ELSE h.new_value END)::boolean AS is_current,
 h.created_at AS at,EXISTS (SELECT 1 FROM item_activities later WHERE later.item_id=w.id AND later.id>h.id AND later.created_at<>h.created_at
  AND later.field NOT IN ('comment','reaction','reminder','merge','code','blocked'))::boolean AS changed_since
FROM item_activities h JOIN work_items w ON w.id=h.item_id JOIN projects p ON p.id=w.project_id
LEFT JOIN project_states old_state ON h.field='state' AND old_state.project_id=p.id AND old_state.id::text=h.old_value
LEFT JOIN project_states new_state ON h.field='state' AND new_state.project_id=p.id AND new_state.id::text=h.new_value
LEFT JOIN people old_person ON h.field='assignee' AND old_person.id::text=h.old_value
LEFT JOIN people new_person ON h.field='assignee' AND new_person.id::text=h.new_value
WHERE p.key=sqlc.arg(project_key)::text AND w.id=sqlc.arg(item_id)::uuid AND h.actor_id=sqlc.arg(actor)::uuid
 AND h.field IN ('comment','state','priority','label','assignee','due date')
 AND (h.field<>'comment' OR EXISTS(SELECT 1 FROM item_comments c WHERE c.id=h.comment_id AND c.deleted_at IS NULL))
 AND h.created_at=now()
ORDER BY h.id;

-- name: DeleteUntouchedItem :execrows
-- Undo of new work from the chat bot. Only its creator may, and only while nothing has happened to it since it was created:
-- no later change, nothing from anyone else, no relation and no file.
DELETE FROM work_items w USING projects p
WHERE p.id=w.project_id AND p.key=sqlc.arg(project_key)::text AND w.number=sqlc.arg(item_number)::bigint
 AND w.created_by=sqlc.arg(actor)::uuid AND project_can(p.id,sqlc.arg(actor)::uuid,'items.write',false)
 AND w.archived_at IS NULL AND w.updated_at=w.created_at
 AND NOT EXISTS (SELECT 1 FROM item_activities h WHERE h.item_id=w.id AND (h.actor_id<>w.created_by OR h.created_at<>w.created_at))
 AND NOT EXISTS (SELECT 1 FROM item_relations r WHERE w.id IN (r.source_id,r.target_id))
 AND NOT EXISTS (SELECT 1 FROM item_attachments a WHERE a.item_id=w.id);
-- name: AttachFetchedFile :one
-- A file fetched from a chat service. Access is checked now, not when the file was asked for. Without it nothing is
-- returned.
WITH target AS (
 SELECT w.id,m.person_id FROM work_items w JOIN projects p ON p.id=w.project_id
 JOIN person_roles m ON m.person_id=sqlc.arg(actor)::uuid
 WHERE w.id=sqlc.arg(item_id)::uuid AND project_can(p.id,m.person_id,'items.write',false)
), stored AS (
 INSERT INTO files(id,file_name,size_bytes,uploaded_by,media_type,sha256)
 SELECT sqlc.arg(attachment_id)::uuid,sqlc.arg(file_name)::text,sqlc.arg(size_bytes)::bigint,person_id,sqlc.arg(media_type)::text,sqlc.arg(digest)::text FROM target
 RETURNING id
)
INSERT INTO item_attachments(id,item_id,comment_id,uploaded_by)
SELECT s.id,t.id,sqlc.narg(comment_id)::bigint,t.person_id FROM stored s, target t RETURNING id;

-- name: WorkItemKey :one
SELECT p.key,w.number FROM work_items w JOIN projects p ON p.id=w.project_id WHERE w.id=sqlc.arg(item_id)::uuid;

-- name: WorkspaceLogo :one
SELECT image FROM workspace_logos WHERE name=sqlc.arg(name)::text;

-- name: OwnCommentText :one
-- A comment of the person on the item, while they may still write comments in its project. With a change it is locked
-- until the transaction ends.
SELECT c.body FROM item_comments c JOIN work_items w ON w.id=c.item_id JOIN projects p ON p.id=w.project_id
WHERE c.id=sqlc.arg(id)::bigint AND c.item_id=sqlc.arg(item_id)::uuid AND c.author_id=sqlc.arg(actor)::uuid AND c.deleted_at IS NULL
 AND p.key=sqlc.arg(project_key)::text AND project_can(p.id,sqlc.arg(actor)::uuid,'comments.write',false)
FOR UPDATE OF c;
