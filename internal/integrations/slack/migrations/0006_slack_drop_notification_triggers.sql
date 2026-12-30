-- description: Slack tells core whom it can message when an account link changes, no longer by triggers that write core's tables
-- needs: core/0056_pilot_actions_file_session
-- migrate: up
DROP TRIGGER slack_drop_deliveries ON slack_account_links;
DROP TRIGGER slack_keep_notification_account ON slack_account_links;
DROP FUNCTION slack_drop_deliveries(),
 slack_keep_notification_account();

-- migrate: down
CREATE FUNCTION slack_drop_deliveries() RETURNS trigger
    LANGUAGE plpgsql
    AS $$
BEGIN
 DELETE FROM notification_deliveries WHERE person_id=OLD.person_id AND provider='slack';
 RETURN OLD;
END $$;

CREATE FUNCTION slack_keep_notification_account() RETURNS trigger
    LANGUAGE plpgsql
    AS $$
BEGIN
 IF TG_OP<>'INSERT' THEN
  DELETE FROM notification_accounts WHERE person_id=OLD.person_id AND provider='slack';
 END IF;
 IF TG_OP<>'DELETE' AND NEW.notify THEN
  INSERT INTO notification_accounts(person_id,provider) VALUES (NEW.person_id,'slack') ON CONFLICT DO NOTHING;
 END IF;
 RETURN NULL;
END $$;

CREATE TRIGGER slack_drop_deliveries AFTER DELETE ON slack_account_links FOR EACH ROW EXECUTE FUNCTION slack_drop_deliveries();

CREATE TRIGGER slack_keep_notification_account AFTER INSERT OR DELETE OR UPDATE OF notify, person_id ON slack_account_links FOR EACH ROW EXECUTE FUNCTION slack_keep_notification_account();
