-- name: CommentReactions :many
SELECT r.comment_id,r.emoji,r.person_id,u.name,(r.person_id=sqlc.arg(actor)::uuid)::boolean AS mine
FROM comment_reactions r JOIN item_comments a ON a.id=r.comment_id AND a.deleted_at IS NULL JOIN work_items w ON w.id=a.item_id
JOIN projects p ON p.id=w.project_id JOIN people u ON u.id=r.person_id
WHERE p.key=sqlc.arg(key)::text AND w.id=sqlc.arg(item_id)::uuid AND project_can(p.id,sqlc.arg(actor)::uuid,'project.read',false)
 AND (sqlc.narg(comment_id)::bigint IS NULL OR r.comment_id=sqlc.narg(comment_id)::bigint)
ORDER BY r.comment_id,r.created_at,r.emoji,u.name LIMIT 2000;

-- name: ReactionTarget :one
-- A comment that the caller may react to: whoever may read its item. Key and item, when given, must be its own.
SELECT a.id,a.author_id,w.id AS item_id,p.key FROM item_comments a JOIN work_items w ON w.id=a.item_id
JOIN projects p ON p.id=w.project_id
WHERE a.id=sqlc.arg(comment_id)::bigint AND a.deleted_at IS NULL
 AND (sqlc.narg(key)::text IS NULL OR p.key=sqlc.narg(key)::text)
 AND (sqlc.narg(item_id)::uuid IS NULL OR w.id=sqlc.narg(item_id)::uuid)
 AND project_can(p.id,sqlc.arg(actor)::uuid,'project.read',false)
FOR SHARE OF a;

-- name: AddReaction :execrows
INSERT INTO comment_reactions(comment_id,person_id,emoji,via)
VALUES(sqlc.arg(comment_id)::bigint,sqlc.arg(actor)::uuid,sqlc.arg(emoji)::text,sqlc.arg(via)::text)
ON CONFLICT DO NOTHING;

-- name: RemoveReaction :execrows
DELETE FROM comment_reactions
WHERE comment_id=sqlc.arg(comment_id)::bigint AND person_id=sqlc.arg(actor)::uuid AND emoji=sqlc.arg(emoji)::text;

-- name: ReactionsMadeHere :one
-- How many of the reactions with this emoji were made in kam, and not in a chat service.
SELECT count(*)::int FROM comment_reactions WHERE comment_id=sqlc.arg(comment_id)::bigint AND emoji=sqlc.arg(emoji)::text AND via='';

-- name: LogReaction :one
-- The reaction in the item's log: the emoji as the new value, or as the old one when it was taken back.
INSERT INTO item_activities(item_id,actor_id,field,old_value,new_value,comment_id)
SELECT a.item_id,sqlc.arg(actor)::uuid,'reaction',CASE WHEN sqlc.arg(added)::boolean THEN '' ELSE sqlc.arg(emoji)::text END,
 CASE WHEN sqlc.arg(added)::boolean THEN sqlc.arg(emoji)::text ELSE '' END,a.id
FROM item_comments a WHERE a.id=sqlc.arg(comment_id)::bigint
RETURNING id;

-- name: ReactionAuthor :many
-- The author to tell of a reaction, unless they reacted themselves, are not a person, or may no longer read the item.
SELECT a.author_id FROM item_comments a JOIN work_items w ON w.id=a.item_id
JOIN people u ON u.id=a.author_id AND u.active AND u.kind='person' AND NOT u.machine
WHERE a.id=sqlc.arg(comment_id)::bigint AND a.author_id<>sqlc.arg(actor)::uuid AND project_can(w.project_id,a.author_id,'project.read',false);

-- name: ReactionTakenBack :one
-- The activity of the reaction that a person takes back: their latest with this emoji on the comment.
SELECT coalesce((SELECT a.id FROM item_activities a WHERE a.comment_id=sqlc.arg(comment_id)::bigint AND a.field='reaction'
 AND a.actor_id=sqlc.arg(actor)::uuid AND a.new_value=sqlc.arg(emoji)::text AND a.id<sqlc.arg(before)::bigint
 ORDER BY a.id DESC LIMIT 1),0)::bigint AS id;
