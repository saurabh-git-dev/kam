-- description: Slack gets people's reminders unless they choose otherwise
-- needs: core/0022_reminders_tables
-- migrate: up
UPDATE notification_places SET reminders = true WHERE person_id IS NULL AND provider = 'slack';
-- migrate: down
UPDATE notification_places SET reminders = false WHERE person_id IS NULL AND provider = 'slack';
