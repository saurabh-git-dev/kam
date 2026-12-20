-- description: Slack's triggers: thread posts for item changes, deliveries of an unlinked account, live changes of tracked threads
-- needs: core/0036_notifications_reaction_notes
-- migrate: up
CREATE OR REPLACE FUNCTION slack_drop_deliveries() RETURNS trigger
    LANGUAGE plpgsql
    AS $$
BEGIN
 DELETE FROM chat_notifications WHERE person_id=OLD.person_id;
 RETURN OLD;
END $$;

CREATE OR REPLACE TRIGGER slack_drop_deliveries AFTER DELETE ON slack_account_links FOR EACH ROW EXECUTE FUNCTION slack_drop_deliveries();

CREATE OR REPLACE TRIGGER slack_announce_delete AFTER DELETE ON slack_item_threads REFERENCING OLD TABLE AS changed FOR EACH STATEMENT EXECUTE FUNCTION items_changed();
CREATE OR REPLACE TRIGGER slack_announce_insert AFTER INSERT ON slack_item_threads REFERENCING NEW TABLE AS changed FOR EACH STATEMENT EXECUTE FUNCTION items_changed();
CREATE OR REPLACE TRIGGER slack_announce_update AFTER UPDATE ON slack_item_threads REFERENCING NEW TABLE AS changed FOR EACH STATEMENT EXECUTE FUNCTION items_changed();

CREATE OR REPLACE FUNCTION slack_queue_thread_post() RETURNS trigger
    LANGUAGE plpgsql
    AS $$
BEGIN
 INSERT INTO slack_thread_posts(thread_id,activity_id)
 SELECT t.id,NEW.id FROM slack_item_threads t
 WHERE t.item_id=NEW.item_id AND t.updates_by IS NOT NULL AND NEW.field IN ('state','assignee');
 RETURN NEW;
END $$;

CREATE OR REPLACE TRIGGER slack_queue_thread_post AFTER INSERT ON item_activity FOR EACH ROW WHEN ((new.via <> 'import'::text)) EXECUTE FUNCTION slack_queue_thread_post();

CREATE OR REPLACE FUNCTION slack_keep_notification_account() RETURNS trigger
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

CREATE OR REPLACE TRIGGER slack_keep_notification_account AFTER INSERT OR DELETE OR UPDATE OF notify, person_id ON slack_account_links FOR EACH ROW EXECUTE FUNCTION slack_keep_notification_account();

-- migrate: down
DROP TRIGGER IF EXISTS slack_keep_notification_account ON slack_account_links;
DROP FUNCTION IF EXISTS slack_keep_notification_account;
DROP TRIGGER IF EXISTS slack_drop_deliveries ON slack_account_links;
DROP TRIGGER IF EXISTS slack_announce_delete ON slack_item_threads;
DROP TRIGGER IF EXISTS slack_announce_insert ON slack_item_threads;
DROP TRIGGER IF EXISTS slack_announce_update ON slack_item_threads;
DROP TRIGGER IF EXISTS slack_queue_thread_post ON item_activity;
DROP FUNCTION IF EXISTS slack_drop_deliveries;
DROP FUNCTION IF EXISTS slack_queue_thread_post;
