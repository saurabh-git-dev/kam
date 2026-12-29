-- description: Pilot keeps the kind of each question, and the team sets how many tokens its helpers may use for one
-- migrate: up
ALTER TABLE pilot_requests ADD COLUMN question_kind text;
ALTER TABLE pilot_settings ADD COLUMN helper_tokens bigint DEFAULT 2000000 NOT NULL;
ALTER TABLE pilot_settings ADD CONSTRAINT pilot_settings_helper_tokens_check CHECK (((helper_tokens >= 0) AND (helper_tokens <= 100000000)));
-- migrate: down
ALTER TABLE pilot_settings DROP COLUMN helper_tokens;
ALTER TABLE pilot_requests DROP COLUMN question_kind;
