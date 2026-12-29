-- name: OpenRequest :one
-- A person asks Pilot something. It is running until it ends. It keeps the surface of its session, or the one given when
-- it has none yet.
INSERT INTO pilot_requests(person_id,project_id,session_id,category,kind,research,trigger,model_list,sub)
VALUES(sqlc.arg(person_id)::uuid,sqlc.narg(project_id)::uuid,sqlc.narg(session_id)::uuid,
 coalesce((SELECT c.surface FROM pilot_sessions c WHERE c.id=sqlc.narg(session_id)::uuid),sqlc.arg(category)::text),
 sqlc.arg(kind)::text,sqlc.arg(research)::boolean,coalesce(nullif(sqlc.arg(trigger)::text,''),'message'),
 coalesce(nullif(sqlc.arg(model_list)::text,''),'chat'),
 coalesce((SELECT c.parent_id IS NOT NULL FROM pilot_sessions c WHERE c.id=sqlc.narg(session_id)::uuid),false)) RETURNING id;

-- name: AddRequestCall :exec
INSERT INTO pilot_request_calls(usage_id,request_id) VALUES(sqlc.arg(usage_id)::bigint,sqlc.arg(request_id)::bigint);

-- name: EndRequest :exec
UPDATE pilot_requests SET status=sqlc.arg(status)::text,ended_at=now() WHERE id=sqlc.arg(id)::bigint AND status='running';

-- name: RunningRequests :many
-- The requests of a person that are being answered. Old says that it runs longer than a short answer may take. One
-- that never finished stops counting after the longest any may take.
SELECT research,sub,model_list,(created_at<now()-interval '12 minutes')::boolean AS old FROM pilot_requests
WHERE person_id=sqlc.arg(person_id)::uuid AND status='running' AND created_at>now()-interval '22 minutes';

-- name: PersonSpent :one
-- What the calls of a person's requests cost, in dollars, today and this month. Days and months begin at midnight UTC.
SELECT coalesce(sum(u.cost) FILTER (WHERE u.created_at>=date_trunc('day',now(),'UTC')),0)::double precision AS today,
 coalesce(sum(u.cost),0)::double precision AS month
FROM pilot_requests r JOIN pilot_request_calls c ON c.request_id=r.id JOIN ai_usage u ON u.id=c.usage_id
WHERE r.person_id=sqlc.arg(person_id)::uuid AND u.created_at>=date_trunc('month',now(),'UTC');

-- name: SpentByPerson :many
-- What each person's requests used this month, the one who spent most first.
SELECT p.name,count(u.id)::bigint AS calls,coalesce(sum(u.input_tokens+u.output_tokens),0)::bigint AS tokens,
 coalesce(sum(u.cost),0)::double precision AS cost
FROM pilot_requests r JOIN people p ON p.id=r.person_id JOIN pilot_request_calls c ON c.request_id=r.id JOIN ai_usage u ON u.id=c.usage_id
WHERE u.created_at>=date_trunc('month',now(),'UTC')
GROUP BY p.id,p.name ORDER BY coalesce(sum(u.cost),0) DESC,coalesce(sum(u.input_tokens+u.output_tokens),0) DESC,p.name;

-- name: RefusedRequest :one
-- A question that was refused before its answer began still gets a request, to say why.
INSERT INTO pilot_requests(person_id,session_id,category,kind,status,ended_at,failure)
VALUES(sqlc.arg(person_id)::uuid,sqlc.narg(session_id)::uuid,sqlc.arg(category)::text,'answer','failed',now(),sqlc.arg(failure)::text) RETURNING id;

-- name: SessionRequestUsage :many
-- What each request of the chat used and cost, all its calls together, and how long it took, for the answers that it
-- wrote.
SELECT c.request_id,coalesce(sum(u.input_tokens+u.output_tokens),0)::bigint AS tokens,coalesce(sum(u.cost),0)::double precision AS cost,
 (array_agg(u.model ORDER BY u.id DESC))[1]::text AS model,
 (round(extract(epoch FROM coalesce(r.ended_at,r.created_at)-r.created_at)*1000))::bigint AS duration_ms
FROM pilot_request_calls c JOIN ai_usage u ON u.id=c.usage_id JOIN pilot_requests r ON r.id=c.request_id
WHERE r.session_id=sqlc.arg(session_id)::uuid GROUP BY c.request_id,r.created_at,r.ended_at;

-- name: NotPosted :exec
-- An answer that its place never took stays in the session, and says so.
UPDATE pilot_requests SET failure=sqlc.arg(failure)::text WHERE id=sqlc.arg(id)::bigint;

-- name: Delivered :exec
-- What the surface posted for a request's answer, which it is handed back to change it.
UPDATE pilot_requests SET delivered=sqlc.narg(delivered)::jsonb WHERE id=sqlc.arg(id)::bigint;

-- name: FailRequest :exec
UPDATE pilot_requests SET failure=sqlc.arg(failure)::text WHERE id=sqlc.arg(id)::bigint;

-- name: InterruptRequests :many
-- A request still running in a session that stopped saying it works stopped with its app. Only answers that say so
-- are looked at: a comment's answer never does, and Stop clears it. Recent says the app stopped less than the team's
-- minutes ago, so its answer may run again by itself.
WITH stale AS (SELECT r.id FROM pilot_requests r JOIN pilot_sessions c ON c.id=r.session_id
 WHERE r.status='running' AND r.created_at<now()-interval '2 minutes' AND c.working_until<now()-interval '1 minute'
 FOR UPDATE OF r SKIP LOCKED)
UPDATE pilot_requests r SET status='interrupted',ended_at=now() FROM stale,pilot_sessions c
WHERE r.id=stale.id AND c.id=r.session_id
RETURNING r.id,c.id AS session_id,r.trigger,c.surface,r.kind,
 (coalesce(c.working_until,r.created_at)>now()-make_interval(mins => coalesce((SELECT a.restart_resume_minutes FROM pilot_settings a),5)))::boolean AS recent;

-- name: SubResultsPosted :exec
-- Marks the results of sub sessions as posted where the person asked, together in one message.
UPDATE pilot_requests SET delivered='{"together":true}'::jsonb WHERE id=ANY(sqlc.arg(requests)::bigint[]);

-- name: MarkPrivateContext :exec
-- The answer used what was said in a private place.
UPDATE pilot_requests SET private_context=true WHERE id=sqlc.arg(id)::bigint;

-- name: ShownRequest :one
-- What the surface delivered for one answer of the person's session, and whether it used private context.
SELECT r.delivered,r.private_context FROM pilot_requests r JOIN pilot_sessions c ON c.id=r.session_id
WHERE r.id=sqlc.arg(id)::bigint AND r.session_id=sqlc.arg(session_id)::uuid AND c.person_id=sqlc.arg(actor)::uuid;

-- name: RunningAdvice :one
-- How many questions to the advisor a person's answers wait for now.
SELECT count(*)::integer FROM pilot_requests
WHERE person_id=sqlc.arg(person_id)::uuid AND model_list='advisor' AND status='running' AND created_at>now()-interval '22 minutes';

-- name: SetQuestionKind :exec
-- The kind of question that the model said it was asked.
UPDATE pilot_requests SET question_kind=sqlc.arg(kind)::text WHERE id=sqlc.arg(id)::bigint;

-- name: HelperTokens :one
-- The tokens that the collectors and the advisor used for one request so far, and how many they may use. They are
-- the requests on the advisor or collector list in its session or in a sub session of it since it began.
SELECT coalesce((SELECT sum(u.input_tokens+u.output_tokens) FROM pilot_requests r
  JOIN pilot_request_calls c ON c.request_id=r.id JOIN ai_usage u ON u.id=c.usage_id
  WHERE r.model_list IN ('collector','advisor') AND r.created_at>=q.created_at
   AND (r.session_id=q.session_id OR r.session_id IN (SELECT s.id FROM pilot_sessions s WHERE s.parent_id=q.session_id))),0)::bigint AS used,
 coalesce((SELECT a.helper_tokens FROM pilot_settings a),2000000)::bigint AS ceiling
FROM pilot_requests q WHERE q.id=sqlc.arg(id)::bigint;
