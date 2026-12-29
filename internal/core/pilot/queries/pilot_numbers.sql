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
-- A request is something a person asked Pilot; its tokens are those of every call it made. Each filter narrows when
-- given; a model keeps the requests that called it, and only those calls. A project that the reader cannot open has
-- no key here and cannot be chosen.
WITH since AS (SELECT ((now() AT TIME ZONE 'UTC')::date-sqlc.arg(days)::integer+1)::timestamp AT TIME ZONE 'UTC' AS t),
picked AS (
 SELECT r.id,r.person_id,r.category,r.kind,r.research,r.status,r.created_at,
  CASE WHEN project_can(p.id,sqlc.arg(actor)::uuid,'project.read') THEN p.key ELSE '' END AS project
 FROM pilot_requests r CROSS JOIN since LEFT JOIN projects p ON p.id=r.project_id
 WHERE r.status<>'running' AND r.created_at>=since.t
  AND (sqlc.arg(kind)::text='' OR r.kind=sqlc.arg(kind)::text)
  AND (sqlc.arg(category)::text='' OR r.category=sqlc.arg(category)::text)
  AND (sqlc.arg(mode)::text='' OR (sqlc.arg(mode)::text='research')=r.research)
  AND (sqlc.narg(person)::uuid IS NULL OR r.person_id=sqlc.narg(person)::uuid)
  AND (sqlc.arg(model)::text='' OR EXISTS(SELECT 1 FROM pilot_request_calls c JOIN ai_usage u ON u.id=c.usage_id WHERE c.request_id=r.id AND u.model=sqlc.arg(model)::text))
),
calls AS (
 SELECT c.request_id,u.model,u.input_tokens,u.output_tokens,u.cost FROM pilot_request_calls c JOIN ai_usage u ON u.id=c.usage_id
 WHERE sqlc.arg(model)::text='' OR u.model=sqlc.arg(model)::text
),
asked AS (
 SELECT picked.id,(picked.created_at AT TIME ZONE 'UTC')::date AS day,picked.status,
  (SELECT coalesce(sum(calls.input_tokens+calls.output_tokens),0) FROM calls WHERE calls.request_id=picked.id) AS tokens
 FROM picked
 WHERE sqlc.arg(project)::text='' OR picked.project=sqlc.arg(project)::text
)
SELECT d.day::date AS day,count(asked.id)::bigint AS requests,(count(asked.id) FILTER (WHERE asked.status='failed'))::bigint AS failed,
 coalesce(sum(asked.tokens),0)::bigint AS tokens
FROM generate_series((now() AT TIME ZONE 'UTC')::date-sqlc.arg(days)::integer+1,(now() AT TIME ZONE 'UTC')::date,interval '1 day') AS d(day)
LEFT JOIN asked ON asked.day=d.day::date GROUP BY d.day ORDER BY d.day;

-- name: AIRequestsBy :many
-- Requests by mode, category, kind, role, kind of question, model and project, with the same filters. A
-- request that used two models counts for each. Priced counts the calls with a cost.
WITH since AS (SELECT ((now() AT TIME ZONE 'UTC')::date-sqlc.arg(days)::integer+1)::timestamp AT TIME ZONE 'UTC' AS t),
picked AS (
 SELECT r.id,r.person_id,r.category,r.kind,r.research,r.status,r.created_at,r.model_list,coalesce(r.question_kind,'') AS question_kind,
  CASE WHEN project_can(p.id,sqlc.arg(actor)::uuid,'project.read') THEN p.key ELSE '' END AS project
 FROM pilot_requests r CROSS JOIN since LEFT JOIN projects p ON p.id=r.project_id
 WHERE r.status<>'running' AND r.created_at>=since.t
  AND (sqlc.arg(kind)::text='' OR r.kind=sqlc.arg(kind)::text)
  AND (sqlc.arg(category)::text='' OR r.category=sqlc.arg(category)::text)
  AND (sqlc.arg(mode)::text='' OR (sqlc.arg(mode)::text='research')=r.research)
  AND (sqlc.narg(person)::uuid IS NULL OR r.person_id=sqlc.narg(person)::uuid)
  AND (sqlc.arg(model)::text='' OR EXISTS(SELECT 1 FROM pilot_request_calls c JOIN ai_usage u ON u.id=c.usage_id WHERE c.request_id=r.id AND u.model=sqlc.arg(model)::text))
),
calls AS (
 SELECT c.request_id,u.model,u.input_tokens,u.output_tokens,u.cost FROM pilot_request_calls c JOIN ai_usage u ON u.id=c.usage_id
 WHERE sqlc.arg(model)::text='' OR u.model=sqlc.arg(model)::text
),
used AS (
 SELECT picked.id,picked.category,picked.kind,picked.research,picked.status,picked.project,picked.model_list,picked.question_kind,calls.model,calls.input_tokens,calls.output_tokens,calls.cost
 FROM picked LEFT JOIN calls ON calls.request_id=picked.id
 WHERE sqlc.arg(project)::text='' OR picked.project=sqlc.arg(project)::text
)
SELECT by.kind::text AS kind,by.name::text AS name,count(DISTINCT used.id)::bigint AS requests,
 (count(DISTINCT used.id) FILTER (WHERE used.status='failed'))::bigint AS failed,
 coalesce(sum(used.input_tokens),0)::bigint AS input_tokens,coalesce(sum(used.output_tokens),0)::bigint AS output_tokens,
 coalesce(sum(used.cost),0)::double precision AS cost,count(used.cost)::bigint AS priced
FROM used CROSS JOIN LATERAL (VALUES ('mode',CASE WHEN used.research THEN 'research' ELSE 'normal' END),
 ('category',used.category),('kind',used.kind),('role',used.model_list),('question',used.question_kind),
 ('model',coalesce(used.model,'')),('project',used.project)) AS by(kind,name)
WHERE by.kind<>'model' OR by.name<>''
GROUP BY by.kind,by.name ORDER BY by.kind,coalesce(sum(used.input_tokens+used.output_tokens),0) DESC,by.name;

-- name: AIRequestsByPerson :many
WITH since AS (SELECT ((now() AT TIME ZONE 'UTC')::date-sqlc.arg(days)::integer+1)::timestamp AT TIME ZONE 'UTC' AS t),
picked AS (
 SELECT r.id,r.person_id,r.category,r.kind,r.research,r.status,r.created_at,
  CASE WHEN project_can(p.id,sqlc.arg(actor)::uuid,'project.read') THEN p.key ELSE '' END AS project
 FROM pilot_requests r CROSS JOIN since LEFT JOIN projects p ON p.id=r.project_id
 WHERE r.status<>'running' AND r.created_at>=since.t
  AND (sqlc.arg(kind)::text='' OR r.kind=sqlc.arg(kind)::text)
  AND (sqlc.arg(category)::text='' OR r.category=sqlc.arg(category)::text)
  AND (sqlc.arg(mode)::text='' OR (sqlc.arg(mode)::text='research')=r.research)
  AND (sqlc.narg(person)::uuid IS NULL OR r.person_id=sqlc.narg(person)::uuid)
  AND (sqlc.arg(model)::text='' OR EXISTS(SELECT 1 FROM pilot_request_calls c JOIN ai_usage u ON u.id=c.usage_id WHERE c.request_id=r.id AND u.model=sqlc.arg(model)::text))
),
calls AS (
 SELECT c.request_id,u.model,u.input_tokens,u.output_tokens,u.cost FROM pilot_request_calls c JOIN ai_usage u ON u.id=c.usage_id
 WHERE sqlc.arg(model)::text='' OR u.model=sqlc.arg(model)::text
)
SELECT u.id,u.name,count(DISTINCT picked.id)::bigint AS requests,(count(DISTINCT picked.id) FILTER (WHERE picked.status='failed'))::bigint AS failed,
 coalesce(sum(calls.input_tokens),0)::bigint AS input_tokens,coalesce(sum(calls.output_tokens),0)::bigint AS output_tokens,
 coalesce(sum(calls.cost),0)::double precision AS cost,count(calls.cost)::bigint AS priced
FROM picked JOIN people u ON u.id=picked.person_id LEFT JOIN calls ON calls.request_id=picked.id
WHERE sqlc.arg(project)::text='' OR picked.project=sqlc.arg(project)::text
GROUP BY u.id,u.name ORDER BY coalesce(sum(calls.input_tokens+calls.output_tokens),0) DESC,count(DISTINCT picked.id) DESC,u.name;

-- name: SessionCounts :many
-- How Pilot's sessions went in the last so many days, in counts only: sessions by place, sub sessions, lookups by
-- model list, answers by how they ended, actions done directly or on a card and undone, memories saved, and the
-- messages that wait now.
WITH since AS (SELECT now()-make_interval(days=>sqlc.arg(days)::integer) AS at)
SELECT 'place'::text AS topic,c.surface::text AS name,count(DISTINCT c.id)::bigint AS count
FROM pilot_sessions c JOIN pilot_requests r ON r.session_id=c.id,since WHERE r.created_at>=since.at GROUP BY c.surface
UNION ALL SELECT 'session','sub sessions',count(*) FROM pilot_sessions c,since WHERE c.parent_id IS NOT NULL AND c.created_at>=since.at
UNION ALL SELECT 'lookup',r.model_list,count(*) FROM pilot_requests r,since WHERE r.created_at>=since.at AND r.kind='answer' GROUP BY r.model_list
UNION ALL SELECT 'answer',r.status,count(*) FROM pilot_requests r,since WHERE r.created_at>=since.at AND r.kind='answer' AND r.status<>'running' GROUP BY r.status
UNION ALL SELECT 'answer',m.ending,count(*) FROM pilot_messages m,since WHERE m.ending IN ('cut_off','empty') AND m.created_at>=since.at GROUP BY m.ending
UNION ALL SELECT 'action',CASE WHEN a.status='undone' THEN 'undone' WHEN a.needs_approval THEN 'card' ELSE 'direct' END,count(*)
FROM pilot_actions a,since WHERE a.created_at>=since.at AND a.status IN ('applied','undone') GROUP BY 2
UNION ALL SELECT 'memory','saved',count(*) FROM pilot_memories m,since WHERE m.created_at>=since.at
UNION ALL SELECT 'waiting','now',count(*) FROM pilot_messages m WHERE m.state='waiting';

-- name: CountUse :exec
INSERT INTO pilot_counts(topic,name) SELECT unnest(sqlc.arg(topics)::text[]),unnest(sqlc.arg(names)::text[])
ON CONFLICT(day,topic,name) DO UPDATE SET count=pilot_counts.count+1;
