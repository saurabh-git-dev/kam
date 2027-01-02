-- name: AnyProject :one
SELECT EXISTS(SELECT 1 FROM projects)::boolean;

-- name: ListProjects :many
SELECT p.id,p.key,p.name,p.description,p.archived_at,p.features_off,project_can(p.id,sqlc.arg(actor)::uuid,'project.manage',true) AS can_archive FROM projects p
WHERE project_can(p.id, sqlc.arg(actor)::uuid,'project.read',false)
ORDER BY name, key;

-- name: CreateProject :one
-- With kam's default statuses and labels, except those that the caller copies from another project or a preset adds in the same transaction.
WITH project AS (
 INSERT INTO projects (key,name,features_off) VALUES ($1,$2,coalesce(sqlc.narg(features_off)::text[],'{}')) RETURNING *
), membership AS (
 INSERT INTO project_members (project_id,person_id,role)
 SELECT id,sqlc.arg(creator_id)::uuid,'admin' FROM project
), seeded AS (
 INSERT INTO labels(project_id,name,color,icon,position,default_key)
 SELECT p.id,d.name,d.color,d.icon,d.position,d.default_key FROM project p CROSS JOIN workflow_label_defaults d
 WHERE NOT sqlc.arg(labels_copied)::boolean
), states AS (
 INSERT INTO project_states (project_id,name,state_group,position,icon,color)
 SELECT project.id,d.name,d.grp,d.pos,d.icon,d.color FROM project CROSS JOIN (VALUES
 ('Backlog','backlog',0,'backlog','#64748b'),('Todo','unstarted',1,'circle','#2563eb'),
 ('In Progress','started',2,'progress','#d97706'),('Review','started',3,'review','#7c3aed'),
 ('Completed','completed',4,'done','#16a34a'),('Cancelled','cancelled',5,'cancel','#dc2626')
 ) AS d(name,grp,pos,icon,color)
 WHERE NOT sqlc.arg(states_copied)::boolean
)
SELECT id,key,name FROM project;

-- name: ProjectToCopy :one
-- A project whose settings a new one starts with, also an archived one. The lock keeps it from being deleted meanwhile.
SELECT p.id,project_can(p.id,sqlc.arg(actor)::uuid,'members.manage',true)::boolean AS can_manage_members FROM projects p
WHERE p.key=sqlc.arg(key)::text AND project_can(p.id,sqlc.arg(actor)::uuid,'project.manage',true) FOR KEY SHARE OF p;

-- name: CopyProjectMembers :exec
-- The members who could still be added today, with their roles. Who is in the new project already keeps their role there.
INSERT INTO project_members(project_id,person_id,role)
SELECT sqlc.arg(target)::uuid,m.person_id,m.role FROM project_members m JOIN people u ON u.id=m.person_id AND u.active
WHERE m.project_id=sqlc.arg(source)::uuid
 AND (EXISTS(SELECT 1 FROM person_roles w WHERE w.person_id=u.id)
  OR EXISTS(SELECT 1 FROM bots b WHERE b.person_id=u.id AND b.enabled AND b.retired_at IS NULL AND b.key=ANY(sqlc.arg(own)::text[])))
 AND project_can(sqlc.arg(source)::uuid,sqlc.arg(actor)::uuid,'members.manage',true)
 AND project_can(sqlc.arg(target)::uuid,sqlc.arg(actor)::uuid,'members.manage',false)
ON CONFLICT(project_id,person_id) DO NOTHING;

-- name: ChangeProject :one
-- The key stays: item keys and links use it. An archived project is read-only, so it keeps its name too. What is left out stays.
UPDATE projects p SET name=coalesce(sqlc.narg(name)::text,p.name),description=coalesce(sqlc.narg(description)::text,p.description),
 features_off=coalesce(sqlc.narg(features_off)::text[],p.features_off)
WHERE p.key=sqlc.arg(key)::text AND project_can(p.id,sqlc.arg(actor)::uuid,'project.manage',false)
RETURNING p.id;

-- name: ProjectMembers :many
-- Emails only for those who manage the members.
SELECT u.id,u.name,(CASE WHEN project_can(p.id,sqlc.arg(actor)::uuid,'members.manage',false) THEN u.email ELSE '' END)::text AS email,m.role,r.name AS role_name,u.active,u.machine,(u.kind='bot')::boolean AS bot FROM project_members m JOIN projects p ON p.id=m.project_id JOIN people u ON u.id=m.person_id JOIN roles r ON r.kind='project' AND r.id=m.role
WHERE p.key=$1 AND project_can(p.id,sqlc.arg(actor)::uuid,'project.read',false) ORDER BY u.active DESC,lower(u.name),u.email;

-- name: PeopleToAdd :many
-- Who is not in the project yet, for those who may add them: people, and the bots that have their own role in projects.
SELECT u.id,u.name,u.email,u.machine,(u.kind='bot')::boolean AS bot FROM projects p CROSS JOIN people u
WHERE p.key=sqlc.arg(key)::text AND project_can(p.id,sqlc.arg(actor)::uuid,'members.manage',false) AND u.active
 AND (EXISTS(SELECT 1 FROM person_roles w WHERE w.person_id=u.id)
  OR EXISTS(SELECT 1 FROM bots b WHERE b.person_id=u.id AND b.enabled AND b.retired_at IS NULL AND b.key=ANY(sqlc.arg(own)::text[])))
 AND NOT EXISTS(SELECT 1 FROM project_members m WHERE m.project_id=p.id AND m.person_id=u.id) ORDER BY lower(u.name),u.email;

-- name: DelegatedBots :many
-- The bots that act for whoever asks, in every project while they are on. Nobody adds or removes them.
SELECT b.key,u.name FROM bots b JOIN people u ON u.id=b.person_id AND u.active JOIN projects p ON p.key=sqlc.arg(key)::text
WHERE b.enabled AND b.retired_at IS NULL AND b.key=ANY(sqlc.arg(delegated)::text[]) AND project_can(p.id,sqlc.arg(actor)::uuid,'project.read',false)
ORDER BY u.name;

-- name: SetProjectMember :one
-- Nobody gives more than they have in this project, and nobody changes someone who has more.
INSERT INTO project_members(project_id,person_id,role)
SELECT p.id,u.id,sqlc.arg(role)::text FROM projects p JOIN people u ON u.email=sqlc.arg(email)::text AND u.active
WHERE p.key=$1 AND (EXISTS(SELECT 1 FROM person_roles wm WHERE wm.person_id=u.id)
  OR EXISTS(SELECT 1 FROM bots b WHERE b.person_id=u.id AND b.retired_at IS NULL AND b.key=ANY(sqlc.arg(own)::text[])))
 AND u.id<>sqlc.arg(actor)::uuid AND project_can(p.id,sqlc.arg(actor)::uuid,'members.manage',false)
 AND NOT EXISTS(SELECT 1 FROM role_permissions r WHERE r.kind='project' AND (r.role=sqlc.arg(role)::text OR r.role=(SELECT m.role FROM project_members m WHERE m.project_id=p.id AND m.person_id=u.id)) AND NOT project_can(p.id,sqlc.arg(actor)::uuid,r.permission,false))
ON CONFLICT(project_id,person_id) DO UPDATE SET role=excluded.role
RETURNING person_id;

-- name: RemoveProjectMember :one
-- The project leaves the person's notification rules with them.
WITH gone AS (
 DELETE FROM project_members m USING projects p,people u
 WHERE m.project_id=p.id AND m.person_id=u.id AND p.key=$1 AND u.email=sqlc.arg(email)::text AND u.id<>sqlc.arg(actor)::uuid AND project_can(p.id,sqlc.arg(actor)::uuid,'members.manage',false)
  AND NOT EXISTS(SELECT 1 FROM role_permissions r WHERE r.kind='project' AND r.role=m.role AND NOT project_can(p.id,sqlc.arg(actor)::uuid,r.permission,false))
 RETURNING m.person_id,m.project_id
), rules AS (
 UPDATE notification_rules r SET projects=array_remove(r.projects,g.project_id) FROM gone g,notification_channel_settings pl
 WHERE pl.id=r.place_id AND pl.person_id=g.person_id AND g.project_id=ANY(r.projects)
)
SELECT person_id FROM gone;

-- name: ArchiveProject :one
UPDATE projects p SET archived_at=CASE WHEN sqlc.arg(archived)::boolean THEN now() END
WHERE p.key=sqlc.arg(key)::text AND project_can(p.id,sqlc.arg(actor)::uuid,'project.manage',true)
 AND (p.archived_at IS NULL)=sqlc.arg(archived)::boolean RETURNING p.name;

-- name: ProjectToDelete :one
SELECT p.id,p.name FROM projects p
WHERE p.key=sqlc.arg(key)::text AND p.archived_at IS NOT NULL
 AND project_can(p.id,sqlc.arg(actor)::uuid,'project.read',false) AND can(sqlc.arg(actor)::uuid,'projects.delete') FOR UPDATE;

-- name: BlockedElsewhere :many
-- Items of other projects that wait for an item of this one.
SELECT DISTINCT r.target_id FROM item_relations r
WHERE r.kind='blocks' AND r.project_id=sqlc.arg(project_id)::uuid AND r.target_project_id<>sqlc.arg(project_id)::uuid ORDER BY r.target_id;

-- name: DeleteProject :exec
DELETE FROM projects WHERE id=sqlc.arg(project_id)::uuid;

-- name: ProjectExport :one
-- Everything in a project, as JSON, for someone who manages it, also while it is archived. Names stand in for IDs, so the export reads on its own.
-- People also have their ID next to the name, because two can have the same name and the ID matches them again in kam.
-- Items in other projects are named only when the person may open them.
WITH p AS (
 SELECT * FROM projects WHERE key=sqlc.arg(key)::text
  AND project_can(id,sqlc.arg(actor)::uuid,'project.manage',true)
), name_of AS (
 SELECT id,name FROM people
)
SELECT jsonb_build_object(
 'format','project-export','version',1,'exportedAt',now(),
 'project',jsonb_build_object('key',p.key,'name',p.name,'archived',p.archived_at IS NOT NULL,'blockedRule',p.blocked_rule),
 'states',coalesce((SELECT jsonb_agg(jsonb_build_object('name',s.name,'group',s.state_group,'color',s.color,'icon',s.icon) ORDER BY s.position) FROM project_states s WHERE s.project_id=p.id),'[]'),
 'labels',coalesce((SELECT jsonb_agg(jsonb_build_object('name',l.name,'color',l.color,'icon',l.icon) ORDER BY l.position,l.name) FROM labels l WHERE l.project_id=p.id),'[]'),
 'modules',coalesce((SELECT jsonb_agg(jsonb_build_object('name',m.name) ORDER BY m.name) FROM modules m WHERE m.project_id=p.id),'[]'),
 'cycles',coalesce((SELECT jsonb_agg(jsonb_build_object('name',c.name,'startsOn',c.starts_on,'endsOn',c.ends_on) ORDER BY c.starts_on) FROM cycles c WHERE c.project_id=p.id),'[]'),
 'fields',coalesce((SELECT jsonb_agg(jsonb_build_object('name',f.name,'kind',f.kind,'hint',f.hint,'archived',f.archived_at IS NOT NULL,
   'options',coalesce((SELECT jsonb_agg(o.name ORDER BY o.position) FROM project_field_options o WHERE o.field_id=f.id),'[]')) ORDER BY f.position) FROM project_fields f WHERE f.project_id=p.id),'[]'),
 'members',coalesce((SELECT jsonb_agg(jsonb_build_object('id',u.id,'name',u.name,'role',m.role,'active',u.active) ORDER BY lower(u.name)) FROM project_members m JOIN people u ON u.id=m.person_id WHERE m.project_id=p.id),'[]'),
 'items',coalesce((SELECT jsonb_agg(jsonb_build_object(
   'key',p.key||'-'||w.number,'number',w.number,'title',w.title,'description',w.description,'priority',w.priority,
   'state',s.name,'stateGroup',s.state_group,'startDate',w.start_date,'dueDate',w.due_date,
   'createdAt',w.created_at,'updatedAt',w.updated_at,'completedAt',w.completed_at,'archivedAt',w.archived_at,'snoozedUntil',w.snoozed_until,
   'createdBy',(SELECT name FROM name_of WHERE id=w.created_by),'createdById',w.created_by,
   'module',(SELECT name FROM modules WHERE id=w.module_id),'cycle',(SELECT name FROM cycles WHERE id=w.cycle_id),
   'assignees',coalesce((SELECT jsonb_agg(u.name ORDER BY u.name,u.id) FROM item_assignees a JOIN people u ON u.id=a.person_id WHERE a.item_id=w.id),'[]'),
   'assigneeIds',coalesce((SELECT jsonb_agg(u.id ORDER BY u.name,u.id) FROM item_assignees a JOIN people u ON u.id=a.person_id WHERE a.item_id=w.id),'[]'),
   'labels',coalesce((SELECT jsonb_agg(l.name ORDER BY l.position,l.name) FROM item_labels il JOIN labels l ON l.id=il.label_id WHERE il.item_id=w.id),'[]'),
   'fields',coalesce((SELECT jsonb_object_agg(f.name,(SELECT jsonb_agg(coalesce(o.name,v.x)) FROM unnest(fv.value) v(x) LEFT JOIN project_field_options o ON o.field_id=f.id AND o.id::text=v.x))
     FROM item_field_values fv JOIN project_fields f ON f.id=fv.field_id WHERE fv.item_id=w.id),'{}'),
   'relations',coalesce((SELECT jsonb_agg(jsonb_build_object('kind',r.kind,'direction',CASE WHEN r.source_id=w.id THEN 'to' ELSE 'from' END,
     'item',CASE WHEN project_can(o.project_id,sqlc.arg(actor)::uuid,'project.read',false) THEN op.key||'-'||o.number ELSE 'hidden' END) ORDER BY r.kind,op.key,o.number)
     FROM item_relations r JOIN work_items o ON o.id=CASE WHEN r.source_id=w.id THEN r.target_id ELSE r.source_id END JOIN projects op ON op.id=o.project_id
     WHERE r.source_id=w.id OR r.target_id=w.id),'[]'),
   'links',coalesce((SELECT jsonb_agg(jsonb_build_object('title',k.title,'url',k.url) ORDER BY k.title) FROM item_links k WHERE k.item_id=w.id),'[]'),
   'attachments',coalesce((SELECT jsonb_agg(jsonb_build_object('id',f.id,'name',f.file_name,'size',f.size_bytes,'mediaType',f.media_type,'sha256',f.sha256,
     'uploadedBy',(SELECT name FROM name_of WHERE id=a.uploaded_by),'uploadedById',a.uploaded_by,'uploadedAt',a.created_at,'comment',a.comment_id) ORDER BY a.created_at,f.id)
     FROM item_attachments a JOIN files f ON f.id=a.id WHERE a.item_id=w.id AND a.deleted_at IS NULL AND NOT a.draft),'[]'),
   'activity',coalesce((SELECT jsonb_agg(jsonb_build_object('id',h.id,'at',h.created_at,'by',u.name,'byId',u.id,'field',h.field,
     'oldId',CASE WHEN h.field IN ('assignee','also assigned') THEN h.old_value END,'newId',CASE WHEN h.field IN ('assignee','also assigned') THEN h.new_value END,'via',h.via,'replyTo',c.reply_to,'editedAt',c.edited_at,
     'old',CASE h.field WHEN 'state' THEN (SELECT name FROM project_states WHERE id::text=h.old_value)
       WHEN 'module' THEN (SELECT name FROM modules WHERE id::text=h.old_value) WHEN 'cycle' THEN (SELECT name FROM cycles WHERE id::text=h.old_value)
       WHEN 'assignee' THEN (SELECT name FROM name_of WHERE id::text=h.old_value) WHEN 'also assigned' THEN (SELECT name FROM name_of WHERE id::text=h.old_value)
       ELSE h.old_value END,
     'new',CASE h.field WHEN 'state' THEN (SELECT name FROM project_states WHERE id::text=h.new_value)
       WHEN 'module' THEN (SELECT name FROM modules WHERE id::text=h.new_value) WHEN 'cycle' THEN (SELECT name FROM cycles WHERE id::text=h.new_value)
       WHEN 'assignee' THEN (SELECT name FROM name_of WHERE id::text=h.new_value) WHEN 'also assigned' THEN (SELECT name FROM name_of WHERE id::text=h.new_value)
       WHEN 'comment' THEN c.body ELSE h.new_value END) ORDER BY h.created_at,h.id)
     FROM item_activities h JOIN people u ON u.id=h.actor_id LEFT JOIN item_comments c ON c.id=h.comment_id
     WHERE h.item_id=w.id AND h.field<>'code' AND NOT (h.field='comment' AND c.deleted_at IS NOT NULL)),'[]')
  ) ORDER BY w.number)
  FROM work_items w JOIN project_states s ON s.id=w.state_id WHERE w.project_id=p.id),'[]')
)::jsonb AS export
FROM p;

-- name: UnreadProjectChanges :many
-- The caller's unread inbox entries about this project, newest first: what an open board highlights, and an open item
-- reads where they are. The same entries as the inbox shows and UnreadProjectCounts counts, so the three always agree.
-- A reaction is to the caller's own comment, whose id it has; the board itself leaves it out.
SELECT a.id,w.id AS item_id,w.number,a.field,a.created_at::timestamptz AS at,u.name::text AS actor_name,
 (sqlc.arg(actor)::uuid=ANY(a.mentions))::boolean AS mentions_me,a.comment_id,
 (CASE WHEN a.field='state' THEN coalesce((SELECT x.name FROM project_states x WHERE x.id::text=a.new_value AND x.project_id=p.id),'')
  WHEN a.field='priority' THEN a.new_value ELSE '' END)::text AS new_value,(CASE WHEN a.field='reaction' THEN a.new_value ELSE '' END)::text AS reaction
FROM inbox_entries e JOIN item_activities a ON a.id=e.item_activity_id JOIN work_items w ON w.id=a.item_id JOIN projects p ON p.id=w.project_id
JOIN people u ON u.id=a.actor_id
WHERE e.recipient_id=sqlc.arg(actor)::uuid AND e.read_at IS NULL AND e.at<=now() AND NOT EXISTS(SELECT 1 FROM item_comments c WHERE c.id=a.comment_id AND c.deleted_at IS NOT NULL)
 AND p.key=sqlc.arg(key)::text AND project_can(p.id,sqlc.arg(actor)::uuid,'project.read',false)
ORDER BY a.id DESC LIMIT 5000;

-- name: UnreadProjectCounts :many
-- How many unread inbox entries the caller has about each project they can read, archived ones too: together they are
-- the number on the inbox. A project's own number leaves reactions to the caller's comments out. Projects with none
-- are left out.
WITH allowed AS MATERIALIZED (
 SELECT p.id,p.key FROM projects p WHERE project_can(p.id,sqlc.arg(actor)::uuid,'project.read',false)
)
SELECT p.key,count(*) FILTER (WHERE a.field<>'reaction')::int AS unread,count(*) FILTER (WHERE a.field='reaction')::int AS reactions
FROM inbox_entries e JOIN item_activities a ON a.id=e.item_activity_id JOIN work_items w ON w.id=a.item_id JOIN allowed p ON p.id=w.project_id
WHERE e.recipient_id=sqlc.arg(actor)::uuid AND e.read_at IS NULL AND e.at<=now() AND NOT EXISTS(SELECT 1 FROM item_comments c WHERE c.id=a.comment_id AND c.deleted_at IS NOT NULL)
GROUP BY p.key;

-- name: NewestChange :one
-- Where an open board starts to look for changes from: no row for someone who can't read the project.
SELECT coalesce((SELECT max(a.id) FROM item_activities a),0)::bigint AS id FROM projects p
WHERE p.key=sqlc.arg(key)::text AND project_can(p.id,sqlc.arg(actor)::uuid,'project.read',false);

-- name: RecentProjectChanges :many
-- What other people changed after the given change, newest first, whether or not it notifies the caller. Imports and
-- reminders are nobody's change, and a reaction is not a change of the item.
SELECT a.id,w.id AS item_id,w.number,a.field,a.created_at AS at,u.name AS actor_name,(sqlc.arg(actor)::uuid=ANY(a.mentions))::boolean AS mentions_me,a.comment_id,
 (CASE WHEN a.field='state' THEN coalesce((SELECT x.name FROM project_states x WHERE x.id::text=a.new_value AND x.project_id=p.id),'')
  WHEN a.field='priority' THEN a.new_value ELSE '' END)::text AS new_value,''::text AS reaction
FROM item_activities a JOIN work_items w ON w.id=a.item_id JOIN projects p ON p.id=w.project_id JOIN people u ON u.id=a.actor_id
WHERE a.id>sqlc.arg(after)::bigint AND p.key=sqlc.arg(key)::text AND project_can(p.id,sqlc.arg(actor)::uuid,'project.read',false)
 AND a.actor_id<>sqlc.arg(actor)::uuid AND a.field NOT IN ('reminder','code','reaction') AND a.via<>'import'
 AND NOT EXISTS(SELECT 1 FROM seen_changes s WHERE s.person_id=sqlc.arg(actor)::uuid AND s.activity_id=a.id)
ORDER BY a.id DESC LIMIT 200;

-- name: MarkChangesRead :exec
-- Changes the caller opened or read one by one: they leave the inbox, and no other place sends them.
-- A reaction to the caller's comment goes the same way.
WITH changes AS (
 SELECT a.id,a.actor_id FROM item_activities a JOIN work_items w ON w.id=a.item_id JOIN projects p ON p.id=w.project_id
 WHERE a.id=ANY(sqlc.arg(ids)::bigint[]) AND p.key=sqlc.arg(key)::text
 AND project_can(p.id,sqlc.arg(actor)::uuid,'project.read',false)
), saved AS (
 INSERT INTO seen_changes(person_id,activity_id) SELECT sqlc.arg(actor)::uuid,changes.id FROM changes
 WHERE changes.actor_id<>sqlc.arg(actor)::uuid ON CONFLICT DO NOTHING
), waiting AS (
 DELETE FROM notification_queue q USING changes WHERE q.item_activity_id=changes.id AND q.recipient_id=sqlc.arg(actor)::uuid
), alerts AS (
 DELETE FROM notification_deliveries d USING inbox_entries x,changes WHERE d.entry_id=x.id AND x.item_activity_id=changes.id AND x.recipient_id=sqlc.arg(actor)::uuid
)
UPDATE inbox_entries e SET read_at=now() FROM changes WHERE e.item_activity_id=changes.id AND e.recipient_id=sqlc.arg(actor)::uuid AND e.read_at IS NULL;

-- name: DeleteOldSeenChanges :exec
-- Only what is still on its way needs the record; a month covers the longest bundle.
DELETE FROM seen_changes WHERE created_at<now()-interval '30 days';

-- name: PresetsToCreateFrom :one
SELECT project_defaults FROM instance_settings;

-- name: AddPresetStates :many
-- In one statement, because the default view is made from the statuses that it adds.
INSERT INTO project_states(project_id,name,state_group,position,aliases,icon,color)
SELECT sqlc.arg(project)::uuid,s.value->>'name',s.value->>'group',s.pos::int-1,'{}',s.value->>'icon',s.value->>'color'
FROM jsonb_array_elements(sqlc.arg(statuses)::text::jsonb) WITH ORDINALITY AS s(value,pos)
WHERE project_can(sqlc.arg(project)::uuid,sqlc.arg(actor)::uuid,'project.manage',false)
RETURNING id,name;

-- name: AddPresetLabels :exec
INSERT INTO labels(project_id,name,color,icon,position)
SELECT sqlc.arg(project)::uuid,l.value->>'name',l.value->>'color',l.value->>'icon',l.pos::int-1
FROM jsonb_array_elements(sqlc.arg(labels)::text::jsonb) WITH ORDINALITY AS l(value,pos)
WHERE project_can(sqlc.arg(project)::uuid,sqlc.arg(actor)::uuid,'project.manage',false);

-- name: AddPresetField :exec
WITH field AS (
 INSERT INTO project_fields(project_id,name,kind,hint,position)
 SELECT sqlc.arg(project)::uuid,sqlc.arg(name)::text,sqlc.arg(kind)::text,sqlc.arg(hint)::text,sqlc.arg(position)::int
 WHERE project_can(sqlc.arg(project)::uuid,sqlc.arg(actor)::uuid,'project.manage',false) RETURNING id
)
INSERT INTO project_field_options(field_id,name,position)
SELECT field.id,o.name,o.pos::int-1 FROM field CROSS JOIN unnest(sqlc.arg(options)::text[]) WITH ORDINALITY AS o(name,pos);

-- name: SetPresetView :exec
UPDATE saved_views v SET layout=sqlc.arg(layout)::text,display=sqlc.arg(display)::text::jsonb,updated_at=now()
WHERE v.project_id=sqlc.arg(project)::uuid AND v.project_default AND project_can(v.project_id,sqlc.arg(actor)::uuid,'project.manage',false);
