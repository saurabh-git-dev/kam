-- name: Settings :one
SELECT coalesce(a.enabled,false)::boolean AS enabled,EXISTS(SELECT 1 FROM ai_accounts v WHERE v.enabled)::boolean AS has_provider,
 -- An empty allowance is no limit. Unsaved says that nothing was saved yet, so a new row's allowances apply.
 a.person_daily_allowance,a.person_monthly_allowance,a.team_monthly_allowance,(a.one IS NULL)::boolean AS unsaved,
 coalesce(a.web_mode,'off')::text AS web_mode,coalesce(a.web_sites,'{}')::text[] AS web_sites,
 coalesce(a.chat_instructions,'')::text AS chat_instructions,coalesce(a.summary_instructions,'')::text AS summary_instructions,
 coalesce(a.archived_days,90)::integer AS archived_days
-- instance_settings always has its one row, so there is an answer before anything is saved.
FROM instance_settings i LEFT JOIN pilot_settings a ON true;

-- name: SetInstructions :exec
INSERT INTO pilot_settings(chat_instructions,summary_instructions) VALUES(sqlc.arg(chats)::text,sqlc.arg(summaries)::text)
ON CONFLICT(one) DO UPDATE SET chat_instructions=excluded.chat_instructions,summary_instructions=excluded.summary_instructions;

-- name: Configure :exec
INSERT INTO pilot_settings(enabled,person_daily_allowance,person_monthly_allowance,team_monthly_allowance,web_mode,web_sites,archived_days)
VALUES(sqlc.arg(enabled)::boolean,sqlc.narg(person_daily_allowance)::double precision,sqlc.narg(person_monthly_allowance)::double precision,
 sqlc.narg(team_monthly_allowance)::double precision,
 coalesce(sqlc.narg(web_mode)::text,'off'),coalesce(sqlc.narg(web_sites)::text[],'{}'),
 coalesce(sqlc.narg(archived_days)::integer,90))
ON CONFLICT(one) DO UPDATE SET enabled=excluded.enabled,person_daily_allowance=excluded.person_daily_allowance,
 person_monthly_allowance=excluded.person_monthly_allowance,team_monthly_allowance=excluded.team_monthly_allowance,
 web_mode=coalesce(sqlc.narg(web_mode)::text,pilot_settings.web_mode),web_sites=coalesce(sqlc.narg(web_sites)::text[],pilot_settings.web_sites),
 archived_days=coalesce(sqlc.narg(archived_days)::integer,pilot_settings.archived_days);

-- name: ProjectSettings :many
-- allowed is the mode that holds: the project's own, at most the highest one the team allows.
SELECT p.id,p.key,p.name,coalesce(a.mode,'propose')::text AS mode,
 (CASE WHEN coalesce(a.mode,'propose') IN ('off','read') THEN coalesce(a.mode,'propose') ELSE (ARRAY['read','propose','act'])[least(array_position(ARRAY['read','propose','act'],coalesce(a.mode,'propose')),
  array_position(ARRAY['read','propose','act'],coalesce((SELECT t.highest_mode FROM pilot_settings t),'act')))] END)::text AS allowed,
 project_can(p.id,sqlc.arg(actor)::uuid,'project.manage',false)::boolean AS can_manage,
 project_can(p.id,sqlc.arg(actor)::uuid,'items.write',false)::boolean AS can_edit,coalesce(a.read_files,false)::boolean AS read_files,coalesce(a.read_code,false)::boolean AS read_code,coalesce(a.read_source,false)::boolean AS read_source,
 coalesce(a.in_comments,true)::boolean AS in_comments,(p.archived_at IS NOT NULL)::boolean AS archived
FROM projects p LEFT JOIN pilot_project_settings a ON a.project_id=p.id
WHERE project_can(p.id,sqlc.arg(actor)::uuid,'project.read',false)
ORDER BY p.name,p.key;

-- name: SetProjectSettings :execrows
INSERT INTO pilot_project_settings(project_id,mode,read_files,read_code,read_source,in_comments)
SELECT p.id,coalesce(sqlc.narg(mode)::text,'propose'),coalesce(sqlc.narg(read_files)::boolean,false),coalesce(sqlc.narg(read_code)::boolean,false),coalesce(sqlc.narg(read_source)::boolean,false),
 coalesce(sqlc.narg(in_comments)::boolean,true) FROM projects p
WHERE p.key=sqlc.arg(key)::text
 AND project_can(p.id,sqlc.arg(actor)::uuid,'project.manage',false)
ON CONFLICT(project_id) DO UPDATE SET mode=coalesce(sqlc.narg(mode)::text,pilot_project_settings.mode),
 read_files=coalesce(sqlc.narg(read_files)::boolean,pilot_project_settings.read_files),read_code=coalesce(sqlc.narg(read_code)::boolean,pilot_project_settings.read_code),read_source=coalesce(sqlc.narg(read_source)::boolean,pilot_project_settings.read_source),
 in_comments=coalesce(sqlc.narg(in_comments)::boolean,pilot_project_settings.in_comments);

-- name: CopyProjectSettings :exec
-- A project that keeps the defaults has no row, and then neither does the copy.
INSERT INTO pilot_project_settings(project_id,mode,read_files,read_code,read_source,in_comments)
SELECT sqlc.arg(target)::uuid,a.mode,a.read_files,a.read_code,a.read_source,a.in_comments FROM pilot_project_settings a
WHERE a.project_id=sqlc.arg(source)::uuid AND project_can(sqlc.arg(source)::uuid,sqlc.arg(actor)::uuid,'project.manage',true)
 AND project_can(sqlc.arg(target)::uuid,sqlc.arg(actor)::uuid,'project.manage',false);

-- name: LockSettings :one
-- Serializes the start of requests, so two at the same time cannot both pass a rule. Only while AI is on.
SELECT person_daily_allowance,person_monthly_allowance,team_monthly_allowance,sessions_at_once FROM pilot_settings a
WHERE a.enabled AND EXISTS(SELECT 1 FROM ai_accounts v WHERE v.enabled) FOR UPDATE OF a;

-- name: Allowances :one
-- The same without waiting, for a check while an answer is written. No row means AI was turned off.
SELECT person_daily_allowance,person_monthly_allowance,team_monthly_allowance FROM pilot_settings a
WHERE a.enabled AND EXISTS(SELECT 1 FROM ai_accounts v WHERE v.enabled);

-- name: PilotProjects :many
-- What the person who asked can read. in_comments tells whether the project lets a reply in another project read it,
-- and open_to_all whether everyone who can open the item's project can open this one too.
SELECT p.key,p.name,
 (NOT EXISTS(SELECT 1 FROM people u WHERE u.active AND u.kind<>'bot' AND project_can(home.id,u.id,'project.read',false) AND NOT project_can(p.id,u.id,'project.read',false)))::boolean AS open_to_all,coalesce(a.mode,'propose')::text AS mode,
 (CASE WHEN coalesce(a.mode,'propose') IN ('off','read') THEN coalesce(a.mode,'propose') ELSE (ARRAY['read','propose','act'])[least(array_position(ARRAY['read','propose','act'],coalesce(a.mode,'propose')),
  array_position(ARRAY['read','propose','act'],coalesce((SELECT t.highest_mode FROM pilot_settings t),'act')))] END)::text AS allowed,project_can(p.id,sqlc.arg(actor)::uuid,'items.write',false)::boolean AS can_edit,coalesce(a.read_files,false)::boolean AS read_files,coalesce(a.read_code,false)::boolean AS read_code,coalesce(a.read_source,false)::boolean AS read_source,
 coalesce(a.in_comments,true)::boolean AS in_comments,(p.archived_at IS NOT NULL)::boolean AS archived
FROM projects home CROSS JOIN projects p LEFT JOIN pilot_project_settings a ON a.project_id=p.id
WHERE home.key=sqlc.arg(key)::text AND coalesce(a.mode,'propose')<>'off'
 AND project_can(p.id,sqlc.arg(actor)::uuid,'project.read',false)
ORDER BY p.name,p.key;

-- name: PostRetryMinutes :one
SELECT coalesce((SELECT post_retry_minutes FROM pilot_settings),5)::integer;

-- name: SubSettings :one
SELECT sub_sessions,advisor_at_once,answer_minutes,collector_minutes,progress_minutes,sub_session_minutes FROM pilot_settings;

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

-- name: AnswerBudgets :one
-- What one answer may use, with the defaults before the team saved any: lookups for an answer and for a sub session,
-- tokens, and minutes for an answer and for a sub session.
SELECT coalesce(a.answer_lookups,15)::integer AS answer_lookups,coalesce(a.sub_session_lookups,150)::integer AS sub_session_lookups,
 coalesce(a.answer_tokens,4000000)::bigint AS answer_tokens,coalesce(a.answer_minutes,10)::integer AS answer_minutes,
 coalesce(a.sub_session_minutes,30)::integer AS sub_session_minutes
FROM instance_settings i LEFT JOIN pilot_settings a ON true;
