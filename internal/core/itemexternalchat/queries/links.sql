-- The conversations of a provider linked to work items. Each query checks the person's right on the item.

-- name: LinkExternalChat :execrows
-- An existing link keeps who turned updates on, unless they are turned on now.
WITH target AS (
 SELECT w.id FROM work_items w JOIN projects p ON p.id=w.project_id
 WHERE w.id=sqlc.arg(item_id)::uuid AND project_can(p.id,sqlc.arg(actor)::uuid,'items.write')
), found AS (
 SELECT o.id FROM external_chat_objects o
 WHERE o.provider=sqlc.arg(provider)::text AND o.channel=sqlc.arg(channel)::text AND o.thread=sqlc.arg(thread)::text AND o.message=sqlc.arg(message)::text
), made AS (
 INSERT INTO external_chat_objects(provider,channel,thread,message)
 SELECT sqlc.arg(provider)::text,sqlc.arg(channel)::text,sqlc.arg(thread)::text,sqlc.arg(message)::text FROM target WHERE NOT EXISTS(SELECT 1 FROM found)
 ON CONFLICT DO NOTHING RETURNING id
)
INSERT INTO item_external_chat_links(item_id,object_id,linked_by,updates_by)
SELECT t.id,o.id,sqlc.arg(actor)::uuid,CASE WHEN sqlc.arg(updates)::boolean THEN sqlc.arg(actor)::uuid END
FROM target t,(SELECT id FROM found UNION ALL SELECT id FROM made) o
ON CONFLICT(item_id,object_id) DO UPDATE SET updates_by=coalesce(excluded.updates_by,item_external_chat_links.updates_by);

-- name: UnlinkExternalChat :execrows
DELETE FROM item_external_chat_links l USING external_chat_objects o,work_items w,projects p
WHERE l.item_id=sqlc.arg(item_id)::uuid AND o.id=l.object_id AND w.id=l.item_id AND p.id=w.project_id
 AND o.provider=sqlc.arg(provider)::text AND o.channel=sqlc.arg(channel)::text AND o.thread=sqlc.arg(thread)::text AND o.message=sqlc.arg(message)::text
 AND project_can(p.id,sqlc.arg(actor)::uuid,'items.write');

-- name: ExternalChatItems :many
SELECT w.id,p.key AS project_key,w.number
FROM external_chat_objects o JOIN item_external_chat_links l ON l.object_id=o.id
JOIN work_items w ON w.id=l.item_id JOIN projects p ON p.id=w.project_id
WHERE o.provider=sqlc.arg(provider)::text AND o.channel=sqlc.arg(channel)::text AND o.thread=sqlc.arg(thread)::text AND o.message=sqlc.arg(message)::text
 AND project_can(p.id,sqlc.arg(actor)::uuid,'project.read')
ORDER BY w.number;

-- name: ItemExternalChatLinks :many
SELECT o.id,o.channel,o.thread,o.message,l.linked_at,l.linked_by,(l.updates_by IS NOT NULL)::boolean AS updates,
 ARRAY(SELECT x.activity_id FROM external_chat_posts x WHERE x.item_id=l.item_id AND x.object_id=l.object_id AND x.shared_by IS NOT NULL ORDER BY x.activity_id)::bigint[] AS shared
FROM item_external_chat_links l JOIN external_chat_objects o ON o.id=l.object_id
JOIN work_items w ON w.id=l.item_id JOIN projects p ON p.id=w.project_id
JOIN people u ON u.id=sqlc.arg(actor)::uuid AND u.active
WHERE l.item_id=sqlc.arg(item_id)::uuid AND p.key=sqlc.arg(project_key)::text AND o.provider=sqlc.arg(provider)::text
 AND project_can(p.id,u.id,'project.read')
ORDER BY l.linked_at DESC,o.channel,o.thread LIMIT 25;

-- name: WritableExternalChatLink :one
SELECT o.channel,o.thread,o.message
FROM item_external_chat_links l JOIN external_chat_objects o ON o.id=l.object_id
JOIN work_items w ON w.id=l.item_id JOIN projects p ON p.id=w.project_id
WHERE l.item_id=sqlc.arg(item_id)::uuid AND l.object_id=sqlc.arg(object_id)::bigint AND p.key=sqlc.arg(project_key)::text
 AND o.provider=sqlc.arg(provider)::text AND project_can(p.id,sqlc.arg(actor)::uuid,'items.write');

-- name: SetExternalChatUpdates :execrows
-- Turning updates off drops the changes that wait; shared comments stay.
WITH link AS (
 SELECT l.item_id,l.object_id FROM item_external_chat_links l JOIN external_chat_objects o ON o.id=l.object_id
 JOIN work_items w ON w.id=l.item_id JOIN projects p ON p.id=w.project_id
 WHERE l.item_id=sqlc.arg(item_id)::uuid AND l.object_id=sqlc.arg(object_id)::bigint AND p.key=sqlc.arg(project_key)::text
  AND o.provider=sqlc.arg(provider)::text AND project_can(p.id,sqlc.arg(actor)::uuid,'items.write')
), dropped AS (
 DELETE FROM external_chat_posts x USING link
 WHERE x.item_id=link.item_id AND x.object_id=link.object_id AND x.shared_by IS NULL AND NOT sqlc.arg(updates)::boolean
)
UPDATE item_external_chat_links t SET updates_by=CASE WHEN sqlc.arg(updates)::boolean THEN sqlc.arg(actor)::uuid END
FROM link WHERE t.item_id=link.item_id AND t.object_id=link.object_id;

-- name: ShareExternalChatComment :execrows
INSERT INTO external_chat_posts(item_id,object_id,activity_id,shared_by,due_at)
SELECT l.item_id,l.object_id,c.id,sqlc.arg(actor)::uuid,now()
FROM item_external_chat_links l JOIN external_chat_objects o ON o.id=l.object_id
JOIN work_items w ON w.id=l.item_id JOIN projects p ON p.id=w.project_id
JOIN item_comments c ON c.id=sqlc.arg(comment_id)::bigint AND c.item_id=l.item_id AND c.deleted_at IS NULL
WHERE l.item_id=sqlc.arg(item_id)::uuid AND l.object_id=sqlc.arg(object_id)::bigint AND p.key=sqlc.arg(project_key)::text
 AND o.provider=sqlc.arg(provider)::text AND project_can(p.id,sqlc.arg(actor)::uuid,'items.write')
ON CONFLICT DO NOTHING;

-- name: ClearExternalChat :exec
DELETE FROM external_chat_objects WHERE provider=sqlc.arg(provider)::text;
