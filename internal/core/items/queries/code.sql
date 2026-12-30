-- name: AddCodeActivities :exec
INSERT INTO item_activities(item_id,actor_id,field,new_value,via,code_object_id)
SELECT unnest(sqlc.arg(item_ids)::uuid[]),sqlc.arg(actor)::uuid,'code',unnest(sqlc.arg(changes)::text[]),sqlc.arg(via)::text,
 sqlc.arg(object_id)::bigint;
