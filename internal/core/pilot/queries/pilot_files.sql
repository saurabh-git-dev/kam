-- name: AddChatFile :one
-- Only into the person's own chat.
WITH chat AS (
 SELECT c.id FROM ai_chats c WHERE c.id=sqlc.arg(chat_id)::uuid AND c.person_id=sqlc.arg(actor)::uuid
), stored AS (
 INSERT INTO files(id,file_name,size_bytes,media_type,sha256,uploaded_by)
 SELECT sqlc.arg(id)::uuid,sqlc.arg(file_name)::text,sqlc.arg(size_bytes)::bigint,sqlc.arg(media_type)::text,sqlc.arg(digest)::text,sqlc.arg(actor)::uuid FROM chat RETURNING id
)
INSERT INTO ai_chat_files(id,chat_id) SELECT s.id,c.id FROM stored s CROSS JOIN chat c RETURNING id;

-- name: ChatFile :one
SELECT f.id,n.file_name,n.size_bytes FROM ai_chat_files f JOIN files n ON n.id=f.id JOIN ai_chats c ON c.id=f.chat_id
WHERE f.id=sqlc.arg(id)::uuid AND c.id=sqlc.arg(chat_id)::uuid AND c.person_id=sqlc.arg(actor)::uuid;

-- name: ChatFiles :many
-- Files of one of the person's chats, in the order asked for. Others are left out.
SELECT f.id,s.file_name,s.size_bytes,s.media_type FROM unnest(sqlc.arg(ids)::uuid[]) WITH ORDINALITY x(id,n)
JOIN ai_chat_files f ON f.id=x.id JOIN files s ON s.id=f.id JOIN ai_chats c ON c.id=f.chat_id
WHERE c.id=sqlc.arg(chat_id)::uuid AND c.person_id=sqlc.arg(actor)::uuid ORDER BY x.n;

-- name: AIChatFile :one
-- A file from any of the person's own chats. Only they read those chats.
SELECT n.file_name,n.size_bytes,n.media_type FROM ai_chat_files f JOIN files n ON n.id=f.id JOIN ai_chats c ON c.id=f.chat_id
WHERE f.id=sqlc.arg(id)::uuid AND c.person_id=sqlc.arg(actor)::uuid LIMIT 1;

-- name: FileToCopy :one
-- A file that the person may see: an attachment of work they can read, or a file of their own chat. An item's file
-- names its project and item, a chat's file only its chat.
SELECT n.file_name,n.size_bytes,n.media_type,n.sha256,p.key AS project_key,w.id AS item_id,NULL::uuid AS chat_id
FROM item_attachments a JOIN files n ON n.id=a.id JOIN work_items w ON w.id=a.item_id JOIN projects p ON p.id=w.project_id
WHERE a.id=sqlc.arg(id)::uuid AND a.deleted_at IS NULL AND NOT a.draft AND project_can(p.id,sqlc.arg(actor)::uuid,'project.read')
UNION ALL
SELECT n.file_name,n.size_bytes,n.media_type,n.sha256,''::text,'00000000-0000-0000-0000-000000000000'::uuid,c.id
FROM ai_chat_files f JOIN files n ON n.id=f.id JOIN ai_chats c ON c.id=f.chat_id WHERE f.id=sqlc.arg(id)::uuid AND c.person_id=sqlc.arg(actor)::uuid
LIMIT 1;
