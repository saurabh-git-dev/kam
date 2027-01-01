-- name: DiscardDrafts :one
-- Links that wait for a save end: an item's drafts after a week, the wiki's after a month.
WITH items AS (
 DELETE FROM item_attachments WHERE draft AND created_at<now()-interval '7 days' RETURNING id
), pages AS (
 DELETE FROM wiki_files WHERE page_id IS NULL AND created_at<now()-interval '30 days' RETURNING id
)
SELECT ((SELECT count(*) FROM items)+(SELECT count(*) FROM pages))::bigint;

-- name: DiscardUnlinked :execrows
-- A file nothing links to or keeps, a day old, goes with its bytes: a draft no save took, or one whose last place let
-- it go.
-- A file a save is linking right now is locked by it, so it is skipped, not waited for, and seen again next time.
-- The files of messages of a discussion are linked by the message alone, which nobody can use elsewhere.
WITH due AS (
 SELECT f.id FROM files f WHERE f.created_at<now()-interval '24 hours' AND NOT file_linked(f.id)
  AND NOT EXISTS(SELECT 1 FROM discussion_message_files d WHERE d.file_id=f.id) FOR UPDATE SKIP LOCKED
), gone AS (
 DELETE FROM files f USING due WHERE f.id=due.id RETURNING f.id
)
INSERT INTO discarded_files(id) SELECT id FROM gone ON CONFLICT DO NOTHING;

-- name: AddFileDraft :exec
INSERT INTO files(id,uploaded_by,file_name,size_bytes,media_type,sha256,modified_ms)
VALUES(sqlc.arg(id)::uuid,sqlc.arg(actor)::uuid,sqlc.arg(file_name)::text,sqlc.arg(size_bytes)::bigint,sqlc.arg(media_type)::text,sqlc.arg(digest)::text,nullif(sqlc.arg(modified)::bigint,0));

-- name: TextFileUses :many
-- What saving the text would do with each file it shows, for this person, in an item or a wiki page (a new page has
-- neither): keep a file linked there already, link one they may use (their own draft, or a file of a place they can
-- open), or nothing, as it is unavailable.
SELECT t.id::uuid AS id,CASE
  WHEN EXISTS(SELECT 1 FROM item_attachments a WHERE a.id=t.id AND a.item_id=sqlc.narg(item)::uuid AND (NOT a.draft OR a.uploaded_by=sqlc.arg(actor)::uuid))
   OR EXISTS(SELECT 1 FROM wiki_files f WHERE f.id=t.id AND f.page_id=sqlc.narg(page)::uuid) THEN 'keep'
  WHEN file_usable(sqlc.arg(actor)::uuid,t.id) THEN 'attach'
  ELSE 'unavailable' END::text AS use
FROM unnest(text_files(sqlc.arg(body)::text)) t(id)
ORDER BY t.id;

-- name: LeaseDiscardedFile :one
UPDATE discarded_files d SET due_at=now()+interval '10 minutes'
WHERE d.id=(SELECT x.id FROM discarded_files x WHERE x.due_at<=now() ORDER BY x.due_at LIMIT 1 FOR UPDATE SKIP LOCKED) RETURNING d.id;

-- name: FinishDiscardedFile :exec
-- The bytes are gone, so they are no longer missing either.
WITH missing AS (DELETE FROM missing_files WHERE id=sqlc.arg(id)::uuid)
DELETE FROM discarded_files WHERE id=sqlc.arg(id)::uuid;

-- name: AddMissingFile :exec
INSERT INTO missing_files(id) VALUES(sqlc.arg(id)::uuid) ON CONFLICT DO NOTHING;

-- name: FileIsBack :exec
DELETE FROM missing_files WHERE id=sqlc.arg(id)::uuid;

-- name: FileIDTaken :one
-- Also while the bytes of a deleted file still wait to go.
SELECT (EXISTS(SELECT 1 FROM files WHERE id=sqlc.arg(id)::uuid) OR EXISTS(SELECT 1 FROM discarded_files WHERE id=sqlc.arg(id)::uuid))::boolean;
