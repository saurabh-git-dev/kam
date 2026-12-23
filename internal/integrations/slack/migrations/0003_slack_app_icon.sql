-- description: The icon an admin uploads for the Slack app, kept with its name and command
-- needs: core/0028_notifications_drop_rule_functions
-- migrate: up
ALTER TABLE slack_app_names ADD COLUMN icon bytea;

-- migrate: down
ALTER TABLE slack_app_names DROP COLUMN icon;
