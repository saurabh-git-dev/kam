-- description: Messages to Pilot wait and are answered together; an answer that stopped is run again or held
-- migrate: up
-- state is waiting while an answer runs in the session, held when it can't run again by itself, and empty once an
-- answer took it. text is what the person wrote, without what kam adds for the model.
ALTER TABLE pilot_messages ADD COLUMN state text DEFAULT ''::text NOT NULL,
 ADD COLUMN text text DEFAULT ''::text NOT NULL;
CREATE INDEX pilot_messages_waiting ON pilot_messages (session_id, id) WHERE state <> ''::text;
CREATE INDEX pilot_messages_words ON pilot_messages USING gin (to_tsvector('english'::regconfig, text)) WHERE text <> ''::text;
-- trigger is what started the request: message, choice, schedule or again. failure says why it did not finish.
ALTER TABLE pilot_requests ADD COLUMN trigger text DEFAULT 'message'::text NOT NULL,
 ADD COLUMN failure text DEFAULT ''::text NOT NULL;
ALTER TABLE pilot_settings ADD COLUMN waiting_messages integer DEFAULT 10 NOT NULL,
 ADD COLUMN sessions_at_once integer DEFAULT 15 NOT NULL,
 ADD COLUMN restart_resume_minutes integer DEFAULT 5 NOT NULL,
 ADD CONSTRAINT pilot_settings_waiting_messages_check CHECK (((waiting_messages >= 1) AND (waiting_messages <= 100))),
 ADD CONSTRAINT pilot_settings_sessions_at_once_check CHECK (((sessions_at_once >= 1) AND (sessions_at_once <= 100))),
 ADD CONSTRAINT pilot_settings_restart_resume_minutes_check CHECK (((restart_resume_minutes >= 0) AND (restart_resume_minutes <= 60)));
-- migrate: down
ALTER TABLE pilot_settings DROP COLUMN restart_resume_minutes, DROP COLUMN sessions_at_once, DROP COLUMN waiting_messages;
ALTER TABLE pilot_requests DROP COLUMN failure, DROP COLUMN trigger;
DROP INDEX pilot_messages_words;
DROP INDEX pilot_messages_waiting;
ALTER TABLE pilot_messages DROP COLUMN text, DROP COLUMN state;
