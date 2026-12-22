-- description: The slash command Root chose for the app, and the one the app in Slack still has
-- needs: core/0027_notifications_digests
-- migrate: up
-- Empty command: the product's name. applied_command: the command the app in Slack has until it is next updated,
-- when that differs from command.
ALTER TABLE slack_app_names ADD COLUMN command text, ADD COLUMN applied_command text;

-- migrate: down
ALTER TABLE slack_app_names DROP COLUMN applied_command, DROP COLUMN command;
