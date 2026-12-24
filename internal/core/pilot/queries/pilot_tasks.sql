-- name: TaskModels :many
SELECT task,model_id,effort FROM pilot_task_models ORDER BY task,rank;

-- name: ClearTaskModels :exec
DELETE FROM pilot_task_models WHERE task=sqlc.arg(task)::text;

-- name: AddTaskModel :exec
INSERT INTO pilot_task_models(task,model_id,effort,rank) VALUES(sqlc.arg(task)::text,sqlc.arg(model_id)::uuid,sqlc.arg(effort)::text,sqlc.arg(rank)::integer);

-- name: HasTaskModels :one
SELECT EXISTS(SELECT 1 FROM pilot_task_models)::boolean;
