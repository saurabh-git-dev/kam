-- description: Drop project_key of GitHub's deliveries, which nothing writes or reads
-- needs: core/0025_pilot_drop_legacy_key
-- migrate: up
ALTER TABLE github_deliveries DROP COLUMN project_key;

-- migrate: down
ALTER TABLE github_deliveries ADD COLUMN project_key text;
