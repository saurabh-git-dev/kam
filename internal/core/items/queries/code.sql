-- name: NoteCodeChanges :exec
-- A line of history for each item whose link to something of a code host changed: linked, unlinked or completed.
INSERT INTO item_activities(item_id,actor,field,new_value,via,code_object_id)
SELECT unnest(sqlc.arg(item_ids)::uuid[]),sqlc.arg(actor)::uuid,'code',unnest(sqlc.arg(changes)::text[]),sqlc.arg(via)::text,
 sqlc.arg(object_id)::bigint;
