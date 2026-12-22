-- name: CommentReactions :many
SELECT r.comment_id,r.emoji,r.person_id,u.name,(r.person_id=sqlc.arg(actor)::uuid)::boolean AS mine
FROM comment_reactions r JOIN item_comments a ON a.id=r.comment_id AND a.deleted_at IS NULL JOIN work_items w ON w.id=a.item_id
JOIN projects p ON p.id=w.project_id JOIN people u ON u.id=r.person_id
WHERE p.key=sqlc.arg(key)::text AND w.id=sqlc.arg(item_id)::uuid AND project_can(p.id,sqlc.arg(actor)::uuid,'project.read')
 AND (sqlc.narg(comment_id)::bigint IS NULL OR r.comment_id=sqlc.narg(comment_id)::bigint)
ORDER BY r.comment_id,r.at,r.emoji,u.name LIMIT 2000;

-- name: ReactionTarget :one
-- A comment that the caller may react to: whoever may read its item. Key and item, when given, must be its own.
SELECT a.id,a.author,w.id AS item_id,p.key FROM item_comments a JOIN work_items w ON w.id=a.item_id
JOIN projects p ON p.id=w.project_id
WHERE a.id=sqlc.arg(comment_id)::bigint AND a.deleted_at IS NULL
 AND (sqlc.narg(key)::text IS NULL OR p.key=sqlc.narg(key)::text)
 AND (sqlc.narg(item_id)::uuid IS NULL OR w.id=sqlc.narg(item_id)::uuid)
 AND project_can(p.id,sqlc.arg(actor)::uuid,'project.read')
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

-- name: ForgetReactionNote :exec
-- The note of an earlier reaction to the comment, which the next one replaces, so that the channels tell of it again.
DELETE FROM inbox_entries e USING item_activities a
WHERE a.id=sqlc.arg(comment_id)::bigint AND e.recipient=a.actor AND e.activity_id=a.id AND e.reaction IS NOT NULL
 AND a.actor<>sqlc.arg(actor)::uuid;

-- name: NoteReaction :execrows
-- Tells the author in the inbox, unless they reacted themselves, turned it off, or may no longer read the item.
INSERT INTO inbox_entries(recipient,activity_id,reaction,reacted_by,reacted_at)
SELECT a.actor,a.id,sqlc.arg(emoji)::text,sqlc.arg(actor)::uuid,now()
FROM item_activities a JOIN work_items w ON w.id=a.item_id
JOIN people u ON u.id=a.actor AND u.active AND u.kind='person' AND NOT u.machine
WHERE a.id=sqlc.arg(comment_id)::bigint AND a.actor<>sqlc.arg(actor)::uuid
 AND inbox_wants(w.id,a.actor,'reaction') AND project_can(w.project_id,a.actor,'project.read')
ON CONFLICT(recipient,activity_id) DO UPDATE SET reaction=excluded.reaction,reacted_by=excluded.reacted_by,
 reacted_at=excluded.reacted_at,read_at=NULL,shown_at=now();

-- name: UnnoteReaction :execrows
-- A note not read yet goes when the reaction it tells of is taken back.
DELETE FROM inbox_entries
WHERE activity_id=sqlc.arg(comment_id)::bigint AND reacted_by=sqlc.arg(actor)::uuid AND reaction=sqlc.arg(emoji)::text AND read_at IS NULL;
