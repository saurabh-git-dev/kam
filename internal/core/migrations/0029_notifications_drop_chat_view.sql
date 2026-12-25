-- description: Drop the chat_notifications view: it only filtered notification_deliveries on one provider
-- migrate: up
DROP VIEW chat_notifications;

-- migrate: down
CREATE VIEW chat_notifications AS
 SELECT person_id,
    activity_id,
    due_at,
    attempts
   FROM notification_deliveries
  WHERE (provider = 'slack'::text)
  WITH LOCAL CHECK OPTION;
