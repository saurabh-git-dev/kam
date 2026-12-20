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
SELECT good,reason,count(*)::bigint AS count FROM ai_ratings
WHERE created_at>=now()-make_interval(days=>sqlc.arg(days)::integer) GROUP BY good,reason ORDER BY good,count(*) DESC,reason;

-- name: RatingNotes :many
SELECT good,reason,note,created_at FROM ai_ratings
WHERE created_at>=now()-make_interval(days=>sqlc.arg(days)::integer) AND note<>'' ORDER BY created_at DESC,id DESC LIMIT 100;

-- name: AIRequestsByDay :many
SELECT d.day::date AS day,count(a.id)::bigint AS requests,(count(a.id) FILTER (WHERE a.status='failed'))::bigint AS failed,
 coalesce(sum(a.input_tokens+a.output_tokens),0)::bigint AS tokens
FROM generate_series((now() AT TIME ZONE 'UTC')::date-sqlc.arg(days)::integer+1,(now() AT TIME ZONE 'UTC')::date,interval '1 day') AS d(day)
LEFT JOIN ai_usage a ON (a.created_at AT TIME ZONE 'UTC')::date=d.day::date
 AND a.created_at>=now()-make_interval(days=>sqlc.arg(days)::integer+1) GROUP BY d.day ORDER BY d.day;

-- name: AIRequestsBy :many
-- A project that the reader cannot open has no name here. A cost is the sum of those the providers reported, and priced
-- counts the requests with one.
WITH used AS (
 SELECT a.feature,a.provider,a.model,a.status,a.input_tokens,a.output_tokens,a.total_cost,CASE WHEN project_can(p.id,sqlc.arg(actor)::uuid,'project.read') THEN p.key ELSE '' END AS project
 FROM ai_usage a LEFT JOIN projects p ON p.id=a.project_id
 WHERE a.created_at>=((now() AT TIME ZONE 'UTC')::date-sqlc.arg(days)::integer+1)::timestamp AT TIME ZONE 'UTC'
)
SELECT by.kind::text AS kind,by.name::text AS name,count(*)::bigint AS requests,(count(*) FILTER (WHERE used.status='failed'))::bigint AS failed,
 sum(used.input_tokens)::bigint AS input_tokens,sum(used.output_tokens)::bigint AS output_tokens,
 coalesce(sum(used.total_cost),0)::double precision AS cost,count(used.total_cost)::bigint AS priced
FROM used CROSS JOIN LATERAL (VALUES ('feature',used.feature),('provider',used.provider),('model',used.model),('project',coalesce(used.project,''))) AS by(kind,name)
GROUP BY by.kind,by.name ORDER BY by.kind,sum(used.input_tokens+used.output_tokens) DESC,by.name;

-- name: AIRequestsByPerson :many
-- For people who manage AI, like the usage of this month in the settings.
SELECT u.id,u.name,count(*)::bigint AS requests,(count(*) FILTER (WHERE a.status='failed'))::bigint AS failed,
 sum(a.input_tokens)::bigint AS input_tokens,sum(a.output_tokens)::bigint AS output_tokens,
 coalesce(sum(a.total_cost),0)::double precision AS cost,count(a.total_cost)::bigint AS priced
FROM ai_usage a JOIN people u ON u.id=a.person_id
WHERE a.created_at>=((now() AT TIME ZONE 'UTC')::date-sqlc.arg(days)::integer+1)::timestamp AT TIME ZONE 'UTC'
GROUP BY u.id,u.name ORDER BY sum(a.input_tokens+a.output_tokens) DESC,count(*) DESC,u.name;
