-- description: How much of what a person said to Pilot near a place comes with a question there
-- migrate: up
ALTER TABLE pilot_settings ADD COLUMN nearby_exchanges integer DEFAULT 3 NOT NULL,
 ADD COLUMN nearby_hours integer DEFAULT 24 NOT NULL,
 ADD CONSTRAINT pilot_settings_nearby_exchanges_check CHECK (((nearby_exchanges >= 0) AND (nearby_exchanges <= 10))),
 ADD CONSTRAINT pilot_settings_nearby_hours_check CHECK (((nearby_hours >= 1) AND (nearby_hours <= 720)));
-- migrate: down
ALTER TABLE pilot_settings DROP COLUMN nearby_hours, DROP COLUMN nearby_exchanges;
