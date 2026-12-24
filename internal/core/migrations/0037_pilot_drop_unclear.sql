-- description: Slack messages that Pilot did not understand are no longer kept.
-- migrate: up
DROP TABLE pilot_unclear_questions;
ALTER TABLE pilot_settings DROP COLUMN keep_unclear;

-- migrate: down
-- The instructions came after keep_unclear, so they are made again after it, with what they held.
ALTER TABLE pilot_settings ADD COLUMN keep_unclear boolean DEFAULT false NOT NULL,
 ADD COLUMN chat_instructions_again text DEFAULT ''::text NOT NULL,
 ADD COLUMN summary_instructions_again text DEFAULT ''::text NOT NULL;
UPDATE pilot_settings SET chat_instructions_again=chat_instructions,summary_instructions_again=summary_instructions;
ALTER TABLE pilot_settings DROP COLUMN chat_instructions, DROP COLUMN summary_instructions;
ALTER TABLE pilot_settings RENAME COLUMN chat_instructions_again TO chat_instructions;
ALTER TABLE pilot_settings RENAME COLUMN summary_instructions_again TO summary_instructions;
ALTER TABLE pilot_settings ADD CONSTRAINT pilot_settings_chat_instructions_check CHECK ((length(chat_instructions) <= 4000)),
 ADD CONSTRAINT pilot_settings_summary_instructions_check CHECK ((length(summary_instructions) <= 4000));
CREATE TABLE pilot_unclear_questions (
    id bigint GENERATED ALWAYS AS IDENTITY,
    body text NOT NULL,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    CONSTRAINT pilot_unclear_questions_body_check CHECK ((length(body) <= 1000)),
    CONSTRAINT pilot_unclear_questions_pkey PRIMARY KEY (id)
);
CREATE INDEX pilot_unclear_questions_time ON pilot_unclear_questions (created_at);
