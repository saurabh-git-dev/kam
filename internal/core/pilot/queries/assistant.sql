-- name: AISettings :one
SELECT coalesce(a.enabled,false)::boolean AS enabled,EXISTS(SELECT 1 FROM ai_accounts v WHERE v.enabled)::boolean AS has_provider,
 -- An empty allowance is no limit. Unsaved says that nothing was saved yet, so a new row's allowances apply.
 a.person_daily_allowance,a.person_monthly_allowance,a.team_monthly_allowance,(a.one IS NULL)::boolean AS unsaved,
 coalesce(a.web_mode,'off')::text AS web_mode,coalesce(a.web_sites,'{}')::text[] AS web_sites,
 coalesce(a.chat_instructions,'')::text AS chat_instructions,coalesce(a.summary_instructions,'')::text AS summary_instructions,
 coalesce(a.archived_days,90)::integer AS archived_days
-- instance_settings always has its one row, so there is an answer before anything is saved.
FROM instance_settings i LEFT JOIN pilot_settings a ON true;

-- name: SetAIInstructions :exec
INSERT INTO pilot_settings(chat_instructions,summary_instructions) VALUES(sqlc.arg(chats)::text,sqlc.arg(summaries)::text)
ON CONFLICT(one) DO UPDATE SET chat_instructions=excluded.chat_instructions,summary_instructions=excluded.summary_instructions;

-- name: ConfigureAI :exec
INSERT INTO pilot_settings(enabled,person_daily_allowance,person_monthly_allowance,team_monthly_allowance,web_mode,web_sites,archived_days)
VALUES(sqlc.arg(enabled)::boolean,sqlc.narg(person_daily_allowance)::double precision,sqlc.narg(person_monthly_allowance)::double precision,
 sqlc.narg(team_monthly_allowance)::double precision,
 coalesce(sqlc.narg(web_mode)::text,'off'),coalesce(sqlc.narg(web_sites)::text[],'{}'),
 coalesce(sqlc.narg(archived_days)::integer,90))
ON CONFLICT(one) DO UPDATE SET enabled=excluded.enabled,person_daily_allowance=excluded.person_daily_allowance,
 person_monthly_allowance=excluded.person_monthly_allowance,team_monthly_allowance=excluded.team_monthly_allowance,
 web_mode=coalesce(sqlc.narg(web_mode)::text,pilot_settings.web_mode),web_sites=coalesce(sqlc.narg(web_sites)::text[],pilot_settings.web_sites),
 archived_days=coalesce(sqlc.narg(archived_days)::integer,pilot_settings.archived_days);

-- name: AIProjects :many
-- allowed is the mode that holds: the project's own, at most the highest one the team allows.
SELECT p.id,p.key,p.name,coalesce(a.mode,'propose')::text AS mode,
 (CASE WHEN coalesce(a.mode,'propose') IN ('off','read') THEN coalesce(a.mode,'propose') ELSE (ARRAY['read','propose','act'])[least(array_position(ARRAY['read','propose','act'],coalesce(a.mode,'propose')),
  array_position(ARRAY['read','propose','act'],coalesce((SELECT t.highest_mode FROM pilot_settings t),'act')))] END)::text AS allowed,
 project_can(p.id,sqlc.arg(actor)::uuid,'project.manage')::boolean AS can_manage,
 project_can(p.id,sqlc.arg(actor)::uuid,'items.write')::boolean AS can_edit,coalesce(a.read_files,false)::boolean AS read_files,coalesce(a.read_code,false)::boolean AS read_code,coalesce(a.read_source,false)::boolean AS read_source,
 coalesce(a.in_comments,true)::boolean AS in_comments,(p.archived_at IS NOT NULL)::boolean AS archived
FROM projects p LEFT JOIN pilot_project_settings a ON a.project_id=p.id
WHERE project_can(p.id,sqlc.arg(actor)::uuid,'project.read')
ORDER BY p.name,p.key;

-- name: AIPeople :many
-- Only people this person already sees elsewhere: in their projects, or in the list for wiki comments.
SELECT x.id,x.name FROM people x WHERE x.active AND NOT x.machine AND x.name<>'' AND (
 EXISTS(SELECT 1 FROM projects p WHERE project_can(p.id,sqlc.arg(actor)::uuid,'project.read')
  AND (EXISTS(SELECT 1 FROM project_members pm WHERE pm.project_id=p.id AND pm.person_id=x.id)
   OR EXISTS(SELECT 1 FROM item_assignees a JOIN work_items w ON w.id=a.item_id WHERE w.project_id=p.id AND a.person_id=x.id)))
 OR EXISTS(SELECT 1 FROM members m WHERE m.person_id=x.id) AND can(sqlc.arg(actor)::uuid,'wiki.write'))
ORDER BY lower(x.name),x.id;

-- name: SetAIProject :execrows
INSERT INTO pilot_project_settings(project_id,mode,read_files,read_code,read_source,in_comments)
SELECT p.id,coalesce(sqlc.narg(mode)::text,'propose'),coalesce(sqlc.narg(read_files)::boolean,false),coalesce(sqlc.narg(read_code)::boolean,false),coalesce(sqlc.narg(read_source)::boolean,false),
 coalesce(sqlc.narg(in_comments)::boolean,true) FROM projects p
WHERE p.key=sqlc.arg(key)::text
 AND project_can(p.id,sqlc.arg(actor)::uuid,'project.manage')
ON CONFLICT(project_id) DO UPDATE SET mode=coalesce(sqlc.narg(mode)::text,pilot_project_settings.mode),
 read_files=coalesce(sqlc.narg(read_files)::boolean,pilot_project_settings.read_files),read_code=coalesce(sqlc.narg(read_code)::boolean,pilot_project_settings.read_code),read_source=coalesce(sqlc.narg(read_source)::boolean,pilot_project_settings.read_source),
 in_comments=coalesce(sqlc.narg(in_comments)::boolean,pilot_project_settings.in_comments);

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

-- name: LockAISettings :one
-- Serializes the start of requests, so two at the same time cannot both pass a rule. Only while AI is on.
SELECT person_daily_allowance,person_monthly_allowance,team_monthly_allowance,sessions_at_once FROM pilot_settings a
WHERE a.enabled AND EXISTS(SELECT 1 FROM ai_accounts v WHERE v.enabled) FOR UPDATE OF a;

-- name: Allowances :one
-- The same without waiting, for a check while an answer is written. No row means AI was turned off.
SELECT person_daily_allowance,person_monthly_allowance,team_monthly_allowance FROM pilot_settings a
WHERE a.enabled AND EXISTS(SELECT 1 FROM ai_accounts v WHERE v.enabled);

-- name: SummaryChat :one
-- The person's latest summary of an item or a project, in the chat it was written in. Only while they can still read
-- it.
SELECT c.id,m.summary,m.source_hash,m.created_at FROM pilot_sessions c
JOIN projects p ON p.id=coalesce((SELECT w.project_id FROM work_items w WHERE w.id=c.item_id),c.scope[1])
JOIN LATERAL (SELECT o.summary,o.source_hash,o.created_at FROM pilot_messages o
 WHERE o.session_id=c.id AND o.role='assistant' AND o.summary IS NOT NULL ORDER BY o.id DESC LIMIT 1) m ON true
WHERE c.person_id=sqlc.arg(actor)::uuid AND c.surface='summary' AND p.key=sqlc.arg(key)::text
 AND (c.item_id=sqlc.narg(item_id)::uuid OR sqlc.narg(item_id)::uuid IS NULL AND c.item_id IS NULL AND cardinality(c.scope)=1)
 AND project_can(p.id,sqlc.arg(actor)::uuid,'project.read')
ORDER BY m.created_at DESC,c.id LIMIT 1;

-- name: AddAISummary :one
-- A message is what makes a chat used, and orders the list.
WITH added AS (INSERT INTO pilot_messages(session_id,role,content,summary,source_hash)
 VALUES(sqlc.arg(session_id)::uuid,'assistant',sqlc.arg(content)::json,sqlc.arg(summary)::jsonb,sqlc.narg(source_hash)::bytea)
 RETURNING session_id,created_at),
used AS (UPDATE pilot_sessions SET used_at=now() WHERE id IN (SELECT session_id FROM added))
SELECT created_at FROM added;

-- name: OpenedAIChat :exec
-- Opening a chat clears its unread mark. It neither moves the chat in the list nor keeps it from being cleaned up.
UPDATE pilot_sessions SET seen_at=now()
WHERE id=sqlc.arg(id)::uuid AND person_id=sqlc.arg(actor)::uuid;

-- name: AIItem :one
SELECT w.id,p.key AS project_key,w.number,w.title,w.description,w.priority,st.name AS state,st.icon AS state_icon,st.state_group,
 coalesce(w.start_date::text,'')::text AS start_date,coalesce(w.due_date::text,'')::text AS due_date,assignee_names(w.id)::text AS assignees,
 coalesce((SELECT string_agg(l.name,', ' ORDER BY l.position,l.name) FROM item_labels il JOIN labels l ON l.id=il.label_id WHERE il.item_id=w.id),'')::text AS labels,
 coalesce(m.name,'')::text AS module,coalesce(c.name,'')::text AS cycle,w.created_at,(w.archived_at IS NOT NULL)::boolean AS archived
FROM work_items w JOIN projects p ON p.id=w.project_id JOIN project_states st ON st.id=w.state_id
LEFT JOIN modules m ON m.id=w.module_id LEFT JOIN cycles c ON c.id=w.cycle_id
WHERE (p.key=sqlc.arg(key)::text AND w.id=sqlc.narg(item_id)::uuid OR w.id=item_by_key(sqlc.arg(key)::text,sqlc.narg(number)::bigint))
 AND project_can(p.id,sqlc.arg(actor)::uuid,'project.read');

-- name: AIItemRelations :many
-- Only parent and blocking links to a hidden project are listed, by key alone, as on the board.
SELECT r.kind,(r.source_id=anchor.id)::boolean AS outgoing,other.key AS project_key,w.number,seen.readable::boolean AS readable,
 (other.id=home.id)::boolean AS same_project,
 (CASE WHEN seen.readable THEN w.title ELSE '' END)::text AS title,(CASE WHEN seen.readable THEN st.name ELSE '' END)::text AS state
FROM work_items anchor JOIN projects home ON home.id=anchor.project_id
JOIN item_relations r ON anchor.id IN (r.source_id,r.target_id)
JOIN work_items w ON w.id=CASE WHEN r.source_id=anchor.id THEN r.target_id ELSE r.source_id END
JOIN project_states st ON st.id=w.state_id JOIN projects other ON other.id=w.project_id
CROSS JOIN LATERAL (SELECT project_can(other.id,sqlc.arg(actor)::uuid,'project.read') AS readable) seen
WHERE home.key=sqlc.arg(key)::text AND anchor.id=sqlc.arg(item_id)::uuid
 AND (seen.readable OR r.kind IN ('parent','blocks'))
 AND project_can(home.id,sqlc.arg(actor)::uuid,'project.read')
ORDER BY r.kind,other.key,w.number;

-- name: AIListItems :many
SELECT p.key AS project_key,w.number,w.title,st.name AS state,st.icon AS state_icon,w.priority,coalesce(w.due_date::text,'')::text AS due_date,
 assignee_names(w.id)::text AS assignees,count(*) OVER()::bigint AS total
FROM work_items w JOIN projects p ON p.id=w.project_id JOIN project_states st ON st.id=w.state_id
WHERE p.key=ANY(sqlc.arg(keys)::text[]) AND w.archived_at IS NULL
 AND project_can(p.id,sqlc.arg(actor)::uuid,'project.read')
 AND (sqlc.arg(state_group)::text='any' OR st.state_group=sqlc.arg(state_group)::text
  OR sqlc.arg(state_group)::text='open' AND st.state_group NOT IN ('completed','cancelled'))
 AND (sqlc.arg(due)::text='any' OR sqlc.arg(due)::text='overdue' AND w.due_date<today(sqlc.arg(actor)::uuid)
  OR sqlc.arg(due)::text='next_7_days' AND w.due_date BETWEEN today(sqlc.arg(actor)::uuid) AND today(sqlc.arg(actor)::uuid)+7)
 AND (NOT sqlc.arg(unassigned)::boolean OR NOT EXISTS(SELECT 1 FROM item_assignees a WHERE a.item_id=w.id))
 AND (NOT sqlc.arg(mine)::boolean OR EXISTS(SELECT 1 FROM item_assignees a WHERE a.item_id=w.id AND a.person_id=sqlc.arg(actor)::uuid))
 AND (sqlc.arg(assignee)::text='' OR EXISTS(SELECT 1 FROM item_assignees a JOIN people x ON x.id=a.person_id
  WHERE a.item_id=w.id AND (x.id::text=lower(sqlc.arg(assignee)::text) OR lower(x.name)=lower(sqlc.arg(assignee)::text))))
 AND (sqlc.arg(module)::text='' OR EXISTS(SELECT 1 FROM modules m WHERE m.id=w.module_id AND lower(m.name)=lower(sqlc.arg(module)::text)))
 AND (sqlc.arg(cycle)::text='' OR EXISTS(SELECT 1 FROM cycles c WHERE c.id=w.cycle_id
  AND (lower(c.name)=lower(sqlc.arg(cycle)::text) OR sqlc.arg(cycle)::text='current' AND today(sqlc.arg(actor)::uuid) BETWEEN c.starts_on AND c.ends_on)))
 AND (NOT sqlc.arg(blocked)::boolean
  OR EXISTS(SELECT 1 FROM item_labels il JOIN labels l ON l.id=il.label_id WHERE il.item_id=w.id AND l.default_key='blocked')
  OR EXISTS(SELECT 1 FROM item_relations r JOIN work_items b ON b.id=r.source_id JOIN project_states bs ON bs.id=b.state_id
   WHERE r.target_id=w.id AND r.kind='blocks' AND b.archived_at IS NULL AND bs.state_group NOT IN ('completed','cancelled')))
 AND (sqlc.narg(changed_since)::timestamptz IS NULL OR w.updated_at>sqlc.narg(changed_since)::timestamptz)
ORDER BY w.due_date NULLS LAST,array_position(ARRAY['urgent','high','medium','low','none'],w.priority),p.key,w.number
LIMIT sqlc.arg(max_rows)::int;

-- name: AIModules :many
SELECT m.name,count(w.id) FILTER (WHERE st.state_group NOT IN ('completed','cancelled'))::bigint AS open,
 count(w.id) FILTER (WHERE st.state_group='completed')::bigint AS completed
FROM modules m JOIN projects p ON p.id=m.project_id
LEFT JOIN work_items w ON w.module_id=m.id AND w.archived_at IS NULL LEFT JOIN project_states st ON st.id=w.state_id
WHERE p.key=sqlc.arg(key)::text
 AND project_can(p.id,sqlc.arg(actor)::uuid,'project.read')
GROUP BY m.id,m.name ORDER BY m.name;

-- name: AIProjectCounts :one
SELECT p.name,
 count(w.id) FILTER (WHERE st.state_group='backlog')::bigint AS backlog,count(w.id) FILTER (WHERE st.state_group='unstarted')::bigint AS unstarted,
 count(w.id) FILTER (WHERE st.state_group='started')::bigint AS started,count(w.id) FILTER (WHERE st.state_group='completed')::bigint AS completed,
 count(w.id) FILTER (WHERE st.state_group='cancelled')::bigint AS cancelled,
 count(w.id) FILTER (WHERE w.created_at>now()-interval '7 days')::bigint AS created_this_week,
 count(w.id) FILTER (WHERE st.state_group='completed' AND EXISTS(SELECT 1 FROM item_activities a WHERE a.item_id=w.id AND a.field='state'
  AND a.new_value=w.state_id::text AND a.at>now()-interval '7 days'))::bigint AS completed_this_week
FROM projects p LEFT JOIN work_items w ON w.project_id=p.id AND w.archived_at IS NULL LEFT JOIN project_states st ON st.id=w.state_id
WHERE p.key=sqlc.arg(key)::text
 AND project_can(p.id,sqlc.arg(actor)::uuid,'project.read')
GROUP BY p.id,p.name;

-- name: AIProjectChanges :many
SELECT w.number,w.title,u.name AS actor,s.name AS state,a.at
FROM item_activities a JOIN work_items w ON w.id=a.item_id JOIN projects p ON p.id=w.project_id JOIN people u ON u.id=a.actor
JOIN project_states s ON s.project_id=p.id AND s.id::text=a.new_value
WHERE a.field='state' AND a.at>now()-interval '7 days' AND w.archived_at IS NULL AND p.key=sqlc.arg(key)::text
 AND project_can(p.id,sqlc.arg(actor)::uuid,'project.read')
ORDER BY a.at DESC,a.id DESC LIMIT 40;

-- name: CreateAIChat :one
-- Only projects the person can read can be in the scope, and only an item in one of them can be its subject.
INSERT INTO pilot_sessions(person_id,scope,item_id,read_only,page_id,surface,research,archived_at,place_key,place,parent_id)
SELECT m.person_id,sqlc.narg(scope)::uuid[],sqlc.narg(item_id)::uuid,sqlc.arg(read_only)::boolean,sqlc.narg(page_id)::uuid,sqlc.arg(surface)::text,
 sqlc.arg(research)::boolean,CASE WHEN sqlc.arg(archived)::boolean THEN now() END,sqlc.arg(place_key)::text,sqlc.narg(place)::jsonb,sqlc.narg(parent_id)::uuid FROM members m
WHERE m.person_id=sqlc.arg(actor)::uuid
 AND NOT EXISTS(SELECT 1 FROM unnest(sqlc.narg(scope)::uuid[]) x(id) LEFT JOIN projects p ON p.id=x.id
  WHERE p.id IS NULL OR NOT project_can(p.id,m.person_id,'project.read'))
 AND (sqlc.narg(item_id)::uuid IS NULL OR EXISTS(SELECT 1 FROM work_items w JOIN projects p ON p.id=w.project_id
  WHERE w.id=sqlc.narg(item_id)::uuid AND project_can(p.id,m.person_id,'project.read')))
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
  AND NOT coalesce((SELECT project_can(p.id,c.person_id,'project.read') FROM projects p WHERE p.id=r.project_id),false))
ORDER BY c.used_at DESC,c.id LIMIT 1;

-- name: AIChats :many
-- A chat shows once it has a title or a message; one without a title shows as Unknown. Pilot Chat lists the web
-- chats, in use or archived, and summaries someone continued; Pilot Sessions lists the sessions of every other place.
-- A sub session is listed with the session that opened it, whichever list that is in.
-- Unread is an answer since the chat was last opened. One that was stopped or failed is none, and an archived chat,
-- such as a summary, was read where it was asked for.
-- State is how each stands, as SessionFacts says it. Place narrows the list to the sessions of one surface, and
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
FROM pilot_sessions c JOIN members m ON m.person_id=c.person_id JOIN st ON st.id=c.id
LEFT JOIN LATERAL (SELECT o.role,o.ending,o.created_at FROM pilot_messages o WHERE o.session_id=c.id ORDER BY o.id DESC LIMIT 1) last ON true
LEFT JOIN pilot_sessions up ON up.id=c.parent_id
JOIN pilot_sessions root ON root.id=coalesce(up.id,c.id)
WHERE c.person_id=sqlc.arg(actor)::uuid AND (c.title<>'' OR EXISTS(SELECT 1 FROM pilot_messages x WHERE x.session_id=c.id))
 AND (CASE WHEN sqlc.arg(sessions)::boolean THEN NOT (root.surface=ANY(sqlc.arg(web)::text[]) OR root.surface='summary' AND root.archived_at IS NULL)
  ELSE (root.surface=ANY(sqlc.arg(web)::text[]) OR root.surface='summary' AND root.archived_at IS NULL) AND (root.archived_at IS NOT NULL)=sqlc.arg(archived)::boolean END)
 AND (sqlc.arg(search)::text='' OR strpos(lower(c.title),lower(sqlc.arg(search)::text))>0)
 AND (sqlc.arg(place)::text='' OR root.surface=sqlc.arg(place)::text)
 AND (NOT sqlc.arg(attention)::boolean OR EXISTS(SELECT 1 FROM st x WHERE (x.id=root.id OR x.parent_id=root.id)
  AND x.state IN ('failed','empty','interrupted','timed_out')))
 AND (sqlc.narg(page_id)::uuid IS NULL OR c.page_id=sqlc.narg(page_id)::uuid)
 AND (sqlc.narg(used_before)::timestamptz IS NULL OR c.used_at<sqlc.narg(used_before)::timestamptz
  OR c.used_at=sqlc.narg(used_before)::timestamptz AND c.id>sqlc.narg(after_id)::uuid)
ORDER BY c.used_at DESC,c.id LIMIT 200;

-- name: AIChatNews :one
-- Whether any chat in the person's list is working or unread, by the rules of AIChats.
SELECT coalesce(bool_or(c.working_until>now()),false)::boolean AS working,
 coalesce(bool_or(last.role='assistant' AND last.ending IN ('','cut_off') AND last.created_at>c.seen_at),false)::boolean AS unread
FROM pilot_sessions c JOIN members m ON m.person_id=c.person_id
LEFT JOIN LATERAL (SELECT o.role,o.ending,o.created_at FROM pilot_messages o WHERE o.session_id=c.id ORDER BY o.id DESC LIMIT 1) last ON true
WHERE c.person_id=sqlc.arg(actor)::uuid AND (c.title<>'' OR EXISTS(SELECT 1 FROM pilot_messages x WHERE x.session_id=c.id)) AND c.archived_at IS NULL;

-- name: AIChatFilters :one
-- Whether any of the person's web chats is archived, and whether they have sessions in other places, which their
-- chat list can show instead, with the surfaces of those.
SELECT coalesce(bool_or(c.archived_at IS NOT NULL AND c.surface=ANY(sqlc.arg(web)::text[])),false)::boolean AS archived,
 coalesce(bool_or(coalesce(up.surface,c.surface)<>ALL(sqlc.arg(web)::text[])),false)::boolean AS sessions,
 coalesce(array_agg(DISTINCT coalesce(up.surface,c.surface)) FILTER (WHERE coalesce(up.surface,c.surface)<>ALL(sqlc.arg(web)::text[])),'{}')::text[] AS places
FROM pilot_sessions c LEFT JOIN pilot_sessions up ON up.id=c.parent_id WHERE c.person_id=sqlc.arg(actor)::uuid AND (c.title<>'' OR EXISTS(SELECT 1 FROM pilot_messages x WHERE x.session_id=c.id));

-- name: AIChat :one
-- A chat belongs to one person. Nobody else can open it, admins included.
-- It is locked when the person can no longer read a project whose content is in it.
SELECT c.id,c.title,c.scope,c.read_only,c.used_at,c.surface,c.research,c.parent_id,coalesce((SELECT up.title FROM pilot_sessions up WHERE up.id=c.parent_id),'')::text AS parent_title,c.model_id,c.effort,c.context_tokens,c.context_estimated,(c.archived_at IS NOT NULL)::boolean AS archived,coalesce(c.working_until>now(),false)::boolean AS working,coalesce(item.key,'')::text AS item,page.id AS page_id,coalesce(page.title,'')::text AS page_title,
 c.web,EXISTS(SELECT 1 FROM pilot_session_projects r WHERE r.session_id=c.id
  AND NOT coalesce((SELECT project_can(p.id,c.person_id,'project.read') FROM projects p WHERE p.id=r.project_id),false))::boolean AS locked,
 -- A sub session of the chat still answers, or is about to: its result comes into the chat when it ends.
 EXISTS(SELECT 1 FROM pilot_sessions s WHERE s.parent_id=c.id
  AND (s.working_until>now() OR EXISTS(SELECT 1 FROM pilot_messages w WHERE w.session_id=s.id AND w.state='waiting')))::boolean AS sub_working,
 ARRAY(SELECT p.key FROM pilot_session_projects r JOIN projects p ON p.id=r.project_id WHERE r.session_id=c.id ORDER BY p.key)::text[] AS read_projects
FROM pilot_sessions c JOIN members m ON m.person_id=c.person_id
LEFT JOIN LATERAL (SELECT p.key || '-' || w.number AS key FROM work_items w JOIN projects p ON p.id=w.project_id
 WHERE w.id=c.item_id AND project_can(p.id,c.person_id,'project.read')) item ON true
LEFT JOIN wiki_pages page ON page.id=c.page_id AND page.deleted_at IS NULL AND (page.private_to IS NULL OR page.private_to=c.person_id) AND can(c.person_id,'wiki.read')
WHERE c.id=sqlc.arg(id)::uuid AND c.person_id=sqlc.arg(actor)::uuid;

-- name: ChangeAIChat :execrows
UPDATE pilot_sessions c SET title=coalesce(sqlc.narg(title)::text,c.title),read_only=coalesce(sqlc.narg(read_only)::boolean,c.read_only),
 archived_at=CASE WHEN sqlc.narg(archived)::boolean IS NULL THEN c.archived_at WHEN sqlc.narg(archived)::boolean THEN coalesce(c.archived_at,now()) END,
 scope=CASE WHEN sqlc.arg(set_scope)::boolean THEN sqlc.narg(scope)::uuid[] ELSE c.scope END
WHERE c.id=sqlc.arg(id)::uuid AND c.person_id=sqlc.arg(actor)::uuid
 AND (NOT sqlc.arg(set_scope)::boolean OR NOT EXISTS(SELECT 1 FROM unnest(sqlc.narg(scope)::uuid[]) x(id) LEFT JOIN projects p ON p.id=x.id
  WHERE p.id IS NULL OR NOT project_can(p.id,c.person_id,'project.read')));

-- name: DeleteAIChat :execrows
DELETE FROM pilot_sessions WHERE id=sqlc.arg(id)::uuid AND person_id=sqlc.arg(actor)::uuid;

-- name: AIMessages :many
-- Sub is the sub session whose result a reference message keeps.
SELECT m.id,m.role,m.content,m.ending,m.created_at,m.covers_id,m.request_id,m.state,r.good,coalesce(r.reason,'')::text AS reason,coalesce(r.note,'')::text AS note,
 coalesce((SELECT s.id::text FROM pilot_sessions s WHERE s.id=m.refers_session_id AND s.parent_id=m.session_id),'')::text AS sub
FROM pilot_messages m JOIN pilot_sessions c ON c.id=m.session_id LEFT JOIN pilot_ratings r ON r.message_id=m.id
WHERE c.id=sqlc.arg(session_id)::uuid AND c.person_id=sqlc.arg(actor)::uuid AND m.role<>'note'
-- A summary comes right after the last message it stands for, also when it was written later, during an answer.
ORDER BY coalesce(m.covers_id,m.id),m.id;

-- name: RateAnswer :execrows
-- Only the person who asked can rate, and the rating does not say who that is.
INSERT INTO pilot_ratings(message_id,good,reason,note)
SELECT m.id,sqlc.arg(good)::boolean,sqlc.arg(reason)::text,sqlc.arg(note)::text FROM pilot_messages m JOIN pilot_sessions c ON c.id=m.session_id
WHERE m.id=sqlc.arg(message)::bigint AND m.role='assistant' AND c.id=sqlc.arg(chat)::uuid AND c.person_id=sqlc.arg(actor)::uuid
ON CONFLICT(message_id) DO UPDATE SET good=excluded.good,reason=excluded.reason,note=excluded.note;

-- name: UnrateAnswer :exec
DELETE FROM pilot_ratings r USING pilot_messages m,pilot_sessions c
WHERE r.message_id=m.id AND c.id=m.session_id AND m.id=sqlc.arg(message)::bigint AND c.id=sqlc.arg(chat)::uuid AND c.person_id=sqlc.arg(actor)::uuid;

-- name: AddAIMessage :exec
-- A message of Pilot names the request that wrote it. A message, the person's or Pilot's, is what makes a chat used,
-- and orders the list.
-- A person's message keeps where it was written, in the words of the provider that handed it over.
-- In a comment's session, what is written for the comment is public; everything else is private.
WITH added AS (INSERT INTO pilot_messages(session_id,role,content,ending,request_id,origin,text,audience)
 VALUES(sqlc.arg(session_id)::uuid,sqlc.arg(role)::text,sqlc.arg(content)::json,sqlc.arg(ending)::text,sqlc.narg(request_id)::bigint,sqlc.narg(origin)::jsonb,
  sqlc.arg(text)::text,coalesce(nullif(sqlc.arg(audience)::text,''),'private'))
 RETURNING session_id)
UPDATE pilot_sessions SET used_at=now() WHERE id IN (SELECT session_id FROM added);

-- name: StartWorking :exec
UPDATE pilot_sessions SET working_on=sqlc.arg(usage)::bigint,working_until=now()+interval '40 seconds' WHERE id=sqlc.arg(id)::uuid;

-- name: KeepWorking :execrows
-- Nothing is kept after the person pressed Stop or deleted the chat.
UPDATE pilot_sessions SET working_until=now()+interval '40 seconds' WHERE id=sqlc.arg(id)::uuid AND working_on=sqlc.arg(usage)::bigint AND working_until IS NOT NULL;

-- name: EndWorking :exec
UPDATE pilot_sessions SET working_until=NULL WHERE id=sqlc.arg(id)::uuid AND working_on=sqlc.arg(usage)::bigint;

-- name: StopAnswer :execrows
UPDATE pilot_sessions SET working_until=NULL WHERE id=sqlc.arg(id)::uuid AND person_id=sqlc.arg(actor)::uuid;

-- name: TouchAIChat :exec
-- The person writing in an archived chat restores it. The message itself marks the chat used.
UPDATE pilot_sessions SET title=CASE WHEN title='' THEN sqlc.arg(title)::text ELSE title END,
 archived_at=CASE WHEN sqlc.arg(restore)::boolean THEN NULL ELSE archived_at END WHERE id=sqlc.arg(id)::uuid;

-- name: DropUnfinishedAnswer :exec
-- An answer that ended early, from its first message on, so a retry answers the same question. Zero drops nothing.
DELETE FROM pilot_messages d WHERE d.session_id=sqlc.arg(session_id)::uuid AND sqlc.arg(first)::bigint>0 AND d.id>=sqlc.arg(first)::bigint;

-- name: LastMessage :one
SELECT coalesce(max(id),0)::bigint FROM pilot_messages WHERE session_id=sqlc.arg(session_id)::uuid;

-- name: NoteChatProjects :exec
INSERT INTO pilot_session_projects(session_id,project_id) SELECT sqlc.arg(session_id)::uuid,p.id FROM projects p
WHERE p.key=ANY(sqlc.arg(keys)::text[]) ON CONFLICT DO NOTHING;

-- name: DiscardOldChats :execrows
-- Web chats in use go after 90 days unused; archived ones and the sessions of other places after the days in
-- Pilot's settings instead. One that is still working stays.
DELETE FROM pilot_sessions WHERE id IN (SELECT id FROM pilot_sessions WHERE used_at<now()-interval '90 days'
 AND archived_at IS NULL AND surface=ANY(sqlc.arg(web)::text[]) AND coalesce(working_until<now(),true) LIMIT 100);

-- name: DiscardArchivedChats :execrows
DELETE FROM pilot_sessions WHERE id IN (SELECT c.id FROM pilot_sessions c WHERE (c.archived_at IS NOT NULL OR c.surface<>ALL(sqlc.arg(web)::text[]))
 AND coalesce(c.working_until<now(),true)
 AND c.used_at<now()-make_interval(days => coalesce((SELECT a.archived_days FROM pilot_settings a),90)) LIMIT 100);

-- name: ItemToChange :one
SELECT w.id,w.number,p.key AS project_key,p.id AS project_id,w.title,w.description,w.priority,w.state_id,st.name AS state,
 coalesce(w.start_date::text,'')::text AS start_date,coalesce(w.due_date::text,'')::text AS due_date,
 w.module_id,coalesce(m.name,'')::text AS module,w.cycle_id,coalesce(c.name,'')::text AS cycle,(w.archived_at IS NOT NULL)::boolean AS archived,
 ARRAY(SELECT a.person_id FROM item_assignees a WHERE a.item_id=w.id ORDER BY a.person_id)::uuid[] AS assignees,
 ARRAY(SELECT l.label_id FROM item_labels l WHERE l.item_id=w.id ORDER BY l.label_id)::uuid[] AS labels,
 h.target_id AS parent_id
FROM work_items w JOIN projects p ON p.id=w.project_id JOIN project_states st ON st.id=w.state_id
LEFT JOIN modules m ON m.id=w.module_id LEFT JOIN cycles c ON c.id=w.cycle_id LEFT JOIN pilot_project_settings a ON a.project_id=p.id
LEFT JOIN item_relations h ON h.source_id=w.id AND h.kind='parent'
WHERE (p.key=sqlc.arg(key)::text AND w.id=sqlc.narg(item_id)::uuid OR w.id=item_by_key(sqlc.arg(key)::text,sqlc.narg(number)::bigint))
 AND coalesce(a.mode,'propose') IN ('propose','act') AND coalesce((SELECT t.highest_mode FROM pilot_settings t),'act')<>'read'
 AND project_can(p.id,sqlc.arg(actor)::uuid,'items.write')
FOR UPDATE OF w;

-- name: AIMembers :many
-- The people who can be assigned and mentioned in a project, as in ChangeChoices, for everyone who can open it.
SELECT u.id,u.name FROM projects p JOIN project_members pm ON pm.project_id=p.id JOIN people u ON u.id=pm.person_id AND u.active AND NOT u.machine
WHERE p.key=sqlc.arg(key)::text AND project_can(p.id,sqlc.arg(actor)::uuid,'project.read') ORDER BY lower(u.name),u.id;

-- name: ChangeChoices :many
WITH target AS (
 SELECT p.id FROM projects p WHERE p.key=sqlc.arg(key)::text
 AND project_can(p.id,sqlc.arg(actor)::uuid,'items.write')
)
SELECT x.field::text AS field,x.id::uuid AS id,x.name::text AS name,x.state_group::text AS state_group FROM (
 SELECT 'state' AS field,s.id,s.name,CASE s.state_group WHEN 'backlog' THEN 0 WHEN 'unstarted' THEN 1 ELSE 3 END AS grp,s.position::bigint AS pos,s.state_group FROM project_states s JOIN target t ON t.id=s.project_id
 UNION ALL SELECT 'assignee',u.id,u.name,0,0,'' FROM target t JOIN project_members pm ON pm.project_id=t.id JOIN people u ON u.id=pm.person_id AND u.active AND NOT u.machine
 UNION ALL SELECT 'module',m.id,m.name,0,0,'' FROM modules m JOIN target t ON t.id=m.project_id
 UNION ALL SELECT 'cycle',c.id,c.name,0,-EXTRACT(EPOCH FROM c.starts_on)::bigint,'' FROM cycles c JOIN target t ON t.id=c.project_id
 UNION ALL SELECT 'label',l.id,l.name,0,l.position::bigint,'' FROM labels l JOIN target t ON t.id=l.project_id
) x ORDER BY x.field,x.grp,x.pos,x.name,x.id;

-- name: AddAction :exec
-- An action that needs earlier ones waits for them. A card lasts by its kind, as the team set it.
INSERT INTO pilot_actions(id,session_id,request_id,call_id,position,project_id,item_id,kind,input,needs,needs_approval,reason,status,expires_at)
SELECT sqlc.arg(id)::uuid,sqlc.arg(session_id)::uuid,sqlc.narg(request_id)::bigint,sqlc.arg(call_id)::text,sqlc.arg(position)::int,p.id,sqlc.narg(item_id)::uuid,sqlc.arg(kind)::text,sqlc.arg(input)::jsonb,
 sqlc.arg(needs)::uuid[],sqlc.arg(needs_approval)::boolean,sqlc.arg(reason)::text,CASE WHEN cardinality(sqlc.arg(needs)::uuid[])>0 THEN 'waiting' ELSE 'open' END,
 now()+make_interval(hours => CASE WHEN sqlc.arg(kind)::text='create_item' THEN coalesce(a.create_card_hours,6) ELSE coalesce(a.card_hours,24) END)
FROM projects p LEFT JOIN pilot_settings a ON true WHERE p.key=sqlc.arg(key)::text;

-- name: Actions :many
-- Only called for a session that its owner may open.
-- Work that moved to another project since is shown with its key there.
SELECT s.id,s.call_id,s.request_id,s.kind,s.input,s.needs,s.needs_approval,s.reason,s.failure,coalesce(wp.key,p.key,'')::text AS project_key,coalesce(wp.name,p.name,'')::text AS project_name,coalesce(w.number,0)::bigint AS number,coalesce(w.title,'')::text AS title,
 (CASE WHEN s.status IN ('open','waiting') AND s.expires_at<now() THEN 'expired' ELSE s.status END)::text AS status
FROM pilot_actions s LEFT JOIN projects p ON p.id=s.project_id LEFT JOIN work_items w ON w.id=s.item_id LEFT JOIN projects wp ON wp.id=w.project_id
WHERE s.session_id=sqlc.arg(session_id)::uuid ORDER BY s.created_at,s.call_id,s.position;

-- name: LockAction :one
-- The lock makes a second click wait, and then find it already done. fresh says whether the card is younger than the
-- time after which a button checks again what it changes.
SELECT s.id,s.item_id,s.kind,s.input,s.activity,s.needs,s.needs_approval,s.failure,coalesce(p.key,'')::text AS project_key,
 (CASE WHEN coalesce(a.mode,'propose') IN ('off','read') THEN coalesce(a.mode,'propose') ELSE (ARRAY['read','propose','act'])[least(array_position(ARRAY['read','propose','act'],coalesce(a.mode,'propose')),
  array_position(ARRAY['read','propose','act'],coalesce((SELECT t.highest_mode FROM pilot_settings t),'act')))] END)::text AS mode,
 (s.created_at>now()-make_interval(mins => coalesce((SELECT t.card_refresh_minutes FROM pilot_settings t),15)))::boolean AS fresh,
 (CASE WHEN s.status IN ('open','waiting') AND s.expires_at<now() THEN 'expired' ELSE s.status END)::text AS status
FROM pilot_actions s LEFT JOIN projects p ON p.id=s.project_id LEFT JOIN pilot_project_settings a ON a.project_id=p.id
WHERE s.id=sqlc.arg(id)::uuid AND s.session_id=sqlc.arg(session_id)::uuid FOR UPDATE OF s;

-- name: SaveAction :exec
UPDATE pilot_actions SET status=sqlc.arg(status)::text,input=sqlc.arg(input)::jsonb,item_id=sqlc.narg(item_id)::uuid,activity=sqlc.arg(activity)::bigint[],
 result=sqlc.narg(result)::jsonb,failure=sqlc.arg(failure)::text WHERE id=sqlc.arg(id)::uuid;

-- name: RenewAction :exec
-- Show current values: the card is checked again from now on.
UPDATE pilot_actions SET input=sqlc.arg(input)::jsonb,created_at=now() WHERE id=sqlc.arg(id)::uuid;

-- name: RequestActions :many
-- The plan of one answer, in its order. Work that moved since is named with its key there.
SELECT s.id,s.kind,s.input,s.needs_approval,s.reason,s.failure,coalesce(wp.key,p.key,'')::text AS project_key,coalesce(w.number,0)::bigint AS number,
 coalesce(wp.name,p.name,'')::text AS project_name,coalesce(w.title,'')::text AS title,
 (CASE WHEN s.status IN ('open','waiting') AND s.expires_at<now() THEN 'expired' ELSE s.status END)::text AS status
FROM pilot_actions s LEFT JOIN projects p ON p.id=s.project_id LEFT JOIN work_items w ON w.id=s.item_id LEFT JOIN projects wp ON wp.id=w.project_id
WHERE s.request_id=sqlc.arg(request_id)::bigint ORDER BY s.created_at,s.call_id,s.position;

-- name: ActionRequest :one
-- The request whose plan an action of the person's session belongs to.
SELECT s.request_id FROM pilot_actions s JOIN pilot_sessions c ON c.id=s.session_id
WHERE s.id=sqlc.arg(id)::uuid AND s.session_id=sqlc.arg(session_id)::uuid AND c.person_id=sqlc.arg(actor)::uuid AND s.request_id IS NOT NULL;

-- name: Needed :many
-- What the earlier actions of a plan became, for the one that waits for them.
SELECT id,kind,status,input,result FROM pilot_actions WHERE id=ANY(sqlc.arg(ids)::uuid[]) ORDER BY created_at,call_id,position;

-- name: NextActions :many
-- The actions that waited for this one and need nothing else now, in the plan's order.
SELECT s.id,s.needs_approval FROM pilot_actions s
WHERE s.session_id=sqlc.arg(session_id)::uuid AND sqlc.arg(id)::uuid=ANY(s.needs) AND s.status='waiting'
 AND NOT EXISTS(SELECT 1 FROM pilot_actions n WHERE n.id=ANY(s.needs) AND n.status<>'applied')
ORDER BY s.created_at,s.call_id,s.position FOR UPDATE OF s;

-- name: OpenAction :exec
UPDATE pilot_actions SET status='open' WHERE id=sqlc.arg(id)::uuid;

-- name: CancelAfter :exec
-- Whatever needs an action that will not happen is cancelled, step by step down the plan.
WITH RECURSIVE gone AS (
 SELECT sqlc.arg(id)::uuid AS id
 UNION
 SELECT s.id FROM pilot_actions s JOIN gone g ON g.id=ANY(s.needs) WHERE s.session_id=sqlc.arg(session_id)::uuid
)
UPDATE pilot_actions s SET status='cancelled' FROM gone g WHERE s.id=g.id AND s.id<>sqlc.arg(id)::uuid AND s.status IN ('open','waiting');

-- name: SimilarOpen :one
-- An open work item whose title is much like a new one, so that creating it asks first.
SELECT w.number,w.title FROM work_items w JOIN projects p ON p.id=w.project_id JOIN project_states st ON st.id=w.state_id
WHERE p.key=sqlc.arg(key)::text AND w.archived_at IS NULL AND st.state_group NOT IN ('completed','cancelled')
 AND similarity(lower(w.title),lower(sqlc.arg(title)::text))>=0.6
ORDER BY similarity(lower(w.title),lower(sqlc.arg(title)::text)) DESC,w.number LIMIT 1;

-- name: ChangesSince :many
-- What others did to a work item after the person's own entries, for an undo that asks first.
SELECT h.field,coalesce(pe.name,'')::text AS name FROM item_activities h LEFT JOIN people pe ON pe.id=h.actor
WHERE h.item_id=sqlc.arg(item_id)::uuid AND h.actor<>sqlc.arg(actor)::uuid AND h.id>sqlc.arg(after)::bigint ORDER BY h.id LIMIT 20;

-- name: ChangedBy :one
-- Who last changed a field of a work item, other than the person.
SELECT coalesce(pe.name,'')::text AS name FROM item_activities h LEFT JOIN people pe ON pe.id=h.actor
WHERE h.item_id=sqlc.arg(item_id)::uuid AND h.field=sqlc.arg(field)::text AND h.actor<>sqlc.arg(actor)::uuid ORDER BY h.id DESC LIMIT 1;

-- name: ActivityJustAdded :many
SELECT id FROM item_activities WHERE item_id=sqlc.arg(item_id)::uuid AND actor=sqlc.arg(actor)::uuid AND at=now() ORDER BY id;

-- name: OthersWorkedOn :one
SELECT EXISTS(SELECT 1 FROM item_activities WHERE item_id=sqlc.arg(item_id)::uuid AND actor<>sqlc.arg(actor)::uuid)::boolean AS others;

-- name: MarkPilotSource :exec
SELECT set_config('app.via','pilot',true);

-- name: MarkAppSource :exec
SELECT set_config('app.via','app:'||sqlc.arg(app)::text,true);

-- name: StartPilotReply :execrows
INSERT INTO pilot_replies(question_id)
SELECT c.id FROM item_comments c JOIN work_items w ON w.id=c.item_id
WHERE c.id=sqlc.arg(question_id)::bigint AND c.deleted_at IS NULL AND w.id=sqlc.arg(item_id)::uuid AND c.author=sqlc.arg(person_id)::uuid AND pilot_on(w.project_id);

-- name: AnnounceReply :exec
-- The item's page hears that an answer started, finished or failed.
SELECT announce_project(w.project_id) FROM item_comments c JOIN work_items w ON w.id=c.item_id WHERE c.id=sqlc.arg(question_id)::bigint;

-- name: PilotProjects :many
-- What the person who asked can read. in_comments tells whether the project lets a reply in another project read it,
-- and open_to_all whether everyone who can open the item's project can open this one too.
SELECT p.key,p.name,
 (NOT EXISTS(SELECT 1 FROM people u WHERE u.active AND u.kind<>'bot' AND project_can(home.id,u.id,'project.read') AND NOT project_can(p.id,u.id,'project.read')))::boolean AS open_to_all,coalesce(a.mode,'propose')::text AS mode,
 (CASE WHEN coalesce(a.mode,'propose') IN ('off','read') THEN coalesce(a.mode,'propose') ELSE (ARRAY['read','propose','act'])[least(array_position(ARRAY['read','propose','act'],coalesce(a.mode,'propose')),
  array_position(ARRAY['read','propose','act'],coalesce((SELECT t.highest_mode FROM pilot_settings t),'act')))] END)::text AS allowed,project_can(p.id,sqlc.arg(actor)::uuid,'items.write')::boolean AS can_edit,coalesce(a.read_files,false)::boolean AS read_files,coalesce(a.read_code,false)::boolean AS read_code,coalesce(a.read_source,false)::boolean AS read_source,
 coalesce(a.in_comments,true)::boolean AS in_comments,(p.archived_at IS NOT NULL)::boolean AS archived
FROM projects home CROSS JOIN projects p LEFT JOIN pilot_project_settings a ON a.project_id=p.id
WHERE home.key=sqlc.arg(key)::text AND coalesce(a.mode,'propose')<>'off'
 AND project_can(p.id,sqlc.arg(actor)::uuid,'project.read')
ORDER BY p.name,p.key;

-- name: PilotWikiOpen :one
SELECT (NOT EXISTS(SELECT 1 FROM projects p JOIN people u ON u.active AND u.kind<>'bot' AND project_can(p.id,u.id,'project.read')
 WHERE p.key=sqlc.arg(key)::text AND NOT can(u.id,'wiki.read')))::boolean AS open;

-- name: ReadyPilotReply :one
-- Nothing is posted when the question was deleted, or when the person lost access meanwhile.
SELECT c.item_id,pilot()::uuid AS pilot FROM pilot_replies r JOIN item_comments c ON c.id=r.question_id JOIN work_items w ON w.id=c.item_id
WHERE r.question_id=sqlc.arg(question_id)::bigint AND r.answer_id IS NULL AND c.deleted_at IS NULL AND project_can(w.project_id,c.author,'project.read')
 AND NOT EXISTS(SELECT 1 FROM projects p WHERE p.id=w.project_id AND p.archived_at IS NOT NULL) FOR UPDATE OF r;

-- name: FinishPilotReply :exec
UPDATE pilot_replies SET answer_id=sqlc.narg(answer_id)::bigint,request_id=sqlc.narg(request_id)::bigint WHERE question_id=sqlc.arg(question_id)::bigint;

-- name: KeepPrivatePart :exec
-- The private part of an answer, which only the person who asked reads under it, is the text of its last message.
UPDATE pilot_messages SET text=sqlc.arg(body)::text
WHERE id=(SELECT max(m.id) FROM pilot_messages m WHERE m.request_id=sqlc.arg(request_id)::bigint AND m.role='assistant' AND m.audience='private');

-- name: RefusedRequest :one
-- A question that was refused before its answer began still gets a request, to say why.
INSERT INTO pilot_requests(person_id,session_id,category,kind,status,ended_at,failure)
VALUES(sqlc.arg(person_id)::uuid,sqlc.narg(session_id)::uuid,sqlc.arg(category)::text,'answer','failed',now(),sqlc.arg(failure)::text) RETURNING id;

-- name: AIFile :one
-- A file can be linked to several items; any one the person can read will do.
SELECT f.file_name,f.size_bytes,f.media_type,p.key AS project_key,w.number FROM item_attachments a JOIN files f ON f.id=a.id JOIN work_items w ON w.id=a.item_id JOIN projects p ON p.id=w.project_id
WHERE a.id=sqlc.arg(id)::uuid AND a.deleted_at IS NULL AND NOT a.draft AND project_can(p.id,sqlc.arg(actor)::uuid,'project.read')
ORDER BY w.number LIMIT 1;

-- name: ProjectRepositories :many
-- The connected repositories of these projects, where this person can read the project. The caller must still check each
-- one with the account of the person. One at a host reached through an app counts only under the app's active
-- installation, while it can reach it.
SELECT h.id AS host_id,r.repository_id,p.key FROM project_repositories r JOIN projects p ON p.id=r.project_id
 JOIN code_hosts h ON h.id::text=r.host LEFT JOIN code_host_sites a ON h.app AND a.kind=h.kind
WHERE p.key=ANY(sqlc.arg(keys)::text[]) AND project_can(p.id,sqlc.arg(actor)::uuid,'project.read')
 AND (NOT h.app OR (a.installation_id=r.installation_id AND r.unreachable_at IS NULL))
ORDER BY h.app DESC,h.id,r.repository_id,p.key LIMIT 100;

-- name: ClosedRepositories :many
-- Repositories of projects where Pilot may not read code. A private chat that reads beyond its projects leaves them
-- out, so a project's choice holds everywhere.
SELECT DISTINCT r.host::uuid AS host_id,r.repository_id FROM project_repositories r JOIN projects p ON p.id=r.project_id
 LEFT JOIN pilot_project_settings a ON a.project_id=p.id
WHERE NOT (coalesce(a.mode,'propose')<>'off' AND coalesce(a.read_source,false));

-- name: MayDeleteOwnComment :one
SELECT EXISTS(SELECT 1 FROM item_comments c JOIN work_items w ON w.id=c.item_id JOIN projects p ON p.id=w.project_id
 WHERE c.id=sqlc.arg(id)::bigint AND c.item_id=sqlc.arg(item_id)::uuid AND c.author=sqlc.arg(actor)::uuid AND c.deleted_at IS NULL
  AND p.key=sqlc.arg(project_key)::text AND project_can(p.id,sqlc.arg(actor)::uuid,'items.write'))::boolean;

-- name: CancelUndoneMessages :exec
-- Whoever has not been told about a change does not hear about its undo either. Reassigning back is never announced.
-- The chat provider drops the posts to threads the same way (CancelUndoneThreadPosts).
WITH people_waiting AS (
 DELETE FROM notification_deliveries n WHERE n.activity_id=ANY(sqlc.arg(undone)::bigint[]) RETURNING n.person_id,n.provider
)
DELETE FROM notification_deliveries n WHERE n.activity_id=ANY(sqlc.arg(reverted)::bigint[])
 AND (EXISTS(SELECT 1 FROM people_waiting p WHERE p.person_id=n.person_id AND p.provider=n.provider)
  OR EXISTS(SELECT 1 FROM item_activities h WHERE h.id=n.activity_id AND h.field='assignee'));

-- name: PilotOffered :one
SELECT (can(sqlc.arg(actor)::uuid,'ai.use') AND pilot_on(p.id))::boolean FROM projects p WHERE p.key=sqlc.arg(key)::text;

-- name: SetChatModel :exec
UPDATE pilot_sessions SET model_id=sqlc.arg(model_id)::uuid,effort=sqlc.arg(effort)::text WHERE id=sqlc.arg(id)::uuid;

-- name: SetChatResearch :exec
-- The last choice of research mode, which the chat's next message starts with.
UPDATE pilot_sessions SET research=sqlc.arg(research)::boolean WHERE id=sqlc.arg(id)::uuid;

-- name: SetChatWeb :exec
-- Whether the chat may read the web from its next message on.
UPDATE pilot_sessions SET web=sqlc.arg(web)::boolean WHERE id=sqlc.arg(id)::uuid;

-- name: SetChatContext :exec
-- What the chat's last call read, as the provider counted it.
UPDATE pilot_sessions SET context_tokens=sqlc.arg(tokens)::integer,context_estimated=false WHERE id=sqlc.arg(id)::uuid;

-- name: EstimateChatContext :exec
UPDATE pilot_sessions SET context_tokens=sqlc.arg(tokens)::integer,context_estimated=true WHERE id=sqlc.arg(id)::uuid;

-- name: AddChatSummary :exec
INSERT INTO pilot_messages(session_id,role,content,covers_id,request_id)
VALUES(sqlc.arg(session_id)::uuid,'summary',sqlc.arg(content)::json,sqlc.arg(covers_id)::bigint,sqlc.narg(request_id)::bigint);

-- name: ChatRequestUsage :many
-- What each request of the chat used and cost, all its calls together, and how long it took, for the answers that it
-- wrote.
SELECT c.request_id,coalesce(sum(u.input_tokens+u.output_tokens),0)::bigint AS tokens,coalesce(sum(u.cost),0)::double precision AS cost,
 (array_agg(u.model ORDER BY u.id DESC))[1]::text AS model,
 (round(extract(epoch FROM coalesce(r.ended_at,r.created_at)-r.created_at)*1000))::bigint AS duration_ms
FROM pilot_request_calls c JOIN ai_usage u ON u.id=c.usage_id JOIN pilot_requests r ON r.id=c.request_id
WHERE r.session_id=sqlc.arg(session_id)::uuid GROUP BY c.request_id,r.created_at,r.ended_at;

-- name: DismissOpenActions :exec
-- A new run of a reminder replaces what earlier runs proposed and nobody decided.
UPDATE pilot_actions SET status='dismissed' WHERE session_id=sqlc.arg(session_id)::uuid AND status IN ('open','waiting');

-- name: PostRetryMinutes :one
SELECT coalesce((SELECT post_retry_minutes FROM pilot_settings),5)::integer;

-- name: NotPosted :exec
-- An answer that its place never took stays in the session, and says so.
UPDATE pilot_requests SET failure=sqlc.arg(failure)::text WHERE id=sqlc.arg(id)::bigint;

-- name: Delivered :exec
-- What the surface posted for a request's answer, which it is handed back to change it.
UPDATE pilot_requests SET delivered=sqlc.narg(delivered)::jsonb WHERE id=sqlc.arg(id)::bigint;

-- name: RequestAnswer :one
-- The last message Pilot wrote for a request.
SELECT coalesce(max(id),0)::bigint FROM pilot_messages WHERE session_id=sqlc.arg(session_id)::uuid AND request_id=sqlc.arg(request_id)::bigint AND role='assistant';

-- name: AddWaitingMessage :one
-- A person's message waits in its session until an answer takes it, with every other that waits there. Only so many
-- wait at once; nothing is added past them.
WITH added AS (INSERT INTO pilot_messages(session_id,role,content,text,origin,state,audience)
 SELECT sqlc.arg(session_id)::uuid,'user',sqlc.arg(content)::json,sqlc.arg(text)::text,sqlc.narg(origin)::jsonb,'waiting',sqlc.arg(audience)::text
 WHERE (SELECT count(*) FROM pilot_messages w WHERE w.session_id=sqlc.arg(session_id)::uuid AND w.state='waiting')
  <coalesce((SELECT a.waiting_messages FROM pilot_settings a),10)
 RETURNING id,session_id),
used AS (UPDATE pilot_sessions SET used_at=now() WHERE id IN (SELECT session_id FROM added))
SELECT id FROM added;

-- name: ClaimSession :many
-- Takes every message that waits in a session for one answer, unless an answer runs there. The session is marked
-- working while the answer runs, which keeps saying so (KeepSession) until it ends.
WITH open AS (SELECT c.id FROM pilot_sessions c WHERE c.id=sqlc.arg(id)::uuid AND (c.working_until IS NULL OR c.working_until<now())
  AND EXISTS(SELECT 1 FROM pilot_messages w WHERE w.session_id=c.id AND w.state='waiting') FOR UPDATE),
claimed AS (UPDATE pilot_sessions c SET working_until=now()+interval '90 seconds',working_on=NULL
 FROM open WHERE c.id=open.id RETURNING c.id)
SELECT m.id,m.text,m.origin FROM pilot_messages m JOIN claimed ON claimed.id=m.session_id WHERE m.state='waiting' ORDER BY m.id;

-- name: TakeMessages :many
-- The messages an answer takes are written again after everything in their session, in their order: an answer that
-- ran while they waited wrote its own messages after them. Returns their new ids.
WITH gone AS (DELETE FROM pilot_messages WHERE id=ANY(sqlc.arg(ids)::bigint[])
 RETURNING id,session_id,role,content,created_at,origin,text,audience)
INSERT INTO pilot_messages(session_id,role,content,created_at,origin,text,audience,request_id)
SELECT session_id,role,content,created_at,origin,text,audience,sqlc.narg(request_id)::bigint FROM gone ORDER BY id
RETURNING id;

-- name: SetQuestion :exec
-- The last message an answer takes carries what kam tells the model with it.
UPDATE pilot_messages SET content=sqlc.arg(content)::json WHERE id=sqlc.arg(id)::bigint;

-- name: KeepSession :execrows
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
   AND NOT coalesce((SELECT project_can(p.id,c.person_id,'project.read') FROM projects p WHERE p.id=s.project_id),false)))
SELECT a.id,a.created_at,
 coalesce((SELECT string_agg(m.text,E'\n' ORDER BY m.id) FROM pilot_messages m WHERE m.request_id=a.id AND m.role='user' AND m.state='' AND m.text<>''),'')::text AS asked,
 coalesce((SELECT m.text FROM pilot_messages m WHERE m.request_id=a.id AND m.role='assistant' AND m.text<>'' ORDER BY m.id DESC LIMIT 1),'')::text AS said,
 coalesce((SELECT array_agg(DISTINCT p.key || '-' || w.number) FROM pilot_actions x JOIN work_items w ON w.id=x.item_id JOIN projects p ON p.id=w.project_id
  WHERE x.request_id=a.id AND x.status='applied' AND project_can(p.id,sqlc.arg(actor)::uuid,'project.read')),'{}')::text[] AS changed,
 EXISTS(SELECT 1 FROM pilot_messages m WHERE m.request_id=a.id AND m.role IN ('user','assistant') AND m.text<>'' AND m.audience='private')::boolean AS private,
 coalesce((SELECT array_agg(s.id::text||' · '||(CASE WHEN coalesce(s.working_until>now(),false) OR EXISTS(SELECT 1 FROM pilot_messages w WHERE w.session_id=s.id AND w.state='waiting') THEN 'working'
  WHEN (SELECT e.ending FROM pilot_messages e WHERE e.session_id=s.id AND e.role='assistant' ORDER BY e.id DESC LIMIT 1)='empty' THEN 'ended empty'
  ELSE coalesce((SELECT CASE q.status WHEN 'running' THEN 'interrupted' ELSE q.status END FROM pilot_requests q WHERE q.session_id=s.id ORDER BY q.id DESC LIMIT 1),'working') END)||' · '||s.title ORDER BY s.created_at) FROM pilot_sessions s
  WHERE s.parent_id=a.session_id AND s.created_at>=a.created_at AND s.created_at<=coalesce(a.ended_at,now())),'{}')::text[] AS subs
FROM asked a WHERE a.nearness IS NOT NULL
ORDER BY a.nearness,a.created_at DESC LIMIT sqlc.arg(max)::integer;

-- name: Asker :one
SELECT p.id,p.email,p.name,m.role,coalesce((SELECT array_agg(r.permission) FROM role_permissions r WHERE r.kind=m.role_kind AND r.role=m.role),'{}')::text[] AS permissions
FROM people p JOIN members m ON m.person_id=p.id
WHERE p.id=sqlc.arg(person_id)::uuid AND p.active;

-- name: HoldMessages :many
-- An answer that failed or stopped holds its messages and every other that waits behind it, until the person runs it
-- again or removes them. What it had written goes.
WITH held AS (UPDATE pilot_messages SET state='held' WHERE session_id=sqlc.arg(session_id)::uuid
  AND (state='waiting' OR role='user' AND text<>'' AND request_id=sqlc.arg(request_id)::bigint AND sqlc.arg(request_id)::bigint<>0)
 RETURNING id,origin),
dropped AS (DELETE FROM pilot_messages d WHERE d.session_id=sqlc.arg(session_id)::uuid AND d.state=''
  AND d.id>(SELECT min(id) FROM held) AND d.id NOT IN (SELECT id FROM held) RETURNING d.id)
SELECT id,origin FROM held ORDER BY id;

-- name: FailRequest :exec
UPDATE pilot_requests SET failure=sqlc.arg(failure)::text WHERE id=sqlc.arg(id)::bigint;

-- name: RunHeldAgain :execrows
-- Run again: the held messages wait once more, for an answer that starts now.
UPDATE pilot_messages m SET state='waiting' FROM pilot_sessions c
WHERE m.session_id=c.id AND c.id=sqlc.arg(id)::uuid AND c.person_id=sqlc.arg(actor)::uuid AND m.state='held';

-- name: RemoveHeld :execrows
DELETE FROM pilot_messages m USING pilot_sessions c
WHERE m.session_id=c.id AND c.id=sqlc.arg(id)::uuid AND c.person_id=sqlc.arg(actor)::uuid AND m.state='held';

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

-- name: ReopenRequest :execrows
-- The messages an interrupted answer took wait again, ahead of those that came after; what it had written goes.
WITH reopened AS (UPDATE pilot_messages SET state='waiting' WHERE request_id=sqlc.arg(request_id)::bigint AND role='user' AND text<>''
 RETURNING id,session_id)
DELETE FROM pilot_messages d USING (SELECT session_id,min(id) AS first FROM reopened GROUP BY session_id) r
WHERE d.session_id=r.session_id AND d.id>r.first AND d.state='' AND d.id NOT IN (SELECT id FROM reopened);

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
  AND NOT coalesce((SELECT project_can(p.id,c.person_id,'project.read') FROM projects p WHERE p.id=r.project_id),false))
ORDER BY (SELECT count(*) FROM unnest(tsvector_to_array(to_tsvector('english',sqlc.arg(query)::text))) AS w(word)
  WHERE to_tsvector('english',m.text) @@ quote_literal(w.word)::tsquery) DESC,
 coalesce((SELECT min(n.i) FROM unnest(sqlc.arg(near)::text[]) WITH ORDINALITY AS n(key,i)
  WHERE c.place_key=n.key OR starts_with(c.place_key,n.key||'/')),CASE WHEN c.surface=sqlc.arg(surface)::text THEN 1000 ELSE 2000 END),
 m.created_at DESC LIMIT 20;

-- name: SessionPassages :many
-- What was said in one of the person's sessions after a message, in order, when its surface is in reach (all when none
-- are given).
SELECT m.id,m.role,m.text,m.created_at,(m.audience='private')::boolean AS private FROM pilot_messages m JOIN pilot_sessions c ON c.id=m.session_id
WHERE c.id=sqlc.arg(session_id)::uuid AND c.person_id=sqlc.arg(actor)::uuid AND m.text<>'' AND m.state='' AND m.role IN ('user','assistant')
 AND m.id>sqlc.arg(after)::bigint AND (sqlc.narg(surfaces)::text[] IS NULL OR c.surface=ANY(sqlc.narg(surfaces)::text[]))
ORDER BY m.id;

-- name: ReadUntil :one
-- How far a session has read another one already.
SELECT coalesce(max(refers_until_id),0)::bigint FROM pilot_messages
WHERE session_id=sqlc.arg(session_id)::uuid AND role='reference' AND refers_session_id=sqlc.arg(refers)::uuid;

-- name: AddReference :exec
-- What an answer took from another session: the passages, and up to which message it read.
INSERT INTO pilot_messages(session_id,role,content,request_id,text,refers_session_id,refers_until_id)
VALUES(sqlc.arg(session_id)::uuid,'reference','[]'::json,sqlc.narg(request_id)::bigint,sqlc.arg(text)::text,sqlc.arg(refers)::uuid,sqlc.arg(until)::bigint);

-- name: SubSettings :one
SELECT sub_sessions,advisor_at_once,answer_minutes,collector_minutes,progress_minutes,sub_session_minutes FROM pilot_settings;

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

-- name: SubPassages :many
-- What was said in a sub session after a message, in order. The caller checked that the person may read it.
SELECT m.id,m.role,m.text,m.created_at,(m.audience='private')::boolean AS private FROM pilot_messages m
WHERE m.session_id=sqlc.arg(session_id)::uuid AND m.text<>'' AND m.state='' AND m.role IN ('user','assistant') AND m.id>sqlc.arg(after)::bigint
ORDER BY m.id;

-- name: SetSubSession :exec
-- A sub session reads what its parent reads, with the model and title given.
UPDATE pilot_sessions c SET scope=p.scope,read_only=true,model_id=sqlc.narg(model_id)::uuid,effort=sqlc.arg(effort)::text,
 title=sqlc.arg(title)::text,web=p.web
FROM pilot_sessions p WHERE c.id=sqlc.arg(id)::uuid AND p.id=c.parent_id;

-- name: AddSubResult :exec
-- A sub session's result, kept in its parent as a reference message that the parent's next answers read. Also what a
-- session that goes on from a full one takes along from it.
INSERT INTO pilot_messages(session_id,role,content,text,refers_session_id,refers_until_id)
VALUES(sqlc.arg(session_id)::uuid,'reference',sqlc.arg(content)::json,sqlc.arg(text)::text,sqlc.arg(refers)::uuid,sqlc.arg(until)::bigint);

-- name: SubResultsToPost :many
-- The sub sessions a session started for one message, oldest first, whose results were not posted yet: whether each
-- still works, and the result it handed its parent. The parent's row is locked, so that two that end together are
-- posted once. The one that ends now counts as ended. One whose answer stopped without handing over a result, as on a
-- restart, is not waited for.
WITH parent AS (SELECT p.id FROM pilot_sessions p WHERE p.id=sqlc.arg(parent)::uuid FOR UPDATE)
SELECT c.id,c.title,coalesce(r.id,0)::bigint AS request,(res.text IS NOT NULL)::boolean AS ended,coalesce(res.text,'')::text AS result,
 (c.id<>sqlc.arg(ended)::uuid AND (coalesce(c.working_until>now(),false)
  OR EXISTS(SELECT 1 FROM pilot_messages w WHERE w.session_id=c.id AND w.state='waiting')
  OR res.text IS NULL AND coalesce(r.status='running',false)))::boolean AS working
FROM parent JOIN pilot_sessions c ON c.parent_id=parent.id
LEFT JOIN LATERAL (SELECT q.id,q.status,q.delivered FROM pilot_requests q WHERE q.session_id=c.id AND q.kind='answer' ORDER BY q.id DESC LIMIT 1) r ON true
LEFT JOIN LATERAL (SELECT m.text FROM pilot_messages m WHERE m.session_id=parent.id AND m.role='reference' AND m.refers_session_id=c.id
  AND (r.id IS NULL OR m.created_at>=(SELECT q.created_at FROM pilot_requests q WHERE q.id=r.id)) ORDER BY m.id DESC LIMIT 1) res ON true
WHERE c.surface='sub' AND c.place IS NOT DISTINCT FROM sqlc.narg(place)::jsonb AND r.delivered IS NULL
 AND (r.id IS NOT NULL OR c.id=sqlc.arg(ended)::uuid)
 AND NOT EXISTS(SELECT 1 FROM pilot_requests k WHERE k.session_id=c.id AND k.model_list='collector')
ORDER BY c.created_at,c.id;

-- name: SubResultsPosted :exec
-- Marks the results of sub sessions as posted where the person asked, together in one message.
UPDATE pilot_requests SET delivered='{"together":true}'::jsonb WHERE id=ANY(sqlc.arg(requests)::bigint[]);

-- name: PilotRules :one
-- The team's rules for Pilot, with their defaults before anything was saved.
SELECT coalesce(a.surfaces_off,'{}')::text[] AS surfaces_off,coalesce(a.highest_mode,'act')::text AS highest_mode,
 coalesce(a.memory,true)::boolean AS memory,coalesce(a.memory_limit,200)::integer AS memory_limit,
 coalesce(a.sessions_at_once,15)::integer AS sessions_at_once,coalesce(a.sub_sessions,5)::integer AS sub_sessions,
 coalesce(a.advisor_at_once,3)::integer AS advisor_at_once,coalesce(a.answer_minutes,10)::integer AS answer_minutes,
 coalesce(a.collector_minutes,15)::integer AS collector_minutes,coalesce(a.progress_minutes,5)::integer AS progress_minutes,
 coalesce(a.waiting_messages,10)::integer AS waiting_messages,coalesce(a.session_gap_hours,12)::integer AS session_gap_hours,
 coalesce(a.post_retry_minutes,5)::integer AS post_retry_minutes,coalesce(a.restart_resume_minutes,5)::integer AS restart_resume_minutes,
 coalesce(a.create_card_hours,6)::integer AS create_card_hours,coalesce(a.card_hours,24)::integer AS card_hours,
 coalesce(a.card_refresh_minutes,15)::integer AS card_refresh_minutes,coalesce(a.nearby_exchanges,3)::integer AS nearby_exchanges,
 coalesce(a.nearby_hours,24)::integer AS nearby_hours,coalesce(a.helper_tokens,2000000)::bigint AS helper_tokens,
 coalesce(a.answer_lookups,15)::integer AS answer_lookups,coalesce(a.sub_session_lookups,150)::integer AS sub_session_lookups,
 coalesce(a.answer_tokens,4000000)::bigint AS answer_tokens,coalesce(a.sub_session_minutes,30)::integer AS sub_session_minutes
FROM instance_settings i LEFT JOIN pilot_settings a ON true;

-- name: SavePilotRules :exec
-- Saves the rules given; one left out keeps what was saved.
INSERT INTO pilot_settings(one) VALUES(true) ON CONFLICT(one) DO UPDATE SET
 surfaces_off=coalesce(sqlc.narg(surfaces_off)::text[],pilot_settings.surfaces_off),
 highest_mode=coalesce(sqlc.narg(highest_mode)::text,pilot_settings.highest_mode),
 memory=coalesce(sqlc.narg(memory)::boolean,pilot_settings.memory),
 memory_limit=coalesce(sqlc.narg(memory_limit)::integer,pilot_settings.memory_limit),
 sessions_at_once=coalesce(sqlc.narg(sessions_at_once)::integer,pilot_settings.sessions_at_once),
 sub_sessions=coalesce(sqlc.narg(sub_sessions)::integer,pilot_settings.sub_sessions),
 advisor_at_once=coalesce(sqlc.narg(advisor_at_once)::integer,pilot_settings.advisor_at_once),
 answer_minutes=coalesce(sqlc.narg(answer_minutes)::integer,pilot_settings.answer_minutes),
 collector_minutes=coalesce(sqlc.narg(collector_minutes)::integer,pilot_settings.collector_minutes),
 progress_minutes=coalesce(sqlc.narg(progress_minutes)::integer,pilot_settings.progress_minutes),
 waiting_messages=coalesce(sqlc.narg(waiting_messages)::integer,pilot_settings.waiting_messages),
 session_gap_hours=coalesce(sqlc.narg(session_gap_hours)::integer,pilot_settings.session_gap_hours),
 post_retry_minutes=coalesce(sqlc.narg(post_retry_minutes)::integer,pilot_settings.post_retry_minutes),
 restart_resume_minutes=coalesce(sqlc.narg(restart_resume_minutes)::integer,pilot_settings.restart_resume_minutes),
 create_card_hours=coalesce(sqlc.narg(create_card_hours)::integer,pilot_settings.create_card_hours),
 card_hours=coalesce(sqlc.narg(card_hours)::integer,pilot_settings.card_hours),
 card_refresh_minutes=coalesce(sqlc.narg(card_refresh_minutes)::integer,pilot_settings.card_refresh_minutes),
 nearby_exchanges=coalesce(sqlc.narg(nearby_exchanges)::integer,pilot_settings.nearby_exchanges),
 nearby_hours=coalesce(sqlc.narg(nearby_hours)::integer,pilot_settings.nearby_hours),
 helper_tokens=coalesce(sqlc.narg(helper_tokens)::bigint,pilot_settings.helper_tokens),
 answer_lookups=coalesce(sqlc.narg(answer_lookups)::integer,pilot_settings.answer_lookups),
 sub_session_lookups=coalesce(sqlc.narg(sub_session_lookups)::integer,pilot_settings.sub_session_lookups),
 answer_tokens=coalesce(sqlc.narg(answer_tokens)::bigint,pilot_settings.answer_tokens),
 sub_session_minutes=coalesce(sqlc.narg(sub_session_minutes)::integer,pilot_settings.sub_session_minutes);

-- name: MarkPrivateContext :exec
-- The answer used what was said in a private place.
UPDATE pilot_requests SET private_context=true WHERE id=sqlc.arg(id)::bigint;

-- name: ShownRequest :one
-- What the surface delivered for one answer of the person's session, and whether it used private context.
SELECT r.delivered,r.private_context FROM pilot_requests r JOIN pilot_sessions c ON c.id=r.session_id
WHERE r.id=sqlc.arg(id)::bigint AND r.session_id=sqlc.arg(session_id)::uuid AND c.person_id=sqlc.arg(actor)::uuid;

-- name: StillWaiting :one
-- Whether a message still waits for an answer.
SELECT EXISTS(SELECT 1 FROM pilot_messages WHERE id=sqlc.arg(id)::bigint AND state='waiting')::boolean;

-- name: AddNote :execrows
-- A working note of a session, up to the most it keeps.
INSERT INTO pilot_messages(session_id,role,content,text)
SELECT sqlc.arg(session_id)::uuid,'note',sqlc.arg(content)::json,sqlc.arg(text)::text
WHERE (SELECT count(*) FROM pilot_messages WHERE session_id=sqlc.arg(session_id)::uuid AND role='note')<sqlc.arg(max)::integer;

-- name: SessionNotes :many
SELECT text FROM pilot_messages WHERE session_id=sqlc.arg(session_id)::uuid AND role='note' ORDER BY id;

-- name: SetSessionPlace :exec
-- Where anything of a session that goes on belongs: the place of its latest message.
UPDATE pilot_sessions SET place=sqlc.narg(place)::jsonb WHERE id=sqlc.arg(id)::uuid AND sqlc.narg(place)::jsonb IS NOT NULL;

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

-- name: AnswerBudgets :one
-- What one answer may use, with the defaults before the team saved any: lookups for an answer and for a sub session,
-- tokens, and minutes for an answer and for a sub session.
SELECT coalesce(a.answer_lookups,15)::integer AS answer_lookups,coalesce(a.sub_session_lookups,150)::integer AS sub_session_lookups,
 coalesce(a.answer_tokens,4000000)::bigint AS answer_tokens,coalesce(a.answer_minutes,10)::integer AS answer_minutes,
 coalesce(a.sub_session_minutes,30)::integer AS sub_session_minutes
FROM instance_settings i LEFT JOIN pilot_settings a ON true;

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

-- name: ReopenInterrupted :one
-- Run again: the messages that the last answer of the person's session took wait once more, when its app stopped
-- while it ran. What it had written goes. It says how many wait again.
WITH newest AS (SELECT q.id,q.status FROM pilot_requests q JOIN pilot_sessions c ON c.id=q.session_id
  WHERE c.id=sqlc.arg(id)::uuid AND c.person_id=sqlc.arg(actor)::uuid AND q.kind='answer' ORDER BY q.id DESC LIMIT 1),
reopened AS (UPDATE pilot_messages m SET state='waiting' FROM newest
 WHERE newest.status='interrupted' AND m.request_id=newest.id AND m.role='user' AND m.text<>'' RETURNING m.id,m.session_id),
dropped AS (DELETE FROM pilot_messages d USING (SELECT session_id,min(id) AS first FROM reopened GROUP BY session_id) r
 WHERE d.session_id=r.session_id AND d.id>r.first AND d.state='' AND d.id NOT IN (SELECT id FROM reopened) RETURNING d.id)
SELECT count(*)::bigint FROM reopened;
