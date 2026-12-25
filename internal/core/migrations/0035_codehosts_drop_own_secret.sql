-- description: Drop own_secret: every repository's webhook has a secret of its own
-- migrate: up
ALTER TABLE code_host_repositories DROP COLUMN own_secret;

-- migrate: down
ALTER TABLE code_host_repositories ADD COLUMN own_secret boolean DEFAULT true NOT NULL;
