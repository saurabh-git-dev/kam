-- description: Pilot's budgets for one answer and for a sub session become team settings
-- migrate: up
ALTER TABLE pilot_settings
 ADD COLUMN answer_lookups integer DEFAULT 15 NOT NULL,
 ADD COLUMN sub_session_lookups integer DEFAULT 150 NOT NULL,
 ADD COLUMN answer_tokens bigint DEFAULT 4000000 NOT NULL,
 ADD COLUMN sub_session_minutes integer DEFAULT 30 NOT NULL,
 ADD CONSTRAINT pilot_settings_answer_lookups_check CHECK (((answer_lookups >= 1) AND (answer_lookups <= 200))),
 ADD CONSTRAINT pilot_settings_sub_session_lookups_check CHECK (((sub_session_lookups >= 1) AND (sub_session_lookups <= 1000))),
 ADD CONSTRAINT pilot_settings_answer_tokens_check CHECK (((answer_tokens >= 100000) AND (answer_tokens <= 100000000))),
 ADD CONSTRAINT pilot_settings_sub_session_minutes_check CHECK (((sub_session_minutes >= 1) AND (sub_session_minutes <= 240)));
-- migrate: down
ALTER TABLE pilot_settings DROP COLUMN answer_lookups, DROP COLUMN sub_session_lookups, DROP COLUMN answer_tokens,
 DROP COLUMN sub_session_minutes;
