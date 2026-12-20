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
 INSERT INTO item_activities(id,item_id,actor,field,new_value,comment_id,on_behalf_of,at,mentions) OVERRIDING SYSTEM VALUE
 SELECT id,item_id,sqlc.arg(author)::uuid,'comment','',id,sqlc.narg(on_behalf_of)::uuid,coalesce(sqlc.narg(at)::timestamptz,now()),mentions
 FROM asked RETURNING id,item_id,actor,via,mentions,on_behalf_of,at
), kept AS (
 UPDATE item_attachments f SET draft=false FROM asked
 WHERE f.item_id=asked.item_id AND f.draft AND f.uploaded_by=sqlc.arg(author)::uuid AND f.id=ANY(text_files(sqlc.arg(body)::text))
), taken AS (
 -- The person's unbound drafts that the text shows become the item's files, with their ids.
 DELETE FROM file_drafts d USING asked a WHERE d.uploaded_by=sqlc.arg(author)::uuid AND d.id=ANY(text_files(sqlc.arg(body)::text)) RETURNING d.*
), attached AS (
 INSERT INTO item_attachments(id,item_id,file_name,size_bytes,uploaded_by,created_at,media_type,sha256,modified_ms)
 SELECT t.id,a.item_id,t.file_name,t.size_bytes,t.uploaded_by,t.created_at,t.media_type,t.sha256,t.modified_ms FROM taken t CROSS JOIN asked a
)
INSERT INTO item_comments(id,item_id,author,body,reply_to,answers,via,mentions,on_behalf_of,created_at)
SELECT l.id,l.item_id,l.actor,sqlc.arg(body)::text,a.reply_to,a.answers,l.via,l.mentions,l.on_behalf_of,l.at FROM logged l JOIN asked a ON a.id=l.id
RETURNING id;

-- name: MayComment :one
-- Whether a person may comment on the item, or reply to a comment of it.
SELECT EXISTS(SELECT 1 FROM work_items w JOIN projects p ON p.id=w.project_id
 WHERE p.key=sqlc.arg(key)::text AND w.id=sqlc.arg(item_id)::uuid AND project_can(p.id,sqlc.arg(actor)::uuid,'comments.write')
  AND (sqlc.narg(reply_to)::bigint IS NULL OR EXISTS(SELECT 1 FROM item_comments c WHERE c.id=sqlc.narg(reply_to)::bigint AND c.item_id=w.id AND c.deleted_at IS NULL)))::boolean;

-- name: OwnComment :one
-- A comment the person wrote, on an item where they may still comment.
SELECT EXISTS(SELECT 1 FROM item_comments c JOIN work_items w ON w.id=c.item_id JOIN projects p ON p.id=w.project_id
 WHERE c.id=sqlc.arg(id)::bigint AND c.deleted_at IS NULL AND c.author=sqlc.arg(actor)::uuid AND w.id=sqlc.arg(item_id)::uuid AND p.key=sqlc.arg(key)::text
  AND project_can(p.id,sqlc.arg(actor)::uuid,'comments.write'))::boolean;

-- name: MayDeleteComment :one
-- People delete their own comments. Whoever manages the project can delete anyone's.
SELECT EXISTS(SELECT 1 FROM item_comments c JOIN work_items w ON w.id=c.item_id JOIN projects p ON p.id=w.project_id
 WHERE c.id=sqlc.arg(id)::bigint AND c.deleted_at IS NULL AND w.id=sqlc.arg(item_id)::uuid AND p.key=sqlc.arg(key)::text
  AND ((c.author=sqlc.arg(actor)::uuid AND project_can(p.id,sqlc.arg(actor)::uuid,'comments.write'))
   OR project_can(p.id,sqlc.arg(actor)::uuid,'project.manage')))::boolean;

-- name: EditComment :execrows
-- The caller has checked who may edit. The people the text newly mentions go on its log row, whose trigger tells them.
-- The author's drafts that the text shows are kept.
WITH found AS (
 SELECT c.id,text_mentions(c.item_id,c.author,sqlc.arg(body)::text,c.body,c.mentions) AS mentions FROM item_comments c
 WHERE c.id=sqlc.arg(id)::bigint AND c.deleted_at IS NULL
), logged AS (
 UPDATE item_activities a SET mentions=f.mentions FROM found f WHERE a.comment_id=f.id AND a.field='comment' AND a.mentions IS DISTINCT FROM f.mentions
), kept AS (
 UPDATE item_attachments f SET draft=false FROM item_comments c
 WHERE c.id=sqlc.arg(id)::bigint AND f.item_id=c.item_id AND f.draft AND f.uploaded_by=c.author AND f.id=ANY(text_files(sqlc.arg(body)::text))
), taken AS (
 -- The person's unbound drafts that the text shows become the item's files, with their ids.
 DELETE FROM file_drafts d USING item_comments c WHERE d.uploaded_by=c.author AND d.id=ANY(text_files(sqlc.arg(body)::text)) AND c.id=sqlc.arg(id)::bigint AND c.deleted_at IS NULL RETURNING d.*
), attached AS (
 INSERT INTO item_attachments(id,item_id,file_name,size_bytes,uploaded_by,created_at,media_type,sha256,modified_ms)
 SELECT t.id,c.item_id,t.file_name,t.size_bytes,t.uploaded_by,t.created_at,t.media_type,t.sha256,t.modified_ms FROM taken t JOIN item_comments c ON c.id=sqlc.arg(id)::bigint
)
UPDATE item_comments c SET body=sqlc.arg(body)::text,mentions=coalesce((SELECT mentions FROM found),c.mentions),
 edited_at=CASE WHEN c.body=sqlc.arg(body)::text AND NOT sqlc.arg(files_changed)::boolean THEN c.edited_at ELSE now() END
WHERE c.id=sqlc.arg(id)::bigint AND c.deleted_at IS NULL;

-- name: DeleteComment :execrows
-- The caller has checked who may delete. The comment stays, marked deleted, and so do its files and its edits; its log
-- row goes, and what waits on it. A row in the history says who deleted it.
WITH marked AS (
 UPDATE item_comments SET deleted_at=now(),deleted_by=sqlc.arg(actor)::uuid WHERE id=sqlc.arg(id)::bigint AND deleted_at IS NULL RETURNING id,item_id
), files AS (
 UPDATE item_attachments f SET deleted_at=now(),deleted_by=sqlc.arg(actor)::uuid FROM marked WHERE f.comment_id=marked.id AND f.deleted_at IS NULL
), gone AS (
 DELETE FROM item_activities a USING marked WHERE a.comment_id=marked.id AND a.field='comment'
), logged AS (
 INSERT INTO item_activities(item_id,actor,field,new_value,comment_id) SELECT item_id,sqlc.arg(actor)::uuid,'comment deleted','',id FROM marked
)
SELECT count(*) FROM marked;

-- name: RestoreComment :execrows
-- Its author or whoever manages the project brings a deleted comment back, with the files it lost then. Its log row
-- comes back with its id and time, telling nobody again.
WITH was AS (
 SELECT c.id,c.deleted_at FROM item_comments c JOIN work_items w ON w.id=c.item_id JOIN projects p ON p.id=w.project_id
 WHERE c.id=sqlc.arg(id)::bigint AND c.deleted_at IS NOT NULL AND w.id=sqlc.arg(item_id)::uuid AND p.key=sqlc.arg(key)::text
  AND ((c.author=sqlc.arg(actor)::uuid AND project_can(p.id,sqlc.arg(actor)::uuid,'comments.write'))
   OR project_can(p.id,sqlc.arg(actor)::uuid,'project.manage'))
), restored AS (
 UPDATE item_comments c SET deleted_at=NULL,deleted_by=NULL FROM was WHERE c.id=was.id
 RETURNING c.id,c.item_id,c.author,c.mentions,c.on_behalf_of,c.created_at
), files AS (
 UPDATE item_attachments f SET deleted_at=NULL,deleted_by=NULL FROM was WHERE f.comment_id=was.id AND f.deleted_at=was.deleted_at
), gone AS (
 DELETE FROM item_activities a USING restored r WHERE a.comment_id=r.id AND a.field='comment deleted'
), logged AS (
 INSERT INTO item_activities(id,item_id,actor,field,new_value,comment_id,on_behalf_of,at,via,mentions) OVERRIDING SYSTEM VALUE
 SELECT id,item_id,author,'comment','',id,on_behalf_of,created_at,'restore',mentions FROM restored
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
 AND p.key=sqlc.arg(key)::text AND project_can(p.id,sqlc.arg(actor)::uuid,'project.manage');

-- name: LiveComments :many
-- The comments of an item that are there, which the Activities tab can open.
SELECT c.id FROM item_comments c JOIN work_items w ON w.id=c.item_id JOIN projects p ON p.id=w.project_id
WHERE c.deleted_at IS NULL AND w.id=sqlc.arg(item_id)::uuid AND p.key=sqlc.arg(key)::text
 AND project_can(p.id,sqlc.arg(actor)::uuid,'project.read')
ORDER BY c.id;

-- name: LinkCommentFiles :execrows
-- Only files the author just uploaded to this item, so a comment cannot claim someone else's. They are drafts no more.
-- The caller refuses the save when fewer than it named are linked.
UPDATE item_attachments a SET comment_id=sqlc.arg(comment_id)::bigint,draft=false FROM item_comments c
WHERE c.id=sqlc.arg(comment_id)::bigint AND c.deleted_at IS NULL AND a.item_id=c.item_id AND a.uploaded_by=c.author
 AND a.id=ANY(sqlc.arg(files)::uuid[]) AND a.comment_id IS NULL AND a.deleted_at IS NULL;

-- name: DeleteCommentFiles :execrows
-- Its author takes files off their comment. They are marked deleted, so they can be restored.
UPDATE item_attachments a SET deleted_at=now(),deleted_by=c.author FROM item_comments c
WHERE c.id=a.comment_id AND a.comment_id=sqlc.arg(comment_id)::bigint AND a.id=ANY(sqlc.arg(files)::uuid[]) AND a.deleted_at IS NULL;

-- name: CountCommentFiles :one
SELECT count(*) FROM item_attachments WHERE comment_id=sqlc.arg(comment_id)::bigint AND deleted_at IS NULL;

-- name: ThreadComments :many
-- The comments of the threads `roots`, deleted ones too, oldest first, with what the caller may do to each. A deleted
-- comment's text stays out of the answer.
SELECT c.id,c.reply_to,c.answers,c.author AS author_id,au.name AS author,(c.author=pilot())::boolean AS from_pilot,c.body,
 c.via,c.on_behalf_of AS on_behalf_of_id,coalesce(ob.name,'')::text AS on_behalf_of,c.created_at,c.edited_at,
 c.deleted_at,c.deleted_by AS deleted_by_id,coalesce(db.name,'')::text AS deleted_by,
 greatest((SELECT count(*) FROM item_text_versions v WHERE v.comment_id=c.id),1)::int AS versions,
 (c.author=sqlc.arg(actor)::uuid AND project_can(p.id,sqlc.arg(actor)::uuid,'comments.write'))::boolean AS own,
 project_can(p.id,sqlc.arg(actor)::uuid,'project.manage')::boolean AS manage
FROM item_comments c JOIN work_items w ON w.id=c.item_id JOIN projects p ON p.id=w.project_id JOIN people au ON au.id=c.author
LEFT JOIN people ob ON ob.id=c.on_behalf_of LEFT JOIN people db ON db.id=c.deleted_by
WHERE w.id=sqlc.arg(item_id)::uuid AND p.key=sqlc.arg(key)::text AND coalesce(c.reply_to,c.id)=ANY(sqlc.arg(roots)::bigint[])
 AND project_can(p.id,sqlc.arg(actor)::uuid,'project.read')
ORDER BY c.id;
