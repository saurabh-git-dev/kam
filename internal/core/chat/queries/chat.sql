-- name: SlackWritableProjects :many
SELECT p.key,p.name,s.id AS state_id
FROM projects p
JOIN LATERAL (
 SELECT id FROM project_states WHERE project_id=p.id
 ORDER BY CASE state_group WHEN 'backlog' THEN 0 WHEN 'unstarted' THEN 1 ELSE 3 END,position,id LIMIT 1
) s ON true
WHERE (sqlc.arg(project_key)::text='' OR p.key=sqlc.arg(project_key)::text)
 AND project_can(p.id,sqlc.arg(actor)::uuid,'items.write')
ORDER BY p.name,p.key;

-- name: SlackCreateChoices :many
WITH target AS (
 SELECT p.id,p.key FROM projects p WHERE p.key=sqlc.arg(project_key)::text
 AND project_can(p.id,sqlc.arg(actor)::uuid,'items.write')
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

-- name: SlackCreateAssigneeEmail :one
SELECT u.email FROM projects p JOIN project_members pm ON pm.project_id=p.id
JOIN people u ON u.id=pm.person_id AND u.active AND NOT u.machine
WHERE p.key=sqlc.arg(project_key)::text AND u.id=sqlc.arg(assignee)::uuid
 AND project_can(p.id,sqlc.arg(actor)::uuid,'items.write');

-- name: SlackWritableItem :one
SELECT w.id FROM work_items w JOIN projects p ON p.id=w.project_id
-- An old key leads to the item after it moved to another project (ATL-268).
WHERE w.id=item_by_key(sqlc.arg(project_key)::text,sqlc.arg(item_number)::bigint)
 AND project_can(p.id,sqlc.arg(actor)::uuid,'items.write')
FOR UPDATE OF w;

-- name: SlackItemContext :one
SELECT w.id,w.title,w.description,ARRAY(SELECT l.icon||':'||l.name FROM labels l JOIN item_labels il ON il.label_id=l.id
 WHERE il.item_id=w.id ORDER BY l.position,l.name)::text[] AS labels,w.priority,w.state_id,w.module_id,w.cycle_id,
 s.name AS state,s.state_group,s.icon AS state_icon,assignee_names(w.id)::text AS assignee,coalesce(w.due_date::text,'')::text AS due_date,(w.archived_at IS NOT NULL)::boolean AS archived,coalesce(m.name,'')::text AS module,coalesce(c.name,'')::text AS cycle,
 coalesce(parent.number,0)::bigint AS parent_number,parent.id AS parent_id,
 project_can(p.id,sqlc.arg(actor)::uuid,'items.write')::boolean AS can_edit
FROM projects p JOIN work_items w ON w.project_id=p.id JOIN project_states s ON s.project_id=p.id AND s.id=w.state_id
LEFT JOIN modules m ON m.id=w.module_id LEFT JOIN cycles c ON c.id=w.cycle_id
LEFT JOIN item_relations hierarchy ON hierarchy.source_id=w.id AND hierarchy.kind='parent'
LEFT JOIN work_items parent ON parent.id=hierarchy.target_id AND parent.project_id=p.id
WHERE w.id=item_by_key(sqlc.arg(project_key)::text,sqlc.arg(item_number)::bigint)
 AND project_can(p.id,sqlc.arg(actor)::uuid,'project.read');

-- name: SlackChildItems :many
SELECT child.id,child.number,child.title,st.name AS state,st.state_group,st.icon AS state_icon,count(*) OVER ()::int AS total
FROM work_items parent JOIN projects p ON p.id=parent.project_id
JOIN item_relations hierarchy ON hierarchy.target_id=parent.id AND hierarchy.kind='parent'
JOIN work_items child ON child.id=hierarchy.source_id AND child.project_id=p.id
JOIN project_states st ON st.id=child.state_id AND st.project_id=p.id
WHERE parent.id=sqlc.arg(item_id)::uuid AND p.key=sqlc.arg(project_key)::text
 AND project_can(p.id,sqlc.arg(actor)::uuid,'project.read')
ORDER BY child.number LIMIT 10;

-- name: SlackRecentItemActivity :many
SELECT h.field,h.at,u.name,
 CASE WHEN h.field='comment' THEN left(plain_mentions(coalesce(c.body,'')),361) ELSE '' END::text AS comment,
 coalesce(st.name,'')::text AS changed_state,coalesce(st.icon,'')::text AS changed_icon,
 count(*) OVER ()::int AS total
FROM item_activities h JOIN work_items w ON w.id=h.item_id JOIN projects p ON p.id=w.project_id
LEFT JOIN item_comments c ON c.id=h.comment_id
JOIN people u ON u.id=h.actor
LEFT JOIN project_states st ON h.field='state' AND st.project_id=p.id AND st.id::text=h.new_value
WHERE p.key=sqlc.arg(project_key)::text AND w.id=sqlc.arg(item_id)::uuid
 AND project_can(p.id,sqlc.arg(actor)::uuid,'project.read')
ORDER BY h.at DESC,h.id DESC LIMIT 5;

-- name: SearchSlackWritableItems :many
SELECT p.key AS project_key,w.number,w.title,s.name AS state
FROM projects p JOIN work_items w ON w.project_id=p.id
JOIN project_states s ON s.project_id=p.id AND s.id=w.state_id
CROSS JOIN LATERAL (SELECT lower(p.key || '-' || w.number::text) AS item_key,lower(w.title) AS title) labels
WHERE project_can(p.id,sqlc.arg(actor)::uuid,'items.write')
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

-- name: MarkSlackSource :exec
SELECT set_config('app.via','slack',true);

-- name: SlackItemsByNumber :many
-- The items with this number in the projects the actor can read, the most recently changed first (ATL-248).
SELECT p.key AS project_key,w.number,w.id,w.title,s.name AS state,s.icon AS state_icon
FROM projects p JOIN work_items w ON w.project_id=p.id JOIN project_states s ON s.project_id=p.id AND s.id=w.state_id
WHERE w.number=sqlc.arg(item_number)::bigint AND w.archived_at IS NULL
 AND project_can(p.id,sqlc.arg(actor)::uuid,'project.read')
ORDER BY w.updated_at DESC,p.key LIMIT 6;
-- name: SearchChatWorkItems :many
-- The cards of up to five items that a person, while active, finds by key or title in a chat service.
SELECT w.id,p.key AS project_key,w.number,w.title,w.description,st.name AS state,st.state_group,st.icon AS state_icon,w.priority,ARRAY(SELECT l.icon||':'||l.name FROM labels l JOIN item_labels il ON il.label_id=l.id
 WHERE il.item_id=w.id ORDER BY l.position,l.name)::text[] AS labels,
 project_can(p.id,actor.id,'items.write')::boolean AS can_edit,
 assignee_names(w.id)::text AS assignee,coalesce(w.due_date::text,'')::text AS due_date,(w.archived_at IS NOT NULL)::boolean AS archived,
 coalesce(m.name,'')::text AS module,coalesce(cycle.name,'')::text AS cycle,
 coalesce(latest.field,'')::text AS activity_field,
 coalesce(nullif(author.name,''),author.email,'')::text AS activity_author,
 latest.at AS activity_at,
 CASE WHEN latest.field='comment' THEN left(plain_mentions(coalesce((SELECT c.body FROM item_comments c WHERE c.id=latest.comment_id),'')),361) ELSE '' END::text AS activity_excerpt
FROM people actor
JOIN members wm ON wm.person_id=actor.id
CROSS JOIN projects p
JOIN work_items w ON w.project_id=p.id
JOIN project_states st ON st.project_id=p.id AND st.id=w.state_id
LEFT JOIN modules m ON m.project_id=p.id AND m.id=w.module_id
LEFT JOIN cycles cycle ON cycle.project_id=p.id AND cycle.id=w.cycle_id
-- A reminder is not work on the item, so it never counts as its latest activity.
LEFT JOIN LATERAL (
 SELECT a.actor,a.field,a.comment_id,a.at FROM item_activities a WHERE a.item_id=w.id AND a.field NOT IN ('reminder','code') ORDER BY a.at DESC,a.id DESC LIMIT 1
) latest ON true
LEFT JOIN people author ON author.id=latest.actor
WHERE actor.id=sqlc.arg(actor)::uuid AND actor.active
 AND project_can(p.id,actor.id,'project.read')
 AND (upper(p.key || '-' || w.number::text)=upper(sqlc.arg(search)::text)
      OR (sqlc.arg(search)::text !~* '^[a-z]{2,6}-[0-9]+$' AND w.archived_at IS NULL AND strpos(lower(w.title),lower(sqlc.arg(search)::text))>0))
ORDER BY (upper(p.key || '-' || w.number::text)=upper(sqlc.arg(search)::text)) DESC,p.key,w.number DESC
LIMIT 5;
-- name: ChatItemWritable :one
-- Whether a person may edit an item, for what a chat provider keeps of it, such as a linked thread or a file to fetch.
SELECT project_can(p.id,sqlc.arg(actor)::uuid,'items.write')::boolean
FROM work_items w JOIN projects p ON p.id=w.project_id WHERE w.id=sqlc.arg(item_id)::uuid;

-- name: ChatReadableItems :many
-- Those of the items that a person may read, such as the items linked to a thread of a chat service.
SELECT w.id,p.key AS project_key,w.number FROM work_items w JOIN projects p ON p.id=w.project_id
WHERE w.id=ANY(sqlc.arg(item_ids)::uuid[]) AND project_can(p.id,sqlc.arg(actor)::uuid,'project.read')
ORDER BY w.number;

-- name: ChatActivePeople :many
-- The names of those of the people who are active, such as the people a chat provider knows the accounts of.
SELECT u.id,u.name FROM people u WHERE u.id=ANY(sqlc.arg(ids)::uuid[]) AND u.active;

-- name: ChatSender :one
-- A person while they are active, with whether their role includes Pilot. The provider knows whose account in the
-- service it is. In a transaction, the person stays as they are until it ends.
SELECT actor.id,can(actor.id,'ai.use')::boolean AS may_ask
FROM people actor JOIN members wm ON wm.person_id=actor.id
WHERE actor.id=sqlc.arg(person_id)::uuid AND actor.active
FOR SHARE OF actor,wm;

-- name: ChatPeopleNames :many
-- The names of people, whether or not they are active, such as who linked a thread.
SELECT u.id,u.name FROM people u WHERE u.id=ANY(sqlc.arg(ids)::uuid[]);

-- name: ChatItemAccess :one
-- What a person may do with an item of a project, for what a chat provider shows and changes of it, such as the
-- threads tracked for it. Nothing comes back when the item is not of the project.
SELECT project_can(p.id,sqlc.arg(actor)::uuid,'project.read')::boolean AS can_read,
 project_can(p.id,sqlc.arg(actor)::uuid,'items.write')::boolean AS can_edit,
 EXISTS(SELECT 1 FROM people u WHERE u.id=sqlc.arg(actor)::uuid AND u.active)::boolean AS active
FROM work_items w JOIN projects p ON p.id=w.project_id
WHERE p.key=sqlc.arg(project_key)::text AND w.id=sqlc.arg(item_id)::uuid;

-- name: ChatItemActivities :many
-- The activity of an item of a project, its comments among it, while a person may read it: for what a chat provider
-- keeps of the comments, such as the messages they were posted as.
SELECT h.id FROM item_activities h JOIN work_items w ON w.id=h.item_id JOIN projects p ON p.id=w.project_id
WHERE p.key=sqlc.arg(project_key)::text AND w.id=sqlc.arg(item_id)::uuid AND project_can(p.id,sqlc.arg(actor)::uuid,'project.read');

-- name: ChatItemComment :one
-- Whether an activity is a comment of an item.
SELECT EXISTS(SELECT 1 FROM item_comments c WHERE c.id=sqlc.arg(activity_id)::bigint AND c.item_id=sqlc.arg(item_id)::uuid AND c.deleted_at IS NULL)::boolean;
-- name: SlackListFilterNames :many
WITH readable_projects AS (
 SELECT id FROM projects WHERE project_can(id,sqlc.arg(actor)::uuid,'project.read')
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

-- name: SlackListWorkItems :many
SELECT w.id,p.key AS project_key,w.number,w.title,st.name AS status,st.state_group,st.icon AS state_icon,
 coalesce(m.name,'')::text AS module,coalesce(c.name,'')::text AS cycle,
 project_can(p.id,sqlc.arg(actor)::uuid,'items.write')::boolean AS can_edit
FROM projects p JOIN work_items w ON w.project_id=p.id JOIN project_states st ON st.project_id=p.id AND st.id=w.state_id
LEFT JOIN modules m ON m.project_id=p.id AND m.id=w.module_id
LEFT JOIN cycles c ON c.project_id=p.id AND c.id=w.cycle_id
-- A reminder is not work on the item, so it never counts as its latest activity.
LEFT JOIN LATERAL (
 SELECT h.at FROM item_activities h WHERE h.item_id=w.id AND h.field NOT IN ('reminder','code') ORDER BY h.at DESC,h.id DESC LIMIT 1
) latest ON true
CROSS JOIN LATERAL (SELECT lower(btrim(coalesce(m.name,''))) AS module,lower(btrim(coalesce(c.name,''))) AS cycle) names
WHERE project_can(p.id,sqlc.arg(actor)::uuid,'project.read')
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
-- name: LeaseChatNotifications :many
-- The deliveries of a chat service, whose kind is their provider. Lease one work item at a time, keeping retries
-- independent.
WITH batch AS (
 SELECT n.person_id,a.item_id,n.attempts FROM notification_deliveries n JOIN item_activities a ON a.id=n.activity_id
 JOIN members m ON m.person_id=n.person_id
 WHERE n.provider=sqlc.arg(provider)::text AND n.due_at<=now() ORDER BY n.due_at,n.activity_id LIMIT 1 FOR NO KEY UPDATE OF m SKIP LOCKED
)
UPDATE notification_deliveries n SET attempts=n.attempts+1,due_at=now()+interval '1 minute'*(2^(n.attempts+1))
FROM batch b,item_activities a WHERE n.provider=sqlc.arg(provider)::text AND n.person_id=b.person_id AND a.id=n.activity_id
 AND a.item_id=b.item_id AND n.due_at<=now() AND n.attempts=b.attempts
RETURNING n.person_id,n.activity_id,n.attempts;

-- name: FinishChatNotifications :exec
-- The deliveries that a chat service sent, or that are not to be sent any more.
DELETE FROM notification_deliveries WHERE provider=sqlc.arg(provider)::text AND person_id=sqlc.arg(person_id)::uuid
 AND activity_id=ANY(sqlc.arg(activity_ids)::bigint[]);

-- name: ChatNotificationsLater :exec
-- The service asked to slow down: try again soon, without counting it as a failed attempt.
UPDATE notification_deliveries SET attempts=greatest(attempts-1,0),due_at=now()+interval '30 seconds'
WHERE provider=sqlc.arg(provider)::text AND person_id=sqlc.arg(person_id)::uuid AND activity_id=ANY(sqlc.arg(activity_ids)::bigint[]);

-- name: DropChatNotifications :exec
-- Everything waiting for a person at a chat service, whose messages they turned off.
DELETE FROM notification_deliveries WHERE provider=sqlc.arg(provider)::text AND person_id=sqlc.arg(person_id)::uuid;

-- name: SlackNotificationDetails :many
-- The changes to send (pending): still waiting for Slack and not seen. Otherwise the changes a message already showed,
-- which an edit shows again. Access is checked now, not when the change was made. Whether the person has Slack and
-- wants its messages, the provider reads.
SELECT h.id AS activity_id,w.id AS item_id,p.key AS project_key,w.number,w.title,st.name AS state,st.state_group,st.icon AS state_icon,w.priority,ARRAY(SELECT l.icon||':'||l.name FROM labels l JOIN item_labels il ON il.label_id=l.id
 WHERE il.item_id=w.id ORDER BY l.position,l.name)::text[] AS labels,
 assignee_names(w.id)::text AS assignee,coalesce(w.due_date::text,'')::text AS due_date,coalesce(m.name,'')::text AS module,coalesce(c.name,'')::text AS cycle,
 CASE WHEN h.field IN ('assignee','also assigned') AND h.new_value<>person.id::text THEN 'assignees' WHEN h.field='blocked' THEN h.new_value WHEN h.field='reminder' THEN h.new_value ELSE h.field END::text AS field,u.name AS actor_name,h.at,coalesce(changed.name,'')::text AS changed_state,coalesce(changed.icon,'')::text AS changed_icon,
 CASE WHEN h.field='priority' THEN coalesce(initial.old_value,'') ELSE '' END::text AS prior_priority,
 CASE WHEN h.field='priority' THEN h.new_value ELSE '' END::text AS next_priority,
 CASE WHEN h.field='comment' THEN left(plain_mentions(coalesce((SELECT c.body FROM item_comments c WHERE c.id=h.comment_id),'')),2001) ELSE '' END::text AS comment,
 (person.id=ANY(h.mentions))::boolean AS mentioned,
 project_can(p.id,person.id,'items.write') AS can_edit
FROM people person
JOIN members wm ON wm.person_id=person.id
JOIN item_activities h ON h.id=ANY(sqlc.arg(activity_ids)::bigint[]) JOIN people u ON u.id=h.actor
LEFT JOIN inbox_entries e ON e.recipient=person.id AND e.activity_id=h.id
JOIN item_activities initial ON initial.id=coalesce(e.first_activity_id,h.id) AND initial.item_id=h.item_id
JOIN work_items w ON w.id=h.item_id JOIN projects p ON p.id=w.project_id
JOIN project_states st ON st.id=w.state_id
LEFT JOIN modules m ON m.id=w.module_id LEFT JOIN cycles c ON c.id=w.cycle_id
LEFT JOIN project_states changed ON h.field='state' AND changed.project_id=p.id AND changed.id::text=h.new_value
WHERE person.id=sqlc.arg(person_id)::uuid AND person.active
 AND (NOT sqlc.arg(pending)::boolean OR e.recipient IS NOT NULL AND e.read_at IS NULL AND EXISTS(SELECT 1 FROM notification_deliveries n
  WHERE n.provider='slack' AND n.person_id=person.id AND n.activity_id=h.id))
 AND project_can(p.id,person.id,'project.read')
ORDER BY h.at,h.id;
-- name: SimilarWorkItems :many
-- Two shared words are needed, or all of them when the message has fewer. Comments count too (ATL-249). With recent,
-- the most recently changed item comes first among those that match the title as well.
WITH words AS (
 SELECT tsvector_to_array(to_tsvector('english'::regconfig,sqlc.arg(search)::text)) AS list,
  replace(plainto_tsquery('english'::regconfig,sqlc.arg(search)::text)::text,'&','|')::tsquery AS query
)
SELECT w.id,p.key AS project_key,w.number,w.title,st.name AS state,st.icon AS state_icon,
 project_can(p.id,sqlc.arg(actor)::uuid,'items.write')::boolean AS can_edit
FROM words CROSS JOIN work_items w JOIN projects p ON p.id=w.project_id JOIN project_states st ON st.id=w.state_id AND st.project_id=p.id
CROSS JOIN LATERAL (
 SELECT w.title || ' ' || w.description || ' ' || coalesce((SELECT string_agg(c.body,' ') FROM (SELECT a.body FROM item_comments a
  WHERE a.item_id=w.id AND a.deleted_at IS NULL ORDER BY a.id DESC LIMIT 20) c),'') AS body
) said
CROSS JOIN LATERAL (
 SELECT (SELECT count(*) FROM unnest(words.list) word WHERE word=ANY(tsvector_to_array(to_tsvector('english'::regconfig,said.body)))) AS total,
  (SELECT count(*) FROM unnest(words.list) word WHERE word=ANY(tsvector_to_array(to_tsvector('english'::regconfig,w.title)))) AS title
) hits
WHERE to_tsvector('english'::regconfig,said.body) @@ words.query AND project_can(p.id,sqlc.arg(actor)::uuid,'project.read')
 AND w.archived_at IS NULL AND hits.total>=least(2,cardinality(words.list))
ORDER BY hits.title DESC,CASE WHEN sqlc.arg(recent)::boolean THEN w.updated_at END DESC NULLS LAST,hits.total DESC,w.number DESC
LIMIT sqlc.arg(max_items)::int;

-- name: OwnItemActivity :many
-- Without IDs this returns what the current transaction just recorded.
SELECT h.id,h.field,coalesce(h.old_value,'')::text AS old_value,h.new_value,
 coalesce(old_state.name,old_person.name,h.old_value,'')::text AS old_label,coalesce(new_state.name,new_person.name,h.new_value)::text AS new_label,
 (h.new_value=CASE h.field WHEN 'state' THEN w.state_id::text WHEN 'priority' THEN w.priority WHEN 'label' THEN
   CASE WHEN EXISTS (SELECT 1 FROM item_labels il JOIN labels l ON l.id=il.label_id
    WHERE il.item_id=w.id AND l.name=h.new_value) THEN h.new_value ELSE '' END
  WHEN 'assignee' THEN CASE WHEN EXISTS (
   SELECT 1 FROM item_assignees a WHERE a.item_id=w.id AND a.person_id::text=coalesce(nullif(h.new_value,''),h.old_value)
  ) THEN coalesce(nullif(h.new_value,''),h.old_value) ELSE '' END WHEN 'due date' THEN coalesce(w.due_date::text,'') ELSE h.new_value END)::boolean AS is_current
FROM item_activities h JOIN work_items w ON w.id=h.item_id JOIN projects p ON p.id=w.project_id
LEFT JOIN project_states old_state ON h.field='state' AND old_state.project_id=p.id AND old_state.id::text=h.old_value
LEFT JOIN project_states new_state ON h.field='state' AND new_state.project_id=p.id AND new_state.id::text=h.new_value
LEFT JOIN people old_person ON h.field='assignee' AND old_person.id::text=h.old_value
LEFT JOIN people new_person ON h.field='assignee' AND new_person.id::text=h.new_value
WHERE p.key=sqlc.arg(project_key)::text AND w.id=sqlc.arg(item_id)::uuid AND h.actor=sqlc.arg(actor)::uuid
 AND h.field IN ('comment','state','priority','label','assignee','due date')
 AND CASE WHEN cardinality(sqlc.arg(ids)::bigint[])=0 THEN h.at=now() ELSE h.id=ANY(sqlc.arg(ids)::bigint[]) END
ORDER BY h.id;

-- name: DeleteUntouchedItem :execrows
-- Undo of new work from Pilot. Only its creator may, and only while nothing has happened to it since it was created:
-- no later change, nothing from anyone else, no relation and no file.
DELETE FROM work_items w USING projects p
WHERE p.id=w.project_id AND p.key=sqlc.arg(project_key)::text AND w.number=sqlc.arg(item_number)::bigint
 AND w.created_by=sqlc.arg(actor)::uuid AND project_can(p.id,sqlc.arg(actor)::uuid,'items.write')
 AND w.archived_at IS NULL AND w.updated_at=w.created_at
 AND NOT EXISTS (SELECT 1 FROM item_activities h WHERE h.item_id=w.id AND (h.actor<>w.created_by OR h.at<>w.created_at))
 AND NOT EXISTS (SELECT 1 FROM item_relations r WHERE w.id IN (r.source_id,r.target_id))
 AND NOT EXISTS (SELECT 1 FROM item_attachments a WHERE a.item_id=w.id);
-- name: ThreadActivityDetails :many
-- The changes of a work item to post to a thread, each with who turned updates on or shared it. That person must
-- still have access; otherwise the change is left out.
WITH x AS (
 SELECT unnest(sqlc.arg(activity_ids)::bigint[]) AS activity_id,unnest(sqlc.arg(sharers)::uuid[]) AS sharer_id
)
SELECT w.id AS item_id,p.key AS project_key,w.number,w.title,
 h.id AS activity_id,h.field,h.at,u.name AS actor_name,coalesce(changed.name,'')::text AS changed_state,coalesce(changed.state_group,'')::text AS changed_group,coalesce(changed.icon,'')::text AS changed_icon,
 coalesce(old.name,'')::text AS old_state,coalesce(old.state_group,'')::text AS old_group,coalesce(old.icon,'')::text AS old_icon,
 coalesce(assigned.name,'')::text AS changed_assignee,(h.field='assignee' AND h.new_value=h.actor::text)::boolean AS self_assigned,
 CASE WHEN h.field='comment' THEN left(plain_mentions(coalesce((SELECT c.body FROM item_comments c WHERE c.id=h.comment_id),'')),2001) ELSE '' END::text AS comment
FROM x
JOIN item_activities h ON h.id=x.activity_id AND h.item_id=sqlc.arg(item_id)::uuid JOIN people u ON u.id=h.actor
JOIN work_items w ON w.id=h.item_id JOIN projects p ON p.id=w.project_id
JOIN people sharer ON sharer.id=x.sharer_id AND sharer.active
JOIN members wm ON wm.person_id=sharer.id
LEFT JOIN project_states changed ON h.field='state' AND changed.project_id=p.id AND changed.id::text=h.new_value
LEFT JOIN project_states old ON h.field='state' AND old.project_id=p.id AND old.id::text=h.old_value
LEFT JOIN people assigned ON h.field='assignee' AND assigned.id::text=h.new_value
WHERE project_can(p.id,sharer.id,'items.write')
ORDER BY h.at,h.id;

-- name: AttachChatFile :one
-- A file fetched from a chat service. Access is checked now, not when the file was asked for. Without it nothing is
-- returned.
WITH target AS (
 SELECT w.id,m.person_id FROM work_items w JOIN projects p ON p.id=w.project_id
 JOIN members m ON m.person_id=sqlc.arg(actor)::uuid
 WHERE w.id=sqlc.arg(item_id)::uuid AND project_can(p.id,m.person_id,'items.write')
), stored AS (
 INSERT INTO files(id,file_name,size_bytes,uploaded_by,media_type,sha256)
 SELECT sqlc.arg(attachment_id)::uuid,sqlc.arg(file_name)::text,sqlc.arg(size_bytes)::bigint,person_id,sqlc.arg(media_type)::text,sqlc.arg(digest)::text FROM target
 RETURNING id
)
INSERT INTO item_attachments(id,item_id,comment_id,uploaded_by)
SELECT s.id,t.id,sqlc.narg(comment_id)::bigint,t.person_id FROM stored s, target t RETURNING id;

-- name: WorkItemKey :one
SELECT p.key,w.number FROM work_items w JOIN projects p ON p.id=w.project_id WHERE w.id=sqlc.arg(item_id)::uuid;

-- name: CountPilot :exec
INSERT INTO pilot_counts(topic,name) SELECT unnest(sqlc.arg(topics)::text[]),unnest(sqlc.arg(names)::text[])
ON CONFLICT(day,topic,name) DO UPDATE SET count=pilot_counts.count+1;

-- name: KeepUnclearMessage :exec
-- Only where an admin turned this on.
INSERT INTO pilot_unclear_questions(body) SELECT left(sqlc.arg(body)::text,1000) FROM ai_settings a WHERE a.keep_unclear;

-- name: ChatAsker :one
-- A person while they are active, whom Pilot AI answers as when they ask in a chat service. The provider knows whose
-- account there it is.
SELECT p.id,p.email,p.name,m.role,coalesce((SELECT array_agg(r.permission) FROM role_permissions r WHERE r.kind=m.role_kind AND r.role=m.role),'{}')::text[] AS permissions
FROM people p JOIN members m ON m.person_id=p.id
WHERE p.id=sqlc.arg(person_id)::uuid AND p.active;
