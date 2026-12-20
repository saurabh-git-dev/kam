-- name: SaveTextVersion :exec
-- The description, or a comment, as saved now becomes its next version, with the files it shows: those in its text,
-- and a comment's own files. A description saved unchanged adds none. The caller has saved it.
WITH saved AS (
 SELECT w.id AS item_id,c.id AS comment_id,coalesce(c.body,w.description) AS body FROM work_items w
 LEFT JOIN item_comments c ON c.id=sqlc.narg(comment_id)::bigint AND c.item_id=w.id
 WHERE w.id=sqlc.arg(item_id)::uuid AND (sqlc.narg(comment_id)::bigint IS NULL OR c.id IS NOT NULL) FOR UPDATE OF w
), latest AS (
 SELECT v.version,v.body FROM item_text_versions v JOIN saved s ON v.item_id=s.item_id
 WHERE v.comment_id IS NOT DISTINCT FROM s.comment_id ORDER BY v.version DESC LIMIT 1
), added AS (
 INSERT INTO item_text_versions(item_id,comment_id,version,body,edited_by)
 SELECT s.item_id,s.comment_id,coalesce((SELECT version FROM latest),0)+1,s.body,sqlc.arg(edited_by)::uuid FROM saved s
 WHERE NOT (s.comment_id IS NULL AND s.body IS NOT DISTINCT FROM coalesce((SELECT body FROM latest),''))
 RETURNING id
), shown AS (
 SELECT v.id AS version_id,a.id AS file_id,(CASE WHEN a.id=ANY(text_files(s.body)) THEN 'inline' ELSE 'attached' END)::text AS placement
 FROM added v CROSS JOIN saved s
 JOIN item_attachments a ON a.item_id=s.item_id AND NOT a.draft
  AND (a.id=ANY(text_files(s.body)) OR (a.comment_id=s.comment_id AND a.deleted_at IS NULL))
)
INSERT INTO item_text_version_files(version_id,file_id,placement) SELECT version_id,file_id,placement FROM shown
ON CONFLICT (version_id,file_id) DO UPDATE SET placement=excluded.placement;

-- name: AddVersionFiles :exec
-- Files put under a comment just after it was saved join its latest version.
INSERT INTO item_text_version_files(version_id,file_id,placement)
SELECT v.id,a.id,'attached' FROM item_attachments a
CROSS JOIN LATERAL (SELECT x.id FROM item_text_versions x WHERE x.comment_id=a.comment_id ORDER BY x.version DESC LIMIT 1) v
WHERE a.comment_id=sqlc.arg(comment_id)::bigint AND a.deleted_at IS NULL AND NOT a.draft
ON CONFLICT (version_id,file_id) DO NOTHING;

-- name: TextVersions :many
-- The versions of the description, or of a comment, deleted or not, newest first.
SELECT v.version,v.body,v.edited_at,v.edited_by,coalesce(u.name,'Unknown person')::text AS editor
FROM item_text_versions v JOIN work_items w ON w.id=v.item_id JOIN projects p ON p.id=w.project_id
LEFT JOIN people u ON u.id=v.edited_by
WHERE w.id=sqlc.arg(item_id)::uuid AND p.key=sqlc.arg(key)::text AND v.comment_id IS NOT DISTINCT FROM sqlc.narg(comment_id)::bigint
 AND project_can(p.id,sqlc.arg(actor)::uuid,'project.read')
ORDER BY v.version DESC LIMIT 200;

-- name: CommentEdits :many
-- Each later version of a comment is an edit, which the Activity tab shows. The first is the comment itself. Those of
-- a page of the log are from `since` on, and before the row `before` when it is given.
SELECT v.id,v.comment_id::bigint AS comment_id,v.edited_at,v.edited_by,u.name,(v.edited_by=sqlc.arg(actor)::uuid)::boolean AS mine
FROM item_text_versions v JOIN work_items w ON w.id=v.item_id JOIN projects p ON p.id=w.project_id JOIN people u ON u.id=v.edited_by
WHERE v.item_id=sqlc.arg(item_id)::uuid AND p.key=sqlc.arg(key)::text AND v.comment_id IS NOT NULL AND v.version>1
 AND (sqlc.narg(since)::timestamptz IS NULL OR v.edited_at>=sqlc.narg(since)::timestamptz)
 AND (sqlc.arg(before)::bigint=0 OR v.edited_at<(SELECT b.at FROM item_activity b WHERE b.id=sqlc.arg(before)::bigint AND b.item_id=w.id))
 AND project_can(p.id,sqlc.arg(actor)::uuid,'project.read');

-- name: RevisedTexts :many
-- The texts of an item that have more than one version, which their menus offer to show: 0 for the description,
-- else the comment.
SELECT coalesce(v.comment_id,0)::bigint AS comment_id FROM item_text_versions v JOIN work_items w ON w.id=v.item_id JOIN projects p ON p.id=w.project_id
WHERE v.item_id=sqlc.arg(item_id)::uuid AND p.key=sqlc.arg(key)::text AND project_can(p.id,sqlc.arg(actor)::uuid,'project.read')
GROUP BY v.comment_id HAVING count(*)>1;
