-- name: SummarySession :one
-- The person's latest summary of an item or a project, in the chat it was written in. Only while they can still read
-- it.
SELECT c.id,m.summary,m.source_hash,m.created_at FROM pilot_sessions c
JOIN projects p ON p.id=coalesce((SELECT w.project_id FROM work_items w WHERE w.id=c.item_id),c.scope[1])
JOIN LATERAL (SELECT o.summary,o.source_hash,o.created_at FROM pilot_messages o
 WHERE o.session_id=c.id AND o.role='assistant' AND o.summary IS NOT NULL ORDER BY o.id DESC LIMIT 1) m ON true
WHERE c.person_id=sqlc.arg(actor)::uuid AND c.surface='summary' AND p.key=sqlc.arg(key)::text
 AND (c.item_id=sqlc.narg(item_id)::uuid OR sqlc.narg(item_id)::uuid IS NULL AND c.item_id IS NULL AND cardinality(c.scope)=1)
 AND project_can(p.id,sqlc.arg(actor)::uuid,'project.read',false)
ORDER BY m.created_at DESC,c.id LIMIT 1;

-- name: OpenedSession :exec
-- Opening a chat clears its unread mark. It neither moves the chat in the list nor keeps it from being cleaned up.
UPDATE pilot_sessions SET seen_at=now()
WHERE id=sqlc.arg(id)::uuid AND person_id=sqlc.arg(actor)::uuid;

-- name: CreateSession :one
-- Only projects the person can read can be in the scope, and only an item in one of them can be its subject.
INSERT INTO pilot_sessions(person_id,scope,item_id,read_only,page_id,surface,research,archived_at,place_key,place,parent_id)
SELECT m.person_id,sqlc.narg(scope)::uuid[],sqlc.narg(item_id)::uuid,sqlc.arg(read_only)::boolean,sqlc.narg(page_id)::uuid,sqlc.arg(surface)::text,
 sqlc.arg(research)::boolean,CASE WHEN sqlc.arg(archived)::boolean THEN now() END,sqlc.arg(place_key)::text,sqlc.narg(place)::jsonb,sqlc.narg(parent_id)::uuid FROM person_roles m
WHERE m.person_id=sqlc.arg(actor)::uuid
 AND NOT EXISTS(SELECT 1 FROM unnest(sqlc.narg(scope)::uuid[]) x(id) LEFT JOIN projects p ON p.id=x.id
  WHERE p.id IS NULL OR NOT project_can(p.id,m.person_id,'project.read',false))
 AND (sqlc.narg(item_id)::uuid IS NULL OR EXISTS(SELECT 1 FROM work_items w JOIN projects p ON p.id=w.project_id
  WHERE w.id=sqlc.narg(item_id)::uuid AND project_can(p.id,m.person_id,'project.read',false)))
 AND (sqlc.narg(page_id)::uuid IS NULL OR can(m.person_id,'wiki.read') AND EXISTS(SELECT 1 FROM wiki_pages w
  WHERE w.id=sqlc.narg(page_id)::uuid AND w.deleted_at IS NULL AND (w.private_to IS NULL OR w.private_to=m.person_id)))
RETURNING id;

-- name: SessionAt :one
-- The person's session at a place of a surface, for the next message there. Where the place goes on, such as a direct
-- message, only one used within the team's gap.
SELECT c.id FROM pilot_sessions c
WHERE c.person_id=sqlc.arg(actor)::uuid AND c.surface=sqlc.arg(surface)::text AND c.place_key=sqlc.arg(place_key)::text
 AND sqlc.arg(place_key)::text<>''
 AND (NOT sqlc.arg(ongoing)::boolean OR c.used_at>now()-make_interval(hours => coalesce((SELECT a.session_gap_hours FROM pilot_settings a),12)))
 -- A locked session is left behind: the place starts a new one.
 AND NOT EXISTS(SELECT 1 FROM pilot_session_projects r WHERE r.session_id=c.id
  AND NOT coalesce((SELECT project_can(p.id,c.person_id,'project.read',false) FROM projects p WHERE p.id=r.project_id),false))
ORDER BY c.used_at DESC,c.id LIMIT 1;

-- name: Sessions :many
-- A chat shows once it has a title or a message; one without a title shows as Unknown. Pilot Chat lists the web
-- chats, in use or archived, and summaries someone continued; Pilot Sessions lists the sessions of every other place.
-- A sub session is listed with the session that opened it, whichever list that is in.
-- Unread is an answer since the chat was last opened. One that was stopped or failed is none, and an archived chat,
-- such as a summary, was read where it was asked for.
-- State is how each stands, as SessionFacts says it. Surface narrows the list to the sessions of one surface, and
-- attention to those that ended badly, or have a sub session that did, with their sub sessions.
WITH st AS NOT MATERIALIZED (SELECT s.id,s.parent_id,
 (CASE WHEN coalesce(s.working_until>now(),false) OR EXISTS(SELECT 1 FROM pilot_messages w WHERE w.session_id=s.id AND w.state='waiting') THEN 'working'
  ELSE coalesce((SELECT CASE e.ending WHEN 'empty' THEN 'empty' WHEN 'stopped' THEN 'stopped' WHEN 'failed' THEN 'failed' WHEN 'declined' THEN 'failed'
     WHEN 'limit' THEN CASE WHEN s.parent_id IS NULL THEN 'failed' ELSE 'timed_out' END END
    FROM pilot_messages e WHERE e.session_id=s.id AND e.role='assistant' ORDER BY e.id DESC LIMIT 1),
   (SELECT CASE q.status WHEN 'running' THEN 'interrupted' ELSE q.status END FROM pilot_requests q
    WHERE q.session_id=s.id AND q.kind='answer' ORDER BY q.id DESC LIMIT 1),'done') END)::text AS state
 FROM pilot_sessions s WHERE s.person_id=sqlc.arg(actor)::uuid)
SELECT c.id,c.title,c.used_at,(c.archived_at IS NOT NULL)::boolean AS archived,c.surface,c.parent_id,
 coalesce(c.working_until>now(),false)::boolean AS working,
 (c.archived_at IS NULL AND coalesce(last.role='assistant' AND last.ending IN ('','cut_off') AND last.created_at>c.seen_at,false))::boolean AS unread,
 st.state,EXISTS(SELECT 1 FROM pilot_requests q WHERE q.session_id=c.id AND q.model_list='collector')::boolean AS collector,
 (SELECT o.origin FROM pilot_messages o WHERE o.session_id=root.id AND o.origin IS NOT NULL ORDER BY o.id LIMIT 1) AS origin
FROM pilot_sessions c JOIN person_roles m ON m.person_id=c.person_id JOIN st ON st.id=c.id
LEFT JOIN LATERAL (SELECT o.role,o.ending,o.created_at FROM pilot_messages o WHERE o.session_id=c.id ORDER BY o.id DESC LIMIT 1) last ON true
LEFT JOIN pilot_sessions up ON up.id=c.parent_id
JOIN pilot_sessions root ON root.id=coalesce(up.id,c.id)
WHERE c.person_id=sqlc.arg(actor)::uuid AND (c.title<>'' OR EXISTS(SELECT 1 FROM pilot_messages x WHERE x.session_id=c.id))
 AND (CASE WHEN sqlc.arg(sessions)::boolean THEN NOT (root.surface=ANY(sqlc.arg(web)::text[]) OR root.surface='summary' AND root.archived_at IS NULL)
  ELSE (root.surface=ANY(sqlc.arg(web)::text[]) OR root.surface='summary' AND root.archived_at IS NULL) AND (root.archived_at IS NOT NULL)=sqlc.arg(archived)::boolean END)
 AND (sqlc.arg(search)::text='' OR strpos(lower(c.title),lower(sqlc.arg(search)::text))>0)
 AND (sqlc.arg(surface)::text='' OR root.surface=sqlc.arg(surface)::text)
 AND (NOT sqlc.arg(attention)::boolean OR EXISTS(SELECT 1 FROM st x WHERE (x.id=root.id OR x.parent_id=root.id)
  AND x.state IN ('failed','empty','interrupted','timed_out')))
 AND (sqlc.narg(page_id)::uuid IS NULL OR c.page_id=sqlc.narg(page_id)::uuid)
 AND (sqlc.narg(used_before)::timestamptz IS NULL OR c.used_at<sqlc.narg(used_before)::timestamptz
  OR c.used_at=sqlc.narg(used_before)::timestamptz AND c.id>sqlc.narg(after_id)::uuid)
ORDER BY c.used_at DESC,c.id LIMIT 200;

-- name: SessionStatus :one
-- Whether any chat in the person's list is working or unread, by the rules of Sessions.
SELECT coalesce(bool_or(c.working_until>now()),false)::boolean AS working,
 coalesce(bool_or(last.role='assistant' AND last.ending IN ('','cut_off') AND last.created_at>c.seen_at),false)::boolean AS unread
FROM pilot_sessions c JOIN person_roles m ON m.person_id=c.person_id
LEFT JOIN LATERAL (SELECT o.role,o.ending,o.created_at FROM pilot_messages o WHERE o.session_id=c.id ORDER BY o.id DESC LIMIT 1) last ON true
WHERE c.person_id=sqlc.arg(actor)::uuid AND (c.title<>'' OR EXISTS(SELECT 1 FROM pilot_messages x WHERE x.session_id=c.id)) AND c.archived_at IS NULL;

-- name: SessionFilters :one
-- Whether any of the person's web chats is archived, and whether they have sessions in other places, which their
-- chat list can show instead, with the surfaces of those.
SELECT coalesce(bool_or(c.archived_at IS NOT NULL AND c.surface=ANY(sqlc.arg(web)::text[])),false)::boolean AS archived,
 coalesce(bool_or(coalesce(up.surface,c.surface)<>ALL(sqlc.arg(web)::text[])),false)::boolean AS sessions,
 coalesce(array_agg(DISTINCT coalesce(up.surface,c.surface)) FILTER (WHERE coalesce(up.surface,c.surface)<>ALL(sqlc.arg(web)::text[])),'{}')::text[] AS places
FROM pilot_sessions c LEFT JOIN pilot_sessions up ON up.id=c.parent_id WHERE c.person_id=sqlc.arg(actor)::uuid AND (c.title<>'' OR EXISTS(SELECT 1 FROM pilot_messages x WHERE x.session_id=c.id));

-- name: Session :one
-- A chat belongs to one person. Nobody else can open it, admins included.
-- It is locked when the person can no longer read a project whose content is in it.
SELECT c.id,c.title,c.scope,c.read_only,c.used_at,c.surface,c.research,c.parent_id,coalesce((SELECT up.title FROM pilot_sessions up WHERE up.id=c.parent_id),'')::text AS parent_title,c.model_id,c.effort,c.context_tokens,c.context_estimated,(c.archived_at IS NOT NULL)::boolean AS archived,coalesce(c.working_until>now(),false)::boolean AS working,coalesce(item.key,'')::text AS item,page.id AS page_id,coalesce(page.title,'')::text AS page_title,
 c.web,EXISTS(SELECT 1 FROM pilot_session_projects r WHERE r.session_id=c.id
  AND NOT coalesce((SELECT project_can(p.id,c.person_id,'project.read',false) FROM projects p WHERE p.id=r.project_id),false))::boolean AS locked,
 -- A sub session of the chat still answers, or is about to: its result comes into the chat when it ends.
 EXISTS(SELECT 1 FROM pilot_sessions s WHERE s.parent_id=c.id
  AND (s.working_until>now() OR EXISTS(SELECT 1 FROM pilot_messages w WHERE w.session_id=s.id AND w.state='waiting')))::boolean AS sub_working,
 ARRAY(SELECT p.key FROM pilot_session_projects r JOIN projects p ON p.id=r.project_id WHERE r.session_id=c.id ORDER BY p.key)::text[] AS read_projects
FROM pilot_sessions c JOIN person_roles m ON m.person_id=c.person_id
LEFT JOIN LATERAL (SELECT p.key || '-' || w.number AS key FROM work_items w JOIN projects p ON p.id=w.project_id
 WHERE w.id=c.item_id AND project_can(p.id,c.person_id,'project.read',false)) item ON true
LEFT JOIN wiki_pages page ON page.id=c.page_id AND page.deleted_at IS NULL AND (page.private_to IS NULL OR page.private_to=c.person_id) AND can(c.person_id,'wiki.read')
WHERE c.id=sqlc.arg(id)::uuid AND c.person_id=sqlc.arg(actor)::uuid;

-- name: ChangeSession :execrows
UPDATE pilot_sessions c SET title=coalesce(sqlc.narg(title)::text,c.title),read_only=coalesce(sqlc.narg(read_only)::boolean,c.read_only),
 archived_at=CASE WHEN sqlc.narg(archived)::boolean IS NULL THEN c.archived_at WHEN sqlc.narg(archived)::boolean THEN coalesce(c.archived_at,now()) END,
 scope=CASE WHEN sqlc.arg(set_scope)::boolean THEN sqlc.narg(scope)::uuid[] ELSE c.scope END
WHERE c.id=sqlc.arg(id)::uuid AND c.person_id=sqlc.arg(actor)::uuid
 AND (NOT sqlc.arg(set_scope)::boolean OR NOT EXISTS(SELECT 1 FROM unnest(sqlc.narg(scope)::uuid[]) x(id) LEFT JOIN projects p ON p.id=x.id
  WHERE p.id IS NULL OR NOT project_can(p.id,c.person_id,'project.read',false)));

-- name: DeleteSession :execrows
DELETE FROM pilot_sessions WHERE id=sqlc.arg(id)::uuid AND person_id=sqlc.arg(actor)::uuid;

-- name: StartWorking :exec
UPDATE pilot_sessions SET working_on=sqlc.arg(usage)::bigint,working_until=now()+interval '40 seconds' WHERE id=sqlc.arg(id)::uuid;

-- name: RenewAnswerLease :execrows
-- Nothing is kept after the person pressed Stop or deleted the chat.
UPDATE pilot_sessions SET working_until=now()+interval '40 seconds' WHERE id=sqlc.arg(id)::uuid AND working_on=sqlc.arg(usage)::bigint AND working_until IS NOT NULL;

-- name: EndWorking :exec
UPDATE pilot_sessions SET working_until=NULL WHERE id=sqlc.arg(id)::uuid AND working_on=sqlc.arg(usage)::bigint;

-- name: StopAnswer :execrows
UPDATE pilot_sessions SET working_until=NULL WHERE id=sqlc.arg(id)::uuid AND person_id=sqlc.arg(actor)::uuid;

-- name: TouchSession :exec
-- The person writing in an archived chat restores it. The message itself marks the chat used.
UPDATE pilot_sessions SET title=CASE WHEN title='' THEN sqlc.arg(title)::text ELSE title END,
 archived_at=CASE WHEN sqlc.arg(restore)::boolean THEN NULL ELSE archived_at END WHERE id=sqlc.arg(id)::uuid;

-- name: AddSessionProjects :exec
INSERT INTO pilot_session_projects(session_id,project_id) SELECT sqlc.arg(session_id)::uuid,p.id FROM projects p
WHERE p.key=ANY(sqlc.arg(keys)::text[]) ON CONFLICT DO NOTHING;

-- name: DiscardOldSessions :execrows
-- Web chats in use go after 90 days unused; archived ones and the sessions of other places after the days in
-- Pilot's settings instead. One that is still working stays.
DELETE FROM pilot_sessions WHERE id IN (SELECT id FROM pilot_sessions WHERE used_at<now()-interval '90 days'
 AND archived_at IS NULL AND surface=ANY(sqlc.arg(web)::text[]) AND coalesce(working_until<now(),true) LIMIT 100);

-- name: DiscardArchivedSessions :execrows
DELETE FROM pilot_sessions WHERE id IN (SELECT c.id FROM pilot_sessions c WHERE (c.archived_at IS NOT NULL OR c.surface<>ALL(sqlc.arg(web)::text[]))
 AND coalesce(c.working_until<now(),true)
 AND c.used_at<now()-make_interval(days => coalesce((SELECT a.archived_days FROM pilot_settings a),90)) LIMIT 100);

-- name: SetSessionModel :exec
UPDATE pilot_sessions SET model_id=sqlc.arg(model_id)::uuid,effort=sqlc.arg(effort)::text WHERE id=sqlc.arg(id)::uuid;

-- name: SetSessionResearch :exec
-- The last choice of research mode, which the chat's next message starts with.
UPDATE pilot_sessions SET research=sqlc.arg(research)::boolean WHERE id=sqlc.arg(id)::uuid;

-- name: SetSessionWeb :exec
-- Whether the chat may read the web from its next message on.
UPDATE pilot_sessions SET web=sqlc.arg(web)::boolean WHERE id=sqlc.arg(id)::uuid;

-- name: SetSessionContext :exec
-- What the chat's last call read, as the provider counted it.
UPDATE pilot_sessions SET context_tokens=sqlc.arg(tokens)::integer,context_estimated=false WHERE id=sqlc.arg(id)::uuid;

-- name: EstimateSessionContext :exec
UPDATE pilot_sessions SET context_tokens=sqlc.arg(tokens)::integer,context_estimated=true WHERE id=sqlc.arg(id)::uuid;

-- name: ClaimSession :many
-- Takes every message that waits in a session for one answer, unless an answer runs there. The session is marked
-- working while the answer runs, which keeps saying so (KeepSession) until it ends.
WITH open AS (SELECT c.id FROM pilot_sessions c WHERE c.id=sqlc.arg(id)::uuid AND (c.working_until IS NULL OR c.working_until<now())
  AND EXISTS(SELECT 1 FROM pilot_messages w WHERE w.session_id=c.id AND w.state='waiting') FOR UPDATE),
claimed AS (UPDATE pilot_sessions c SET working_until=now()+interval '90 seconds',working_on=NULL
 FROM open WHERE c.id=open.id RETURNING c.id)
SELECT m.id,m.text,m.origin,m.files FROM pilot_messages m JOIN claimed ON claimed.id=m.session_id WHERE m.state='waiting' ORDER BY m.id;

-- name: RenewSessionLease :execrows
-- None when the person stopped the answer.
UPDATE pilot_sessions SET working_until=now()+interval '90 seconds' WHERE id=sqlc.arg(id)::uuid AND working_until IS NOT NULL;

-- name: ReleaseSession :exec
UPDATE pilot_sessions SET working_until=NULL WHERE id=sqlc.arg(id)::uuid;

-- name: SessionAnswering :one
-- Whether an answer runs now in one of the person's sessions.
SELECT EXISTS(SELECT 1 FROM pilot_sessions c WHERE c.id=sqlc.arg(id)::uuid AND c.person_id=sqlc.arg(actor)::uuid AND c.working_until>now())::boolean;

-- name: AnsweringSession :one
-- A session as its answer runs: whose it is, its surface and its place.
-- A sub session reads with its own model when it has one.
SELECT c.id,c.person_id,c.surface,c.place,c.title,c.parent_id,c.model_id,c.effort,c.research,c.scope,c.read_only,c.place_key FROM pilot_sessions c WHERE c.id=sqlc.arg(id)::uuid;

-- name: NearbyExchanges :many
-- The person's last exchanges with Pilot at the places near a session, from their other sessions of the same surface:
-- the nearest place first, then the newest. A session is at a place when its key is the place's, or starts with it
-- and a slash. Each is what the person asked, what Pilot said last, and the work items it changed that they can still
-- read. A session that read a project the person can no longer read is left out.
WITH near AS (SELECT n.key,n.i FROM unnest(sqlc.arg(near)::text[]) WITH ORDINALITY AS n(key,i)),
asked AS (SELECT r.id,r.created_at,r.session_id,r.ended_at,
  (SELECT min(n.i) FROM near n WHERE c.place_key=n.key OR starts_with(c.place_key,n.key||'/')) AS nearness
 FROM pilot_requests r JOIN pilot_sessions c ON c.id=r.session_id
 WHERE c.person_id=sqlc.arg(actor)::uuid AND c.surface=sqlc.arg(surface)::text AND c.id<>sqlc.arg(current)::uuid AND c.parent_id IS NULL
  AND r.status='done' AND r.created_at>now()-make_interval(hours => sqlc.arg(hours)::integer)
  AND NOT EXISTS(SELECT 1 FROM pilot_session_projects s WHERE s.session_id=c.id
   AND NOT coalesce((SELECT project_can(p.id,c.person_id,'project.read',false) FROM projects p WHERE p.id=s.project_id),false)))
SELECT a.id,a.created_at,
 coalesce((SELECT string_agg(m.text,E'\n' ORDER BY m.id) FROM pilot_messages m WHERE m.request_id=a.id AND m.role='user' AND m.state='' AND m.text<>''),'')::text AS asked,
 coalesce((SELECT m.text FROM pilot_messages m WHERE m.request_id=a.id AND m.role='assistant' AND m.text<>'' ORDER BY m.id DESC LIMIT 1),'')::text AS said,
 coalesce((SELECT array_agg(DISTINCT p.key || '-' || w.number) FROM pilot_actions x JOIN work_items w ON w.id=x.item_id JOIN projects p ON p.id=w.project_id
  WHERE x.request_id=a.id AND x.status='applied' AND project_can(p.id,sqlc.arg(actor)::uuid,'project.read',false)),'{}')::text[] AS changed,
 EXISTS(SELECT 1 FROM pilot_messages m WHERE m.request_id=a.id AND m.role IN ('user','assistant') AND m.text<>'' AND m.audience='private')::boolean AS private,
 coalesce((SELECT array_agg(s.id::text||' · '||(CASE WHEN coalesce(s.working_until>now(),false) OR EXISTS(SELECT 1 FROM pilot_messages w WHERE w.session_id=s.id AND w.state='waiting') THEN 'working'
  WHEN (SELECT e.ending FROM pilot_messages e WHERE e.session_id=s.id AND e.role='assistant' ORDER BY e.id DESC LIMIT 1)='empty' THEN 'ended empty'
  ELSE coalesce((SELECT CASE q.status WHEN 'running' THEN 'interrupted' ELSE q.status END FROM pilot_requests q WHERE q.session_id=s.id ORDER BY q.id DESC LIMIT 1),'working') END)||' · '||s.title ORDER BY s.created_at) FROM pilot_sessions s
  WHERE s.parent_id=a.session_id AND s.created_at>=a.created_at AND s.created_at<=coalesce(a.ended_at,now())),'{}')::text[] AS subs
FROM asked a WHERE a.nearness IS NOT NULL
ORDER BY a.nearness,a.created_at DESC LIMIT sqlc.arg(max)::integer;

-- name: SearchSessions :many
-- What the person and Pilot said in the person's other sessions that matches any of the words, of the surfaces in
-- reach (all when none are given): those that match the most words first; among them the sessions at the places near
-- the current one, nearest first, then the others of its surface, then the rest, each newest first. A session that
-- read a project the person can no longer read is left out.
SELECT m.session_id,m.id,m.role,m.text,m.created_at,c.title,c.surface,(m.audience='private')::boolean AS private FROM pilot_messages m JOIN pilot_sessions c ON c.id=m.session_id
WHERE c.person_id=sqlc.arg(actor)::uuid AND c.id<>sqlc.arg(current)::uuid AND m.text<>'' AND m.state='' AND m.role IN ('user','assistant')
 AND (sqlc.narg(surfaces)::text[] IS NULL OR c.surface=ANY(sqlc.narg(surfaces)::text[]))
 AND to_tsvector('english',m.text) @@ replace(plainto_tsquery('english',sqlc.arg(query)::text)::text,'&','|')::tsquery
 AND NOT EXISTS(SELECT 1 FROM pilot_session_projects r WHERE r.session_id=c.id
  AND NOT coalesce((SELECT project_can(p.id,c.person_id,'project.read',false) FROM projects p WHERE p.id=r.project_id),false))
ORDER BY (SELECT count(*) FROM unnest(tsvector_to_array(to_tsvector('english',sqlc.arg(query)::text))) AS w(word)
  WHERE to_tsvector('english',m.text) @@ quote_literal(w.word)::tsquery) DESC,
 coalesce((SELECT min(n.i) FROM unnest(sqlc.arg(near)::text[]) WITH ORDINALITY AS n(key,i)
  WHERE c.place_key=n.key OR starts_with(c.place_key,n.key||'/')),CASE WHEN c.surface=sqlc.arg(surface)::text THEN 1000 ELSE 2000 END),
 m.created_at DESC LIMIT 20;

-- name: BusySubSessions :one
-- The person's sub sessions that answer or have a message waiting.
SELECT count(*)::integer AS busy FROM pilot_sessions c
WHERE c.person_id=sqlc.arg(actor)::uuid AND c.parent_id IS NOT NULL
 AND (c.working_until>now() OR EXISTS(SELECT 1 FROM pilot_messages m WHERE m.session_id=c.id AND m.state='waiting'));

-- name: PersonSubSession :one
-- A sub session the person started from a session of a surface in reach (all when none are given), with its state:
-- working, done, failed, ended empty, stopped or interrupted. Its task is the first message it was given.
SELECT s.id,s.title,s.parent_id,s.research,
 (CASE WHEN coalesce(s.working_until>now(),false) OR EXISTS(SELECT 1 FROM pilot_messages w WHERE w.session_id=s.id AND w.state='waiting') THEN 'working'
  WHEN (SELECT e.ending FROM pilot_messages e WHERE e.session_id=s.id AND e.role='assistant' ORDER BY e.id DESC LIMIT 1)='empty' THEN 'ended empty'
  ELSE coalesce((SELECT CASE q.status WHEN 'running' THEN 'interrupted' ELSE q.status END FROM pilot_requests q WHERE q.session_id=s.id ORDER BY q.id DESC LIMIT 1),'working') END)::text AS state,
 coalesce((SELECT m.text FROM pilot_messages m WHERE m.session_id=s.id AND m.role='user' AND m.text<>'' ORDER BY m.id LIMIT 1),'')::text AS task,
 coalesce((SELECT m.text FROM pilot_messages m WHERE m.session_id=s.id AND m.role='assistant' AND m.text<>'' ORDER BY m.id DESC LIMIT 1),'')::text AS answer
FROM pilot_sessions s JOIN pilot_sessions p ON p.id=s.parent_id
WHERE s.id=sqlc.arg(id)::uuid AND s.person_id=sqlc.arg(actor)::uuid AND (sqlc.narg(surfaces)::text[] IS NULL OR p.surface=ANY(sqlc.narg(surfaces)::text[]));

-- name: PersonSubSessions :many
-- The person's recent sub sessions from sessions of the surfaces in reach (all when none are given): those started at
-- the places near first, nearest first, then the newest, with their state and the start of their last answer.
SELECT s.id,s.title,s.created_at,
 (CASE WHEN coalesce(s.working_until>now(),false) OR EXISTS(SELECT 1 FROM pilot_messages w WHERE w.session_id=s.id AND w.state='waiting') THEN 'working'
  WHEN (SELECT e.ending FROM pilot_messages e WHERE e.session_id=s.id AND e.role='assistant' ORDER BY e.id DESC LIMIT 1)='empty' THEN 'ended empty'
  ELSE coalesce((SELECT CASE q.status WHEN 'running' THEN 'interrupted' ELSE q.status END FROM pilot_requests q WHERE q.session_id=s.id ORDER BY q.id DESC LIMIT 1),'working') END)::text AS state,
 left(coalesce((SELECT m.text FROM pilot_messages m WHERE m.session_id=s.id AND m.role='assistant' AND m.text<>'' ORDER BY m.id DESC LIMIT 1),''),300)::text AS answer
FROM pilot_sessions s JOIN pilot_sessions p ON p.id=s.parent_id
WHERE s.person_id=sqlc.arg(actor)::uuid AND (sqlc.narg(surfaces)::text[] IS NULL OR p.surface=ANY(sqlc.narg(surfaces)::text[]))
ORDER BY coalesce((SELECT min(n.i) FROM unnest(sqlc.arg(near)::text[]) WITH ORDINALITY AS n(key,i)
  WHERE p.place_key=n.key OR starts_with(p.place_key,n.key||'/')),1000),s.created_at DESC LIMIT sqlc.arg(max)::integer;

-- name: SetSubSession :exec
-- A sub session reads what its parent reads, with the model and title given.
UPDATE pilot_sessions c SET scope=p.scope,read_only=true,model_id=sqlc.narg(model_id)::uuid,effort=sqlc.arg(effort)::text,
 title=sqlc.arg(title)::text,web=p.web
FROM pilot_sessions p WHERE c.id=sqlc.arg(id)::uuid AND p.id=c.parent_id;

-- name: LockSubResults :exec
-- Locks the parent of sub sessions, so that two that end together post their results once. It is its own statement,
-- so that SubResultsToPost, which follows it, sees what the one before posted.
SELECT 1 FROM pilot_sessions WHERE id=sqlc.arg(parent)::uuid FOR UPDATE;

-- name: SubResultsToPost :many
-- The sub sessions a session started for one message, oldest first, whose results were not posted yet: whether each
-- still works, and the result it handed its parent. LockSubResults comes first. The one that ends now counts as ended, and so does one that handed its result while its answer still
-- closes. One that waits to start counts as working. One whose answer stopped without handing over a result, as on a
-- restart, is not waited for. The parent works while its answer that may open more of them still runs.
WITH parent AS (SELECT p.id,coalesce(p.working_until>now(),false)
  AND EXISTS(SELECT 1 FROM pilot_requests q WHERE q.session_id=p.id AND q.kind='answer' AND q.status='running') AS working
 FROM pilot_sessions p WHERE p.id=sqlc.arg(parent)::uuid)
SELECT c.id,c.title,c.place,parent.working::boolean AS parent_working,coalesce(r.id,0)::bigint AS request,
 (res.text IS NOT NULL)::boolean AS ended,coalesce(res.text,'')::text AS result,coalesce(r.private_context,false)::boolean AS private,
 (c.id<>sqlc.arg(ended)::uuid AND (EXISTS(SELECT 1 FROM pilot_messages w WHERE w.session_id=c.id AND w.state='waiting')
  OR res.text IS NULL AND (coalesce(c.working_until>now(),false) OR coalesce(r.status='running',false))))::boolean AS working
FROM parent JOIN pilot_sessions c ON c.parent_id=parent.id
LEFT JOIN LATERAL (SELECT q.id,q.status,q.delivered,q.private_context FROM pilot_requests q WHERE q.session_id=c.id AND q.kind='answer' ORDER BY q.id DESC LIMIT 1) r ON true
LEFT JOIN LATERAL (SELECT m.text FROM pilot_messages m WHERE m.session_id=parent.id AND m.role='reference' AND m.refers_session_id=c.id
  AND (r.id IS NULL OR m.created_at>=(SELECT q.created_at FROM pilot_requests q WHERE q.id=r.id)) ORDER BY m.id DESC LIMIT 1) res ON true
WHERE c.surface='sub' AND c.place IS NOT DISTINCT FROM sqlc.narg(place)::jsonb AND r.delivered IS NULL
 AND (r.id IS NOT NULL OR c.id=sqlc.arg(ended)::uuid OR res.text IS NULL)
 AND NOT EXISTS(SELECT 1 FROM pilot_requests k WHERE k.session_id=c.id AND k.model_list='collector')
ORDER BY c.created_at,c.id;

-- name: SetSessionPlace :exec
-- Where anything of a session that goes on belongs: the place of its latest message.
UPDATE pilot_sessions SET place=sqlc.narg(place)::jsonb WHERE id=sqlc.arg(id)::uuid AND sqlc.narg(place)::jsonb IS NOT NULL;

-- name: SessionFacts :many
-- How the person's sessions with the ids given stand, or the sub sessions of one, oldest first, and what each used.
-- State is working while an answer runs or a message waits; else how its last answer ended: done, empty (it wrote
-- nothing), failed, stopped, timed_out (a sub session whose minutes ran out) or interrupted (its app stopped). A
-- collector is a sub session that asked the collector list. Working is what its answer wrote last, while it runs.
SELECT s.id,s.title,s.surface,s.used_at,coalesce(last.created_at,s.created_at)::timestamptz AS started_at,last.ended_at,
 (CASE WHEN coalesce(s.working_until>now(),false) OR EXISTS(SELECT 1 FROM pilot_messages w WHERE w.session_id=s.id AND w.state='waiting') THEN 'working'
  ELSE coalesce((SELECT CASE e.ending WHEN 'empty' THEN 'empty' WHEN 'stopped' THEN 'stopped' WHEN 'failed' THEN 'failed' WHEN 'declined' THEN 'failed'
     WHEN 'limit' THEN CASE WHEN s.parent_id IS NULL THEN 'failed' ELSE 'timed_out' END END
    FROM pilot_messages e WHERE e.session_id=s.id AND e.role='assistant' ORDER BY e.id DESC LIMIT 1),
   (SELECT CASE q.status WHEN 'running' THEN 'interrupted' ELSE q.status END FROM pilot_requests q
    WHERE q.session_id=s.id AND q.kind='answer' ORDER BY q.id DESC LIMIT 1),'done') END)::text AS state,
 EXISTS(SELECT 1 FROM pilot_requests q WHERE q.session_id=s.id AND q.model_list='collector')::boolean AS collector,
 coalesce(last.model_list,'')::text AS role,coalesce(last.failure,'')::text AS failure,
 used.tokens,used.cost,coalesce(used.model,'')::text AS model,
 coalesce((SELECT m.text FROM pilot_messages m WHERE m.session_id=s.id AND m.role='user' AND m.text<>'' ORDER BY m.id LIMIT 1),'')::text AS task,
 left(coalesce((SELECT m.text FROM pilot_messages m WHERE m.session_id=s.id AND m.role='assistant' AND m.text<>'' ORDER BY m.id DESC LIMIT 1),''),300)::text AS answer,
 (SELECT count(*) FROM pilot_messages m WHERE m.session_id=s.id AND m.role='note')::integer AS notes,
 (SELECT m.origin FROM pilot_messages m WHERE m.session_id=s.id AND m.origin IS NOT NULL ORDER BY m.id LIMIT 1) AS origin,
 (CASE WHEN s.working_until>now() THEN (SELECT m.content FROM pilot_messages m WHERE m.session_id=s.id AND m.role='assistant' ORDER BY m.id DESC LIMIT 1) END)::json AS working
FROM pilot_sessions s
LEFT JOIN LATERAL (SELECT q.model_list,q.failure,q.created_at,q.ended_at FROM pilot_requests q
 WHERE q.session_id=s.id AND q.kind='answer' ORDER BY q.id DESC LIMIT 1) last ON true
LEFT JOIN LATERAL (SELECT coalesce(sum(u.input_tokens+u.output_tokens),0)::bigint AS tokens,coalesce(sum(u.cost),0)::double precision AS cost,
  (array_agg(u.model ORDER BY u.id DESC))[1]::text AS model
 FROM pilot_requests q JOIN pilot_request_calls c ON c.request_id=q.id JOIN ai_usage u ON u.id=c.usage_id WHERE q.session_id=s.id) used ON true
WHERE s.person_id=sqlc.arg(actor)::uuid AND (s.id=ANY(sqlc.arg(ids)::uuid[]) OR s.parent_id=sqlc.narg(parent)::uuid)
ORDER BY s.created_at,s.id;
