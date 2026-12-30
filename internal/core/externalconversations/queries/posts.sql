-- The changes of items that wait for their linked conversations, sent by the job of core through the provider.

-- name: LeaseExternalConversationPosts :many
-- The posts of one link that are due, and those due soon after, so that quick changes go together. Each attempt waits
-- twice as long as the one before.
WITH next AS (
 SELECT x.item_id,x.object_id FROM external_conversation_posts x WHERE x.sent_at IS NULL AND x.due_at<=now() ORDER BY x.due_at LIMIT 1 FOR UPDATE SKIP LOCKED
)
UPDATE external_conversation_posts x SET attempts=x.attempts+1,due_at=now()+interval '1 minute'*(2^(x.attempts+1))
FROM next WHERE x.item_id=next.item_id AND x.object_id=next.object_id AND x.sent_at IS NULL AND x.due_at<=now()+interval '20 seconds'
RETURNING x.item_id,x.object_id,x.activity_id,x.attempts;

-- name: ExternalConversationPosts :many
-- Where the posts of a link go, and who turned updates on or shared each one.
SELECT o.provider,o.channel,o.thread,o.message,x.activity_id,coalesce(x.shared_by,l.updates_by)::uuid AS sharer_id
FROM external_conversation_posts x JOIN item_external_conversation_links l ON l.item_id=x.item_id AND l.object_id=x.object_id
JOIN external_conversation_objects o ON o.id=x.object_id
WHERE x.item_id=sqlc.arg(item_id)::uuid AND x.object_id=sqlc.arg(object_id)::bigint AND x.activity_id=ANY(sqlc.arg(activity_ids)::bigint[])
 AND x.sent_at IS NULL AND coalesce(x.shared_by,l.updates_by) IS NOT NULL;

-- name: ExternalConversationChanges :many
-- The changes of a work item to post, each with who turned updates on or shared it. That person must still be able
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

-- name: FinishExternalConversationPosts :exec
-- Delivered comments are kept, so the same one is not shared to a conversation twice.
WITH kept AS (
 UPDATE external_conversation_posts x SET sent_at=now()
 WHERE x.item_id=sqlc.arg(item_id)::uuid AND x.object_id=sqlc.arg(object_id)::bigint AND x.activity_id=ANY(sqlc.arg(activity_ids)::bigint[])
  AND x.shared_by IS NOT NULL AND sqlc.arg(delivered)::boolean
)
DELETE FROM external_conversation_posts d
WHERE d.item_id=sqlc.arg(item_id)::uuid AND d.object_id=sqlc.arg(object_id)::bigint AND d.activity_id=ANY(sqlc.arg(activity_ids)::bigint[])
 AND (d.shared_by IS NULL OR NOT sqlc.arg(delivered)::boolean);

-- name: StopExternalConversationUpdates :exec
WITH dropped AS (
 DELETE FROM external_conversation_posts x WHERE x.item_id=sqlc.arg(item_id)::uuid AND x.object_id=sqlc.arg(object_id)::bigint AND x.shared_by IS NULL
)
UPDATE item_external_conversation_links l SET updates_by=NULL WHERE l.item_id=sqlc.arg(item_id)::uuid AND l.object_id=sqlc.arg(object_id)::bigint;

-- name: DropProviderPosts :exec
-- What waits for a provider that is not connected: it could not be posted, and is not posted after it connects again.
DELETE FROM external_conversation_posts x USING external_conversation_objects o
WHERE o.id=x.object_id AND o.provider=sqlc.arg(provider)::text AND x.sent_at IS NULL;

-- name: CancelUndonePosts :exec
-- A conversation that has not been told about a change does not hear about its undo either, as core does for people.
WITH waiting AS (
 DELETE FROM external_conversation_posts x WHERE x.activity_id=ANY(sqlc.arg(undone)::bigint[]) AND x.sent_at IS NULL RETURNING x.item_id,x.object_id
)
DELETE FROM external_conversation_posts r WHERE r.activity_id=ANY(sqlc.arg(reverted)::bigint[])
 AND (r.item_id,r.object_id) IN (SELECT item_id,object_id FROM waiting);
