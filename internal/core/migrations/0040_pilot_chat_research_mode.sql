-- description: A chat's category says how it started and research is a mode it remembers; a request keeps its category, kind and mode
-- migrate: up
-- How a chat started, such as chat, summary, cause, plan, slack or comment. Comments' chats had no category.
UPDATE pilot_chats c SET category=CASE WHEN c.research<>'' THEN c.research WHEN c.category='Summaries' THEN 'summary'
 WHEN c.category='Slack' THEN 'slack'
 WHEN EXISTS(SELECT 1 FROM pilot_requests r WHERE r.chat_id=c.id AND r.feature='comment') THEN 'comment' ELSE 'chat' END;
ALTER TABLE pilot_chats ALTER COLUMN category SET DEFAULT 'chat'::text;
-- Research was the kind of chat; it is now the last choice of research mode for its next message.
ALTER TABLE pilot_chats DROP CONSTRAINT pilot_chats_research_check,
 ALTER COLUMN research DROP DEFAULT,
 ALTER COLUMN research TYPE boolean USING research<>'',
 ALTER COLUMN research SET DEFAULT false;
-- Every archived chat goes after the days in Pilot's settings.
DROP INDEX pilot_chats_archived;
CREATE INDEX pilot_chats_archived ON pilot_chats (used_at) WHERE archived_at IS NOT NULL;

-- A request keeps the category of its chat, or the one given when it has no chat yet, so usage keeps it after the chat
-- is gone. Kind is what it did: answer, summary or compact. Research says it ran in research mode.
ALTER TABLE pilot_requests ADD COLUMN category text DEFAULT ''::text NOT NULL,
 ADD COLUMN kind text DEFAULT 'answer'::text NOT NULL,
 ADD COLUMN research boolean DEFAULT false NOT NULL;
UPDATE pilot_requests r SET category=c.category FROM pilot_chats c WHERE c.id=r.chat_id;
UPDATE pilot_requests SET category='summary',kind='summary' WHERE feature IN ('item_summary','project_summary');
UPDATE pilot_requests SET kind='compact' WHERE feature='compact';
UPDATE pilot_requests SET research=true WHERE feature='research';
UPDATE pilot_requests SET category=CASE feature WHEN 'slack' THEN 'slack' WHEN 'comment' THEN 'comment'
 WHEN 'research' THEN 'cause' ELSE 'chat' END WHERE category='';
ALTER TABLE pilot_requests ALTER COLUMN category DROP DEFAULT,
 ALTER COLUMN kind DROP DEFAULT,
 DROP COLUMN feature,
 DROP COLUMN task;

-- migrate: down
ALTER TABLE pilot_requests ADD COLUMN feature text DEFAULT 'chat'::text NOT NULL,
 ADD COLUMN task text DEFAULT 'chat'::text NOT NULL;
UPDATE pilot_requests SET feature=CASE WHEN kind='compact' THEN 'compact' WHEN kind='summary' THEN 'item_summary'
 WHEN research THEN 'research' WHEN category IN ('slack','comment') THEN category ELSE 'chat' END,
 task=CASE WHEN kind<>'answer' THEN 'summary' WHEN category='slack' THEN 'general' ELSE 'chat' END;
ALTER TABLE pilot_requests ALTER COLUMN feature DROP DEFAULT,
 ALTER COLUMN task DROP DEFAULT;
-- The columns after them come back in their order.
ALTER TABLE pilot_requests RENAME COLUMN status TO status_again;
ALTER TABLE pilot_requests RENAME COLUMN created_at TO created_at_again;
ALTER TABLE pilot_requests RENAME COLUMN ended_at TO ended_at_again;
ALTER TABLE pilot_requests ADD COLUMN status text DEFAULT 'running'::text NOT NULL,
 ADD COLUMN created_at timestamp with time zone DEFAULT now() NOT NULL,
 ADD COLUMN ended_at timestamp with time zone;
UPDATE pilot_requests SET status=status_again,created_at=created_at_again,ended_at=ended_at_again;
DROP INDEX pilot_requests_period;
DROP INDEX pilot_requests_running;
ALTER TABLE pilot_requests DROP COLUMN status_again,
 DROP COLUMN created_at_again,
 DROP COLUMN ended_at_again,
 DROP COLUMN category,
 DROP COLUMN kind,
 DROP COLUMN research;
CREATE INDEX pilot_requests_period ON pilot_requests (created_at);
CREATE INDEX pilot_requests_running ON pilot_requests (person_id) WHERE status = 'running';

DROP INDEX pilot_chats_archived;
ALTER TABLE pilot_chats ALTER COLUMN research DROP DEFAULT,
 ALTER COLUMN research TYPE text USING CASE WHEN category IN ('cause','plan') THEN category ELSE '' END,
 ALTER COLUMN research SET DEFAULT ''::text,
 ADD CONSTRAINT pilot_chats_research_check CHECK ((research = ANY (ARRAY[''::text, 'cause'::text, 'plan'::text])));
UPDATE pilot_chats SET category=CASE category WHEN 'summary' THEN 'Summaries' WHEN 'slack' THEN 'Slack' ELSE '' END;
ALTER TABLE pilot_chats ALTER COLUMN category SET DEFAULT ''::text;
CREATE INDEX pilot_chats_archived ON pilot_chats (used_at) WHERE archived_at IS NOT NULL AND category <> ''::text;
