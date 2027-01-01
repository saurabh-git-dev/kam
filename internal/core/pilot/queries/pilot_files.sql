-- name: AddSessionFile :one
WITH chat AS (
 SELECT c.id FROM pilot_sessions c WHERE c.id=sqlc.arg(session_id)::uuid AND c.person_id=sqlc.arg(actor)::uuid
), stored AS (
 INSERT INTO files(id,file_name,size_bytes,media_type,sha256,uploaded_by)
 SELECT sqlc.arg(id)::uuid,sqlc.arg(file_name)::text,sqlc.arg(size_bytes)::bigint,sqlc.arg(media_type)::text,sqlc.arg(digest)::text,sqlc.arg(actor)::uuid FROM chat RETURNING id
)
INSERT INTO pilot_session_files(id,session_id) SELECT s.id,c.id FROM stored s CROSS JOIN chat c RETURNING id;

-- name: SessionFile :one
-- A file of the person's session, or one they sent with a message there that was kept only to be attached.
SELECT n.id,n.file_name,n.size_bytes FROM files n JOIN pilot_sessions c ON c.id=sqlc.arg(session_id)::uuid AND c.person_id=sqlc.arg(actor)::uuid
WHERE n.id=sqlc.arg(id)::uuid AND (EXISTS(SELECT 1 FROM pilot_session_files f WHERE f.id=n.id AND f.session_id=c.id)
 OR n.uploaded_by=c.person_id AND EXISTS(SELECT 1 FROM pilot_messages m WHERE m.session_id=c.id AND m.files @> jsonb_build_array(jsonb_build_object('id',n.id::text))));

-- name: StoredFiles :many
-- Which of these files kam has.
SELECT id FROM files WHERE id=ANY(sqlc.arg(ids)::uuid[]);

-- name: SessionFiles :many
SELECT f.id,s.file_name,s.size_bytes,s.media_type FROM unnest(sqlc.arg(ids)::uuid[]) WITH ORDINALITY x(id,n)
JOIN pilot_session_files f ON f.id=x.id JOIN files s ON s.id=f.id JOIN pilot_sessions c ON c.id=f.session_id
WHERE c.id=sqlc.arg(session_id)::uuid AND c.person_id=sqlc.arg(actor)::uuid ORDER BY x.n;

-- name: OwnSessionFile :one
SELECT n.file_name,n.size_bytes,n.media_type FROM pilot_session_files f JOIN files n ON n.id=f.id JOIN pilot_sessions c ON c.id=f.session_id
WHERE f.id=sqlc.arg(id)::uuid AND c.person_id=sqlc.arg(actor)::uuid LIMIT 1;

-- name: FileToAttach :one
-- A file of an item or a chat is copied. The person's own draft, which nothing links to yet, is linked as it is.
SELECT n.file_name,n.size_bytes,n.media_type,n.sha256,p.key AS project_key,w.id AS item_id,NULL::uuid AS session_id,false AS draft
FROM item_attachments a JOIN files n ON n.id=a.id JOIN work_items w ON w.id=a.item_id JOIN projects p ON p.id=w.project_id
WHERE a.id=sqlc.arg(id)::uuid AND a.deleted_at IS NULL AND NOT a.draft AND project_can(p.id,sqlc.arg(actor)::uuid,'project.read',false)
UNION ALL
SELECT n.file_name,n.size_bytes,n.media_type,n.sha256,''::text,'00000000-0000-0000-0000-000000000000'::uuid,c.id,false
FROM pilot_session_files f JOIN files n ON n.id=f.id JOIN pilot_sessions c ON c.id=f.session_id WHERE f.id=sqlc.arg(id)::uuid AND c.person_id=sqlc.arg(actor)::uuid
UNION ALL
SELECT n.file_name,n.size_bytes,n.media_type,n.sha256,''::text,'00000000-0000-0000-0000-000000000000'::uuid,NULL::uuid,true
FROM files n WHERE n.id=sqlc.arg(id)::uuid AND n.uploaded_by=sqlc.arg(actor)::uuid AND NOT file_linked(n.id)
LIMIT 1;

-- name: FileState :one
-- Whether kam has a file, or still deletes what it stored under that ID before.
SELECT EXISTS(SELECT 1 FROM files WHERE id=sqlc.arg(id)::uuid)::boolean AS stored,
 EXISTS(SELECT 1 FROM discarded_files WHERE id=sqlc.arg(id)::uuid)::boolean AS discarded;
