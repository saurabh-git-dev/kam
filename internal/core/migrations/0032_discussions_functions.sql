-- description: Discussions: an item's changes wait for its subscriptions, and its links and subscriptions are announced
-- migrate: up
-- A status or assignee change waits for each subscription of the item that the provider has not stopped.
CREATE FUNCTION queue_discussion_post() RETURNS trigger
    LANGUAGE plpgsql
    AS $$
BEGIN
 INSERT INTO discussion_posts(item_id,channel_id,thread_key,activity_id,subscription_id)
 SELECT s.item_id,s.channel_id,s.thread_key,NEW.id,s.id FROM item_subscriptions s
 WHERE s.item_id=NEW.item_id AND s.stopped_at IS NULL AND NEW.field IN ('state','assignee');
 RETURN NEW;
END $$;

CREATE TRIGGER queue_discussion_post AFTER INSERT ON item_activities FOR EACH ROW WHEN ((new.via <> 'import'::text)) EXECUTE FUNCTION queue_discussion_post();

CREATE TRIGGER announce_delete AFTER DELETE ON item_discussion_links REFERENCING OLD TABLE AS changed FOR EACH STATEMENT EXECUTE FUNCTION items_changed();
CREATE TRIGGER announce_insert AFTER INSERT ON item_discussion_links REFERENCING NEW TABLE AS changed FOR EACH STATEMENT EXECUTE FUNCTION items_changed();
CREATE TRIGGER announce_update AFTER UPDATE ON item_discussion_links REFERENCING NEW TABLE AS changed FOR EACH STATEMENT EXECUTE FUNCTION items_changed();
CREATE TRIGGER announce_delete AFTER DELETE ON item_subscriptions REFERENCING OLD TABLE AS changed FOR EACH STATEMENT EXECUTE FUNCTION items_changed();
CREATE TRIGGER announce_insert AFTER INSERT ON item_subscriptions REFERENCING NEW TABLE AS changed FOR EACH STATEMENT EXECUTE FUNCTION items_changed();
CREATE TRIGGER announce_update AFTER UPDATE ON item_subscriptions REFERENCING NEW TABLE AS changed FOR EACH STATEMENT EXECUTE FUNCTION items_changed();

-- migrate: down
DROP TRIGGER announce_update ON item_subscriptions;
DROP TRIGGER announce_insert ON item_subscriptions;
DROP TRIGGER announce_delete ON item_subscriptions;
DROP TRIGGER announce_update ON item_discussion_links;
DROP TRIGGER announce_insert ON item_discussion_links;
DROP TRIGGER announce_delete ON item_discussion_links;
DROP TRIGGER queue_discussion_post ON item_activities;
DROP FUNCTION queue_discussion_post();
