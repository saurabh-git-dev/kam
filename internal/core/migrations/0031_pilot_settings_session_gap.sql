-- description: How long a conversation that goes on, such as a direct message, keeps its Pilot session
-- migrate: up
ALTER TABLE pilot_settings ADD COLUMN session_gap_hours integer DEFAULT 12 NOT NULL,
 ADD CONSTRAINT pilot_settings_session_gap_hours_check CHECK (((session_gap_hours >= 1) AND (session_gap_hours <= 720)));
-- migrate: down
ALTER TABLE pilot_settings DROP COLUMN session_gap_hours;
