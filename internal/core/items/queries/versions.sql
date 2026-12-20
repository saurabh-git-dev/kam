-- name: SaveTextVersion :exec
-- The description, or a comment, as saved now becomes its next version, with the files it shows: those in its text,
-- and a comment's own files. Saves of a description by the same person within 15 minutes are one version, as they are
-- one entry in the history, and a description saved unchanged adds none. The caller has saved it.
WITH saved AS (
 SELECT w.id AS item_id,c.id AS comment_id,coalesce(c.body,w.description) AS body FROM work_items w
 LEFT JOIN item_comments c ON c.id=sqlc.narg(comment_id)::bigint AND c.item_id=w.id
 WHERE w.id=sqlc.arg(item_id)::uuid AND (sqlc.narg(comment_id)::bigint IS NULL OR c.id IS NOT NULL) FOR UPDATE OF w
), latest AS (
 SELECT v.id,v.version,v.body,v.edited_by,v.edited_at FROM item_text_versions v JOIN saved s ON v.item_id=s.item_id
 WHERE v.comment_id IS NOT DISTINCT FROM s.comment_id ORDER BY v.version DESC LIMIT 1
), merged AS (
 UPDATE item_text_versions v SET body=s.body,edited_at=now() FROM latest l,saved s
 WHERE v.id=l.id AND s.comment_id IS NULL AND l.edited_by=sqlc.arg(edited_by)::uuid AND l.edited_at>now()-interval '15 minutes'
 RETURNING v.id
), added AS (
 INSERT INTO item_text_versions(item_id,comment_id,version,body,edited_by)
 SELECT s.item_id,s.comment_id,coalesce((SELECT version FROM latest),0)+1,s.body,sqlc.arg(edited_by)::uuid FROM saved s
 WHERE NOT EXISTS(SELECT 1 FROM merged)
  AND NOT (s.comment_id IS NULL AND s.body IS NOT DISTINCT FROM coalesce((SELECT body FROM latest),''))
 RETURNING id
), shown AS (
 SELECT v.id AS version_id,a.id AS file_id,(CASE WHEN a.id=ANY(text_files(s.body)) THEN 'inline' ELSE 'attached' END)::text AS placement
 FROM (SELECT id FROM merged UNION ALL SELECT id FROM added) v CROSS JOIN saved s
 JOIN item_attachments a ON a.item_id=s.item_id AND NOT a.draft
  AND (a.id=ANY(text_files(s.body)) OR (a.comment_id=s.comment_id AND a.deleted_at IS NULL))
), stale AS (
 DELETE FROM item_text_version_files f USING merged m
 WHERE f.version_id=m.id AND NOT EXISTS(SELECT 1 FROM shown x WHERE x.file_id=f.file_id)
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
