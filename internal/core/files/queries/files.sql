-- name: DiscardDrafts :execrows
-- A file pasted into text and not saved with it within a day goes. The drafts of an item from before ATL-296 wait a
-- week, and wiki pages longer still.
WITH unbound AS (
 DELETE FROM file_drafts WHERE created_at<now()-interval '24 hours' RETURNING id
), items AS (
 DELETE FROM item_attachments WHERE draft AND created_at<now()-interval '7 days' RETURNING id
), pages AS (
 DELETE FROM wiki_files WHERE page_id IS NULL AND created_at<now()-interval '30 days' RETURNING id
)
INSERT INTO discarded_files(id) SELECT id FROM unbound UNION ALL SELECT id FROM items UNION ALL SELECT id FROM pages ON CONFLICT DO NOTHING;

-- name: AddFileDraft :exec
INSERT INTO file_drafts(id,uploaded_by,file_name,size_bytes,media_type,sha256,modified_ms)
VALUES(sqlc.arg(id)::uuid,sqlc.arg(actor)::uuid,sqlc.arg(file_name)::text,sqlc.arg(size_bytes)::bigint,sqlc.arg(media_type)::text,sqlc.arg(digest)::text,nullif(sqlc.arg(modified)::bigint,0));

-- name: TextFileUses :many
-- What saving the text would do with each file it shows, for this person, in an item or a wiki page (a new page has
-- neither, and takes the person's wiki drafts as a page does): attach their
-- own unbound draft, keep a file already there, copy one they can open elsewhere, or nothing, as it is unavailable.
-- A file to copy comes with what its copy needs.
SELECT t.id::uuid AS id,CASE
  WHEN EXISTS(SELECT 1 FROM file_drafts d WHERE d.id=t.id AND d.uploaded_by=sqlc.arg(actor)::uuid) THEN 'attach'
  WHEN EXISTS(SELECT 1 FROM item_attachments a WHERE a.id=t.id AND a.item_id=sqlc.narg(item)::uuid AND (NOT a.draft OR a.uploaded_by=sqlc.arg(actor)::uuid))
   OR EXISTS(SELECT 1 FROM wiki_files f WHERE f.id=t.id AND (f.page_id=sqlc.narg(page)::uuid OR sqlc.narg(item)::uuid IS NULL AND f.page_id IS NULL AND f.uploaded_by=sqlc.arg(actor)::uuid)) THEN 'keep'
  WHEN src.id IS NOT NULL THEN 'copy'
  ELSE 'unavailable' END::text AS use,
 coalesce(src.file_name,'')::text AS file_name,coalesce(src.size_bytes,0)::bigint AS size_bytes,coalesce(src.media_type,'')::text AS media_type,
 coalesce(src.sha256,'')::text AS sha256,coalesce(src.modified_ms,0)::bigint AS modified_ms
FROM unnest(text_files(sqlc.arg(body)::text)) t(id)
LEFT JOIN LATERAL (
 SELECT a.id,a.file_name,a.size_bytes,a.media_type,a.sha256,a.modified_ms
 FROM item_attachments a JOIN work_items w ON w.id=a.item_id JOIN projects p ON p.id=w.project_id
 WHERE a.id=t.id AND a.deleted_at IS NULL AND (NOT a.draft OR a.uploaded_by=sqlc.arg(actor)::uuid) AND project_can(p.id,sqlc.arg(actor)::uuid,'project.read')
 UNION ALL
 SELECT x.id,x.file_name,x.size_bytes,x.media_type,x.sha256,x.modified_ms
 FROM wiki_files x JOIN members m ON m.person_id=sqlc.arg(actor)::uuid
 WHERE x.id=t.id AND (x.page_id IS NULL AND x.uploaded_by=m.person_id OR can(m.person_id,'wiki.read') AND EXISTS(SELECT 1 FROM wiki_pages w WHERE w.id=x.page_id AND w.deleted_at IS NULL AND (w.private_to IS NULL OR w.private_to=m.person_id)))
 LIMIT 1
) src ON true
ORDER BY t.id;

-- name: LeaseDiscardedFile :one
UPDATE discarded_files d SET due_at=now()+interval '10 minutes'
WHERE d.id=(SELECT x.id FROM discarded_files x WHERE x.due_at<=now() ORDER BY x.due_at LIMIT 1 FOR UPDATE SKIP LOCKED) RETURNING d.id;

-- name: FinishDiscardedFile :exec
DELETE FROM discarded_files WHERE id=sqlc.arg(id)::uuid;

-- name: NoteMissingFile :exec
INSERT INTO missing_files(id) VALUES(sqlc.arg(id)::uuid) ON CONFLICT DO NOTHING;

-- name: FileIsBack :exec
DELETE FROM missing_files WHERE id=sqlc.arg(id)::uuid;
