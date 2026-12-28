-- description: How long kam tries again to post an answer of Pilot that a place refused
-- migrate: up
ALTER TABLE pilot_settings ADD COLUMN post_retry_minutes integer DEFAULT 5 NOT NULL,
 ADD CONSTRAINT pilot_settings_post_retry_minutes_check CHECK (((post_retry_minutes >= 0) AND (post_retry_minutes <= 60)));
-- migrate: down
ALTER TABLE pilot_settings DROP COLUMN post_retry_minutes;
