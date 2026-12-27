-- description: Outgoing email is set up in kam settings instead of the server's environment
-- migrate: up
-- The settings without their secrets, by kind of mail: transactional, and notifications when they go another way.
ALTER TABLE instance_settings ADD COLUMN email_settings jsonb NOT NULL DEFAULT '{}'::jsonb;
-- Their passwords and keys, sealed with KAM_SECRET_KEY, by the same kinds.
ALTER TABLE instance_settings ADD COLUMN sealed_email_secrets bytea;
-- migrate: down
ALTER TABLE instance_settings DROP COLUMN sealed_email_secrets;
ALTER TABLE instance_settings DROP COLUMN email_settings;
