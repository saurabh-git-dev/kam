-- name: AddComment :one
-- The caller has checked who may comment. A comment and its row in the log share one id. An answer to a reply joins
-- the same thread, so there is only one level. The text is the comment's alone; its log row carries the people it
-- mentions, whom its triggers tell. The author's drafts that the text shows are kept.
WITH asked AS (
 SELECT w.id AS item_id,nextval(pg_get_serial_sequence('item_activities','id')) AS id,coalesce(parent.reply_to,parent.id) AS reply_to,parent.id AS answers,
  text_mentions(w.id,sqlc.arg(author)::uuid,sqlc.arg(body)::text,'','{}') AS mentions
 FROM work_items w LEFT JOIN item_comments parent ON parent.id=sqlc.narg(reply_to)::bigint AND parent.item_id=w.id AND parent.deleted_at IS NULL
 WHERE w.id=sqlc.arg(item_id)::uuid AND (sqlc.narg(reply_to)::bigint IS NULL OR parent.id IS NOT NULL)
), logged AS (
 INSERT INTO item_activities(id,item_id,actor_id,field,new_value,comment_id,on_behalf_of,created_at,mentions) OVERRIDING SYSTEM VALUE
 SELECT id,item_id,sqlc.arg(author)::uuid,'comment','',id,sqlc.narg(on_behalf_of)::uuid,coalesce(sqlc.narg(at)::timestamptz,now()),mentions
 FROM asked RETURNING id,item_id,actor_id,via,mentions,on_behalf_of,created_at AS at
), kept AS (
 UPDATE item_attachments f SET draft=false FROM asked
 WHERE f.item_id=asked.item_id AND f.draft AND f.uploaded_by=sqlc.arg(author)::uuid AND f.id=ANY(text_files(sqlc.arg(body)::text))
), linked AS (
 -- The files the text shows that the person may use are linked here: the same ids, nothing copied.
 INSERT INTO item_attachments(item_id,id,uploaded_by)
 SELECT a.item_id,t.id,sqlc.arg(author)::uuid FROM asked a CROSS JOIN unnest(text_files(sqlc.arg(body)::text)) t(id)
 WHERE file_usable(sqlc.arg(author)::uuid,t.id)
 ON CONFLICT DO NOTHING
)
INSERT INTO item_comments(id,item_id,author_id,body,reply_to,answers,via,mentions,on_behalf_of,created_at)
SELECT l.id,l.item_id,l.actor_id,sqlc.arg(body)::text,a.reply_to,a.answers,l.via,l.mentions,l.on_behalf_of,l.at FROM logged l JOIN asked a ON a.id=l.id
RETURNING id;

-- name: MayComment :one
SELECT EXISTS(SELECT 1 FROM work_items w JOIN projects p ON p.id=w.project_id
 WHERE p.key=sqlc.arg(key)::text AND w.id=sqlc.arg(item_id)::uuid AND project_can(p.id,sqlc.arg(actor)::uuid,'comments.write',false)
  AND (sqlc.narg(reply_to)::bigint IS NULL OR EXISTS(SELECT 1 FROM item_comments c WHERE c.id=sqlc.narg(reply_to)::bigint AND c.item_id=w.id AND c.deleted_at IS NULL)))::boolean;

-- name: OwnComment :one
SELECT EXISTS(SELECT 1 FROM item_comments c JOIN work_items w ON w.id=c.item_id JOIN projects p ON p.id=w.project_id
 WHERE c.id=sqlc.arg(id)::bigint AND c.deleted_at IS NULL AND c.author_id=sqlc.arg(actor)::uuid AND w.id=sqlc.arg(item_id)::uuid AND p.key=sqlc.arg(key)::text
  AND project_can(p.id,sqlc.arg(actor)::uuid,'comments.write',false))::boolean;

-- name: MayDeleteComment :one
-- People delete their own comments. Whoever manages the project can delete anyone's.
SELECT EXISTS(SELECT 1 FROM item_comments c JOIN work_items w ON w.id=c.item_id JOIN projects p ON p.id=w.project_id
 WHERE c.id=sqlc.arg(id)::bigint AND c.deleted_at IS NULL AND w.id=sqlc.arg(item_id)::uuid AND p.key=sqlc.arg(key)::text
  AND ((c.author_id=sqlc.arg(actor)::uuid AND project_can(p.id,sqlc.arg(actor)::uuid,'comments.write',false))
   OR project_can(p.id,sqlc.arg(actor)::uuid,'project.manage',false)))::boolean;

-- name: EditComment :execrows
-- The caller has checked who may edit, and saves the next version, whose row in the log tells whom the text newly
-- mentions. The author's drafts that the text shows are kept.
WITH found AS (
 SELECT c.id,text_mentions(c.item_id,c.author_id,sqlc.arg(body)::text,c.body,c.mentions) AS mentions FROM item_comments c
 WHERE c.id=sqlc.arg(id)::bigint AND c.deleted_at IS NULL
), kept AS (
 UPDATE item_attachments f SET draft=false FROM item_comments c
 WHERE c.id=sqlc.arg(id)::bigint AND f.item_id=c.item_id AND f.draft AND f.uploaded_by=c.author_id AND f.id=ANY(text_files(sqlc.arg(body)::text))
), linked AS (
 INSERT INTO item_attachments(item_id,id,uploaded_by)
 SELECT c.item_id,t.id,c.author_id FROM item_comments c CROSS JOIN unnest(text_files(sqlc.arg(body)::text)) t(id)
 WHERE c.id=sqlc.arg(id)::bigint AND c.deleted_at IS NULL AND file_usable(c.author_id,t.id)
 ON CONFLICT DO NOTHING
)
UPDATE item_comments c SET body=sqlc.arg(body)::text,mentions=coalesce((SELECT mentions FROM found),c.mentions),
 edited_at=CASE WHEN c.body=sqlc.arg(body)::text AND NOT sqlc.arg(files_changed)::boolean THEN c.edited_at ELSE now() END
WHERE c.id=sqlc.arg(id)::bigint AND c.deleted_at IS NULL;

-- name: DeleteComment :execrows
-- The caller has checked who may delete. The comment stays, marked deleted, and so do its files, its edits and its rows
-- in the log, which only gains one saying who deleted it. What still waits to tell of it is dropped; inbox entries
-- about it are hidden while it is deleted.
WITH marked AS (
 UPDATE item_comments SET deleted_at=now(),deleted_by=sqlc.arg(actor)::uuid WHERE id=sqlc.arg(id)::bigint AND deleted_at IS NULL RETURNING id,item_id
), files AS (
 UPDATE item_attachments f SET deleted_at=now() FROM marked WHERE f.comment_id=marked.id AND f.deleted_at IS NULL
), events AS (
 SELECT a.id FROM item_activities a JOIN marked ON a.comment_id=marked.id
), queued AS (
 DELETE FROM item_change_queue q USING events e WHERE q.activity_id=e.id
), waiting AS (
 DELETE FROM notification_queue q USING events e WHERE q.item_activity_id=e.id
), due AS (
 DELETE FROM notification_deliveries d USING inbox_entries x,events e WHERE d.entry_id=x.id AND x.item_activity_id=e.id
), hooks AS (
 DELETE FROM webhook_deliveries d USING events e WHERE d.activity_id=e.id AND d.sent_at IS NULL
), logged AS (
 INSERT INTO item_activities(item_id,actor_id,field,new_value,comment_id) SELECT item_id,sqlc.arg(actor)::uuid,'comment deleted','',id FROM marked
)
SELECT count(*) FROM marked;

-- name: RestoreComment :execrows
-- Its author or whoever manages the project brings a deleted comment back, with the files it lost then. The log gains
-- a row saying who restored it, telling nobody. A comment deleted before the log kept its row gets that row back, with
-- its id and time.
WITH was AS (
 SELECT c.id,c.deleted_at FROM item_comments c JOIN work_items w ON w.id=c.item_id JOIN projects p ON p.id=w.project_id
 WHERE c.id=sqlc.arg(id)::bigint AND c.deleted_at IS NOT NULL AND w.id=sqlc.arg(item_id)::uuid AND p.key=sqlc.arg(key)::text
  AND ((c.author_id=sqlc.arg(actor)::uuid AND project_can(p.id,sqlc.arg(actor)::uuid,'comments.write',false))
   OR project_can(p.id,sqlc.arg(actor)::uuid,'project.manage',false))
), restored AS (
 UPDATE item_comments c SET deleted_at=NULL,deleted_by=NULL FROM was WHERE c.id=was.id
 RETURNING c.id,c.item_id,c.author_id,c.mentions,c.on_behalf_of,c.created_at
), files AS (
 UPDATE item_attachments f SET deleted_at=NULL FROM was WHERE f.comment_id=was.id AND f.deleted_at=was.deleted_at
), lost AS (
 INSERT INTO item_activities(id,item_id,actor_id,field,new_value,comment_id,on_behalf_of,created_at,via,mentions) OVERRIDING SYSTEM VALUE
 SELECT id,item_id,author_id,'comment','',id,on_behalf_of,created_at,'restore',mentions FROM restored r
 WHERE NOT EXISTS(SELECT 1 FROM item_activities a WHERE a.id=r.id)
), logged AS (
 INSERT INTO item_activities(item_id,actor_id,field,new_value,comment_id) SELECT item_id,sqlc.arg(actor)::uuid,'comment restored','',id FROM restored
)
SELECT id FROM restored;

-- name: LoosenReplies :exec
-- The replies of a comment that goes for good stay, on their own, and answer nothing. The caller deletes it in the
-- same transaction.
UPDATE item_comments SET reply_to=NULL,answers=NULL WHERE reply_to=sqlc.arg(id)::bigint;

-- name: PurgeComment :execrows
-- Whoever manages the project deletes a deleted comment for good, with its versions.
DELETE FROM item_comments c USING work_items w JOIN projects p ON p.id=w.project_id
WHERE c.id=sqlc.arg(id)::bigint AND c.deleted_at IS NOT NULL AND w.id=c.item_id AND w.id=sqlc.arg(item_id)::uuid
 AND p.key=sqlc.arg(key)::text AND project_can(p.id,sqlc.arg(actor)::uuid,'project.manage',false);

-- name: LiveComments :many
SELECT c.id FROM item_comments c JOIN work_items w ON w.id=c.item_id JOIN projects p ON p.id=w.project_id
WHERE c.deleted_at IS NULL AND w.id=sqlc.arg(item_id)::uuid AND p.key=sqlc.arg(key)::text
 AND project_can(p.id,sqlc.arg(actor)::uuid,'project.read',false)
ORDER BY c.id;

-- name: LinkCommentFiles :execrows
-- Only files the author just uploaded to this item, so a comment cannot claim someone else's. They are drafts no more.
-- The caller refuses the save when fewer than it named are linked.
UPDATE item_attachments a SET comment_id=sqlc.arg(comment_id)::bigint,draft=false FROM item_comments c
WHERE c.id=sqlc.arg(comment_id)::bigint AND c.deleted_at IS NULL AND a.item_id=c.item_id AND a.uploaded_by=c.author_id
 AND a.id=ANY(sqlc.arg(files)::uuid[]) AND a.comment_id IS NULL AND a.deleted_at IS NULL;

-- name: DeleteCommentFiles :execrows
-- Its author takes files off their comment. They are marked deleted, so they can be restored.
UPDATE item_attachments a SET deleted_at=now() FROM item_comments c
WHERE c.id=a.comment_id AND a.comment_id=sqlc.arg(comment_id)::bigint AND a.id=ANY(sqlc.arg(files)::uuid[]) AND a.deleted_at IS NULL;

-- name: CountCommentFiles :one
SELECT count(*) FROM item_attachments WHERE comment_id=sqlc.arg(comment_id)::bigint AND deleted_at IS NULL;

-- name: CommentThread :one
-- The thread that a comment of this item is in, by the ID of its first comment. Deleted comments count too.
SELECT coalesce(c.reply_to,c.id)::bigint FROM item_comments c JOIN work_items w ON w.id=c.item_id JOIN projects p ON p.id=w.project_id
WHERE c.id=sqlc.arg(id)::bigint AND w.id=sqlc.arg(item_id)::uuid AND p.key=sqlc.arg(key)::text AND project_can(p.id,sqlc.arg(actor)::uuid,'project.read',false);

-- name: ThreadComments :many
-- The comments of the threads `roots`, deleted ones too, oldest first, with what the caller may do to each. A deleted
-- comment's text stays out of the answer.
SELECT c.id,c.reply_to,c.answers,c.author_id AS author_id,au.name AS author,(c.author_id=pilot())::boolean AS from_pilot,c.body,
 c.via,c.on_behalf_of AS on_behalf_of_id,coalesce(ob.name,'')::text AS on_behalf_of,c.created_at,c.edited_at,
 c.deleted_at,c.deleted_by AS deleted_by_id,coalesce(db.name,'')::text AS deleted_by,
 greatest((SELECT count(*) FROM item_text_versions v WHERE v.comment_id=c.id),1)::int AS versions,
 (c.author_id=sqlc.arg(actor)::uuid AND project_can(p.id,sqlc.arg(actor)::uuid,'comments.write',false))::boolean AS own,
 project_can(p.id,sqlc.arg(actor)::uuid,'project.manage',false)::boolean AS manage
FROM item_comments c JOIN work_items w ON w.id=c.item_id JOIN projects p ON p.id=w.project_id JOIN people au ON au.id=c.author_id
LEFT JOIN people ob ON ob.id=c.on_behalf_of LEFT JOIN people db ON db.id=c.deleted_by
WHERE w.id=sqlc.arg(item_id)::uuid AND p.key=sqlc.arg(key)::text AND coalesce(c.reply_to,c.id)=ANY(sqlc.arg(roots)::bigint[])
 AND project_can(p.id,sqlc.arg(actor)::uuid,'project.read',false)
ORDER BY c.id;

-- name: MayDeleteOwnComment :one
SELECT EXISTS(SELECT 1 FROM item_comments c JOIN work_items w ON w.id=c.item_id JOIN projects p ON p.id=w.project_id
 WHERE c.id=sqlc.arg(id)::bigint AND c.item_id=sqlc.arg(item_id)::uuid AND c.author_id=sqlc.arg(actor)::uuid AND c.deleted_at IS NULL
  AND p.key=sqlc.arg(project_key)::text AND project_can(p.id,sqlc.arg(actor)::uuid,'items.write',false))::boolean;
