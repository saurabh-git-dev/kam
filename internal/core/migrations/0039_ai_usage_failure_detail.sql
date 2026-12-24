-- description: A failed call keeps what the provider said, so an admin can read why it failed
-- migrate: up
ALTER TABLE ai_usage ADD COLUMN failure_detail text DEFAULT ''::text NOT NULL;

-- migrate: down
ALTER TABLE ai_usage DROP COLUMN failure_detail;
