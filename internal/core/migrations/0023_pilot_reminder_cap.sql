-- description: How many Pilot reminders each person may have running
-- migrate: up
ALTER TABLE pilot_settings ADD COLUMN reminder_cap integer DEFAULT 10 NOT NULL;
ALTER TABLE pilot_settings ADD CONSTRAINT pilot_settings_reminder_cap_check CHECK (((reminder_cap >= 0) AND (reminder_cap <= 100)));
-- migrate: down
ALTER TABLE pilot_settings DROP COLUMN reminder_cap;
