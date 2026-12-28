-- description: Whether an answer of Pilot used what was said in a private place
-- migrate: up
ALTER TABLE pilot_requests ADD COLUMN private_context boolean DEFAULT false NOT NULL;
-- migrate: down
ALTER TABLE pilot_requests DROP COLUMN private_context;
