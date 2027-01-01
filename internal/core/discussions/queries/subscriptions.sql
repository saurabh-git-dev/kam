-- The subscriptions of work items: where an item's changes are posted, the item's card in a channel, and what kam
-- keeps of its own posts. Each query that acts for a person checks their right on the item.
-- A waiting post with both a subscription and shared_by asks for the item's card only, for who subscribed the item.

-- name: GetItemRights :one
-- Whether the person may edit an item that they may read; no row when they may not read it.
SELECT project_can(p.id,sqlc.arg(actor)::uuid,'items.write',false)::boolean AS can_edit
FROM work_items w JOIN projects p ON p.id=w.project_id
WHERE w.id=sqlc.arg(item_id)::uuid AND p.key=sqlc.arg(project_key)::text AND project_can(p.id,sqlc.arg(actor)::uuid,'project.read',false);

-- name: ListItemSubscriptions :many
-- The channel's name and keys are for a member of it only: the caller asks who is one. paused: who subscribed the
-- item may no longer edit it, so nothing is posted. link_id: the item's link to the same thread, or 0.
WITH listed AS (
 SELECT s.*,c.source,c.name,c.key AS channel_key,p.id AS project_id
 FROM item_subscriptions s JOIN discussion_channels c ON c.id=s.channel_id
 JOIN work_items w ON w.id=s.item_id JOIN projects p ON p.id=w.project_id
 WHERE s.item_id=sqlc.arg(item_id)::uuid AND p.key=sqlc.arg(project_key)::text AND project_can(p.id,sqlc.arg(actor)::uuid,'project.read',false)
)
SELECT s.id,s.source,s.channel_id,s.channel_key,s.name AS channel,coalesce(s.card_key,'')::text AS card_key,s.thread_key,s.comments,s.created_at,s.stopped_at,
 u.name AS subscribed_by,
 (NOT (u.active AND EXISTS(SELECT 1 FROM person_roles r WHERE r.person_id=u.id) AND project_can(s.project_id,u.id,'items.write',false)))::boolean AS paused,
 coalesce((SELECT l.id FROM item_discussion_links l
  WHERE s.thread_key<>'' AND l.item_id=s.item_id AND l.channel_id=s.channel_id AND l.thread_key=s.thread_key ORDER BY l.message_key LIMIT 1),0)::bigint AS link_id
FROM listed s JOIN people u ON u.id=s.subscribed_by
ORDER BY s.created_at,s.id;

-- name: ListSubscribedChannels :many
-- The channels that the item's changes are posted in now.
SELECT c.source,c.key FROM item_subscriptions s JOIN discussion_channels c ON c.id=s.channel_id
WHERE s.item_id=sqlc.arg(item_id)::uuid AND s.thread_key='' AND s.stopped_at IS NULL AND c.archived_at IS NULL;

-- name: ListUnsubscribedThreads :many
-- The item's linked threads that its changes are not posted in. The channel's name is for a member of it only: the
-- caller asks who is one.
SELECT DISTINCT ON (l.channel_id,l.thread_key) l.id,c.source,l.channel_id,c.name AS channel
FROM item_discussion_links l JOIN discussion_channels c ON c.id=l.channel_id
WHERE l.item_id=sqlc.arg(item_id)::uuid AND l.thread_key<>'' AND c.archived_at IS NULL
 AND NOT EXISTS(SELECT 1 FROM item_subscriptions s
  WHERE s.item_id=l.item_id AND s.channel_id=l.channel_id AND s.thread_key=l.thread_key AND s.stopped_at IS NULL)
ORDER BY l.channel_id,l.thread_key,l.message_key;

-- name: SubscribeItem :one
-- The channel is made the first time something of it is needed, with nothing read from the provider. A subscription
-- that is on stays as it is; one that the provider stopped starts again, with a new card. A channel gets the item's
-- card at once. allowed: the person may edit the item. The channel is found as a link finds it, and what it keeps does
-- not change. An archived one is brought back before this; in one that stays archived nothing is subscribed, and
-- archived says so.
WITH target AS (
 SELECT w.id FROM work_items w JOIN projects p ON p.id=w.project_id
 WHERE w.id=sqlc.arg(item_id)::uuid AND project_can(p.id,sqlc.arg(actor)::uuid,'items.write',false)
), found AS (
 SELECT c.id,(c.archived_at IS NOT NULL) AS archived FROM discussion_channels c
 WHERE c.source=sqlc.arg(provider)::text AND c.key=sqlc.arg(channel)::text AND (c.archived_at IS NULL OR c.unreachable_at IS NULL OR c.workspace='')
 ORDER BY (c.archived_at IS NOT NULL),(c.unreachable_at IS NOT NULL),c.created_at LIMIT 1
), made AS (
 INSERT INTO discussion_channels(kind,source,workspace,key,name,created_by)
 SELECT 'external',sqlc.arg(provider)::text,sqlc.arg(workspace)::text,sqlc.arg(channel)::text,sqlc.arg(name)::text,sqlc.arg(actor)::uuid
 FROM target WHERE NOT EXISTS(SELECT 1 FROM found)
 ON CONFLICT DO NOTHING RETURNING id
), channel AS (
 SELECT id FROM found WHERE NOT archived UNION ALL SELECT id FROM made
), named AS (
 UPDATE discussion_channels c SET name=sqlc.arg(name)::text FROM found,target WHERE c.id=found.id AND c.name='' AND sqlc.arg(name)::text<>''
), subscribed AS (
 INSERT INTO item_subscriptions(item_id,channel_id,thread_key,comments,subscribed_by)
 SELECT t.id,c.id,sqlc.arg(thread)::text,sqlc.arg(comments)::boolean,sqlc.arg(actor)::uuid FROM target t,channel c
 ON CONFLICT(item_id,channel_id,thread_key) DO UPDATE
  SET subscribed_by=excluded.subscribed_by,comments=excluded.comments,card_key=NULL,stopped_at=NULL,created_at=now()
  WHERE item_subscriptions.stopped_at IS NOT NULL
 RETURNING id,item_id,channel_id,thread_key
), card AS (
 INSERT INTO discussion_posts(item_id,channel_id,thread_key,activity_id,subscription_id,shared_by,due_at)
 SELECT s.item_id,s.channel_id,s.thread_key,latest.id,s.id,sqlc.arg(actor)::uuid,now()
 FROM subscribed s CROSS JOIN LATERAL (SELECT max(a.id) AS id FROM item_activities a WHERE a.item_id=s.item_id) latest
 WHERE s.thread_key='' AND latest.id IS NOT NULL
 ON CONFLICT DO NOTHING
)
SELECT (SELECT count(*) FROM target)::bigint AS allowed,(SELECT count(*) FROM subscribed)::bigint AS added,
 EXISTS(SELECT 1 FROM found WHERE archived)::boolean AS archived;

-- name: GetItemPlaceChannel :one
-- The channel of a link or a subscription of the item, for someone who may edit the item.
SELECT c.id,c.source,c.workspace,c.key,x.thread_key,(c.archived_at IS NOT NULL)::boolean AS archived
FROM (
 SELECT l.item_id,l.channel_id,l.thread_key FROM item_discussion_links l WHERE l.id=sqlc.arg(link_id)::bigint
 UNION ALL SELECT s.item_id,s.channel_id,s.thread_key FROM item_subscriptions s WHERE s.id=sqlc.arg(subscription_id)::bigint
) x JOIN discussion_channels c ON c.id=x.channel_id
JOIN work_items w ON w.id=x.item_id JOIN projects p ON p.id=w.project_id
WHERE x.item_id=sqlc.arg(item_id)::uuid AND p.key=sqlc.arg(project_key)::text
 AND project_can(p.id,sqlc.arg(actor)::uuid,'items.write',false)
LIMIT 1;

-- name: SubscribeLinkedThread :one
-- The item's changes are posted into the link's thread as the person. found: the link is the item's, of a thread in a
-- channel that is not archived, and the person may edit the item.
WITH link AS (
 SELECT l.item_id,l.channel_id,l.thread_key FROM item_discussion_links l
 JOIN work_items w ON w.id=l.item_id JOIN projects p ON p.id=w.project_id
 JOIN discussion_channels c ON c.id=l.channel_id AND c.archived_at IS NULL
 WHERE l.item_id=sqlc.arg(item_id)::uuid AND l.id=sqlc.arg(link_id)::bigint AND l.thread_key<>'' AND p.key=sqlc.arg(project_key)::text
  AND project_can(p.id,sqlc.arg(actor)::uuid,'items.write',false)
), subscribed AS (
 INSERT INTO item_subscriptions(item_id,channel_id,thread_key,comments,subscribed_by)
 SELECT link.item_id,link.channel_id,link.thread_key,sqlc.arg(comments)::boolean,sqlc.arg(actor)::uuid FROM link
 ON CONFLICT(item_id,channel_id,thread_key) DO UPDATE
  SET subscribed_by=excluded.subscribed_by,comments=excluded.comments,stopped_at=NULL,created_at=now()
  WHERE item_subscriptions.stopped_at IS NOT NULL
 RETURNING id
)
SELECT (SELECT count(*) FROM link)::bigint AS found,(SELECT count(*) FROM subscribed)::bigint AS added;

-- name: UnsubscribeItem :execrows
-- The changes that wait for the subscription go with it.
DELETE FROM item_subscriptions s USING discussion_channels c,work_items w,projects p
WHERE s.item_id=sqlc.arg(item_id)::uuid AND c.id=s.channel_id AND w.id=s.item_id AND p.id=w.project_id
 AND c.source=sqlc.arg(provider)::text AND c.key=sqlc.arg(channel)::text AND (c.archived_at IS NULL OR c.unreachable_at IS NULL OR c.workspace='') AND s.thread_key=sqlc.arg(thread)::text
 AND project_can(p.id,sqlc.arg(actor)::uuid,'items.write',false);

-- name: DeleteItemSubscription :one
-- The changes that wait for the subscription go with it. It answers where it was, for the notice
-- there; stopped: nothing can be posted there.
WITH removed AS (
 DELETE FROM item_subscriptions s USING work_items w,projects p
 WHERE s.id=sqlc.arg(id)::bigint AND s.item_id=sqlc.arg(item_id)::uuid AND w.id=s.item_id AND p.id=w.project_id
  AND p.key=sqlc.arg(project_key)::text AND project_can(p.id,sqlc.arg(actor)::uuid,'items.write',false)
 RETURNING s.item_id,s.channel_id,s.thread_key,s.card_key,s.stopped_at
)
SELECT c.source,c.key AS channel,r.thread_key,coalesce(r.card_key,'')::text AS card_key,(r.stopped_at IS NOT NULL OR c.archived_at IS NOT NULL)::boolean AS stopped,
 p.key AS project_key,w.number,w.title,u.name AS actor_name
FROM removed r JOIN discussion_channels c ON c.id=r.channel_id JOIN work_items w ON w.id=r.item_id JOIN projects p ON p.id=w.project_id
JOIN people u ON u.id=sqlc.arg(actor)::uuid;

-- name: SetSubscriptionComments :execrows
UPDATE item_subscriptions s SET comments=sqlc.arg(comments)::boolean FROM work_items w,projects p
WHERE s.id=sqlc.arg(id)::bigint AND s.item_id=sqlc.arg(item_id)::uuid AND w.id=s.item_id AND p.id=w.project_id
 AND p.key=sqlc.arg(project_key)::text AND project_can(p.id,sqlc.arg(actor)::uuid,'items.write',false);

-- name: TakeOverSubscription :one
-- The item's changes are posted as the person from now on. A card in a channel is brought up to date.
WITH taken AS (
 UPDATE item_subscriptions s SET subscribed_by=sqlc.arg(actor)::uuid FROM work_items w,projects p
 WHERE s.id=sqlc.arg(id)::bigint AND s.item_id=sqlc.arg(item_id)::uuid AND w.id=s.item_id AND p.id=w.project_id
  AND p.key=sqlc.arg(project_key)::text AND project_can(p.id,sqlc.arg(actor)::uuid,'items.write',false)
 RETURNING s.id,s.item_id,s.channel_id,s.thread_key,s.stopped_at
), card AS (
 INSERT INTO discussion_posts(item_id,channel_id,thread_key,activity_id,subscription_id,shared_by,due_at)
 SELECT t.item_id,t.channel_id,t.thread_key,latest.id,t.id,sqlc.arg(actor)::uuid,now()
 FROM taken t JOIN discussion_channels c ON c.id=t.channel_id AND c.archived_at IS NULL
 CROSS JOIN LATERAL (SELECT max(a.id) AS id FROM item_activities a WHERE a.item_id=t.item_id) latest
 WHERE t.thread_key='' AND t.stopped_at IS NULL AND latest.id IS NOT NULL
 ON CONFLICT DO NOTHING
)
SELECT count(*) FROM taken;

-- name: ListSubscribedItems :many
-- The items whose changes are posted in a channel itself, that the person may read.
SELECT w.id,p.key AS project_key,w.number,w.title,st.name AS state,st.icon AS state_icon,
 project_can(p.id,sqlc.arg(actor)::uuid,'items.write',false)::boolean AS can_edit
FROM discussion_channels c JOIN item_subscriptions s ON s.channel_id=c.id
JOIN work_items w ON w.id=s.item_id JOIN projects p ON p.id=w.project_id JOIN project_states st ON st.id=w.state_id
WHERE c.source=sqlc.arg(provider)::text AND c.key=sqlc.arg(channel)::text AND c.archived_at IS NULL
 AND s.thread_key='' AND s.stopped_at IS NULL AND project_can(p.id,sqlc.arg(actor)::uuid,'project.read',false)
ORDER BY p.key,w.number LIMIT 50;

-- name: GetSubscriptionCard :one
-- The item as it is now, for its card in the channel of a subscription.
SELECT w.id AS item_id,p.key AS project_key,w.number,w.title,st.name AS state,st.state_group,st.icon AS state_icon,
 assignee_names(w.id)::text AS assignee,u.name AS subscribed_by,s.comments
FROM item_subscriptions s JOIN work_items w ON w.id=s.item_id JOIN projects p ON p.id=w.project_id
JOIN project_states st ON st.id=w.state_id JOIN people u ON u.id=s.subscribed_by
WHERE s.id=sqlc.arg(id)::bigint;

-- name: ListCardActivity :many
-- The item's latest five changes, newest first. Comments are among them only when the subscription posts them.
SELECT h.id AS activity_id,h.field,h.created_at AS at,u.name AS actor_name,
 coalesce(st.name,'')::text AS changed_state,coalesce(st.state_group,'')::text AS changed_group,coalesce(st.icon,'')::text AS changed_icon
FROM item_activities h JOIN people u ON u.id=h.actor_id JOIN work_items w ON w.id=h.item_id
LEFT JOIN project_states st ON h.field='state' AND st.project_id=w.project_id AND st.id::text=h.new_value
WHERE h.item_id=sqlc.arg(item_id)::uuid AND h.field<>'reaction'
 AND (sqlc.arg(comments)::boolean OR h.field NOT IN ('comment','comment deleted','comment restored'))
ORDER BY h.created_at DESC,h.id DESC LIMIT 5;

-- name: SetSubscriptionCard :exec
UPDATE item_subscriptions SET card_key=sqlc.arg(card_key)::text WHERE id=sqlc.arg(id)::bigint;

-- name: SaveSelfPerson :one
-- kam's own app in a provider's workspace, the author of what kam posts there.
INSERT INTO discussion_people(source,workspace,key,kind,name)
VALUES (sqlc.arg(provider)::text,sqlc.arg(workspace)::text,sqlc.arg(key)::text,'self',sqlc.arg(name)::text)
ON CONFLICT (source,workspace,key) DO UPDATE SET kind=excluded.kind,name=excluded.name
RETURNING id;

-- name: SaveEntry :exec
-- What kam posted about an item is a message of the channel. There is one row for one message at the provider: when
-- the provider's own report of the message was stored first, that row becomes the entry. edited: the card changed in
-- place.
INSERT INTO discussion_messages(channel_id,key,thread_key,author_id,item_id,text,sent_at,edited_at)
VALUES (sqlc.arg(channel_id)::uuid,sqlc.arg(key)::text,sqlc.arg(thread_key)::text,sqlc.narg(author_id)::uuid,sqlc.arg(item_id)::uuid,sqlc.arg(body)::text,now(),
 CASE WHEN sqlc.arg(edited)::boolean THEN now() END)
ON CONFLICT (channel_id,key) DO UPDATE SET item_id=excluded.item_id,text=excluded.text,
 edited_at=coalesce(excluded.edited_at,discussion_messages.edited_at),
 author_id=coalesce(discussion_messages.author_id,excluded.author_id);
