-- The channels, threads and messages linked to a work item, as the item's panel shows and changes them. The item is
-- read with the person's rights on its project; the channel's name and messages only by its members.

-- name: ListItemLinks :many
-- updates: the item is subscribed to the link's thread, and the provider has not stopped it.
SELECT x.id,x.thread_key,x.message_key,x.linked_at,x.linked_by,x.importing,x.updates,x.shared,x.source,x.member,x.archived,
 (CASE WHEN x.member THEN x.channel_id ELSE '00000000-0000-0000-0000-000000000000'::uuid END)::uuid AS channel_id,
 (CASE WHEN x.member THEN x.channel_key ELSE '' END)::text AS channel_key,
 (CASE WHEN x.member THEN x.channel_name ELSE '' END)::text AS channel_name,
 (CASE WHEN x.member THEN x.sync ELSE '' END)::text AS sync,
 (CASE WHEN x.member THEN x.messages ELSE 0 END)::bigint AS messages
FROM (
 SELECT l.id,l.thread_key,l.message_key,l.linked_at,coalesce(linker.name,'')::text AS linked_by,(l.import_due_at IS NOT NULL)::boolean AS importing,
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

-- name: RemoveItemLink :one
-- The thread's subscription and what waits for it go with its last link of the item. last says that it was, so the
-- thread is no longer synced to the item.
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
SELECT c.id AS channel_id,c.source,c.key AS channel,(c.archived_at IS NOT NULL)::boolean AS archived,r.thread_key,pr.key AS project_key,w.number,
 EXISTS(SELECT 1 FROM last)::boolean AS last,
 coalesce((SELECT u.name FROM people u WHERE u.id=sqlc.arg(actor)::uuid),'')::text AS actor_name
FROM removed r JOIN discussion_channels c ON c.id=r.channel_id JOIN work_items w ON w.id=r.item_id JOIN projects pr ON pr.id=w.project_id;

-- name: ListItemPlaces :many
-- Every place of the chat services that has to do with a work item the person may read, one row for a channel or a
-- thread of one: the item's link to it and its subscription there, whichever there are. updates: the item's changes
-- are posted there, and the provider has not stopped it. paused: who turned the updates on may no longer edit the
-- item. The channel's name and key, and what is stored of the thread, are for a member of the channel only.
WITH item AS (
 SELECT w.id,p.id AS project_id FROM work_items w JOIN projects p ON p.id=w.project_id
 JOIN people me ON me.id=sqlc.arg(actor)::uuid AND me.active
 WHERE w.id=sqlc.arg(item_id)::uuid AND p.key=sqlc.arg(project_key)::text AND project_can(p.id,me.id,'project.read',false)
), places AS (
 SELECT l.channel_id,l.thread_key FROM item_discussion_links l JOIN item ON item.id=l.item_id
 UNION
 SELECT s.channel_id,s.thread_key FROM item_subscriptions s JOIN item ON item.id=s.item_id
), listed AS (
 SELECT pl.thread_key,c.id AS channel_id,c.source,c.key AS channel_key,c.name AS channel_name,c.sync,(c.archived_at IS NOT NULL)::boolean AS archived,
  EXISTS(SELECT 1 FROM discussion_members dm LEFT JOIN discussion_people dp ON dp.id=dm.discussion_person_id
   WHERE dm.channel_id=c.id AND (dm.person_id=sqlc.arg(actor)::uuid OR dp.person_id=sqlc.arg(actor)::uuid
    AND (c.archived_at IS NOT NULL OR NOT c.source=ANY(sqlc.arg(connected)::text[]) OR c.members_synced_at>now()-interval '24 hours')))::boolean AS member,
  coalesce(l.id,0)::bigint AS link_id,l.linked_at,coalesce(l.linked_by,'')::text AS linked_by,coalesce(l.importing,false)::boolean AS importing,
  coalesce(s.id,0)::bigint AS subscription_id,coalesce(s.comments,false)::boolean AS comments,s.created_at AS subscribed_at,s.stopped_at,
  coalesce(s.card_key,'')::text AS card_key,coalesce(s.subscribed_by,'')::text AS subscribed_by,coalesce(s.paused,false)::boolean AS paused,
  (SELECT count(*) FROM discussion_messages g WHERE g.channel_id=c.id AND g.thread_key=pl.thread_key AND pl.thread_key<>'')::bigint AS messages,
  (SELECT min(g.sent_at) FROM discussion_messages g WHERE g.channel_id=c.id AND g.thread_key=pl.thread_key AND pl.thread_key<>'')::timestamptz AS started_at
 FROM places pl JOIN discussion_channels c ON c.id=pl.channel_id CROSS JOIN item
 LEFT JOIN LATERAL (
  SELECT k.id,k.linked_at,linker.name AS linked_by,(k.import_due_at IS NOT NULL) AS importing
  FROM item_discussion_links k LEFT JOIN people linker ON linker.id=k.linked_by
  WHERE k.item_id=item.id AND k.channel_id=pl.channel_id AND k.thread_key=pl.thread_key ORDER BY k.message_key,k.id LIMIT 1) l ON true
 LEFT JOIN LATERAL (
  SELECT u.id,u.comments,u.created_at,u.stopped_at,u.card_key,who.name AS subscribed_by,
   NOT (who.active AND EXISTS(SELECT 1 FROM person_roles r WHERE r.person_id=who.id) AND project_can(item.project_id,who.id,'items.write',false)) AS paused
  FROM item_subscriptions u JOIN people who ON who.id=u.subscribed_by
  WHERE u.item_id=item.id AND u.channel_id=pl.channel_id AND u.thread_key=pl.thread_key) s ON true
)
SELECT x.thread_key,x.source,x.archived,x.member,x.link_id,x.linked_at,x.linked_by,x.importing,x.subscription_id,x.comments,x.subscribed_at,x.stopped_at,
 x.subscribed_by,x.paused,
 (CASE WHEN x.member THEN x.channel_id ELSE '00000000-0000-0000-0000-000000000000'::uuid END)::uuid AS channel_id,
 (CASE WHEN x.member THEN x.channel_key ELSE '' END)::text AS channel_key,
 (CASE WHEN x.member THEN x.channel_name ELSE '' END)::text AS channel_name,
 (CASE WHEN x.member THEN x.card_key ELSE '' END)::text AS card_key,
 (CASE WHEN x.member THEN x.sync ELSE '' END)::text AS sync,
 (CASE WHEN x.member THEN x.messages ELSE 0 END)::bigint AS messages,
 (CASE WHEN x.member THEN x.started_at END)::timestamptz AS started_at
FROM listed x
ORDER BY coalesce(x.linked_at,x.subscribed_at) DESC,x.link_id DESC,x.subscription_id DESC LIMIT 100;
