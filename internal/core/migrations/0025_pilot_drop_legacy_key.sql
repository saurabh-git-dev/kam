-- description: Drop the single key of a Pilot service from before it could have several headers
-- migrate: up
DO $$ BEGIN
 IF EXISTS(SELECT 1 FROM pilot_connections WHERE sealed_key IS NOT NULL AND sealed_headers IS NULL) THEN
  RAISE EXCEPTION 'A service of Pilot still has a key saved in the old way: save its key again in Settings, then migrate';
 END IF;
END $$;
ALTER TABLE pilot_connections DROP COLUMN header, DROP COLUMN sealed_key;

-- migrate: down
ALTER TABLE pilot_connections ADD COLUMN header text DEFAULT 'Authorization'::text NOT NULL, ADD COLUMN sealed_key bytea;
