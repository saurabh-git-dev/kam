-- The channels, threads and messages of a provider linked to work items. Each query checks the person's right on the
-- item.
-- A place the provider names is in the workspace it is connected to now. Its channel is the one that is not archived,
-- or the one archived by hand, which the provider still reaches: so a link into that one makes no second row for it.
-- A channel archived with its workspace is unreachable, and not the one a place names, unless its workspace was never
-- learned: then no other row can be made for its key.

-- name: LinkDiscussion :one
-- The channel is made the first time something of it is linked, with nothing read from the provider. A link that
-- exists stays as it is. A linked thread is synced: it is brought in whole, and a channel that kept nothing keeps
-- its linked threads from then on. With updates, the item is subscribed to the thread as the person. An archived
-- channel takes the link only: nothing is read from it or posted there.
WITH target AS (
 SELECT w.id FROM work_items w JOIN projects p ON p.id=w.project_id
 WHERE w.id=sqlc.arg(item_id)::uuid AND project_can(p.id,sqlc.arg(actor)::uuid,'items.write',false)
), found AS (
 SELECT c.id,(c.archived_at IS NOT NULL) AS archived FROM discussion_channels c
 WHERE c.source=sqlc.arg(provider)::text AND c.key=sqlc.arg(channel)::text AND (c.archived_at IS NULL OR c.unreachable_at IS NULL OR c.workspace='')
 ORDER BY (c.archived_at IS NOT NULL),(c.unreachable_at IS NOT NULL),c.created_at LIMIT 1
), made AS (
 INSERT INTO discussion_channels(kind,source,key,created_by,sync)
 SELECT 'external',sqlc.arg(provider)::text,sqlc.arg(channel)::text,sqlc.arg(actor)::uuid,CASE WHEN sqlc.arg(thread)::text<>'' THEN 'thread' ELSE 'off' END
 FROM target WHERE NOT EXISTS(SELECT 1 FROM found)
 ON CONFLICT DO NOTHING RETURNING id
), channel AS (
 SELECT id,archived FROM found UNION ALL SELECT id,false FROM made
), linked AS (
 INSERT INTO item_discussion_links(item_id,channel_id,thread_key,message_key,linked_by,import_due_at)
 SELECT t.id,c.id,sqlc.arg(thread)::text,sqlc.arg(message)::text,sqlc.arg(actor)::uuid,CASE WHEN sqlc.arg(thread)::text<>'' AND NOT c.archived THEN now() END
 FROM target t,channel c
 ON CONFLICT(item_id,channel_id,thread_key,message_key) DO UPDATE SET linked_by=item_discussion_links.linked_by
 RETURNING id,(xmax=0) AS added
), widened AS (
 UPDATE discussion_channels c SET sync='thread' FROM found
 WHERE c.id=found.id AND c.sync='off' AND NOT found.archived AND sqlc.arg(thread)::text<>'' AND EXISTS(SELECT 1 FROM linked WHERE added)
), subscribed AS (
 INSERT INTO item_subscriptions(item_id,channel_id,thread_key,comments,subscribed_by)
 SELECT t.id,c.id,sqlc.arg(thread)::text,false,sqlc.arg(actor)::uuid FROM target t,channel c WHERE sqlc.arg(updates)::boolean
  AND NOT EXISTS(SELECT 1 FROM discussion_channels a WHERE a.id=c.id AND a.archived_at IS NOT NULL)
 ON CONFLICT(item_id,channel_id,thread_key) DO UPDATE SET subscribed_by=excluded.subscribed_by,stopped_at=NULL
)
SELECT count(*) FROM linked;

-- name: UnlinkDiscussion :one
-- The thread's subscription and what waits for it go with its last link of the item.
WITH removed AS (
 DELETE FROM item_discussion_links l USING discussion_channels c,work_items w,projects p
 WHERE l.item_id=sqlc.arg(item_id)::uuid AND c.id=l.channel_id AND w.id=l.item_id AND p.id=w.project_id
  AND c.source=sqlc.arg(provider)::text AND c.key=sqlc.arg(channel)::text AND (c.archived_at IS NULL OR c.unreachable_at IS NULL OR c.workspace='')
  AND l.thread_key=sqlc.arg(thread)::text AND l.message_key=sqlc.arg(message)::text
  AND project_can(p.id,sqlc.arg(actor)::uuid,'items.write',false)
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

-- name: ListLinkedItems :many
SELECT w.id,p.key AS project_key,w.number
FROM discussion_channels c JOIN item_discussion_links l ON l.channel_id=c.id
JOIN work_items w ON w.id=l.item_id JOIN projects p ON p.id=w.project_id
WHERE c.source=sqlc.arg(provider)::text AND c.key=sqlc.arg(channel)::text AND (c.archived_at IS NULL OR c.unreachable_at IS NULL OR c.workspace='')
 AND l.thread_key=sqlc.arg(thread)::text AND l.message_key=sqlc.arg(message)::text
 AND project_can(p.id,sqlc.arg(actor)::uuid,'project.read',false)
ORDER BY w.number;

-- name: ListItemDiscussionLinks :many
-- updates: the item is subscribed to the link's thread, and the provider has not stopped it.
SELECT l.id,c.key AS channel,l.thread_key,l.message_key,l.linked_at,l.linked_by,
 EXISTS(SELECT 1 FROM item_subscriptions s WHERE s.item_id=l.item_id AND s.channel_id=l.channel_id AND s.thread_key=l.thread_key AND s.stopped_at IS NULL)::boolean AS updates,
 ARRAY(SELECT x.activity_id FROM discussion_posts x WHERE x.item_id=l.item_id AND x.channel_id=l.channel_id AND x.thread_key=l.thread_key AND x.shared_by IS NOT NULL AND x.subscription_id IS NULL ORDER BY x.activity_id)::bigint[] AS shared
FROM item_discussion_links l JOIN discussion_channels c ON c.id=l.channel_id
JOIN work_items w ON w.id=l.item_id JOIN projects p ON p.id=w.project_id
JOIN people u ON u.id=sqlc.arg(actor)::uuid AND u.active
WHERE l.item_id=sqlc.arg(item_id)::uuid AND p.key=sqlc.arg(project_key)::text AND c.source=sqlc.arg(provider)::text
 AND project_can(p.id,u.id,'project.read',false)
ORDER BY l.linked_at DESC,c.key,l.thread_key LIMIT 25;

-- name: GetWritableDiscussionLink :one
SELECT c.key AS channel,l.thread_key,l.message_key
FROM item_discussion_links l JOIN discussion_channels c ON c.id=l.channel_id
JOIN work_items w ON w.id=l.item_id JOIN projects p ON p.id=w.project_id
WHERE l.item_id=sqlc.arg(item_id)::uuid AND l.id=sqlc.arg(link_id)::bigint AND p.key=sqlc.arg(project_key)::text
 AND c.source=sqlc.arg(provider)::text AND project_can(p.id,sqlc.arg(actor)::uuid,'items.write',false);

-- name: ShareDiscussionComment :execrows
-- Nothing is posted in an archived channel.
INSERT INTO discussion_posts(item_id,channel_id,thread_key,activity_id,shared_by,due_at)
SELECT l.item_id,l.channel_id,l.thread_key,m.id,sqlc.arg(actor)::uuid,now()
FROM item_discussion_links l JOIN discussion_channels c ON c.id=l.channel_id
JOIN work_items w ON w.id=l.item_id JOIN projects p ON p.id=w.project_id
JOIN item_comments m ON m.id=sqlc.arg(comment_id)::bigint AND m.item_id=l.item_id AND m.deleted_at IS NULL
WHERE l.item_id=sqlc.arg(item_id)::uuid AND l.id=sqlc.arg(link_id)::bigint AND p.key=sqlc.arg(project_key)::text
 AND c.source=sqlc.arg(provider)::text AND c.archived_at IS NULL AND project_can(p.id,sqlc.arg(actor)::uuid,'items.write',false)
ON CONFLICT DO NOTHING;

-- name: CountLinkedDiscussions :one
-- The provider's channels, threads and messages that are linked to a work item, in the workspace it is connected to.
SELECT count(*) FROM (
 SELECT DISTINCT l.channel_id,l.thread_key,l.message_key
 FROM item_discussion_links l JOIN discussion_channels c ON c.id=l.channel_id
 WHERE c.source=sqlc.arg(provider)::text AND (c.archived_at IS NULL OR c.unreachable_at IS NULL)
) linked;

-- name: ArchiveProviderChannels :exec
-- The provider was removed, or its workspace replaced. Its channels with stored messages become read-only and keep
-- their messages, members and links to work items: nothing more is read from the provider or posted there, so their
-- subscriptions stop and what waits for them is dropped. They count as unreachable, which tells them from a channel
-- archived by hand in a workspace that is still connected. The other channels go with their links and subscriptions.
WITH kept AS (
 UPDATE discussion_channels c SET archived_at=coalesce(c.archived_at,now()),unreachable_at=coalesce(c.unreachable_at,now()),sync='off',import_due_at=NULL,import_cursor=NULL
 WHERE c.source=sqlc.arg(provider)::text AND EXISTS(SELECT 1 FROM discussion_messages m WHERE m.channel_id=c.id)
 RETURNING c.id
), waiting AS (
 UPDATE item_discussion_links l SET import_due_at=NULL,import_cursor=NULL FROM kept WHERE l.channel_id=kept.id AND l.import_due_at IS NOT NULL
), files AS (
 UPDATE discussion_message_files f SET skipped='off',due_at=NULL FROM discussion_messages m,kept
 WHERE m.id=f.message_id AND m.channel_id=kept.id AND f.due_at IS NOT NULL
), dropped AS (
 DELETE FROM discussion_posts x USING kept WHERE x.channel_id=kept.id AND x.sent_at IS NULL
), stopped AS (
 UPDATE item_subscriptions s SET stopped_at=now() FROM kept WHERE s.channel_id=kept.id AND s.stopped_at IS NULL
)
DELETE FROM discussion_channels c
WHERE c.source=sqlc.arg(provider)::text AND NOT EXISTS(SELECT 1 FROM discussion_messages m WHERE m.channel_id=c.id);

-- name: DeleteProviderChannels :exec
-- The provider's channels go with their links, subscriptions and members. A channel with stored messages stays, with
-- its messages and members, and loses only what linked it to work items.
WITH kept AS (
 SELECT c.id FROM discussion_channels c
 WHERE c.source=sqlc.arg(provider)::text AND EXISTS(SELECT 1 FROM discussion_messages m WHERE m.channel_id=c.id)
), unlinked AS (
 DELETE FROM item_discussion_links l USING kept WHERE l.channel_id=kept.id
), unposted AS (
 DELETE FROM discussion_posts x USING kept WHERE x.channel_id=kept.id
), unsubscribed AS (
 DELETE FROM item_subscriptions s USING kept WHERE s.channel_id=kept.id
)
DELETE FROM discussion_channels c WHERE c.source=sqlc.arg(provider)::text AND c.id NOT IN (SELECT id FROM kept);
