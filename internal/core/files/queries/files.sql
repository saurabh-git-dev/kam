-- name: DiscardDrafts :execrows
-- Wiki pages wait longer, because an unpublished draft stays in the writer's browser.
WITH items AS (
 UPDATE item_attachments SET removed=true,draft=false WHERE draft AND created_at<now()-interval '1 day' RETURNING id
), pages AS (
 DELETE FROM wiki_files WHERE page_id IS NULL AND created_at<now()-interval '30 days' RETURNING id
)
INSERT INTO discarded_files(id) SELECT id FROM items UNION ALL SELECT id FROM pages ON CONFLICT DO NOTHING;

-- name: LeaseDiscardedFile :one
UPDATE discarded_files d SET due_at=now()+interval '10 minutes'
WHERE d.id=(SELECT x.id FROM discarded_files x WHERE x.due_at<=now() ORDER BY x.due_at LIMIT 1 FOR UPDATE SKIP LOCKED) RETURNING d.id;

-- name: FinishDiscardedFile :exec
DELETE FROM discarded_files WHERE id=sqlc.arg(id)::uuid;

-- name: NoteMissingFile :exec
INSERT INTO missing_files(id) VALUES(sqlc.arg(id)::uuid) ON CONFLICT DO NOTHING;

-- name: FileIsBack :exec
DELETE FROM missing_files WHERE id=sqlc.arg(id)::uuid;
