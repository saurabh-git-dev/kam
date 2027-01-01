-- description: Pilot: the files that came with a message
-- migrate: up
-- A list of objects: key (the provider's for the file, empty for an upload to the web chat), name, type, size in
-- bytes, id (of the file in kam, once one is chosen) and left (why kam leaves the file out, or empty).
ALTER TABLE pilot_messages ADD COLUMN files jsonb;

-- migrate: down
ALTER TABLE pilot_messages DROP COLUMN files;
