-- description: A channel says whether it is set up, so that nothing waits for one that can't send
-- migrate: up
ALTER TABLE notification_providers ADD COLUMN ready boolean DEFAULT true NOT NULL;
-- migrate: down
ALTER TABLE notification_providers DROP COLUMN ready;
