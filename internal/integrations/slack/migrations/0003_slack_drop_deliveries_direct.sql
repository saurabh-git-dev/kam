-- description: Slack drops an unlinked account's deliveries from notification_deliveries itself, not through core's view
-- needs: core/0028_ai_builtin_tool_price
-- migrate: up
CREATE OR REPLACE FUNCTION slack_drop_deliveries() RETURNS trigger
    LANGUAGE plpgsql
    AS $$
BEGIN
 DELETE FROM notification_deliveries WHERE person_id=OLD.person_id AND provider='slack';
 RETURN OLD;
END $$;

-- migrate: down
CREATE OR REPLACE FUNCTION slack_drop_deliveries() RETURNS trigger
    LANGUAGE plpgsql
    AS $$
BEGIN
 DELETE FROM chat_notifications WHERE person_id=OLD.person_id;
 RETURN OLD;
END $$;
