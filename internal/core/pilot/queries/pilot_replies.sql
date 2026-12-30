-- name: StartPilotReply :execrows
INSERT INTO pilot_replies(question_id)
SELECT c.id FROM item_comments c JOIN work_items w ON w.id=c.item_id
WHERE c.id=sqlc.arg(question_id)::bigint AND c.deleted_at IS NULL AND w.id=sqlc.arg(item_id)::uuid AND c.author_id=sqlc.arg(person_id)::uuid AND pilot_on(w.project_id);

-- name: AnnounceReply :exec
-- The item's page hears that an answer started, finished or failed.
SELECT announce_project(w.project_id) FROM item_comments c JOIN work_items w ON w.id=c.item_id WHERE c.id=sqlc.arg(question_id)::bigint;

-- name: ReadyPilotReply :one
-- Nothing is posted when the question was deleted, or when the person lost access meanwhile.
SELECT c.item_id,pilot()::uuid AS pilot FROM pilot_replies r JOIN item_comments c ON c.id=r.question_id JOIN work_items w ON w.id=c.item_id
WHERE r.question_id=sqlc.arg(question_id)::bigint AND r.answer_id IS NULL AND c.deleted_at IS NULL AND project_can(w.project_id,c.author_id,'project.read',false)
 AND NOT EXISTS(SELECT 1 FROM projects p WHERE p.id=w.project_id AND p.archived_at IS NOT NULL) FOR UPDATE OF r;

-- name: FinishPilotReply :exec
UPDATE pilot_replies SET answer_id=sqlc.narg(answer_id)::bigint,request_id=sqlc.narg(request_id)::bigint WHERE question_id=sqlc.arg(question_id)::bigint;
