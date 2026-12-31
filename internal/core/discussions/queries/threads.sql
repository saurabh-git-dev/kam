-- The channels, threads and messages linked to a work item, as the item's panel shows and changes them. The item is
-- read with the person's rights on its project; the channel's name and messages only by its members.

-- name: ListItemLinks :many
-- updates: the item is subscribed to the link's thread, and the provider has not stopped it.
SELECT x.id,x.thread_key,x.message_key,x.linked_at,x.linked_by,x.synced,x.importing,x.updates,x.shared,x.source,x.member,x.archived,
 (CASE WHEN x.member THEN x.channel_id ELSE '00000000-0000-0000-0000-000000000000'::uuid END)::uuid AS channel_id,
 (CASE WHEN x.member THEN x.channel_key ELSE '' END)::text AS channel_key,
 (CASE WHEN x.member THEN x.channel_name ELSE '' END)::text AS channel_name,
 (CASE WHEN x.member THEN x.sync ELSE '' END)::text AS sync,
 (CASE WHEN x.member THEN x.messages ELSE 0 END)::bigint AS messages
FROM (
 SELECT l.id,l.thread_key,l.message_key,l.linked_at,coalesce(linker.name,'')::text AS linked_by,l.synced,(l.import_due_at IS NOT NULL)::boolean AS importing,
  EXISTS(SELECT 1 FROM item_subscriptions s WHERE s.item_id=l.item_id AND s.channel_id=l.channel_id AND s.thread_key=l.thread_key AND s.stopped_at IS NULL)::boolean AS updates,
  ARRAY(SELECT p.activity_id FROM discussion_posts p WHERE p.item_id=l.item_id AND p.channel_id=l.channel_id AND p.thread_key=l.thread_key AND p.shared_by IS NOT NULL ORDER BY p.activity_id)::bigint[] AS shared,
  c.id AS channel_id,c.source,c.key AS channel_key,c.name AS channel_name,c.sync,(c.archived_at IS NOT NULL)::boolean AS archived,
  (SELECT count(*) FROM discussion_messages g WHERE g.channel_id=c.id AND g.thread_key=l.thread_key AND l.thread_key<>'')::bigint AS messages,
  EXISTS(SELECT 1 FROM discussion_members dm LEFT JOIN discussion_people dp ON dp.id=dm.discussion_person_id
   WHERE dm.channel_id=c.id AND (dm.person_id=me.id OR dp.person_id=me.id
    AND (c.archived_at IS NOT NULL OR NOT c.source=ANY(sqlc.arg(connected)::text[]) OR c.members_synced_at>now()-interval '24 hours')))::boolean AS member
 FROM item_discussion_links l JOIN discussion_channels c ON c.id=l.channel_id
 JOIN work_items w ON w.id=l.item_id JOIN projects pr ON pr.id=w.project_id
 JOIN people me ON me.id=sqlc.arg(actor)::uuid AND me.active
 LEFT JOIN people linker ON linker.id=l.linked_by
 WHERE l.item_id=sqlc.arg(item_id)::uuid AND pr.key=sqlc.arg(project_key)::text AND project_can(pr.id,me.id,'project.read',false)
) x
ORDER BY x.linked_at DESC,x.id DESC LIMIT 50;

-- name: SetLinkSynced :one
-- Someone who may edit the item and is a member of the channel has the link's thread stored, or no longer. Turning
-- it on brings the thread in whole, and a channel that kept nothing then keeps its linked threads. newly says that
-- no link had the thread stored before.
WITH link AS (
 SELECT l.id,l.channel_id,l.thread_key,l.synced,c.source,c.key AS channel_key,
  EXISTS(SELECT 1 FROM item_discussion_links o WHERE o.channel_id=l.channel_id AND o.thread_key=l.thread_key AND o.synced)::boolean AS stored
 FROM item_discussion_links l JOIN discussion_channels c ON c.id=l.channel_id
 JOIN work_items w ON w.id=l.item_id JOIN projects pr ON pr.id=w.project_id
 JOIN people me ON me.id=sqlc.arg(actor)::uuid AND me.active
 WHERE l.id=sqlc.arg(link_id)::bigint AND l.item_id=sqlc.arg(item_id)::uuid AND pr.key=sqlc.arg(project_key)::text
  AND l.thread_key<>'' AND c.archived_at IS NULL AND project_can(pr.id,me.id,'items.write',false)
  AND EXISTS(SELECT 1 FROM discussion_members dm LEFT JOIN discussion_people dp ON dp.id=dm.discussion_person_id
   WHERE dm.channel_id=c.id AND (dm.person_id=me.id OR dp.person_id=me.id
    AND (NOT c.source=ANY(sqlc.arg(connected)::text[]) OR c.members_synced_at>now()-interval '24 hours')))
), marked AS (
 UPDATE item_discussion_links l SET synced=sqlc.arg(synced)::boolean,
  import_due_at=CASE WHEN NOT sqlc.arg(synced)::boolean THEN NULL WHEN l.synced THEN l.import_due_at ELSE now() END,
  import_cursor=CASE WHEN sqlc.arg(synced)::boolean AND l.synced THEN l.import_cursor END
 FROM link WHERE l.id=link.id
), widened AS (
 UPDATE discussion_channels c SET sync='thread' FROM link WHERE c.id=link.channel_id AND c.sync='off' AND sqlc.arg(synced)::boolean
)
SELECT link.source,link.channel_key,link.thread_key,(sqlc.arg(synced)::boolean AND NOT link.stored)::boolean AS newly FROM link;

-- name: RemoveItemLink :one
-- The thread's subscription and what waits for it go with its last link of the item.
WITH removed AS (
 DELETE FROM item_discussion_links l USING work_items w,projects pr
 WHERE l.id=sqlc.arg(link_id)::bigint AND l.item_id=sqlc.arg(item_id)::uuid AND w.id=l.item_id AND pr.id=w.project_id
  AND pr.key=sqlc.arg(project_key)::text AND project_can(pr.id,sqlc.arg(actor)::uuid,'items.write',false)
 RETURNING l.item_id,l.channel_id,l.thread_key,l.message_key
), last AS (
 SELECT r.item_id,r.channel_id,r.thread_key FROM removed r
 WHERE NOT EXISTS(SELECT 1 FROM item_discussion_links o
  WHERE o.item_id=r.item_id AND o.channel_id=r.channel_id AND o.thread_key=r.thread_key AND o.message_key<>r.message_key)
), unsubscribed AS (
 DELETE FROM item_subscriptions s USING last WHERE s.item_id=last.item_id AND s.channel_id=last.channel_id AND s.thread_key=last.thread_key
), dropped AS (
 DELETE FROM discussion_posts x USING last WHERE x.item_id=last.item_id AND x.channel_id=last.channel_id AND x.thread_key=last.thread_key
)
SELECT count(*) FROM removed;
