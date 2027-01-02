-- name: Roles :many
SELECT r.kind,r.id,r.name,r.about,r.fixed,
 coalesce((SELECT array_agg(p.permission ORDER BY p.permission) FROM role_permissions p WHERE p.kind=r.kind AND p.role=r.id),'{}')::text[] AS permissions,
 -- Someone in several projects counts once for each.
 (CASE WHEN r.kind='instance' THEN (SELECT count(*) FROM person_roles m JOIN people p ON p.id=m.person_id AND p.deleted_at IS NULL WHERE m.role=r.id)
  ELSE (SELECT count(*) FROM project_members m JOIN people p ON p.id=m.person_id AND p.deleted_at IS NULL WHERE m.role=r.id) END)::int AS people
FROM roles r WHERE r.kind<>'machine' ORDER BY r.kind,r.position,lower(r.name),r.id;

-- name: CreateRole :exec
INSERT INTO roles(kind,id,name,about) VALUES(sqlc.arg(kind)::text,sqlc.arg(id)::text,sqlc.arg(name)::text,sqlc.arg(about)::text);

-- name: ChangeRole :execrows
UPDATE roles SET name=sqlc.arg(name)::text,about=sqlc.arg(about)::text WHERE kind=sqlc.arg(kind)::text AND id=sqlc.arg(id)::text AND NOT fixed;

-- name: ClearRole :exec
DELETE FROM role_permissions WHERE kind=sqlc.arg(kind)::text AND role=sqlc.arg(role)::text;

-- name: FillRole :exec
INSERT INTO role_permissions(kind,role,permission) SELECT sqlc.arg(kind)::text,sqlc.arg(role)::text,unnest(sqlc.arg(permissions)::text[]);

-- name: RemoveRole :execrows
DELETE FROM roles WHERE kind=sqlc.arg(kind)::text AND id=sqlc.arg(id)::text AND NOT fixed;

-- name: RoleInUse :one
-- Accounts that are switched off count too, because they can come back.
SELECT (CASE WHEN sqlc.arg(kind)::text='instance' THEN EXISTS(SELECT 1 FROM person_roles m WHERE m.role=sqlc.arg(id)::text) OR EXISTS(SELECT 1 FROM sign_in_roles s WHERE s.role=sqlc.arg(id)::text)
 ELSE EXISTS(SELECT 1 FROM project_members m WHERE m.role=sqlc.arg(id)::text) END)::boolean;

-- name: AccountToManage :one
SELECT p.id,p.name,p.email,p.active,p.machine,(p.deleted_at IS NOT NULL)::boolean AS deleted,coalesce(m.role,'')::text AS role,(m.provider_id IS NOT NULL)::boolean AS from_provider,
 coalesce((SELECT array_agg(r.permission) FROM role_permissions r WHERE r.kind=m.role_kind AND r.role=m.role),'{}')::text[] AS permissions
FROM people p LEFT JOIN person_roles m ON m.person_id=p.id WHERE p.id=sqlc.arg(id)::uuid;

-- name: DeletePersonRole :execrows
DELETE FROM person_roles WHERE person_id=sqlc.arg(person_id)::uuid;

-- name: SetActive :execrows
UPDATE people SET active=sqlc.arg(active)::boolean WHERE id=sqlc.arg(id)::uuid AND active<>sqlc.arg(active)::boolean AND deleted_at IS NULL AND NOT machine;

-- name: HandOverItems :one
-- Gives open items to someone else, in the projects that person belongs to. The rest stays as it is.
WITH open AS (
 SELECT a.item_id FROM item_assignees a JOIN work_items w ON w.id=a.item_id AND w.archived_at IS NULL JOIN project_states s ON s.id=w.state_id AND s.state_group NOT IN ('completed','cancelled')
 WHERE a.person_id=sqlc.arg(from_person)::uuid AND EXISTS(SELECT 1 FROM project_members m JOIN people u ON u.id=m.person_id AND u.active AND NOT u.machine WHERE m.project_id=w.project_id AND m.person_id=sqlc.arg(to_person)::uuid)
), added AS (INSERT INTO item_assignees(item_id,person_id) SELECT item_id,sqlc.arg(to_person)::uuid FROM open ON CONFLICT DO NOTHING RETURNING item_id),
 gone AS (DELETE FROM item_assignees a USING open WHERE a.item_id=open.item_id AND a.person_id=sqlc.arg(from_person)::uuid),
 left_log AS (INSERT INTO item_activities(item_id,actor_id,field,old_value,new_value) SELECT item_id,sqlc.arg(actor)::uuid,'assignee',sqlc.arg(from_person)::uuid::text,'' FROM open),
 new_log AS (INSERT INTO item_activities(item_id,actor_id,field,old_value,new_value) SELECT item_id,sqlc.arg(actor)::uuid,'assignee','',sqlc.arg(to_person)::uuid::text FROM added)
SELECT count(*)::int FROM open;

-- name: DeletePerson :execrows
-- For good. The address is free for a new account, and the name and username stay on the work.
UPDATE people SET deleted_at=now(),email=id::text||'@deleted.invalid',password_hash=NULL WHERE id=sqlc.arg(id)::uuid AND NOT active AND NOT machine AND deleted_at IS NULL;

-- name: DeletePersonSignIn :exec
-- The person's accounts at chat services their providers forget in the same transaction (provider.PersonRemover).
WITH a AS (DELETE FROM sign_in_identities WHERE person_id=sqlc.arg(id)::uuid),
 b AS (DELETE FROM two_steps WHERE person_id=sqlc.arg(id)::uuid),
 k AS (DELETE FROM passkeys WHERE person_id=sqlc.arg(id)::uuid),
 l AS (DELETE FROM two_step_challenges WHERE person_id=sqlc.arg(id)::uuid),
 c AS (DELETE FROM password_links WHERE person_id=sqlc.arg(id)::uuid),
 calendar AS (DELETE FROM calendar_links WHERE person_id=sqlc.arg(id)::uuid),
 d AS (DELETE FROM sign_in_steps WHERE person_id=sqlc.arg(id)::uuid),
 code_accounts AS (DELETE FROM code_host_accounts WHERE person_id=sqlc.arg(id)::uuid),
 m AS (DELETE FROM pilot_connection_accounts WHERE person_id=sqlc.arg(id)::uuid),
 o AS (DELETE FROM pilot_connection_access WHERE person_id=sqlc.arg(id)::uuid),
 own_apps AS (DELETE FROM oauth_apps WHERE owner_id=sqlc.arg(id)::uuid),
 q AS (UPDATE webhooks SET enabled=false WHERE owner_id=sqlc.arg(id)::uuid)
DELETE FROM pilot_connection_states WHERE person_id=sqlc.arg(id)::uuid;

-- name: DeletePersonalData :exec
-- Notification settings go with the membership. What Pilot cost stays, without the chats.
WITH a AS (DELETE FROM inbox_entries WHERE recipient_id=sqlc.arg(id)::uuid), waiting AS (DELETE FROM notification_queue WHERE recipient_id=sqlc.arg(id)::uuid),
 b AS (DELETE FROM pilot_sessions WHERE person_id=sqlc.arg(id)::uuid),
 c AS (DELETE FROM saved_views WHERE owner_id=sqlc.arg(id)::uuid AND visibility='private'),
 d AS (DELETE FROM item_watchers WHERE person_id=sqlc.arg(id)::uuid),
 e AS (DELETE FROM project_members WHERE person_id=sqlc.arg(id)::uuid)
DELETE FROM person_roles WHERE person_id=sqlc.arg(id)::uuid;

-- name: RemoveAddressFromHistory :exec
UPDATE instance_history SET detail=replace(detail,sqlc.arg(email)::text,'deleted account') WHERE strpos(detail,sqlc.arg(email)::text)>0;

-- name: AnonymizePerson :execrows
UPDATE people SET name='Former user',username=NULL WHERE id=sqlc.arg(id)::uuid AND deleted_at IS NOT NULL;

-- name: AnonymizeItemMentions :exec
-- A mention keeps the name it was written with. Earlier versions too.
WITH d AS (UPDATE work_items SET description=regexp_replace(description,'\[@[^]\n]+\](\(person:'||sqlc.arg(id)::uuid::text||'\))','[@Former user]\1','g') WHERE strpos(description,'](person:'||sqlc.arg(id)::uuid::text||')')>0),
 c AS (UPDATE item_comments SET body=regexp_replace(body,'\[@[^]\n]+\](\(person:'||sqlc.arg(id)::uuid::text||'\))','[@Former user]\1','g') WHERE strpos(body,'](person:'||sqlc.arg(id)::uuid::text||')')>0),
 v AS (UPDATE item_text_versions SET body=regexp_replace(body,'\[@[^]\n]+\](\(person:'||sqlc.arg(id)::uuid::text||'\))','[@Former user]\1','g') WHERE strpos(body,'](person:'||sqlc.arg(id)::uuid::text||')')>0)
UPDATE item_activities SET old_value=regexp_replace(old_value,'\[@[^]\n]+\](\(person:'||sqlc.arg(id)::uuid::text||'\))','[@Former user]\1','g'),new_value=regexp_replace(new_value,'\[@[^]\n]+\](\(person:'||sqlc.arg(id)::uuid::text||'\))','[@Former user]\1','g')
WHERE strpos(old_value,'](person:'||sqlc.arg(id)::uuid::text||')')>0 OR strpos(new_value,'](person:'||sqlc.arg(id)::uuid::text||')')>0;

-- name: AnonymizeWikiMentions :exec
-- Earlier texts too. A shared draft cannot be rewritten, so one that names them is discarded; its editors are told.
WITH v AS (
 UPDATE wiki_versions SET body=regexp_replace(body,'\[@[^]\n]+\](\(person:'||sqlc.arg(id)::uuid::text||'\))','[@Former user]\1','g') WHERE strpos(body,'](person:'||sqlc.arg(id)::uuid::text||')')>0
), d AS (
 DELETE FROM wiki_drafts d WHERE EXISTS(SELECT 1 FROM wiki_pages w WHERE w.id=d.page_id AND strpos(w.body,'](person:'||sqlc.arg(id)::uuid::text||')')>0)
  OR EXISTS(SELECT 1 FROM wiki_draft_steps s WHERE s.draft=d.id AND position(convert_to(sqlc.arg(id)::uuid::text,'UTF8') IN s.data)>0)
)
UPDATE wiki_pages SET body=regexp_replace(body,'\[@[^]\n]+\](\(person:'||sqlc.arg(id)::uuid::text||'\))','[@Former user]\1','g') WHERE strpos(body,'](person:'||sqlc.arg(id)::uuid::text||')')>0;

-- name: MarkedAccounts :many
-- Accounts that look different wherever their name shows: those of programs, and those that nobody can use now.
-- host is the kind of code host whose bot it is, such as github, or empty.
SELECT u.id,u.active,(u.deleted_at IS NOT NULL)::boolean AS deleted,u.kind,coalesce(b.key,'')::text AS host
FROM people u LEFT JOIN bots b ON b.person_id=u.id AND b.connection IS NOT NULL WHERE NOT u.active OR u.machine;

-- name: InstancePeople :many
SELECT p.id,p.name,(CASE WHEN p.deleted_at IS NULL THEN p.email ELSE '' END)::text AS email,coalesce(p.username,'')::text AS username,p.active,(p.deleted_at IS NOT NULL)::boolean AS deleted,
 (p.password_hash IS NOT NULL)::boolean AS has_password,p.password_allowed,
 EXISTS(SELECT 1 FROM sign_in_identities i WHERE i.person_id=p.id) AS has_provider,
 -- The providers someone signs in with. One that syncs roles sets them again at the next sign-in.
 coalesce((SELECT jsonb_agg(jsonb_build_object('id',o.id,'name',o.name,'kind',o.kind,'account',i.account,'syncs',o.sync_roles AND EXISTS(SELECT 1 FROM sign_in_roles r WHERE r.provider_id=o.id)) ORDER BY lower(o.name)) FROM sign_in_identities i JOIN sign_in_providers o ON o.issuer=i.issuer WHERE i.person_id=p.id),'[]')::jsonb AS providers,(EXISTS(SELECT 1 FROM two_steps t WHERE t.person_id=p.id AND (t.confirmed OR t.email)) OR EXISTS(SELECT 1 FROM passkeys k WHERE k.person_id=p.id))::boolean AS two_step,
 (SELECT max(s.idle_until)-interval '4 days' FROM oauth_grants s WHERE s.person_id=p.id AND s.app_id='web')::timestamptz AS seen_at,
 p.created_at,
 coalesce(m.role,'')::text AS role,(m.provider_id IS NOT NULL)::boolean AS from_provider,
 (SELECT count(*) FROM item_assignees a JOIN work_items w ON w.id=a.item_id AND w.archived_at IS NULL JOIN project_states s ON s.id=w.state_id AND s.state_group NOT IN ('completed','cancelled') WHERE a.person_id=p.id)::int AS open_items
FROM people p LEFT JOIN person_roles m ON m.person_id=p.id WHERE NOT p.machine ORDER BY lower(p.name),p.id;

-- name: ChangePerson :one
UPDATE people SET name=sqlc.arg(name)::text,email=sqlc.arg(email)::text,username=nullif(sqlc.arg(username)::text,'')
WHERE id=sqlc.arg(id)::uuid AND NOT machine AND deleted_at IS NULL RETURNING email;

-- name: HasEnabledProvider :one
SELECT EXISTS(SELECT 1 FROM sign_in_identities i JOIN sign_in_providers o ON o.issuer=i.issuer AND o.enabled WHERE i.person_id=sqlc.arg(id)::uuid)::boolean;

-- name: PersonPreferences :one
SELECT coalesce((SELECT p.preferences FROM person_preferences p WHERE p.person_id=sqlc.arg(person_id)::uuid),'{}')::jsonb AS own,
 (SELECT s.person_defaults FROM instance_settings s)::jsonb AS defaults;

-- name: LockPersonPreferences :one
-- Makes the row when there is none yet, and keeps it locked until the change is saved.
INSERT INTO person_preferences AS p (person_id) VALUES (sqlc.arg(person_id)::uuid)
ON CONFLICT (person_id) DO UPDATE SET person_id=p.person_id RETURNING p.preferences;

-- name: SavePersonPreferences :exec
UPDATE person_preferences SET preferences=sqlc.arg(preferences)::jsonb,updated_at=now() WHERE person_id=sqlc.arg(person_id)::uuid;
