-- description: Which browser and system each web session signed in from
-- migrate: up
ALTER TABLE oauth_grants ADD COLUMN device text;
-- migrate: down
ALTER TABLE oauth_grants DROP COLUMN IF EXISTS device;
