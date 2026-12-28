-- description: Pilot opens sub sessions for longer lookups, with limits, time limits and the model list a request used
-- migrate: up
ALTER TABLE pilot_sessions ADD COLUMN parent_id uuid,
 ADD CONSTRAINT pilot_sessions_parent_id_fkey FOREIGN KEY (parent_id) REFERENCES pilot_sessions(id) ON DELETE CASCADE;
-- The sub sessions of a session.
CREATE INDEX pilot_sessions_parent ON pilot_sessions (parent_id) WHERE (parent_id IS NOT NULL);
ALTER TABLE pilot_requests ADD COLUMN model_list text DEFAULT 'chat'::text NOT NULL,
 ADD COLUMN sub boolean DEFAULT false NOT NULL;
-- Chats and comments asked the chat model; everything else asked the general list.
UPDATE pilot_requests SET model_list='general' WHERE category NOT IN ('chat','comment');
ALTER TABLE pilot_settings ADD COLUMN sub_sessions integer DEFAULT 5 NOT NULL,
 ADD COLUMN reasoning_at_once integer DEFAULT 3 NOT NULL,
 ADD COLUMN answer_minutes integer DEFAULT 10 NOT NULL,
 ADD COLUMN reasoning_minutes integer DEFAULT 15 NOT NULL,
 ADD COLUMN progress_minutes integer DEFAULT 5 NOT NULL,
 ADD CONSTRAINT pilot_settings_sub_sessions_check CHECK (((sub_sessions >= 0) AND (sub_sessions <= 20))),
 ADD CONSTRAINT pilot_settings_reasoning_at_once_check CHECK (((reasoning_at_once >= 0) AND (reasoning_at_once <= sub_sessions))),
 ADD CONSTRAINT pilot_settings_answer_minutes_check CHECK (((answer_minutes >= 1) AND (answer_minutes <= 60))),
 ADD CONSTRAINT pilot_settings_reasoning_minutes_check CHECK (((reasoning_minutes >= 1) AND (reasoning_minutes <= 120))),
 ADD CONSTRAINT pilot_settings_progress_minutes_check CHECK (((progress_minutes >= 0) AND (progress_minutes <= 60)));
-- migrate: down
ALTER TABLE pilot_settings DROP COLUMN progress_minutes, DROP COLUMN reasoning_minutes, DROP COLUMN answer_minutes,
 DROP COLUMN reasoning_at_once, DROP COLUMN sub_sessions;
ALTER TABLE pilot_requests DROP COLUMN sub, DROP COLUMN model_list;
DELETE FROM pilot_sessions WHERE parent_id IS NOT NULL;
ALTER TABLE pilot_sessions DROP COLUMN parent_id;
