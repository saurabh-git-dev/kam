-- description: Note when a person was welcomed by email
-- migrate: up
ALTER TABLE people ADD COLUMN welcomed_at timestamp with time zone;
-- Whoever is here already knows their way around.
UPDATE people SET welcomed_at=now() WHERE kind='person';
-- migrate: down
ALTER TABLE people DROP COLUMN welcomed_at;
