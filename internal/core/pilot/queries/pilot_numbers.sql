-- name: DiscardUnclearMessages :exec
DELETE FROM pilot_unclear_questions WHERE created_at<now()-interval '30 days';

-- name: ForgetUnclearMessages :exec
DELETE FROM pilot_unclear_questions;

-- name: UnclearMessages :many
SELECT body,created_at FROM pilot_unclear_questions WHERE created_at>=now()-interval '30 days' ORDER BY created_at DESC,id DESC LIMIT 100;

-- name: PilotCounts :many
SELECT topic,name,sum(count)::bigint AS count FROM pilot_counts
WHERE day>(now() AT TIME ZONE 'UTC')::date-sqlc.arg(days)::integer GROUP BY topic,name ORDER BY topic,sum(count) DESC,name;

-- name: AnswerRatings :many
SELECT good,reason,count(*)::bigint AS count FROM pilot_ratings
WHERE created_at>=now()-make_interval(days=>sqlc.arg(days)::integer) GROUP BY good,reason ORDER BY good,count(*) DESC,reason;

-- name: RatingNotes :many
SELECT good,reason,note,created_at FROM pilot_ratings
WHERE created_at>=now()-make_interval(days=>sqlc.arg(days)::integer) AND note<>'' ORDER BY created_at DESC,id DESC LIMIT 100;

-- name: AIRequestsByDay :many
-- A request is something a person asked Pilot; its tokens are those of every call it made.
WITH since AS (SELECT ((now() AT TIME ZONE 'UTC')::date-sqlc.arg(days)::integer+1)::timestamp AT TIME ZONE 'UTC' AS t),
asked AS (
 SELECT r.id,(r.created_at AT TIME ZONE 'UTC')::date AS day,r.status,
  (SELECT coalesce(sum(u.input_tokens+u.output_tokens),0) FROM pilot_request_calls c JOIN ai_usage u ON u.id=c.usage_id WHERE c.request_id=r.id) AS tokens
 FROM pilot_requests r,since WHERE r.status<>'running' AND r.created_at>=since.t
)
SELECT d.day::date AS day,count(asked.id)::bigint AS requests,(count(asked.id) FILTER (WHERE asked.status='failed'))::bigint AS failed,
 coalesce(sum(asked.tokens),0)::bigint AS tokens
FROM generate_series((now() AT TIME ZONE 'UTC')::date-sqlc.arg(days)::integer+1,(now() AT TIME ZONE 'UTC')::date,interval '1 day') AS d(day)
LEFT JOIN asked ON asked.day=d.day::date GROUP BY d.day ORDER BY d.day;

-- name: AIRequestsBy :many
-- Requests by what asked, the setting that chose the model, the model and the project. A request that used two models
-- counts for each. A project that the reader cannot open has no name here. Priced counts the calls with a cost.
WITH since AS (SELECT ((now() AT TIME ZONE 'UTC')::date-sqlc.arg(days)::integer+1)::timestamp AT TIME ZONE 'UTC' AS t),
used AS (
 SELECT r.id,r.feature,r.task,r.status,u.model,u.input_tokens,u.output_tokens,u.cost,
  CASE WHEN project_can(p.id,sqlc.arg(actor)::uuid,'project.read') THEN p.key ELSE '' END AS project
 FROM pilot_requests r CROSS JOIN since LEFT JOIN projects p ON p.id=r.project_id
 LEFT JOIN pilot_request_calls c ON c.request_id=r.id LEFT JOIN ai_usage u ON u.id=c.usage_id
 WHERE r.status<>'running' AND r.created_at>=since.t
)
SELECT by.kind::text AS kind,by.name::text AS name,count(DISTINCT used.id)::bigint AS requests,
 (count(DISTINCT used.id) FILTER (WHERE used.status='failed'))::bigint AS failed,
 coalesce(sum(used.input_tokens),0)::bigint AS input_tokens,coalesce(sum(used.output_tokens),0)::bigint AS output_tokens,
 coalesce(sum(used.cost),0)::double precision AS cost,count(used.cost)::bigint AS priced
FROM used CROSS JOIN LATERAL (VALUES ('feature',used.feature),('task',used.task),('model',coalesce(used.model,'')),('project',used.project)) AS by(kind,name)
WHERE by.kind<>'model' OR by.name<>''
GROUP BY by.kind,by.name ORDER BY by.kind,coalesce(sum(used.input_tokens+used.output_tokens),0) DESC,by.name;

-- name: AIRequestsByPerson :many
WITH since AS (SELECT ((now() AT TIME ZONE 'UTC')::date-sqlc.arg(days)::integer+1)::timestamp AT TIME ZONE 'UTC' AS t)
SELECT p.id,p.name,count(DISTINCT r.id)::bigint AS requests,(count(DISTINCT r.id) FILTER (WHERE r.status='failed'))::bigint AS failed,
 coalesce(sum(u.input_tokens),0)::bigint AS input_tokens,coalesce(sum(u.output_tokens),0)::bigint AS output_tokens,
 coalesce(sum(u.cost),0)::double precision AS cost,count(u.cost)::bigint AS priced
FROM pilot_requests r CROSS JOIN since JOIN people p ON p.id=r.person_id
LEFT JOIN pilot_request_calls c ON c.request_id=r.id LEFT JOIN ai_usage u ON u.id=c.usage_id
WHERE r.status<>'running' AND r.created_at>=since.t
GROUP BY p.id,p.name ORDER BY coalesce(sum(u.input_tokens+u.output_tokens),0) DESC,count(DISTINCT r.id) DESC,p.name;
