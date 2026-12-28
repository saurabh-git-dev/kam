-- description: The places where the team turned Pilot off
-- migrate: up
ALTER TABLE pilot_settings ADD COLUMN surfaces_off text[] DEFAULT '{}'::text[] NOT NULL;
-- migrate: down
ALTER TABLE pilot_settings DROP COLUMN surfaces_off;
