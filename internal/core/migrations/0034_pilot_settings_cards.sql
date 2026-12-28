-- description: How long Pilot's cards last, and when a pressed button checks again what it changes
-- migrate: up
ALTER TABLE pilot_settings ADD COLUMN create_card_hours integer DEFAULT 6 NOT NULL,
 ADD COLUMN card_hours integer DEFAULT 24 NOT NULL,
 ADD COLUMN card_refresh_minutes integer DEFAULT 15 NOT NULL,
 ADD CONSTRAINT pilot_settings_create_card_hours_check CHECK (((create_card_hours >= 1) AND (create_card_hours <= 720))),
 ADD CONSTRAINT pilot_settings_card_hours_check CHECK (((card_hours >= 1) AND (card_hours <= 720))),
 ADD CONSTRAINT pilot_settings_card_refresh_minutes_check CHECK (((card_refresh_minutes >= 1) AND (card_refresh_minutes <= 1440)));
-- migrate: down
ALTER TABLE pilot_settings DROP COLUMN card_refresh_minutes, DROP COLUMN card_hours, DROP COLUMN create_card_hours;
