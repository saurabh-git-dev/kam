-- The changes of items that wait for a channel or a thread of it, sent by the job of core through the provider.

-- name: LeaseDiscussionPosts :many
-- The posts of one item for one place that are due, and those due soon after, so that quick changes go together.
-- Each attempt waits twice as long as the one before. Nothing is posted in an archived channel.
WITH next AS (
 SELECT x.item_id,x.channel_id,x.thread_key FROM discussion_posts x JOIN discussion_channels c ON c.id=x.channel_id
 WHERE x.sent_at IS NULL AND x.due_at<=now() AND c.archived_at IS NULL ORDER BY x.due_at LIMIT 1 FOR UPDATE OF x SKIP LOCKED
)
UPDATE discussion_posts x SET attempts=x.attempts+1,due_at=now()+interval '1 minute'*(2^(x.attempts+1))
FROM next WHERE x.item_id=next.item_id AND x.channel_id=next.channel_id AND x.thread_key=next.thread_key
 AND x.sent_at IS NULL AND x.due_at<=now()+interval '20 seconds'
RETURNING x.item_id,x.channel_id,x.thread_key,x.activity_id,x.attempts;

-- name: ListDiscussionPosts :many
-- Where the posts of an item for one place go, and who subscribed the item or shared each one. card_only: it asks
-- for the item's card, not for a reply about its change.
SELECT c.source,c.key AS channel,x.activity_id,coalesce(x.shared_by,s.subscribed_by)::uuid AS sharer_id,
 coalesce(x.subscription_id,0)::bigint AS subscription_id,coalesce(s.card_key,'')::text AS card_key,
 (x.subscription_id IS NOT NULL AND x.shared_by IS NOT NULL)::boolean AS card_only
FROM discussion_posts x JOIN discussion_channels c ON c.id=x.channel_id
LEFT JOIN item_subscriptions s ON s.id=x.subscription_id
WHERE x.item_id=sqlc.arg(item_id)::uuid AND x.channel_id=sqlc.arg(channel_id)::uuid AND x.thread_key=sqlc.arg(thread_key)::text
 AND x.activity_id=ANY(sqlc.arg(activity_ids)::bigint[])
 AND x.sent_at IS NULL AND coalesce(x.shared_by,s.subscribed_by) IS NOT NULL;

-- name: ListDiscussionChanges :many
-- The changes of a work item to post, each with who subscribed the item or shared it. That person must still be able
-- to edit the item; otherwise the change is left out.
WITH x AS (
 SELECT unnest(sqlc.arg(activity_ids)::bigint[]) AS activity_id,unnest(sqlc.arg(sharers)::uuid[]) AS sharer_id
)
SELECT w.id AS item_id,p.key AS project_key,w.number,w.title,
 h.id AS activity_id,h.field,h.created_at AS at,u.name AS actor_name,coalesce(changed.name,'')::text AS changed_state,coalesce(changed.state_group,'')::text AS changed_group,coalesce(changed.icon,'')::text AS changed_icon,
 coalesce(old.name,'')::text AS old_state,coalesce(old.state_group,'')::text AS old_group,coalesce(old.icon,'')::text AS old_icon,
 coalesce(assigned.name,'')::text AS changed_assignee,(h.field='assignee' AND h.new_value=h.actor_id::text)::boolean AS self_assigned,
 CASE WHEN h.field='comment' THEN left(plain_mentions(coalesce((SELECT c.body FROM item_comments c WHERE c.id=h.comment_id AND c.deleted_at IS NULL),'')),2001) ELSE '' END::text AS comment
FROM x
JOIN item_activities h ON h.id=x.activity_id AND h.item_id=sqlc.arg(item_id)::uuid JOIN people u ON u.id=h.actor_id
JOIN work_items w ON w.id=h.item_id JOIN projects p ON p.id=w.project_id
JOIN people sharer ON sharer.id=x.sharer_id AND sharer.active
JOIN person_roles wm ON wm.person_id=sharer.id
LEFT JOIN project_states changed ON h.field='state' AND changed.project_id=p.id AND changed.id::text=h.new_value
LEFT JOIN project_states old ON h.field='state' AND old.project_id=p.id AND old.id::text=h.old_value
LEFT JOIN people assigned ON h.field='assignee' AND assigned.id::text=h.new_value
WHERE project_can(p.id,sharer.id,'items.write',false)
ORDER BY h.created_at,h.id;

-- name: FinishDiscussionPosts :exec
-- Delivered comments are kept, so the same one is not shared to a place twice.
WITH kept AS (
 UPDATE discussion_posts x SET sent_at=now()
 WHERE x.item_id=sqlc.arg(item_id)::uuid AND x.channel_id=sqlc.arg(channel_id)::uuid AND x.thread_key=sqlc.arg(thread_key)::text
  AND x.activity_id=ANY(sqlc.arg(activity_ids)::bigint[]) AND x.shared_by IS NOT NULL AND x.subscription_id IS NULL AND sqlc.arg(delivered)::boolean
)
DELETE FROM discussion_posts d
WHERE d.item_id=sqlc.arg(item_id)::uuid AND d.channel_id=sqlc.arg(channel_id)::uuid AND d.thread_key=sqlc.arg(thread_key)::text
 AND d.activity_id=ANY(sqlc.arg(activity_ids)::bigint[]) AND (d.subscription_id IS NOT NULL OR NOT sqlc.arg(delivered)::boolean);

-- name: StopSubscription :exec
-- The provider can no longer post there: the subscription stops, and the changes that wait for it are dropped.
WITH dropped AS (
 DELETE FROM discussion_posts x
 WHERE x.item_id=sqlc.arg(item_id)::uuid AND x.channel_id=sqlc.arg(channel_id)::uuid AND x.thread_key=sqlc.arg(thread_key)::text AND x.subscription_id IS NOT NULL
)
UPDATE item_subscriptions s SET stopped_at=now()
WHERE s.item_id=sqlc.arg(item_id)::uuid AND s.channel_id=sqlc.arg(channel_id)::uuid AND s.thread_key=sqlc.arg(thread_key)::text AND s.stopped_at IS NULL;

-- name: DeleteWaitingPosts :exec
-- Anything left from before the channel was archived, such as a change saved at that very moment.
DELETE FROM discussion_posts x WHERE x.channel_id=sqlc.arg(channel_id)::uuid AND x.sent_at IS NULL;

-- name: QueueChannelCards :exec
-- A channel came back: the card of each item whose changes are posted there is brought up to date once, as who
-- subscribed the item.
INSERT INTO discussion_posts(item_id,channel_id,thread_key,activity_id,subscription_id,shared_by,due_at)
SELECT s.item_id,s.channel_id,s.thread_key,latest.id,s.id,s.subscribed_by,now()
FROM item_subscriptions s CROSS JOIN LATERAL (SELECT max(a.id) AS id FROM item_activities a WHERE a.item_id=s.item_id) latest
WHERE s.channel_id=sqlc.arg(channel_id)::uuid AND s.thread_key='' AND s.stopped_at IS NULL AND latest.id IS NOT NULL
ON CONFLICT DO NOTHING;

-- name: DeleteProviderPosts :exec
-- What waits for a provider that is not connected: it could not be posted, and is not posted after it connects again.
DELETE FROM discussion_posts x USING discussion_channels c
WHERE c.id=x.channel_id AND c.source=sqlc.arg(provider)::text AND x.sent_at IS NULL;

-- name: DeleteUndonePosts :exec
-- A place that has not been told about a change does not hear about its undo either, as core does for people.
WITH waiting AS (
 DELETE FROM discussion_posts x WHERE x.activity_id=ANY(sqlc.arg(undone)::bigint[]) AND x.sent_at IS NULL RETURNING x.item_id,x.channel_id,x.thread_key
)
DELETE FROM discussion_posts r WHERE r.activity_id=ANY(sqlc.arg(reverted)::bigint[])
 AND (r.item_id,r.channel_id,r.thread_key) IN (SELECT item_id,channel_id,thread_key FROM waiting);
