-- name: ItemDetails :one
SELECT w.id,w.snoozed_until,w.number,w.title,w.description,w.priority,w.state_id,
 coalesce(w.start_date::text,'')::text AS start_date,coalesce(w.due_date::text,'')::text AS due_date,w.created_at,w.updated_at,w.archived_at,
 (SELECT c.name FROM people c WHERE c.id=w.created_by)::text AS created_by,w.created_by AS created_by_id,
 ARRAY(SELECT a.person_id FROM item_assignees a WHERE a.item_id=w.id ORDER BY a.person_id)::uuid[] AS assignee_ids,
 EXISTS(SELECT 1 FROM item_followers(w.id) f WHERE f.person_id=sqlc.arg(actor)::uuid AND f.watching)::boolean AS watching,
 ARRAY(SELECT x.name FROM item_followers(w.id) f JOIN people x ON x.id=f.person_id AND x.active AND NOT x.machine WHERE f.watching ORDER BY x.name)::text[] AS watchers,
 ARRAY(SELECT x.id FROM item_followers(w.id) f JOIN people x ON x.id=f.person_id AND x.active AND NOT x.machine WHERE f.watching ORDER BY x.name)::uuid[] AS watcher_ids,
 ARRAY(SELECT x.name FROM item_assignees a JOIN people x ON x.id=a.person_id WHERE a.item_id=w.id ORDER BY a.person_id)::text[] AS assignee_names,
 greatest((SELECT count(*) FROM item_text_versions v WHERE v.item_id=w.id AND v.comment_id IS NULL),1)::int AS description_versions,
 project_can(p.id,sqlc.arg(actor)::uuid,'items.write',false)::boolean AS can_edit,project_can(p.id,sqlc.arg(actor)::uuid,'comments.write',false)::boolean AS can_comment,
 project_can(p.id,sqlc.arg(actor)::uuid,'project.manage',false)::boolean AS can_manage
FROM work_items w JOIN projects p ON p.id=w.project_id WHERE p.key=sqlc.arg(key)::text AND w.id=sqlc.arg(item_id)::uuid AND project_can(p.id,sqlc.arg(actor)::uuid,'project.read',false);

-- name: ItemHistory :many
-- Some fields are stored as IDs. Readers get the names. A link to code says only its kind here: its title and address
-- come from the Development panel, which checks each repository with the reader's account. `part` picks what is read:
-- '' everything, oldest first; 'comments' the comments of the threads `roots`; 'activity' a page of the log, newest
-- first from before the row `before`, where a comment or the description is only named, and text_change says how the
-- description changed. Reactions to comments are left out unless `reactions`; comment_author names whose comment a
-- reaction is on.
SELECT a.id,c.reply_to,c.answers,a.field,a.created_at AS at,
 -- A comment brought back keeps the way it was first written.
 (CASE WHEN a.via='restore' THEN coalesce(c.via,'') ELSE a.via END)::text AS via,c.edited_at,u.name,a.actor_id AS actor_id,
 -- A bot that acted for someone, such as the bot of a code host completing an item when a pull request is merged.
 coalesce((SELECT x.name FROM people x WHERE x.id=a.on_behalf_of),'')::text AS on_behalf_of,(CASE WHEN a.field IN ('assignee','also assigned') THEN coalesce(a.old_value,'') ELSE '' END)::text AS old_person,(CASE WHEN a.field IN ('assignee','also assigned') THEN coalesce(a.new_value,'') ELSE '' END)::text AS new_person,(a.actor_id=sqlc.arg(actor)::uuid)::boolean AS mine,
 a.on_behalf_of AS on_behalf_of_id,a.comment_id,(a.comment_id IS NOT NULL AND (c.id IS NULL OR c.deleted_at IS NOT NULL))::boolean AS comment_gone,
 (CASE WHEN a.field='reaction' THEN coalesce((SELECT x.name FROM people x WHERE x.id=c.author_id),'') ELSE '' END)::text AS comment_author,
 (CASE WHEN a.field='description' THEN (SELECT count(*) FROM item_text_versions v WHERE v.item_id=w.id AND v.comment_id IS NULL AND v.edited_at<=a.created_at) ELSE 0 END)::int AS description_version,
 (CASE WHEN a.field='code' THEN coalesce((SELECT o.kind FROM code_host_objects o WHERE o.id=a.code_object_id),'')
  WHEN coalesce(a.old_value,'')='' THEN ''
  WHEN a.field='state' THEN coalesce((SELECT x.name FROM project_states x WHERE x.id::text=a.old_value AND x.project_id=ANY(f.projects)),'Deleted status')
  WHEN a.field IN ('assignee','also assigned') THEN coalesce((SELECT x.name FROM people x WHERE x.id::text=a.old_value),'Unknown person')
  WHEN a.field='module' THEN coalesce((SELECT x.name FROM modules x WHERE x.id::text=a.old_value AND x.project_id=ANY(f.projects)),'Deleted module')
  WHEN a.field='cycle' THEN coalesce((SELECT x.name FROM cycles x WHERE x.id::text=a.old_value AND x.project_id=ANY(f.projects)),'Deleted cycle')
  WHEN a.field='description' AND sqlc.arg(part)::text='activity' THEN ''
  ELSE a.old_value END)::text AS old_value,
 (CASE WHEN a.field='description' THEN CASE WHEN coalesce(a.old_value,'')='' THEN 'added' WHEN a.new_value='' THEN 'removed' ELSE 'edited' END
  ELSE '' END)::text AS text_change,
 (CASE WHEN a.field IN ('comment','description') AND sqlc.arg(part)::text='activity' THEN ''
  WHEN a.field='comment' THEN CASE WHEN c.deleted_at IS NULL THEN coalesce(c.body,'') ELSE '' END
  WHEN a.field IN ('comment deleted','comment restored') THEN a.comment_id::text
  WHEN coalesce(a.new_value,'')='' THEN ''
  WHEN a.field='state' THEN coalesce((SELECT x.name FROM project_states x WHERE x.id::text=a.new_value AND x.project_id=ANY(f.projects)),'Deleted status')
  WHEN a.field IN ('assignee','also assigned') THEN coalesce((SELECT x.name FROM people x WHERE x.id::text=a.new_value),'Unknown person')
  WHEN a.field='module' THEN coalesce((SELECT x.name FROM modules x WHERE x.id::text=a.new_value AND x.project_id=ANY(f.projects)),'Deleted module')
  WHEN a.field='cycle' THEN coalesce((SELECT x.name FROM cycles x WHERE x.id::text=a.new_value AND x.project_id=ANY(f.projects)),'Deleted cycle')
  ELSE a.new_value END)::text AS new_value
FROM work_items w JOIN projects p ON p.id=w.project_id JOIN item_activities a ON a.item_id=w.id JOIN people u ON u.id=a.actor_id
 LEFT JOIN item_comments c ON c.id=a.comment_id
 -- A moved item's history names the statuses, cycles and modules of the projects it was in.
 CROSS JOIN LATERAL (SELECT array_append(ARRAY(SELECT k.project_id FROM item_former_keys k WHERE k.item_id=w.id),p.id) AS projects) f WHERE p.key=sqlc.arg(key)::text AND w.id=sqlc.arg(item_id)::uuid AND project_can(p.id,sqlc.arg(actor)::uuid,'project.read',false)
 AND (a.field<>'reaction' OR sqlc.arg(reactions)::boolean)
 AND CASE sqlc.arg(part)::text
  WHEN 'comments' THEN a.field='comment' AND c.deleted_at IS NULL AND coalesce(c.reply_to,c.id)=ANY(sqlc.arg(roots)::bigint[])
  WHEN 'activity' THEN sqlc.arg(before)::bigint=0 OR (a.created_at,a.id)<(SELECT b.created_at,b.id FROM item_activities b WHERE b.id=sqlc.arg(before)::bigint AND b.item_id=w.id)
  ELSE true END
ORDER BY CASE WHEN sqlc.arg(part)::text='activity' THEN a.created_at END DESC,CASE WHEN sqlc.arg(part)::text='activity' THEN a.id END DESC,a.created_at,a.id
LIMIT CASE WHEN sqlc.arg(part)::text='activity' THEN sqlc.arg(page)::int END;

-- name: CommentThreads :many
SELECT c.id FROM item_comments c JOIN work_items w ON w.id=c.item_id JOIN projects p ON p.id=w.project_id
WHERE c.item_id=sqlc.arg(item_id)::uuid AND p.key=sqlc.arg(key)::text AND c.reply_to IS NULL
 AND (sqlc.arg(before)::bigint=0 OR c.id<sqlc.arg(before)::bigint) AND project_can(p.id,sqlc.arg(actor)::uuid,'project.read',false)
ORDER BY c.id DESC LIMIT sqlc.arg(page)::int;

-- name: OldestThreads :many
-- As CommentThreads, from the start of the discussion on.
SELECT c.id FROM item_comments c JOIN work_items w ON w.id=c.item_id JOIN projects p ON p.id=w.project_id
WHERE c.item_id=sqlc.arg(item_id)::uuid AND p.key=sqlc.arg(key)::text AND c.reply_to IS NULL
 AND c.id>sqlc.arg(after)::bigint AND project_can(p.id,sqlc.arg(actor)::uuid,'project.read',false)
ORDER BY c.id LIMIT sqlc.arg(page)::int;

-- name: ItemCounts :one
SELECT (SELECT count(*) FROM item_comments c WHERE c.item_id=w.id AND c.deleted_at IS NULL)::bigint AS comments,
 (SELECT count(*) FROM item_activities a WHERE a.item_id=w.id)::bigint AS activities,
 -- The changes that the Activity feed shows, as the web app's feedRows leaves out the rest.
 (SELECT count(*) FROM item_activities a WHERE a.item_id=w.id AND a.field NOT IN ('reaction','reminder','snooze','triage snooze','watch','watching','subscribed',
   'comment','comment edited','comment deleted','comment restored','description'))::bigint AS changes,
 (SELECT count(*) FROM (SELECT s.channel_id,s.thread_key FROM item_subscriptions s WHERE s.item_id=w.id
   UNION SELECT l.channel_id,l.thread_key FROM item_discussion_links l WHERE l.item_id=w.id) places)::bigint AS discussions
FROM work_items w JOIN projects p ON p.id=w.project_id
WHERE w.id=sqlc.arg(item_id)::uuid AND p.key=sqlc.arg(key)::text AND project_can(p.id,sqlc.arg(actor)::uuid,'project.read',false);

-- name: DescriptionChange :one
SELECT coalesce(a.old_value,'')::text AS old_value,a.new_value FROM item_activities a JOIN work_items w ON w.id=a.item_id JOIN projects p ON p.id=w.project_id
WHERE a.id=sqlc.arg(id)::bigint AND a.field='description' AND w.id=sqlc.arg(item_id)::uuid AND p.key=sqlc.arg(key)::text
 AND project_can(p.id,sqlc.arg(actor)::uuid,'project.read',false);

-- name: AddItem :one
WITH target AS (
 SELECT p.id AS project_id,s.id AS state_id,s.state_group FROM projects p JOIN project_states s ON s.project_id=p.id
 WHERE p.key=$1 AND s.id=sqlc.arg(state_id)::uuid AND project_can(p.id, sqlc.arg(actor)::uuid,'items.write',false)
 AND (sqlc.arg(parent)::text='' OR EXISTS (SELECT 1 FROM work_items parent WHERE parent.project_id=p.id AND parent.id=nullif(sqlc.arg(parent)::text,'')::uuid))
), counter AS (
 INSERT INTO project_counters SELECT project_id,1 FROM target ON CONFLICT(project_id) DO UPDATE SET last_number=project_counters.last_number+1 RETURNING *
), added AS (
 INSERT INTO work_items(project_id,number,title,state_id,created_by,completed_at)
 SELECT t.project_id,c.last_number,sqlc.arg(title)::text,t.state_id,sqlc.arg(actor)::uuid,CASE WHEN t.state_group='completed' THEN now() END
 FROM target t JOIN counter c USING(project_id) RETURNING *
), linked AS (
 INSERT INTO item_relations(project_id,source_id,target_id,kind)
 SELECT project_id,id,nullif(sqlc.arg(parent)::text,'')::uuid,'parent' FROM added WHERE sqlc.arg(parent)::text<>''
), classified AS (
 INSERT INTO item_labels(project_id,item_id,label_id)
 SELECT a.project_id,a.id,l.id FROM added a JOIN labels l ON l.project_id=a.project_id
 WHERE l.default_key=sqlc.arg(classification_key)::text ON CONFLICT DO NOTHING
), activity AS (
 INSERT INTO item_activities(item_id,actor_id,field,new_value) SELECT id,created_by,'created',title FROM added
)
SELECT id,number,title,state_id FROM added;

-- name: EditItem :one
WITH prior AS (
 SELECT w.*,u.id AS selected FROM work_items w JOIN projects p ON p.id=w.project_id
 LEFT JOIN (people u JOIN project_members m ON m.person_id=u.id AND u.active) ON m.project_id=p.id AND u.id=sqlc.narg(assignee)::uuid
 WHERE p.key=sqlc.arg(key)::text AND w.id=sqlc.arg(item_id)::uuid AND project_can(p.id,sqlc.arg(actor)::uuid,'items.write',false) AND (sqlc.narg(assignee)::uuid IS NULL OR u.id IS NOT NULL) FOR UPDATE OF w
), changed AS (
 UPDATE work_items w SET title=sqlc.arg(title)::text,description=coalesce(sqlc.narg(description)::text,prior.description),priority=sqlc.arg(priority)::text,
 start_date=CASE WHEN sqlc.narg(start_date)::text IS NULL THEN prior.start_date ELSE nullif(sqlc.narg(start_date)::text,'')::date END,
 due_date=CASE WHEN sqlc.narg(due_date)::text IS NULL THEN prior.due_date ELSE nullif(sqlc.narg(due_date)::text,'')::date END
 FROM prior WHERE w.id=prior.id RETURNING w.*
), assigned AS (
 INSERT INTO item_assignees(item_id,person_id)
 SELECT c.id,p.selected FROM changed c JOIN prior p USING(id) WHERE p.selected IS NOT NULL
 ON CONFLICT DO NOTHING RETURNING item_id,person_id
), assignment_log AS (
 INSERT INTO item_activities(item_id,actor_id,field,old_value,new_value)
 SELECT item_id,sqlc.arg(actor)::uuid,'assignee','',person_id::text FROM assigned
), logged AS (
 INSERT INTO item_activities(item_id,actor_id,field,old_value,new_value)
 SELECT c.id,sqlc.arg(actor)::uuid,v.field,v.old_value,v.new_value FROM changed c JOIN prior b USING(id)
 CROSS JOIN LATERAL (VALUES ('title',b.title,c.title),('description',b.description,c.description),('priority',b.priority,c.priority),
  ('start date',coalesce(b.start_date::text,''),coalesce(c.start_date::text,'')),('due date',coalesce(b.due_date::text,''),coalesce(c.due_date::text,''))) v(field,old_value,new_value)
 WHERE v.old_value IS DISTINCT FROM v.new_value
), kept AS (
 UPDATE item_attachments f SET draft=false FROM changed c
 WHERE f.item_id=c.id AND f.draft AND f.uploaded_by=sqlc.arg(actor)::uuid AND f.id=ANY(text_files(c.description))
), linked AS (
 INSERT INTO item_attachments(item_id,id,uploaded_by)
 SELECT c.id,t.id,sqlc.arg(actor)::uuid FROM changed c CROSS JOIN unnest(text_files(c.description)) t(id)
 WHERE file_usable(sqlc.arg(actor)::uuid,t.id)
 ON CONFLICT DO NOTHING
) SELECT id FROM changed;

-- name: SaveDescription :one
-- Saves the description when its writer says so; each save is one entry in the history. The change is refused when the
-- text is no longer what they started from.
WITH prior AS (
 SELECT w.id,w.description FROM work_items w JOIN projects p ON p.id=w.project_id
 WHERE p.key=sqlc.arg(key)::text AND w.id=sqlc.arg(item_id)::uuid
  AND project_can(p.id,sqlc.arg(actor)::uuid,'items.write',false) FOR UPDATE OF w
), changed AS (
 UPDATE work_items w SET description=sqlc.arg(description)::text,updated_at=now() FROM prior
 WHERE w.id=prior.id AND prior.description=sqlc.arg(was)::text AND prior.description<>sqlc.arg(description)::text RETURNING w.id
), logged AS (
 INSERT INTO item_activities(item_id,actor_id,field,old_value,new_value)
 SELECT prior.id,sqlc.arg(actor)::uuid,'description',prior.description,sqlc.arg(description)::text FROM prior JOIN changed USING(id)
), kept AS (
 UPDATE item_attachments f SET draft=false FROM changed
 WHERE f.item_id=changed.id AND f.draft AND f.uploaded_by=sqlc.arg(actor)::uuid
  AND (f.id=ANY(sqlc.arg(files)::uuid[]) OR f.id=ANY(text_files(sqlc.arg(description)::text)))
), linked AS (
 INSERT INTO item_attachments(item_id,id,uploaded_by)
 SELECT c.id,t.id,sqlc.arg(actor)::uuid FROM changed c CROSS JOIN unnest(text_files(sqlc.arg(description)::text)) t(id)
 WHERE file_usable(sqlc.arg(actor)::uuid,t.id)
 ON CONFLICT DO NOTHING
)
SELECT (prior.description IN (sqlc.arg(was)::text,sqlc.arg(description)::text))::boolean AS saved,prior.description AS current FROM prior;

-- name: BulkEditItemProperties :one
WITH prior AS (
 SELECT w.id,w.priority,w.due_date,u.id AS selected
 FROM work_items w JOIN projects p ON p.id=w.project_id
 LEFT JOIN (people u JOIN project_members m ON m.person_id=u.id AND u.active)
 ON m.project_id=p.id AND u.id=sqlc.narg(assignee)::uuid
 WHERE p.key=sqlc.arg(key)::text
   AND w.id=ANY(sqlc.arg(item_ids)::uuid[])
   AND project_can(p.id,sqlc.arg(actor)::uuid,'items.write',false)
   AND (NOT sqlc.arg(set_assignee)::boolean OR sqlc.narg(assignee)::uuid IS NULL OR u.id IS NOT NULL)
 ORDER BY w.id FOR UPDATE OF w
), changed AS (
 UPDATE work_items w
 SET priority=coalesce(nullif(sqlc.arg(priority)::text,''),prior.priority),
     due_date=CASE WHEN sqlc.narg(due_date)::text IS NULL THEN prior.due_date ELSE nullif(sqlc.narg(due_date)::text,'')::date END
 FROM prior
 WHERE w.id=prior.id AND (SELECT count(*) FROM prior)=cardinality(sqlc.arg(item_ids)::uuid[])
 RETURNING w.id,w.priority,w.due_date
), assigned AS (
 INSERT INTO item_assignees(item_id,person_id)
 SELECT c.id,p.selected FROM changed c JOIN prior p USING(id) WHERE sqlc.arg(set_assignee)::boolean AND p.selected IS NOT NULL
 ON CONFLICT DO NOTHING RETURNING item_id,person_id
), assignment_log AS (
 INSERT INTO item_activities(item_id,actor_id,field,old_value,new_value)
 SELECT item_id,sqlc.arg(actor)::uuid,'assignee','',person_id::text FROM assigned
), cleared AS (
 DELETE FROM item_assignees a USING changed c
 WHERE a.item_id=c.id AND sqlc.arg(set_assignee)::boolean AND sqlc.narg(assignee)::uuid IS NULL
 RETURNING a.item_id,a.person_id
), removal_log AS (
 INSERT INTO item_activities(item_id,actor_id,field,old_value,new_value)
 SELECT item_id,sqlc.arg(actor)::uuid,'assignee',person_id::text,'' FROM cleared
), logged AS (
 INSERT INTO item_activities(item_id,actor_id,field,old_value,new_value)
 SELECT c.id,sqlc.arg(actor)::uuid,v.field,v.old_value,v.new_value
 FROM changed c JOIN prior p USING(id)
 CROSS JOIN LATERAL (VALUES ('priority',p.priority,c.priority),
   ('due date',coalesce(p.due_date::text,''),coalesce(c.due_date::text,''))) v(field,old_value,new_value)
 WHERE v.old_value IS DISTINCT FROM v.new_value
)
SELECT count(*)::int FROM changed;

-- name: MarkItemSeen :exec
-- Someone who opened the item has seen its changes so far: nothing that waits has to reach the inbox or another notification channel.
-- Comments and reactions to them are the exception: each counts once it was read in the open item (MarkChangesRead),
-- unless the comment is deleted.
WITH changes AS (
 SELECT a.id,a.actor_id,a.created_at AS at FROM item_activities a JOIN work_items w ON w.id=a.item_id JOIN projects p ON p.id=w.project_id
 WHERE w.id=sqlc.arg(item_id)::uuid AND p.key=sqlc.arg(key)::text
 AND project_can(p.id,sqlc.arg(actor)::uuid,'project.read',false)
 AND (a.field NOT IN ('comment','reaction') OR NOT EXISTS(SELECT 1 FROM item_comments c WHERE c.id=a.comment_id AND c.deleted_at IS NULL))
), saved AS (
 INSERT INTO seen_changes(person_id,activity_id) SELECT sqlc.arg(actor)::uuid,changes.id FROM changes
 WHERE changes.actor_id<>sqlc.arg(actor)::uuid AND changes.at>now()-interval '30 days' ON CONFLICT DO NOTHING
), waiting AS (
 DELETE FROM notification_queue q USING changes WHERE q.item_activity_id=changes.id AND q.recipient_id=sqlc.arg(actor)::uuid
), alerts AS (
 DELETE FROM notification_deliveries d USING inbox_entries x,changes WHERE d.entry_id=x.id AND x.item_activity_id=changes.id AND x.recipient_id=sqlc.arg(actor)::uuid
)
UPDATE inbox_entries e SET read_at=now() FROM changes WHERE e.item_activity_id=changes.id AND e.recipient_id=sqlc.arg(actor)::uuid AND e.read_at IS NULL;

-- name: PlaceItem :one
WITH target AS (
 SELECT w.id,w.project_id FROM work_items w JOIN projects p ON p.id=w.project_id
 WHERE p.key=sqlc.arg(key)::text AND w.id=sqlc.arg(item_id)::uuid
 AND project_can(p.id,sqlc.arg(actor)::uuid,'items.write',false) FOR UPDATE OF w
), place AS (
 SELECT t.id,CASE WHEN sqlc.narg(before_id)::uuid IS NULL THEN floor((SELECT max(o.rank) FROM work_items o WHERE o.project_id=t.project_id))+1
  ELSE (SELECT (b.rank+coalesce((SELECT max(o.rank) FROM work_items o WHERE o.project_id=t.project_id AND o.rank<b.rank AND o.id<>t.id),b.rank-2))*0.5
   FROM work_items b WHERE b.id=sqlc.narg(before_id)::uuid AND b.project_id=t.project_id AND b.id<>t.id) END AS rank
 FROM target t
)
UPDATE work_items w SET rank=place.rank FROM place WHERE w.id=place.id AND place.rank IS NOT NULL RETURNING w.id;

-- name: ArchiveItems :one
WITH target AS (
 SELECT w.id,w.archived_at FROM work_items w JOIN projects p ON p.id=w.project_id
 WHERE p.key=sqlc.arg(key)::text AND w.id=ANY(sqlc.arg(item_ids)::uuid[])
 AND project_can(p.id,sqlc.arg(actor)::uuid,'items.write',false)
 ORDER BY w.id FOR UPDATE OF w
), changed AS (
 UPDATE work_items w SET archived_at=CASE WHEN sqlc.arg(archived)::boolean THEN coalesce(w.archived_at,now()) END
 FROM target t WHERE w.id=t.id AND (SELECT count(*) FROM target)=cardinality(sqlc.arg(item_ids)::uuid[]) RETURNING w.id
), logged AS (
 INSERT INTO item_activities(item_id,actor_id,field,old_value,new_value)
 SELECT t.id,sqlc.arg(actor)::uuid,'archive',CASE WHEN sqlc.arg(archived)::boolean THEN '' ELSE 'archived' END,CASE WHEN sqlc.arg(archived)::boolean THEN 'archived' ELSE '' END
 FROM target t JOIN changed USING(id) WHERE (t.archived_at IS NOT NULL)<>sqlc.arg(archived)::boolean
)
SELECT count(*)::int FROM changed;

-- name: MoveItems :one
WITH target AS (
 SELECT w.id,w.state_id AS old_state,s.id AS new_state,s.state_group FROM work_items w JOIN projects p ON p.id=w.project_id JOIN project_states s ON s.project_id=p.id
 WHERE p.key=$1 AND w.id=ANY(sqlc.arg(item_ids)::uuid[]) AND s.id=sqlc.arg(state_id)::uuid AND project_can(p.id, sqlc.arg(actor)::uuid,'items.write',false)
 ORDER BY w.id FOR UPDATE OF w
), moved AS (
 UPDATE work_items w SET state_id=t.new_state,completed_at=CASE WHEN t.state_group='completed' THEN coalesce(w.completed_at,now()) END,
 snoozed_until=CASE WHEN t.state_group NOT IN ('completed','cancelled') THEN w.snoozed_until END FROM target t WHERE w.id=t.id AND (SELECT count(*) FROM target)=cardinality(sqlc.arg(item_ids)::uuid[]) RETURNING w.id
), activity AS (
 INSERT INTO item_activities(item_id,actor_id,field,old_value,new_value,on_behalf_of)
 SELECT t.id,sqlc.arg(actor)::uuid,'state',t.old_state::text,t.new_state::text,sqlc.narg(on_behalf_of)::uuid
 FROM target t JOIN moved USING(id) WHERE t.old_state<>t.new_state
)
SELECT count(*)::int FROM moved;

-- name: LockParentChange :one
-- Take the row lock in a separate statement so SetItemParent sees a fresh
-- snapshot of any parent assigned while this request was waiting.
SELECT w.id FROM work_items w JOIN projects p ON p.id=w.project_id
WHERE w.id=sqlc.arg(item_id)::uuid AND p.key=sqlc.arg(key)::text
 AND project_can(p.id,sqlc.arg(actor)::uuid,'items.write',false)
FOR UPDATE OF w;

-- name: SetItemParent :one
WITH target AS (
 SELECT w.id,w.project_id,nullif(sqlc.arg(parent)::text,'')::uuid AS parent_id
 FROM work_items w JOIN projects p ON p.id=w.project_id
 WHERE p.key=sqlc.arg(key)::text
 AND w.id=sqlc.arg(item_id)::uuid
 AND project_can(p.id,sqlc.arg(actor)::uuid,'items.write',false)
 AND (sqlc.arg(parent)::text='' OR EXISTS (
   SELECT 1 FROM work_items parent WHERE parent.id=nullif(sqlc.arg(parent)::text,'')::uuid AND parent.project_id=p.id
 ))
 AND NOT EXISTS (SELECT 1 FROM item_relations old WHERE old.source_id=w.id AND old.kind='parent'
  AND NOT project_can(old.target_project_id,sqlc.arg(actor)::uuid,'items.write',false))
 FOR UPDATE OF w
), removed AS (
 DELETE FROM item_relations r USING target t
 WHERE r.kind='parent' AND r.source_id=t.id AND t.parent_id IS NULL
), linked AS (
 INSERT INTO item_relations(project_id,source_id,target_id,kind)
 SELECT t.project_id,t.id,t.parent_id,'parent' FROM target t WHERE t.parent_id IS NOT NULL
 ON CONFLICT (source_id) WHERE kind='parent' DO UPDATE SET target_id=excluded.target_id
)
SELECT id FROM target;

-- name: SetItemSnooze :one
WITH prior AS (
 SELECT w.id,w.snoozed_until
 FROM work_items w JOIN projects p ON p.id=w.project_id JOIN project_states s ON s.id=w.state_id
 WHERE w.id=sqlc.arg(item_id)::uuid AND p.key=sqlc.arg(key)::text
   AND s.state_group NOT IN ('completed','cancelled') AND w.archived_at IS NULL AND project_can(p.id,sqlc.arg(actor)::uuid,'items.write',false)
 FOR UPDATE OF w
), changed AS (
 UPDATE work_items w SET snoozed_until=sqlc.narg(until_at)::timestamptz
 FROM prior WHERE w.id=prior.id RETURNING w.id,w.snoozed_until
), logged AS (
 INSERT INTO item_activities(item_id,actor_id,field,old_value,new_value)
 SELECT c.id,sqlc.arg(actor)::uuid,'snooze',p.snoozed_until::text,coalesce(c.snoozed_until::text,'')
 FROM prior p JOIN changed c USING(id)
 WHERE p.snoozed_until IS DISTINCT FROM c.snoozed_until
)
SELECT id FROM changed;

-- name: DuplicateToMark :one
-- What marking an item as a duplicate sets and what is there already, with what stands in its way, by the rules of
-- ResolveDuplicate. An item that is cancelled already keeps its status. Work that the person can't open has no key.
SELECT p.key||'-'||w.number AS item,(op.key||'-'||o.number)::text AS original,(o.project_id=w.project_id)::boolean AS same_project,
 w.state_id,st.name AS state,closed.id AS closed_id,coalesce(closed.name,'')::text AS closed,l.id AS label_id,coalesce(l.name,'')::text AS label,
 EXISTS(SELECT 1 FROM item_labels il WHERE il.item_id=w.id AND il.label_id=l.id)::boolean AS labelled,
 (r.id IS NOT NULL)::boolean AS linked,(r.duplicate_item_id IS NOT DISTINCT FROM w.id AND st.state_group='cancelled')::boolean AS marked,
 coalesce((SELECT CASE WHEN project_can(xp.id,sqlc.arg(actor)::uuid,'project.read',false) THEN xp.key||'-'||x.number ELSE 'another work item' END
  FROM item_relations d JOIN work_items x ON x.id=CASE WHEN d.source_id=o.id THEN d.target_id ELSE d.source_id END JOIN projects xp ON xp.id=x.project_id
  WHERE d.duplicate_item_id=o.id AND ost.state_group='cancelled' LIMIT 1),'')::text AS original_of,
 coalesce((SELECT CASE WHEN project_can(xp.id,sqlc.arg(actor)::uuid,'project.read',false) THEN xp.key||'-'||x.number ELSE 'Another work item' END
  FROM item_relations d JOIN work_items x ON x.id=d.duplicate_item_id JOIN project_states xs ON xs.id=x.state_id JOIN projects xp ON xp.id=x.project_id
  WHERE w.id IN (d.source_id,d.target_id) AND x.id<>w.id AND xs.state_group='cancelled' LIMIT 1),'')::text AS has_duplicate,
 coalesce((SELECT CASE WHEN project_can(xp.id,sqlc.arg(actor)::uuid,'project.read',false) THEN xp.key||'-'||x.number ELSE 'another work item' END
  FROM item_relations d JOIN work_items x ON x.id=CASE WHEN d.source_id=w.id THEN d.target_id ELSE d.source_id END JOIN projects xp ON xp.id=x.project_id
  WHERE d.duplicate_item_id=w.id AND x.id<>o.id LIMIT 1),'')::text AS already_of
FROM work_items w JOIN projects p ON p.id=w.project_id JOIN project_states st ON st.id=w.state_id
JOIN work_items o ON o.id=sqlc.arg(original_id)::uuid AND o.id<>w.id AND o.archived_at IS NULL JOIN projects op ON op.id=o.project_id JOIN project_states ost ON ost.id=o.state_id
LEFT JOIN labels l ON l.project_id=p.id AND l.default_key='duplicate'
LEFT JOIN item_relations r ON r.kind='duplicate' AND r.source_id=least(w.id,o.id) AND r.target_id=greatest(w.id,o.id)
LEFT JOIN project_states closed ON closed.id=(SELECT s.id FROM project_states s WHERE s.project_id=p.id AND s.state_group='cancelled' ORDER BY s.id<>w.state_id,s.position,s.id LIMIT 1)
WHERE w.id=sqlc.arg(item_id)::uuid AND p.key=sqlc.arg(key)::text
 AND project_can(p.id,sqlc.arg(actor)::uuid,'items.write',false) AND project_can(op.id,sqlc.arg(actor)::uuid,'items.write',false);

-- name: UnlockDuplicate :exec
UPDATE item_relations r SET duplicate_item_id=NULL FROM projects p
WHERE p.key=sqlc.arg(key)::text AND r.duplicate_item_id=sqlc.arg(item_id)::uuid AND sqlc.arg(original_id)::uuid IN (r.source_id,r.target_id)
 AND EXISTS(SELECT 1 FROM work_items w WHERE w.id=r.duplicate_item_id AND w.project_id=p.id)
 AND project_can(r.project_id,sqlc.arg(actor)::uuid,'items.write',false) AND project_can(r.target_project_id,sqlc.arg(actor)::uuid,'items.write',false);

-- name: ResolveDuplicate :one
WITH target AS (
 SELECT w.id,w.project_id,w.state_id,original.id AS original_id,closed.id AS closed_id,l.id AS label_id
 FROM work_items w
 JOIN projects p ON p.id=w.project_id
 JOIN labels l ON l.project_id=p.id AND l.default_key='duplicate'
 JOIN project_states closed ON closed.project_id=p.id AND closed.state_group='cancelled'
 JOIN work_items original ON original.project_id=p.id AND original.archived_at IS NULL
 WHERE p.key=sqlc.arg(key)::text
   AND w.id=sqlc.arg(item_id)::uuid AND original.id=sqlc.arg(original_id)::uuid AND w.id<>original.id
   AND closed.id=sqlc.arg(state_id)::uuid
   AND project_can(p.id,sqlc.arg(actor)::uuid,'items.write',false)
 AND NOT EXISTS(SELECT 1 FROM item_relations r JOIN work_items other ON other.id=r.duplicate_item_id
   JOIN project_states ds ON ds.id=other.state_id AND ds.state_group='cancelled'
   WHERE (w.id IN(r.source_id,r.target_id) AND other.id<>w.id)
     OR other.id=original.id)
 AND NOT EXISTS(SELECT 1 FROM item_relations r WHERE r.duplicate_item_id=w.id
   AND original.id NOT IN(r.source_id,r.target_id))
 FOR UPDATE OF w,original
), linked AS (
 INSERT INTO item_relations(project_id,source_id,target_id,kind,duplicate_item_id)
 SELECT project_id,least(id,original_id),greatest(id,original_id),'duplicate',id FROM target
 ON CONFLICT(source_id,target_id,kind) DO UPDATE SET duplicate_item_id=EXCLUDED.duplicate_item_id
), tagged AS (
 INSERT INTO item_labels(project_id,item_id,label_id)
 SELECT project_id,id,label_id FROM target ON CONFLICT DO NOTHING
), resolved AS (
 UPDATE work_items w SET state_id=t.closed_id,snoozed_until=NULL,completed_at=NULL
 FROM target t WHERE w.id=t.id RETURNING w.id
), logged AS (
 INSERT INTO item_activities(item_id,actor_id,field,old_value,new_value)
 SELECT t.id,sqlc.arg(actor)::uuid,'state',t.state_id::text,t.closed_id::text FROM target t JOIN resolved USING(id) WHERE t.state_id<>t.closed_id
)
SELECT id FROM resolved;

-- name: PlanItem :one
WITH prior AS (
 SELECT w.id,w.module_id,w.cycle_id FROM work_items w JOIN projects p ON p.id=w.project_id
 WHERE p.key=$1 AND w.id=sqlc.arg(item_id)::uuid
 AND project_can(p.id,sqlc.arg(actor)::uuid,'items.write',false) FOR UPDATE OF w
), changed AS (
 UPDATE work_items w SET module_id=sqlc.narg(module_id)::uuid,cycle_id=sqlc.narg(cycle_id)::uuid FROM prior WHERE w.id=prior.id RETURNING w.id,w.module_id,w.cycle_id
), history AS (
 INSERT INTO item_activities(item_id,actor_id,field,old_value,new_value)
 SELECT changed.id,sqlc.arg(actor)::uuid,v.field,v.old_value,coalesce(v.new_value,'') FROM changed JOIN prior USING(id)
 CROSS JOIN LATERAL (VALUES ('module',prior.module_id::text,changed.module_id::text),('cycle',prior.cycle_id::text,changed.cycle_id::text)) AS v(field,old_value,new_value)
 WHERE v.old_value IS DISTINCT FROM v.new_value
) SELECT id FROM changed;

-- name: ApplyTemplate :one
-- Fills in work that was just added. Labels deleted since the template was saved are left out.
WITH template AS (
 SELECT t.* FROM item_templates t JOIN projects p ON p.id=t.project_id
 WHERE t.id=sqlc.arg(id)::uuid AND p.key=sqlc.arg(key)::text
 AND project_can(p.id,sqlc.arg(actor)::uuid,'items.write',false)
), filled AS (
 UPDATE work_items w SET description=t.description,priority=t.priority FROM template t
 WHERE w.id=sqlc.arg(item_id)::uuid AND w.project_id=t.project_id RETURNING w.id,w.project_id
), labelled AS (
 INSERT INTO item_labels(project_id,item_id,label_id)
 SELECT f.project_id,f.id,l.id FROM filled f CROSS JOIN template t JOIN labels l ON l.project_id=f.project_id AND l.id=ANY(t.label_ids)
 ON CONFLICT DO NOTHING
)
SELECT id FROM filled;

-- name: ToggleItemAssignee :one
WITH target AS (
 SELECT w.id,u.id AS person_id FROM work_items w JOIN projects p ON p.id=w.project_id JOIN people u ON u.id=sqlc.arg(person_id)::uuid
 WHERE p.key=sqlc.arg(key)::text AND w.id=sqlc.arg(item_id)::uuid
 AND project_can(p.id,sqlc.arg(actor)::uuid,'items.write',false)
 AND (NOT sqlc.arg(selected)::boolean OR (u.active AND NOT u.machine AND EXISTS(SELECT 1 FROM project_members m WHERE m.project_id=p.id AND m.person_id=u.id)))
 FOR UPDATE OF w
), added AS (
 INSERT INTO item_assignees SELECT id,person_id FROM target WHERE sqlc.arg(selected)::boolean ON CONFLICT DO NOTHING RETURNING item_id
), removed AS (
 DELETE FROM item_assignees a USING target t WHERE NOT sqlc.arg(selected)::boolean AND a.item_id=t.id AND a.person_id=t.person_id RETURNING a.item_id
), logged AS (
 INSERT INTO item_activities(item_id,actor_id,field,old_value,new_value)
 SELECT t.id,sqlc.arg(actor)::uuid,'assignee',CASE WHEN sqlc.arg(selected)::boolean THEN '' ELSE t.person_id::text END,CASE WHEN sqlc.arg(selected)::boolean THEN t.person_id::text ELSE '' END
 FROM target t WHERE EXISTS(SELECT 1 FROM added) OR EXISTS(SELECT 1 FROM removed)
)
SELECT id FROM target;

-- name: SetWatching :one
INSERT INTO item_watchers(item_id,person_id,watching)
SELECT w.id,sqlc.arg(actor)::uuid,sqlc.arg(watching)::boolean FROM work_items w JOIN projects p ON p.id=w.project_id
WHERE p.key=sqlc.arg(key)::text AND w.id=sqlc.arg(item_id)::uuid
 AND project_can(p.id,sqlc.arg(actor)::uuid,'project.read',false)
ON CONFLICT(item_id,person_id) DO UPDATE SET watching=excluded.watching RETURNING item_id;

-- name: ItemField :one
-- Locks the item, so two changes at once are told in the right order.
SELECT f.kind FROM work_items w JOIN projects p ON p.id=w.project_id JOIN project_fields f ON f.project_id=p.id AND f.archived_at IS NULL
WHERE p.key=sqlc.arg(key)::text AND w.id=sqlc.arg(item_id)::uuid AND f.id=sqlc.arg(field_id)::uuid
 AND project_can(p.id,sqlc.arg(actor)::uuid,'items.write',false) FOR UPDATE OF w;

-- name: SetItemField :one
WITH prior AS (
 SELECT f.id,f.project_id,f.kind,f.name,(SELECT v.value FROM item_field_values v WHERE v.item_id=sqlc.arg(item_id)::uuid AND v.field_id=f.id) AS value
 FROM project_fields f WHERE f.id=sqlc.arg(field_id)::uuid
), checked AS (
 SELECT prior.*,(CASE
  WHEN prior.kind IN ('choice','choices') THEN NOT EXISTS(SELECT 1 FROM unnest(sqlc.arg(value)::text[]) x WHERE NOT EXISTS(
   SELECT 1 FROM project_field_options o WHERE o.field_id=prior.id AND o.id::text=x AND (NOT o.archived OR x=ANY(prior.value))))
  WHEN prior.kind='person' THEN cardinality(sqlc.arg(value)::text[])=0 OR EXISTS(SELECT 1 FROM people p JOIN project_members m ON m.person_id=p.id AND m.project_id=prior.project_id
   WHERE p.id::text=(sqlc.arg(value)::text[])[1] AND p.active)
  ELSE true END)::boolean AS ok FROM prior
), saved AS (
 INSERT INTO item_field_values(project_id,item_id,field_id,value) SELECT c.project_id,sqlc.arg(item_id)::uuid,c.id,sqlc.arg(value)::text[] FROM checked c WHERE c.ok AND cardinality(sqlc.arg(value)::text[])>0
 ON CONFLICT(item_id,field_id) DO UPDATE SET value=excluded.value
), cleared AS (
 DELETE FROM item_field_values v USING checked c WHERE c.ok AND cardinality(sqlc.arg(value)::text[])=0 AND v.item_id=sqlc.arg(item_id)::uuid AND v.field_id=c.id
), logged AS (
 INSERT INTO item_activities(item_id,actor_id,field,old_value,new_value)
 SELECT sqlc.arg(item_id)::uuid,sqlc.arg(actor)::uuid,'field:'||c.name,field_words(c.id,c.kind,c.value),field_words(c.id,c.kind,nullif(sqlc.arg(value)::text[],'{}'))
 FROM checked c WHERE c.ok AND coalesce(c.value,'{}')<>sqlc.arg(value)::text[]
)
SELECT ok FROM checked;

-- name: AssignedLabels :many
SELECT l.label_id FROM item_labels l JOIN work_items w ON w.id=l.item_id JOIN projects p ON p.id=w.project_id WHERE w.id=sqlc.arg(item_id)::uuid AND p.key=sqlc.arg(key)::text AND project_can(p.id,sqlc.arg(actor)::uuid,'project.read',false) ORDER BY l.label_id;

-- name: ToggleItemLabel :one
WITH target AS (
 SELECT w.id,p.id AS project_id,l.id AS label_id,l.name FROM work_items w JOIN projects p ON p.id=w.project_id JOIN labels l ON l.project_id=p.id
 WHERE w.id=sqlc.arg(item_id)::uuid AND l.id=sqlc.arg(label_id)::uuid AND p.key=sqlc.arg(key)::text AND project_can(p.id,sqlc.arg(actor)::uuid,'items.write',false) FOR UPDATE OF w FOR KEY SHARE OF l
), added AS (
 INSERT INTO item_labels SELECT project_id,id,label_id FROM target WHERE sqlc.arg(selected)::boolean ON CONFLICT DO NOTHING RETURNING item_id
), removed AS (
 DELETE FROM item_labels il USING target t WHERE NOT sqlc.arg(selected)::boolean AND il.item_id=t.id AND il.label_id=t.label_id RETURNING il.item_id
), logged AS (
 INSERT INTO item_activities(item_id,actor_id,field,old_value,new_value)
 SELECT t.id,sqlc.arg(actor)::uuid,'label',CASE WHEN NOT sqlc.arg(selected)::boolean THEN t.name END,CASE WHEN sqlc.arg(selected)::boolean THEN t.name ELSE '' END FROM target t
 WHERE EXISTS(SELECT 1 FROM added) OR EXISTS(SELECT 1 FROM removed)
) SELECT id FROM target;

-- name: CanAttachFile :one
SELECT w.id FROM work_items w JOIN projects p ON p.id=w.project_id WHERE w.id=sqlc.arg(item_id)::uuid AND p.key=sqlc.arg(key)::text
 AND project_can(p.id,sqlc.arg(actor)::uuid,'items.write',false);

-- name: AddAttachment :one
WITH target AS (
 SELECT w.id FROM work_items w JOIN projects p ON p.id=w.project_id WHERE w.id=sqlc.arg(item_id)::uuid AND p.key=sqlc.arg(key)::text
  AND project_can(p.id,sqlc.arg(actor)::uuid,'items.write',false)
), stored AS (
 INSERT INTO files(id,file_name,size_bytes,uploaded_by,media_type,sha256,modified_ms)
 SELECT sqlc.arg(attachment_id)::uuid,sqlc.arg(file_name)::text,sqlc.arg(size_bytes)::bigint,sqlc.arg(actor)::uuid,sqlc.arg(media_type)::text,sqlc.arg(digest)::text,nullif(sqlc.arg(modified)::bigint,0)
 FROM target RETURNING id
)
INSERT INTO item_attachments(id,item_id,uploaded_by,draft)
SELECT s.id,t.id,sqlc.arg(actor)::uuid,sqlc.arg(draft)::boolean FROM stored s CROSS JOIN target t RETURNING id;

-- name: AttachDraft :one
-- The uploader's own file that nothing links to yet becomes one of the item, with its id.
INSERT INTO item_attachments(id,item_id,uploaded_by)
SELECT f.id,w.id,f.uploaded_by FROM files f CROSS JOIN work_items w JOIN projects p ON p.id=w.project_id
WHERE f.id=sqlc.arg(file_id)::uuid AND f.uploaded_by=sqlc.arg(actor)::uuid AND NOT file_linked(f.id)
 AND w.id=sqlc.arg(item_id)::uuid AND p.key=sqlc.arg(key)::text AND project_can(p.id,sqlc.arg(actor)::uuid,'items.write',false)
RETURNING id;

-- name: ListAttachments :many
SELECT a.id,f.file_name,f.size_bytes,a.created_at,u.name AS uploader,a.uploaded_by,f.media_type,f.sha256,
 coalesce(f.modified_ms,0)::bigint AS modified_ms,coalesce(a.comment_id,0)::bigint AS comment_id,EXISTS(SELECT 1 FROM missing_files x WHERE x.id=a.id)::boolean AS missing,
 standalone_file(a.id,a.item_id,a.comment_id)::boolean AS standalone
FROM item_attachments a JOIN files f ON f.id=a.id JOIN people u ON u.id=a.uploaded_by JOIN work_items w ON w.id=a.item_id JOIN projects p ON p.id=w.project_id
WHERE a.deleted_at IS NULL AND NOT a.draft AND w.id=sqlc.arg(item_id)::uuid AND p.key=sqlc.arg(key)::text
 AND project_can(p.id,sqlc.arg(actor)::uuid,'project.read',false) ORDER BY a.created_at,a.id;

-- name: DownloadAttachment :one
-- Drafts are the uploader's own.
SELECT a.id,f.file_name,f.size_bytes FROM item_attachments a JOIN files f ON f.id=a.id JOIN work_items w ON w.id=a.item_id JOIN projects p ON p.id=w.project_id
WHERE a.deleted_at IS NULL AND (NOT a.draft OR a.uploaded_by=sqlc.arg(actor)::uuid) AND a.id=sqlc.arg(attachment_id)::uuid AND w.id=sqlc.arg(item_id)::uuid AND p.key=sqlc.arg(key)::text
 AND project_can(p.id,sqlc.arg(actor)::uuid,'project.read',false);

-- name: RemoveAttachment :one
-- Marks a file deleted, keeping what is stored so it can be restored. Its uploader may, or whoever manages the project.
UPDATE item_attachments a SET deleted_at=now() FROM work_items w JOIN projects p ON p.id=w.project_id
WHERE a.item_id=w.id AND a.id=sqlc.arg(attachment_id)::uuid AND w.id=sqlc.arg(item_id)::uuid AND p.key=sqlc.arg(key)::text AND a.deleted_at IS NULL
 AND ((a.uploaded_by=sqlc.arg(actor)::uuid AND project_can(p.id,sqlc.arg(actor)::uuid,'items.write',false)) OR project_can(p.id,sqlc.arg(actor)::uuid,'project.manage',false))
RETURNING a.id;

-- name: RestoreAttachment :one
-- Its uploader may, or whoever manages the project.
UPDATE item_attachments a SET deleted_at=NULL FROM work_items w JOIN projects p ON p.id=w.project_id
WHERE a.item_id=w.id AND a.id=sqlc.arg(attachment_id)::uuid AND w.id=sqlc.arg(item_id)::uuid AND p.key=sqlc.arg(key)::text AND a.deleted_at IS NOT NULL
 AND ((a.uploaded_by=sqlc.arg(actor)::uuid AND project_can(p.id,sqlc.arg(actor)::uuid,'items.write',false)) OR project_can(p.id,sqlc.arg(actor)::uuid,'project.manage',false))
RETURNING a.id;

-- name: ListItemLinks :many
SELECT a.id,a.title,a.url,u.name AS added_by,a.created_at,a.added_by AS added_by_id FROM item_links a JOIN people u ON u.id=a.added_by
JOIN work_items w ON w.id=a.item_id JOIN projects p ON p.id=w.project_id
WHERE w.id=sqlc.arg(item_id)::uuid AND p.key=sqlc.arg(key)::text
 AND project_can(p.id,sqlc.arg(actor)::uuid,'project.read',false) ORDER BY lower(coalesce(a.title,a.url)),a.id;

-- name: SaveItemLink :one
INSERT INTO item_links(item_id,title,url,added_by)
SELECT w.id,nullif(sqlc.arg(title)::text,''),sqlc.arg(url)::text,sqlc.arg(actor)::uuid FROM work_items w JOIN projects p ON p.id=w.project_id WHERE w.id=sqlc.arg(item_id)::uuid AND p.key=sqlc.arg(key)::text
 AND project_can(p.id,sqlc.arg(actor)::uuid,'items.write',false)
ON CONFLICT(item_id,url) DO UPDATE SET title=excluded.title RETURNING id;

-- name: RemoveItemLink :one
DELETE FROM item_links l USING work_items w JOIN projects p ON p.id=w.project_id WHERE w.id=sqlc.arg(item_id)::uuid AND p.key=sqlc.arg(key)::text
 AND project_can(p.id,sqlc.arg(actor)::uuid,'items.write',false)
 AND l.item_id=w.id AND l.id=sqlc.arg(link_id)::uuid RETURNING l.id;

-- name: ListItemRelations :many
SELECT r.id,r.kind,(coalesce(r.duplicate_item_id,r.source_id)=sqlc.arg(item_id)::uuid)::boolean AS outgoing,
 (r.duplicate_item_id IS NOT NULL)::boolean AS directed,
 EXISTS(SELECT 1 FROM work_items d JOIN project_states ds ON ds.id=d.state_id WHERE d.id=r.duplicate_item_id AND ds.state_group='cancelled')::boolean AS locked,
 w.id AS other_id,w.number,w.title,other.key AS other_key,
 project_can(other.id,sqlc.arg(actor)::uuid,'items.write',false)::boolean AS can_edit_other
FROM item_relations r JOIN work_items anchor ON anchor.id=sqlc.arg(item_id)::uuid JOIN projects p ON p.id=anchor.project_id
JOIN work_items w ON w.id=CASE WHEN r.source_id=sqlc.arg(item_id)::uuid THEN r.target_id ELSE r.source_id END
-- Hierarchy is already projected in BoardItems and ChildItems.
JOIN projects other ON other.id=w.project_id
WHERE project_can(other.id,sqlc.arg(actor)::uuid,'project.read',false)
 AND r.kind <> 'parent' AND sqlc.arg(item_id)::uuid IN (r.source_id,r.target_id) AND p.key=sqlc.arg(key)::text
 AND project_can(p.id,sqlc.arg(actor)::uuid,'project.read',false)
ORDER BY w.number,r.kind,r.id;

-- name: RelationBetween :one
SELECT id FROM item_relations WHERE source_id=sqlc.arg(source_id)::uuid AND target_id=sqlc.arg(target_id)::uuid AND kind=sqlc.arg(kind)::text;

-- name: AddItemRelation :one
INSERT INTO item_relations(project_id,source_id,target_id,kind)
SELECT a.project_id,a.id,b.id,sqlc.arg(kind)::text
FROM projects p JOIN work_items anchor ON anchor.project_id=p.id
JOIN work_items a ON a.id=sqlc.arg(source_id)::uuid JOIN projects pa ON pa.id=a.project_id
JOIN work_items b ON b.id=sqlc.arg(target_id)::uuid JOIN projects pb ON pb.id=b.project_id
WHERE anchor.id=sqlc.arg(item_id)::uuid AND anchor.id IN (a.id,b.id)
 AND project_can(pa.id,sqlc.arg(actor)::uuid,'items.write',false)
 AND project_can(pb.id,sqlc.arg(actor)::uuid,'items.write',false) AND p.key=sqlc.arg(key)::text
 AND project_can(p.id,sqlc.arg(actor)::uuid,'items.write',false)
ON CONFLICT (source_id,target_id,kind) DO UPDATE SET kind=EXCLUDED.kind
RETURNING id;

-- name: UpdateItemRelation :one
UPDATE item_relations r SET project_id=a.project_id,source_id=a.id,target_id=b.id,kind=sqlc.arg(kind)::text
FROM projects p JOIN work_items anchor ON anchor.project_id=p.id
JOIN work_items a ON a.id=sqlc.arg(source_id)::uuid JOIN projects pa ON pa.id=a.project_id
JOIN work_items b ON b.id=sqlc.arg(target_id)::uuid JOIN projects pb ON pb.id=b.project_id
WHERE r.id=sqlc.arg(relation_id)::uuid AND anchor.id=sqlc.arg(item_id)::uuid
 AND project_can(pa.id,sqlc.arg(actor)::uuid,'items.write',false)
 AND project_can(pb.id,sqlc.arg(actor)::uuid,'items.write',false)
 AND project_can(r.project_id,sqlc.arg(actor)::uuid,'items.write',false)
 AND project_can(r.target_project_id,sqlc.arg(actor)::uuid,'items.write',false)
 AND r.kind <> 'parent' AND r.duplicate_item_id IS NULL
 AND sqlc.arg(item_id)::uuid IN (r.source_id,r.target_id)
 AND sqlc.arg(item_id)::uuid IN (a.id,b.id)
 AND a.id=sqlc.arg(source_id)::uuid AND b.id=sqlc.arg(target_id)::uuid AND p.key=sqlc.arg(key)::text
 AND project_can(p.id,sqlc.arg(actor)::uuid,'items.write',false)
RETURNING r.id;

-- name: RemoveItemRelation :one
DELETE FROM item_relations r USING projects p JOIN work_items anchor ON anchor.project_id=p.id
WHERE NOT EXISTS(SELECT 1 FROM work_items d JOIN project_states ds ON ds.id=d.state_id WHERE d.id=r.duplicate_item_id AND ds.state_group='cancelled')
 AND r.id=sqlc.arg(relation_id)::uuid AND sqlc.arg(item_id)::uuid IN (r.source_id,r.target_id)
 AND anchor.id=sqlc.arg(item_id)::uuid
 AND project_can(r.project_id,sqlc.arg(actor)::uuid,'items.write',false)
 AND project_can(r.target_project_id,sqlc.arg(actor)::uuid,'items.write',false) AND p.key=sqlc.arg(key)::text
 AND project_can(p.id,sqlc.arg(actor)::uuid,'items.write',false)
RETURNING r.id;

-- name: ExternalRelationItems :many
-- The editor searches writable projects for what someone typed, a page at a time, without exposing
-- inaccessible parents or siblings. The board's linked rows come from BoardRelationItems.
SELECT w.id,w.number,w.title,w.archived_at,w.state_id,w.priority,p.key AS project_key,
 st.name AS status_name,st.state_group,st.icon,st.color,h.target_id AS parent_id,
 EXISTS(SELECT 1 FROM item_relations r WHERE r.source_id=w.id AND r.kind='parent'
   AND NOT project_can(r.target_project_id,sqlc.arg(actor)::uuid,'items.write',false)) AS parent_restricted,
 coalesce(w.start_date::text,'')::text AS start_date,coalesce(w.due_date::text,'')::text AS due_date,
 project_can(p.id,sqlc.arg(actor)::uuid,'items.write',false)::boolean AS writable,
 ARRAY(SELECT u.name FROM item_assignees a JOIN people u ON u.id=a.person_id WHERE a.item_id=w.id ORDER BY u.name)::text[] AS assignees
FROM projects home JOIN projects p ON p.id<>home.id
JOIN work_items w ON w.project_id=p.id JOIN project_states st ON st.id=w.state_id
CROSS JOIN LATERAL (SELECT lower(p.key || '-' || w.number::text) AS name,lower(trim(sqlc.arg(search)::text)) AS asked) t
LEFT JOIN item_relations h ON h.source_id=w.id AND h.kind='parent'
 AND project_can(h.target_project_id,sqlc.arg(actor)::uuid,'project.read',false)
WHERE home.key=sqlc.arg(key)::text
 AND project_can(home.id,sqlc.arg(actor)::uuid,'project.read',false)
 AND project_can(p.id,sqlc.arg(actor)::uuid,'project.read',false)
 AND CASE WHEN sqlc.arg(candidates)::boolean THEN w.archived_at IS NULL
       AND project_can(home.id,sqlc.arg(actor)::uuid,'items.write',false)
       AND project_can(p.id,sqlc.arg(actor)::uuid,'items.write',false)
       AND (t.asked='' OR starts_with(t.name,t.asked) OR starts_with(w.number::text,t.asked) OR strpos(lower(w.title),t.asked)>0)
  ELSE EXISTS (SELECT 1 FROM item_relations r WHERE
    (r.source_id=w.id AND r.target_project_id=home.id) OR (r.target_id=w.id AND r.project_id=home.id)) END
ORDER BY (sqlc.arg(candidates)::boolean AND (t.name=t.asked OR w.number::text=t.asked)) DESC,
 (sqlc.arg(candidates)::boolean AND t.asked<>'' AND (starts_with(t.name,t.asked) OR starts_with(w.number::text,t.asked))) DESC,
 CASE WHEN sqlc.arg(candidates)::boolean THEN w.updated_at END DESC NULLS LAST,p.key,w.number
LIMIT CASE WHEN sqlc.arg(candidates)::boolean THEN 50 END;

-- name: OpenBlockers :many
-- What stands in the way of completing these items. Items that are completed together don't hold each other up.
-- A blocker that the person cannot open has no key and no title.
SELECT p.blocked_rule AS rule,w.number,
 (CASE WHEN seen.ok THEN bp.key||'-'||b.number ELSE '' END)::text AS blocker_key,(CASE WHEN seen.ok THEN b.title ELSE '' END)::text AS blocker_title
FROM projects p JOIN project_states s ON s.project_id=p.id AND s.id=sqlc.arg(state_id)::uuid AND s.state_group='completed'
JOIN work_items w ON w.project_id=p.id AND w.id=ANY(sqlc.arg(item_ids)::uuid[])
JOIN project_states now ON now.id=w.state_id AND now.state_group NOT IN ('completed','cancelled')
JOIN item_relations r ON r.target_id=w.id AND r.kind='blocks'
JOIN work_items b ON b.id=r.source_id AND b.archived_at IS NULL AND b.id<>ALL(sqlc.arg(item_ids)::uuid[])
JOIN project_states bs ON bs.id=b.state_id AND bs.state_group NOT IN ('completed','cancelled')
JOIN projects bp ON bp.id=b.project_id
CROSS JOIN LATERAL (SELECT project_can(bp.id,sqlc.arg(actor)::uuid,'project.read',false) AS ok) seen
WHERE p.key=sqlc.arg(key)::text AND p.blocked_rule<>'inform' AND project_can(p.id,sqlc.arg(actor)::uuid,'items.write',false)
ORDER BY w.number,seen.ok DESC,bp.key,b.number;

-- name: AddBlockedActivity :exec
SELECT note_blocked(x,sqlc.arg(actor)::uuid) FROM unnest(sqlc.arg(item_ids)::uuid[]) x;

-- name: RelationTarget :one
-- Only for use next to a change of the same link, which checks the rights.
SELECT target_id FROM item_relations WHERE id=sqlc.arg(relation_id)::uuid;

-- name: LoosenTitleTrigrams :exec
-- Until the transaction ends, a title is close to what was typed when it holds half of its trigrams in a row.
-- pg_trgm's default of 0.6 misses one wrong letter in a word of six.
SELECT set_config('pg_trgm.word_similarity_threshold','0.5',true);

-- name: SearchWorkItems :many
-- The text indexes pick the candidates first: the newest 300 items whose words or title match, and the items of the
-- newest 300 matching comments, in projects the caller can read. Ranking and excerpts then look at those only, so a
-- common word stays quick in a large kam. Titles close to what was typed, for a misspelled word, come after those, and
-- when fewer than five items have all the words, items with any of them come too.
WITH asked AS (
 SELECT websearch_to_tsquery('english'::regconfig,sqlc.arg(search)::text) AS words,lower(btrim(sqlc.arg(search)::text)) AS plain,
  -- What was typed without the words marked with a minus, any of its words, and any of the words marked.
  lower(btrim(regexp_replace(sqlc.arg(search)::text,'(^|\s)-\S+','','g'))) AS kept,
  (SELECT string_agg(quote_literal(x.lexeme),' | ') FROM unnest(to_tsvector('english'::regconfig,
   regexp_replace(sqlc.arg(search)::text,'(^|\s)-\S+','','g'))) x)::tsquery AS loose,
  (SELECT string_agg(quote_literal(x.lexeme),' | ') FROM unnest(to_tsvector('english'::regconfig,
   (SELECT string_agg(m[1],' ') FROM regexp_matches(sqlc.arg(search)::text,'(?:^|\s)-(\S+)','g') m))) x)::tsquery AS unwanted
), visible AS MATERIALIZED (
 SELECT p.id,p.key,p.name FROM projects p WHERE project_can(p.id,sqlc.arg(actor)::uuid,'project.read',false)
), readable AS MATERIALIZED (
 -- Checked by hash: a common word is in tens of thousands of comments, far more than the planner expects.
 SELECT w.id FROM work_items w JOIN visible v ON v.id=w.project_id
), found AS (
 (SELECT w.id FROM asked,work_items w JOIN visible v ON v.id=w.project_id
  WHERE to_tsvector('english'::regconfig,w.title || ' ' || w.description) @@ asked.words ORDER BY w.updated_at DESC LIMIT 300)
 UNION
 (SELECT w.id FROM asked,work_items w JOIN visible v ON v.id=w.project_id
  WHERE strpos(lower(w.title),asked.plain)>0 ORDER BY w.updated_at DESC LIMIT 300)
 UNION
 (SELECT w.id FROM asked,visible v JOIN work_items w ON w.project_id=v.id WHERE lower(v.key || '-' || w.number::text)=asked.plain)
 UNION
 (SELECT f.item_id FROM asked,item_former_keys f JOIN projects fp ON fp.id=f.project_id
  WHERE lower(fp.key || '-' || f.number::text)=asked.plain AND f.item_id IN (SELECT id FROM readable))
 UNION
 (SELECT c.item_id FROM asked,item_comments c
  WHERE c.deleted_at IS NULL AND to_tsvector('english'::regconfig,c.body) @@ asked.words AND c.item_id IN (SELECT id FROM readable)
  ORDER BY c.id DESC LIMIT 300)
), candidates AS (
 SELECT id FROM found
 UNION
 (SELECT w.id FROM asked,work_items w JOIN visible v ON v.id=w.project_id
  WHERE char_length(asked.kept)>=4 AND asked.kept <% lower(w.title) ORDER BY w.updated_at DESC LIMIT 300)
 UNION
 (SELECT w.id FROM asked,work_items w JOIN visible v ON v.id=w.project_id
  WHERE (SELECT count(*) FROM found)<5 AND to_tsvector('english'::regconfig,w.title || ' ' || w.description) @@ asked.loose
  ORDER BY w.updated_at DESC LIMIT 300)
)
SELECT w.id,p.key AS project_key,p.name AS project_name,w.number,w.title,st.name AS state,st.icon AS state_icon,st.color AS state_color,st.state_group,w.priority,
 coalesce(w.due_date::text,'')::text AS due_date,(w.archived_at IS NOT NULL)::boolean AS archived,assignee_names(w.id)::text AS assignees,
 (said.body IS NOT NULL)::boolean AS in_comment,
 -- The excerpt is cut from the text without its Markdown (table rows, links, marks), so it never ends inside a mark.
 coalesce(ts_headline('english'::regconfig,regexp_replace(regexp_replace(regexp_replace(regexp_replace(regexp_replace(regexp_replace(plain_mentions(CASE WHEN said.body IS NOT NULL THEN said.body
  WHEN to_tsvector('english'::regconfig,w.description) @@ asked.words THEN w.description END),
  '^[ \t]*(```|~~~).*$|^[ \t]*\|?[ \t]*:?-{3,}:?[ \t]*(\|[ \t]*:?-*:?[ \t]*)*\|?[ \t]*$|^[ \t]*([-*_][ \t]*){3,}$','','gn'),
  '^[ \t]*\|[ \t]*|[ \t]*\|[ \t]*$','','gn'),'[ \t]*\|[ \t]*',' · ','g'),
  '^[ \t]*(>[ \t]?)*(#{1,6}[ \t]+|([-*+]|[0-9]+[.)])[ \t]+(\[[ xX]\][ \t]+)?)?','','gn'),
  '!?\[([^]\n]*)\]\([^)\n]*\)','\1','g'),'\*+|~~|`+','','g'),
  asked.words,'StartSel="",StopSel="",MaxWords=35,MinWords=15'),'')::text AS excerpt
FROM asked CROSS JOIN visible p JOIN work_items w ON w.project_id=p.id JOIN candidates c ON c.id=w.id JOIN project_states st ON st.id=w.state_id
CROSS JOIN LATERAL (SELECT (to_tsvector('english'::regconfig,w.title || ' ' || w.description) @@ asked.words OR strpos(lower(w.title),asked.plain)>0) AS written,
 (lower(p.key || '-' || w.number::text)=asked.plain OR EXISTS(SELECT 1 FROM item_former_keys f JOIN projects fp ON fp.id=f.project_id
  WHERE f.item_id=w.id AND lower(fp.key || '-' || f.number::text)=asked.plain)) AS named,
 coalesce(to_tsvector('english'::regconfig,w.title || ' ' || w.description) @@ asked.loose,false) AS loose,
 (char_length(asked.kept)>=4 AND asked.kept <% lower(w.title)) AS near,
 coalesce(to_tsvector('english'::regconfig,w.title || ' ' || w.description) @@ asked.unwanted,false) AS unwanted) hit
LEFT JOIN LATERAL (
 SELECT c.body FROM item_comments c WHERE c.item_id=w.id AND c.deleted_at IS NULL AND NOT hit.written
 AND to_tsvector('english'::regconfig,c.body) @@ asked.words ORDER BY c.created_at DESC LIMIT 1
) said ON true
WHERE asked.plain<>'' AND (hit.named OR hit.written OR said.body IS NOT NULL OR ((hit.loose OR hit.near) AND NOT hit.unwanted))
ORDER BY hit.named DESC,(w.archived_at IS NOT NULL),(strpos(lower(w.title),asked.plain)>0) DESC,hit.written DESC,(said.body IS NOT NULL) DESC,
 ts_rank(to_tsvector('english'::regconfig,w.title || ' ' || w.description),asked.words) DESC,hit.loose DESC,
 ts_rank(to_tsvector('english'::regconfig,w.title || ' ' || w.description),asked.loose) DESC,word_similarity(asked.kept,lower(w.title)) DESC,w.updated_at DESC
LIMIT 51;

-- name: ItemReferences :many
-- Either the items with the given IDs or keys, or the best matches for what someone typed after a #. A search finds only
-- items the caller can open. Of an item they can't open, they get only its key and status, without its title:
-- asked for by its ID, which only a saved reference gives away, or by its key once a comment or description they can read
-- mentions it, so that keys can't be tried one by one. Then the ID is given only to someone who already had it.
SELECT (CASE WHEN r.open OR cardinality(sqlc.arg(ids)::uuid[])>0 THEN w.id::text ELSE '' END)::text AS id,p.key AS project_key,w.number,
 (CASE WHEN r.open THEN w.title ELSE '' END)::text AS title,st.name AS state,st.icon,st.color,(NOT coalesce(r.open,false))::boolean AS restricted
FROM work_items w JOIN projects p ON p.id=w.project_id JOIN project_states st ON st.id=w.state_id
CROSS JOIN LATERAL (SELECT lower(p.key || '-' || w.number::text) AS name,lower(sqlc.arg(search)::text) AS asked,p.key || '-' || w.number::text AS item_key,
 '(^|[^A-Za-z0-9-])' || p.key || '-' || w.number::text || '($|[^0-9])' AS mention) t
CROSS JOIN LATERAL (SELECT project_can(p.id,sqlc.arg(actor)::uuid,'project.read',false) AS open) r
WHERE CASE WHEN cardinality(sqlc.arg(ids)::uuid[])>0 THEN w.id=ANY(sqlc.arg(ids)::uuid[])
  WHEN cardinality(sqlc.arg(keys)::text[])>0 THEN t.item_key=ANY(sqlc.arg(keys)::text[]) AND (r.open
   OR EXISTS (SELECT 1 FROM item_comments c JOIN work_items seen ON seen.id=c.item_id JOIN projects sp ON sp.id=seen.project_id
    WHERE c.deleted_at IS NULL AND strpos(c.body,t.item_key)>0 AND c.body ~ t.mention
     AND project_can(sp.id,sqlc.arg(actor)::uuid,'project.read',false))
   OR EXISTS (SELECT 1 FROM work_items seen JOIN projects sp ON sp.id=seen.project_id
    WHERE strpos(seen.description,t.item_key)>0 AND seen.description ~ t.mention
     AND project_can(sp.id,sqlc.arg(actor)::uuid,'project.read',false)))
  ELSE r.open AND w.archived_at IS NULL AND (starts_with(t.name,t.asked) OR starts_with(w.number::text,t.asked) OR strpos(lower(w.title),t.asked)>0) END
ORDER BY (t.name=t.asked OR w.number::text=t.asked) DESC,(starts_with(t.name,t.asked) OR starts_with(w.number::text,t.asked)) DESC,w.updated_at DESC
LIMIT CASE WHEN cardinality(sqlc.arg(ids)::uuid[])+cardinality(sqlc.arg(keys)::text[])>0 THEN 50 ELSE 8 END;

-- name: PilotReplies :many
-- Everyone on the item sees who asked. The session with its actions, the private part, and why an answer failed, are
-- only for that person. An answer still running after any may take was lost in a restart. An earlier answer to the
-- same question comes after the current one, as done, with nothing private.
SELECT x.question_id,x.answer_id,x.person_id,x.person,x.status,x.message,x.chat,x.suggests,x.private_answer FROM (
 SELECT r.question_id,r.answer_id,c.author_id AS person_id,u.name AS person,false AS earlier,
  (CASE WHEN r.answer_id IS NOT NULL OR q.status='done' THEN 'done'
   WHEN coalesce(q.status,'running')='running' AND coalesce(q.created_at,c.created_at)>now()-interval '7 minutes' THEN 'running' ELSE 'failed' END)::text AS status,
  (CASE WHEN c.author_id=sqlc.arg(actor)::uuid THEN coalesce(q.failure,'') ELSE '' END)::text AS message,
  (CASE WHEN c.author_id=sqlc.arg(actor)::uuid THEN coalesce(q.session_id::text,'') ELSE '' END)::text AS chat,
  (c.author_id=sqlc.arg(actor)::uuid AND EXISTS(SELECT 1 FROM pilot_actions g WHERE g.request_id=q.id))::boolean AS suggests,
  (CASE WHEN c.author_id=sqlc.arg(actor)::uuid THEN coalesce((SELECT m.text FROM pilot_messages m WHERE m.request_id=q.id AND m.role='assistant' AND m.audience='private' ORDER BY m.id DESC LIMIT 1),'') ELSE '' END)::text AS private_answer
 FROM pilot_replies r JOIN item_comments c ON c.id=r.question_id JOIN people u ON u.id=c.author_id JOIN work_items w ON w.id=c.item_id JOIN projects p ON p.id=w.project_id
 LEFT JOIN pilot_requests q ON q.id=r.request_id
 WHERE p.key=sqlc.arg(key)::text AND w.id=sqlc.arg(item_id)::uuid AND project_can(p.id,sqlc.arg(actor)::uuid,'project.read',false)
 UNION ALL
 SELECT r.question_id,a.id,c.author_id,u.name,true,'done','','',false,''::text
 FROM pilot_replies r JOIN item_comments c ON c.id=r.question_id JOIN people u ON u.id=c.author_id JOIN work_items w ON w.id=c.item_id JOIN projects p ON p.id=w.project_id
 JOIN item_comments a ON a.item_id=w.id AND a.answers=r.question_id AND a.author_id=pilot() AND a.deleted_at IS NULL
 WHERE p.key=sqlc.arg(key)::text AND w.id=sqlc.arg(item_id)::uuid
  AND project_can(p.id,sqlc.arg(actor)::uuid,'project.read',false) AND a.id IS DISTINCT FROM r.answer_id
) x ORDER BY x.question_id,x.earlier,x.answer_id;
