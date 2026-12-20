-- name: AISettings :one
SELECT coalesce(a.enabled,false)::boolean AS enabled,EXISTS(SELECT 1 FROM ai_providers v WHERE v.enabled)::boolean AS has_provider,
 coalesce(a.person_daily_tokens,2000000)::bigint AS person_daily_tokens,coalesce(a.monthly_tokens,50000000)::bigint AS monthly_tokens,
 coalesce(a.web_mode,'off')::text AS web_mode,coalesce(a.web_sites,'{}')::text[] AS web_sites,coalesce(a.keep_unclear,false)::boolean AS keep_unclear,
 coalesce(a.chat_instructions,'')::text AS chat_instructions,coalesce(a.summary_instructions,'')::text AS summary_instructions
-- instance_settings always has its one row, so there is an answer before anything is saved.
FROM instance_settings i LEFT JOIN ai_settings a ON true;

-- name: SetAIInstructions :exec
INSERT INTO ai_settings(chat_instructions,summary_instructions) VALUES(sqlc.arg(chats)::text,sqlc.arg(summaries)::text)
ON CONFLICT(one) DO UPDATE SET chat_instructions=excluded.chat_instructions,summary_instructions=excluded.summary_instructions;

-- name: ConfigureAI :exec
INSERT INTO ai_settings(enabled,person_daily_tokens,monthly_tokens,web_mode,web_sites,keep_unclear)
VALUES(sqlc.arg(enabled)::boolean,sqlc.arg(person_daily_tokens)::bigint,sqlc.arg(monthly_tokens)::bigint,
 coalesce(sqlc.narg(web_mode)::text,'off'),coalesce(sqlc.narg(web_sites)::text[],'{}'),coalesce(sqlc.narg(keep_unclear)::boolean,false))
ON CONFLICT(one) DO UPDATE SET enabled=excluded.enabled,person_daily_tokens=excluded.person_daily_tokens,
 monthly_tokens=excluded.monthly_tokens,
 web_mode=coalesce(sqlc.narg(web_mode)::text,ai_settings.web_mode),web_sites=coalesce(sqlc.narg(web_sites)::text[],ai_settings.web_sites),
 keep_unclear=coalesce(sqlc.narg(keep_unclear)::boolean,ai_settings.keep_unclear);

-- name: AIProviders :many
SELECT * FROM ai_providers ORDER BY position,kind;

-- name: SaveAIProvider :exec
INSERT INTO ai_providers(kind,sealed_key,key_hint,model,enabled,position)
SELECT sqlc.arg(kind)::text,sqlc.arg(sealed_key)::bytea,sqlc.arg(key_hint)::text,sqlc.arg(model)::text,
 sqlc.arg(enabled)::boolean,coalesce(max(position),0)+1 FROM ai_providers
ON CONFLICT(kind) DO UPDATE SET sealed_key=excluded.sealed_key,key_hint=excluded.key_hint,model=excluded.model,
 enabled=excluded.enabled,failed_at=NULL,failure='';

-- name: RemoveAIProvider :execrows
DELETE FROM ai_providers WHERE kind=$1;

-- name: OrderAIProviders :exec
UPDATE ai_providers SET position=coalesce(array_position(sqlc.arg(kinds)::text[],kind),100);

-- name: ReportAIProvider :exec
UPDATE ai_providers SET failure=sqlc.arg(failure)::text,failed_at=CASE WHEN sqlc.arg(failure)::text='' THEN NULL ELSE now() END
WHERE kind=sqlc.arg(kind)::text;

-- name: AIProjects :many
SELECT p.id,p.key,p.name,coalesce(a.mode,'propose')::text AS mode,
 project_can(p.id,sqlc.arg(actor)::uuid,'project.manage')::boolean AS can_manage,
 project_can(p.id,sqlc.arg(actor)::uuid,'items.write')::boolean AS can_edit,coalesce(a.read_files,false)::boolean AS read_files,coalesce(a.read_code,false)::boolean AS read_code,coalesce(a.read_source,false)::boolean AS read_source,
 coalesce(a.in_comments,true)::boolean AS in_comments
FROM projects p LEFT JOIN ai_project_settings a ON a.project_id=p.id
WHERE project_can(p.id,sqlc.arg(actor)::uuid,'project.read')
ORDER BY p.name,p.key;

-- name: AIPeople :many
-- Only people this person already sees elsewhere: in their projects, or in the list for wiki comments.
SELECT x.id,x.name,x.email FROM people x WHERE x.active AND NOT x.machine AND x.name<>'' AND (
 EXISTS(SELECT 1 FROM projects p WHERE project_can(p.id,sqlc.arg(actor)::uuid,'project.read')
  AND (EXISTS(SELECT 1 FROM project_members pm WHERE pm.project_id=p.id AND pm.person_id=x.id)
   OR EXISTS(SELECT 1 FROM item_assignees a JOIN work_items w ON w.id=a.item_id WHERE w.project_id=p.id AND a.person_id=x.id)))
 OR EXISTS(SELECT 1 FROM members m WHERE m.person_id=x.id) AND can(sqlc.arg(actor)::uuid,'wiki.write'))
ORDER BY lower(x.name),x.id;

-- name: SetAIProject :execrows
-- What is left out stays as it was.
INSERT INTO ai_project_settings(project_id,mode,read_files,read_code,read_source,in_comments)
SELECT p.id,coalesce(sqlc.narg(mode)::text,'propose'),coalesce(sqlc.narg(read_files)::boolean,false),coalesce(sqlc.narg(read_code)::boolean,false),coalesce(sqlc.narg(read_source)::boolean,false),
 coalesce(sqlc.narg(in_comments)::boolean,true) FROM projects p
WHERE p.key=sqlc.arg(key)::text
 AND project_can(p.id,sqlc.arg(actor)::uuid,'project.manage')
ON CONFLICT(project_id) DO UPDATE SET mode=coalesce(sqlc.narg(mode)::text,ai_project_settings.mode),
 read_files=coalesce(sqlc.narg(read_files)::boolean,ai_project_settings.read_files),read_code=coalesce(sqlc.narg(read_code)::boolean,ai_project_settings.read_code),read_source=coalesce(sqlc.narg(read_source)::boolean,ai_project_settings.read_source),
 in_comments=coalesce(sqlc.narg(in_comments)::boolean,ai_project_settings.in_comments);

-- name: LockAISettings :one
-- Serializes reservations, so requests at the same time cannot pass a limit together.
SELECT person_daily_tokens,monthly_tokens FROM ai_settings a WHERE a.enabled AND EXISTS(SELECT 1 FROM ai_providers v WHERE v.enabled) FOR UPDATE OF a;

-- name: AISpend :one
-- Limits count input and output tokens, with what is held for calls that are running.
SELECT coalesce(sum(input_tokens+output_tokens+reserved_tokens) FILTER (WHERE person_id=sqlc.arg(person_id)::uuid AND created_at>=date_trunc('day',now(),'UTC')),0)::bigint AS person_today,
 coalesce(sum(input_tokens+output_tokens+reserved_tokens),0)::bigint AS kam_month,
 -- Longer than any answer may take, so one that never finished stops blocking.
 -- Longer research runs next to other questions, but only one at a time.
 (count(*) FILTER (WHERE person_id=sqlc.arg(person_id)::uuid AND status='running' AND feature<>'research' AND created_at>now()-interval '7 minutes'))::bigint AS running,
 (count(*) FILTER (WHERE person_id=sqlc.arg(person_id)::uuid AND status='running' AND feature='research' AND created_at>now()-interval '22 minutes'))::bigint AS researching
FROM ai_usage WHERE created_at>=date_trunc('month',now(),'UTC');

-- name: ReserveAIUsage :one
INSERT INTO ai_usage(person_id,project_id,feature,reserved_tokens) VALUES($1,$2,$3,$4) RETURNING id;

-- name: FinishAIUsage :exec
-- Held tokens stay only for a call that failed in a way that may have been billed. The costs are those the provider reported.
UPDATE ai_usage SET status=sqlc.arg(status)::text,provider=sqlc.arg(provider)::text,model=sqlc.arg(model)::text,
 input_tokens=sqlc.arg(input_tokens)::bigint,output_tokens=sqlc.arg(output_tokens)::bigint,
 cache_read_tokens=sqlc.arg(cache_read_tokens)::bigint,cache_write_tokens=sqlc.arg(cache_write_tokens)::bigint,
 reserved_tokens=sqlc.arg(held_tokens)::bigint,input_cost=sqlc.narg(input_cost)::double precision,
 output_cost=sqlc.narg(output_cost)::double precision,total_cost=sqlc.narg(total_cost)::double precision
WHERE id=sqlc.arg(id)::bigint;

-- name: AIUsageByPerson :many
SELECT u.name,count(*)::bigint AS calls,sum(a.input_tokens+a.output_tokens+a.reserved_tokens)::bigint AS tokens FROM ai_usage a JOIN people u ON u.id=a.person_id
WHERE a.created_at>=date_trunc('month',now(),'UTC') GROUP BY u.id,u.name ORDER BY sum(a.input_tokens+a.output_tokens+a.reserved_tokens) DESC,u.name;

-- name: GetAISummary :one
SELECT s.body,s.source_hash,s.created_at FROM ai_summaries s JOIN work_items w ON w.id=s.item_id JOIN projects p ON p.id=w.project_id
WHERE p.key=sqlc.arg(key)::text AND w.id=sqlc.arg(item_id)::uuid
 AND project_can(p.id,sqlc.arg(actor)::uuid,'project.read');

-- name: SaveAISummary :one
INSERT INTO ai_summaries(item_id,body,source_hash)
SELECT w.id,sqlc.arg(body)::text,sqlc.arg(source_hash)::bytea FROM work_items w JOIN projects p ON p.id=w.project_id
WHERE p.key=sqlc.arg(key)::text AND w.id=sqlc.arg(item_id)::uuid
 AND project_can(p.id,sqlc.arg(actor)::uuid,'project.read')
ON CONFLICT(item_id) DO UPDATE SET body=excluded.body,source_hash=excluded.source_hash,created_at=now()
RETURNING created_at;

-- name: AIItem :one
SELECT w.id,p.key AS project_key,w.number,w.title,w.description,w.priority,st.name AS state,st.state_group,
 coalesce(w.start_date::text,'')::text AS start_date,coalesce(w.due_date::text,'')::text AS due_date,assignee_names(w.id)::text AS assignees,
 coalesce((SELECT string_agg(l.name,', ' ORDER BY l.position,l.name) FROM item_labels il JOIN labels l ON l.id=il.label_id WHERE il.item_id=w.id),'')::text AS labels,
 coalesce(m.name,'')::text AS module,coalesce(c.name,'')::text AS cycle,w.created_at,(w.archived_at IS NOT NULL)::boolean AS archived
FROM work_items w JOIN projects p ON p.id=w.project_id JOIN project_states st ON st.id=w.state_id
LEFT JOIN modules m ON m.id=w.module_id LEFT JOIN cycles c ON c.id=w.cycle_id
-- By number, an old key leads to the item after it moved to another project (ATL-268).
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
SELECT p.key AS project_key,w.number,w.title,st.name AS state,w.priority,coalesce(w.due_date::text,'')::text AS due_date,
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
ORDER BY w.due_date NULLS LAST,array_position(ARRAY['urgent','high','medium','low','none'],w.priority),p.key,w.number
LIMIT sqlc.arg(max_rows)::int;

-- name: AIModules :many
-- Counts per module come from SQL, so the model never has to count.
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

-- name: GrowAIUsage :execrows
-- Holds the tokens of the finished calls and the next one of the same answer. Nothing changes when that would pass a limit.
UPDATE ai_usage u SET reserved_tokens=sqlc.arg(tokens)::bigint FROM ai_settings a
WHERE u.id=sqlc.arg(id)::bigint AND a.enabled
 AND sqlc.arg(tokens)::bigint-u.reserved_tokens+(SELECT coalesce(sum(o.input_tokens+o.output_tokens+o.reserved_tokens),0) FROM ai_usage o
  WHERE o.person_id=u.person_id AND o.created_at>=date_trunc('day',now(),'UTC'))<=a.person_daily_tokens
 AND sqlc.arg(tokens)::bigint-u.reserved_tokens+(SELECT coalesce(sum(o.input_tokens+o.output_tokens+o.reserved_tokens),0) FROM ai_usage o
  WHERE o.created_at>=date_trunc('month',now(),'UTC'))<=a.monthly_tokens;

-- name: CreateAIChat :one
-- Only projects the person can read can be in the scope, and only an item in one of them can be its subject.
INSERT INTO ai_chats(person_id,scope,item_id,read_only,page_id,research)
SELECT m.person_id,sqlc.narg(scope)::uuid[],sqlc.narg(item_id)::uuid,sqlc.arg(read_only)::boolean,sqlc.narg(page_id)::uuid,sqlc.arg(research)::text FROM members m
WHERE m.person_id=sqlc.arg(actor)::uuid
 AND NOT EXISTS(SELECT 1 FROM unnest(sqlc.narg(scope)::uuid[]) x(id) LEFT JOIN projects p ON p.id=x.id
  WHERE p.id IS NULL OR NOT project_can(p.id,m.person_id,'project.read'))
 AND (sqlc.narg(item_id)::uuid IS NULL OR EXISTS(SELECT 1 FROM work_items w JOIN projects p ON p.id=w.project_id
  WHERE w.id=sqlc.narg(item_id)::uuid AND project_can(p.id,m.person_id,'project.read')))
 AND (sqlc.narg(page_id)::uuid IS NULL OR can(m.person_id,'wiki.read') AND EXISTS(SELECT 1 FROM wiki_pages w
  WHERE w.id=sqlc.narg(page_id)::uuid AND w.deleted_at IS NULL AND (w.private_to IS NULL OR w.private_to=m.person_id)))
RETURNING id;

-- name: AIChats :many
SELECT c.id,c.title,c.used_at FROM ai_chats c JOIN members m ON m.person_id=c.person_id
WHERE c.person_id=sqlc.arg(actor)::uuid AND c.title<>''
 AND (sqlc.arg(search)::text='' OR strpos(lower(c.title),lower(sqlc.arg(search)::text))>0)
 AND (sqlc.narg(page_id)::uuid IS NULL OR c.page_id=sqlc.narg(page_id)::uuid)
 -- The next page starts after the last chat of the one before.
 AND (sqlc.narg(used_before)::timestamptz IS NULL OR c.used_at<sqlc.narg(used_before)::timestamptz
  OR c.used_at=sqlc.narg(used_before)::timestamptz AND c.id>sqlc.narg(after_id)::uuid)
ORDER BY c.used_at DESC,c.id LIMIT 200;

-- name: AIChat :one
-- A chat belongs to one person. Nobody else can open it, admins included.
-- It is locked when the person can no longer read a project whose content is in it.
SELECT c.id,c.title,c.scope,c.read_only,c.used_at,c.research,coalesce(c.working_until>now(),false)::boolean AS working,coalesce(item.key,'')::text AS item,page.id AS page_id,coalesce(page.title,'')::text AS page_title,
 EXISTS(SELECT 1 FROM ai_chat_projects r WHERE r.chat_id=c.id
  AND NOT coalesce((SELECT project_can(p.id,c.person_id,'project.read') FROM projects p WHERE p.id=r.project_id),false))::boolean AS locked,
 ARRAY(SELECT p.key FROM ai_chat_projects r JOIN projects p ON p.id=r.project_id WHERE r.chat_id=c.id ORDER BY p.key)::text[] AS read_projects
FROM ai_chats c JOIN members m ON m.person_id=c.person_id
LEFT JOIN LATERAL (SELECT p.key || '-' || w.number AS key FROM work_items w JOIN projects p ON p.id=w.project_id
 WHERE w.id=c.item_id AND project_can(p.id,c.person_id,'project.read')) item ON true
LEFT JOIN wiki_pages page ON page.id=c.page_id AND page.deleted_at IS NULL AND (page.private_to IS NULL OR page.private_to=c.person_id) AND can(c.person_id,'wiki.read')
WHERE c.id=sqlc.arg(id)::uuid AND c.person_id=sqlc.arg(actor)::uuid;

-- name: ChangeAIChat :execrows
UPDATE ai_chats c SET title=coalesce(sqlc.narg(title)::text,c.title),read_only=coalesce(sqlc.narg(read_only)::boolean,c.read_only),
 scope=CASE WHEN sqlc.arg(set_scope)::boolean THEN sqlc.narg(scope)::uuid[] ELSE c.scope END
WHERE c.id=sqlc.arg(id)::uuid AND c.person_id=sqlc.arg(actor)::uuid
 AND (NOT sqlc.arg(set_scope)::boolean OR NOT EXISTS(SELECT 1 FROM unnest(sqlc.narg(scope)::uuid[]) x(id) LEFT JOIN projects p ON p.id=x.id
  WHERE p.id IS NULL OR NOT project_can(p.id,c.person_id,'project.read')));

-- name: DeleteAIChat :execrows
DELETE FROM ai_chats WHERE id=sqlc.arg(id)::uuid AND person_id=sqlc.arg(actor)::uuid;

-- name: AIMessages :many
SELECT m.id,m.role,m.content,m.ending,m.created_at,r.good,coalesce(r.reason,'')::text AS reason,coalesce(r.note,'')::text AS note
FROM ai_messages m JOIN ai_chats c ON c.id=m.chat_id LEFT JOIN ai_ratings r ON r.message_id=m.id
WHERE c.id=sqlc.arg(chat_id)::uuid AND c.person_id=sqlc.arg(actor)::uuid ORDER BY m.id;

-- name: RateAnswer :execrows
-- Only the person who asked can rate, and the rating does not say who that is.
INSERT INTO ai_ratings(message_id,good,reason,note)
SELECT m.id,sqlc.arg(good)::boolean,sqlc.arg(reason)::text,sqlc.arg(note)::text FROM ai_messages m JOIN ai_chats c ON c.id=m.chat_id
WHERE m.id=sqlc.arg(message)::bigint AND m.role='assistant' AND c.id=sqlc.arg(chat)::uuid AND c.person_id=sqlc.arg(actor)::uuid
ON CONFLICT(message_id) DO UPDATE SET good=excluded.good,reason=excluded.reason,note=excluded.note;

-- name: UnrateAnswer :exec
DELETE FROM ai_ratings r USING ai_messages m,ai_chats c
WHERE r.message_id=m.id AND c.id=m.chat_id AND m.id=sqlc.arg(message)::bigint AND c.id=sqlc.arg(chat)::uuid AND c.person_id=sqlc.arg(actor)::uuid;

-- name: AddAIMessage :exec
INSERT INTO ai_messages(chat_id,role,content,ending) VALUES(sqlc.arg(chat_id)::uuid,sqlc.arg(role)::text,sqlc.arg(content)::json,sqlc.arg(ending)::text);

-- name: StartResearch :exec
UPDATE ai_chats SET working_on=sqlc.arg(usage)::bigint,working_until=now()+interval '40 seconds' WHERE id=sqlc.arg(id)::uuid;

-- name: KeepResearching :execrows
-- Nothing is kept after the person pressed Stop or deleted the chat.
UPDATE ai_chats SET working_until=now()+interval '40 seconds' WHERE id=sqlc.arg(id)::uuid AND working_on=sqlc.arg(usage)::bigint AND working_until IS NOT NULL;

-- name: EndResearch :exec
UPDATE ai_chats SET working_until=NULL WHERE id=sqlc.arg(id)::uuid AND working_on=sqlc.arg(usage)::bigint;

-- name: StopResearch :execrows
UPDATE ai_chats SET working_until=NULL WHERE id=sqlc.arg(id)::uuid AND person_id=sqlc.arg(actor)::uuid;

-- name: TouchAIChat :exec
-- The first question becomes the title until the person renames the chat.
UPDATE ai_chats SET used_at=now(),title=CASE WHEN title='' THEN sqlc.arg(title)::text ELSE title END WHERE id=sqlc.arg(id)::uuid;

-- name: DropUnfinishedAnswer :exec
-- Only the last message, and only one that ended early, so a retry answers the same question.
DELETE FROM ai_messages d WHERE d.chat_id=sqlc.arg(chat_id)::uuid AND d.ending<>'' AND d.id=(SELECT max(o.id) FROM ai_messages o WHERE o.chat_id=sqlc.arg(chat_id)::uuid);

-- name: NoteChatProjects :exec
INSERT INTO ai_chat_projects(chat_id,project_id) SELECT sqlc.arg(chat_id)::uuid,p.id FROM projects p
WHERE p.key=ANY(sqlc.arg(keys)::text[]) ON CONFLICT DO NOTHING;

-- name: DiscardOldChats :execrows
DELETE FROM ai_chats WHERE id IN (SELECT id FROM ai_chats WHERE used_at<now()-interval '90 days' LIMIT 100);

-- name: ItemToChange :one
-- The values a suggestion changes, for someone who may change them, in a project that lets Pilot suggest changes.
SELECT w.id,w.number,p.key AS project_key,p.id AS project_id,w.title,w.description,w.priority,w.state_id,st.name AS state,
 coalesce(w.start_date::text,'')::text AS start_date,coalesce(w.due_date::text,'')::text AS due_date,
 w.module_id,coalesce(m.name,'')::text AS module,w.cycle_id,coalesce(c.name,'')::text AS cycle,(w.archived_at IS NOT NULL)::boolean AS archived,
 ARRAY(SELECT a.person_id FROM item_assignees a WHERE a.item_id=w.id ORDER BY a.person_id)::uuid[] AS assignees,
 ARRAY(SELECT l.label_id FROM item_labels l WHERE l.item_id=w.id ORDER BY l.label_id)::uuid[] AS labels
FROM work_items w JOIN projects p ON p.id=w.project_id JOIN project_states st ON st.id=w.state_id
LEFT JOIN modules m ON m.id=w.module_id LEFT JOIN cycles c ON c.id=w.cycle_id LEFT JOIN ai_project_settings a ON a.project_id=p.id
-- By number, an old key leads to the item after it moved to another project (ATL-268).
WHERE (p.key=sqlc.arg(key)::text AND w.id=sqlc.narg(item_id)::uuid OR w.id=item_by_key(sqlc.arg(key)::text,sqlc.narg(number)::bigint))
 AND coalesce(a.mode,'propose')='propose' AND project_can(p.id,sqlc.arg(actor)::uuid,'items.write')
FOR UPDATE OF w;

-- name: ChangeChoices :many
-- What a name in a suggestion can stand for.
WITH target AS (
 SELECT p.id FROM projects p WHERE p.key=sqlc.arg(key)::text
 AND project_can(p.id,sqlc.arg(actor)::uuid,'items.write')
)
SELECT x.field::text AS field,x.id::uuid AS id,x.name::text AS name FROM (
 SELECT 'state' AS field,s.id,s.name,CASE s.state_group WHEN 'backlog' THEN 0 WHEN 'unstarted' THEN 1 ELSE 3 END AS grp,s.position::bigint AS pos FROM project_states s JOIN target t ON t.id=s.project_id
 UNION ALL SELECT 'assignee',u.id,u.name,0,0 FROM target t JOIN project_members pm ON pm.project_id=t.id JOIN people u ON u.id=pm.person_id AND u.active AND NOT u.machine
 UNION ALL SELECT 'module',m.id,m.name,0,0 FROM modules m JOIN target t ON t.id=m.project_id
 UNION ALL SELECT 'cycle',c.id,c.name,0,-EXTRACT(EPOCH FROM c.starts_on)::bigint FROM cycles c JOIN target t ON t.id=c.project_id
 UNION ALL SELECT 'label',l.id,l.name,0,l.position::bigint FROM labels l JOIN target t ON t.id=l.project_id
) x ORDER BY x.field,x.grp,x.pos,x.name,x.id;

-- name: AddSuggestion :exec
INSERT INTO ai_suggestions(id,chat_id,call_id,position,project_id,item_id,is_new,fields)
SELECT sqlc.arg(id)::uuid,sqlc.arg(chat_id)::uuid,sqlc.arg(call_id)::text,sqlc.arg(position)::int,p.id,sqlc.narg(item_id)::uuid,sqlc.narg(item_id)::uuid IS NULL,sqlc.arg(fields)::jsonb
FROM projects p WHERE p.key=sqlc.arg(key)::text;

-- name: Suggestions :many
-- Only called for a chat that its owner may open.
-- Work that moved to another project since is shown with its key there (ATL-268).
SELECT s.id,s.call_id,s.is_new,s.fields,coalesce(wp.key,p.key)::text AS project_key,coalesce(wp.name,p.name)::text AS project_name,coalesce(w.number,0)::bigint AS number,coalesce(w.title,'')::text AS title,
 (CASE WHEN s.status='open' AND s.created_at<now()-interval '24 hours' THEN 'expired' ELSE s.status END)::text AS status
FROM ai_suggestions s JOIN projects p ON p.id=s.project_id LEFT JOIN work_items w ON w.id=s.item_id LEFT JOIN projects wp ON wp.id=w.project_id
WHERE s.chat_id=sqlc.arg(chat_id)::uuid ORDER BY s.created_at,s.call_id,s.position;

-- name: LockSuggestion :one
-- The lock makes a second click wait, and then find it already done.
SELECT s.id,s.item_id,s.is_new,s.fields,s.activity,p.key AS project_key,coalesce(a.mode,'propose')::text AS mode,
 (CASE WHEN s.status='open' AND s.created_at<now()-interval '24 hours' THEN 'expired' ELSE s.status END)::text AS status
FROM ai_suggestions s JOIN projects p ON p.id=s.project_id LEFT JOIN ai_project_settings a ON a.project_id=p.id
WHERE s.id=sqlc.arg(id)::uuid AND s.chat_id=sqlc.arg(chat_id)::uuid FOR UPDATE OF s;

-- name: SaveSuggestion :exec
UPDATE ai_suggestions SET status=sqlc.arg(status)::text,fields=sqlc.arg(fields)::jsonb,item_id=sqlc.narg(item_id)::uuid,activity=sqlc.arg(activity)::bigint[] WHERE id=sqlc.arg(id)::uuid;

-- name: ActivityJustAdded :many
-- What this person's current transaction added to an item's history.
SELECT id FROM item_activities WHERE item_id=sqlc.arg(item_id)::uuid AND actor=sqlc.arg(actor)::uuid AND at=now() ORDER BY id;

-- name: OthersWorkedOn :one
SELECT EXISTS(SELECT 1 FROM item_activities WHERE item_id=sqlc.arg(item_id)::uuid AND actor<>sqlc.arg(actor)::uuid)::boolean AS others;

-- name: MarkPilotSource :exec
SELECT set_config('app.via','pilot',true);

-- name: MarkAppSource :exec
-- History then names the app that a person connected.
SELECT set_config('app.via','app:'||sqlc.arg(app)::text,true);

-- name: StartPilotReply :execrows
INSERT INTO ai_replies(question_id,item_id,person_id,chat_id)
SELECT c.id,w.id,c.author,sqlc.arg(chat_id)::uuid FROM item_comments c JOIN work_items w ON w.id=c.item_id
WHERE c.id=sqlc.arg(question_id)::bigint AND c.deleted_at IS NULL AND w.id=sqlc.arg(item_id)::uuid AND c.author=sqlc.arg(person_id)::uuid AND ai_on(w.project_id);

-- name: PilotProjects :many
-- What the person who asked can read. in_comments tells whether the project lets a reply in another project read it.
SELECT p.key,p.name,coalesce(a.mode,'propose')::text AS mode,project_can(p.id,sqlc.arg(actor)::uuid,'items.write')::boolean AS can_edit,coalesce(a.read_files,false)::boolean AS read_files,coalesce(a.read_code,false)::boolean AS read_code,coalesce(a.read_source,false)::boolean AS read_source,
 coalesce(a.in_comments,true)::boolean AS in_comments
FROM projects home CROSS JOIN projects p LEFT JOIN ai_project_settings a ON a.project_id=p.id
WHERE home.key=sqlc.arg(key)::text AND coalesce(a.mode,'propose')<>'off'
 AND project_can(p.id,sqlc.arg(actor)::uuid,'project.read')
ORDER BY p.name,p.key;

-- name: PilotWikiOpen :one
SELECT (NOT EXISTS(SELECT 1 FROM projects p JOIN people u ON u.active AND u.kind<>'bot' AND project_can(p.id,u.id,'project.read')
 WHERE p.key=sqlc.arg(key)::text AND NOT can(u.id,'wiki.read')))::boolean AS open;

-- name: ReadyPilotReply :one
-- A reply still running, held until its answer is posted, while the person who asked may read the item.
SELECT r.item_id,pilot()::uuid AS pilot FROM ai_replies r JOIN work_items w ON w.id=r.item_id
WHERE r.question_id=sqlc.arg(question_id)::bigint AND r.status='running' AND project_can(w.project_id,r.person_id,'project.read')
 AND NOT EXISTS(SELECT 1 FROM projects p WHERE p.id=w.project_id AND p.archived_at IS NOT NULL) FOR UPDATE OF r;

-- name: FinishPilotReply :exec
UPDATE ai_replies SET status='done',answer_id=sqlc.arg(answer_id)::bigint WHERE question_id=sqlc.arg(question_id)::bigint;

-- name: KeepPrivateReply :execrows
-- An answer only for the person who asked. It is not a comment, so nobody else is told or can read it.
UPDATE ai_replies r SET status='done',private_answer=sqlc.arg(body)::text FROM work_items w
WHERE r.question_id=sqlc.arg(question_id)::bigint AND r.status='running' AND w.id=r.item_id AND project_can(w.project_id,r.person_id,'project.read')
 AND NOT EXISTS(SELECT 1 FROM projects p WHERE p.id=w.project_id AND p.archived_at IS NOT NULL)
 AND EXISTS(SELECT 1 FROM item_comments asked WHERE asked.id=r.question_id AND asked.deleted_at IS NULL);

-- name: TellAboutReply :exec
-- The person who asked hears of the answer, also without watching the item.
INSERT INTO inbox_entries(recipient,activity_id) VALUES(sqlc.arg(person_id)::uuid,sqlc.arg(activity_id)::bigint) ON CONFLICT DO NOTHING;

-- name: FailPilotReply :exec
UPDATE ai_replies SET status='failed',message=sqlc.arg(message)::text WHERE question_id=sqlc.arg(question_id)::bigint AND status='running';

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
-- out, so a project's choice holds everywhere (ATL-230).
SELECT DISTINCT r.host::uuid AS host_id,r.repository_id FROM project_repositories r JOIN projects p ON p.id=r.project_id
 LEFT JOIN ai_project_settings a ON a.project_id=p.id
WHERE NOT (coalesce(a.mode,'propose')<>'off' AND coalesce(a.read_source,false));

-- name: MayDeleteOwnComment :one
-- A comment of the person, while they may edit the item.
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
-- Pilot is offered in a project's @ picker to people who may use it, where AI is on.
SELECT (can(sqlc.arg(actor)::uuid,'ai.use') AND ai_on(p.id))::boolean FROM projects p WHERE p.key=sqlc.arg(key)::text;
