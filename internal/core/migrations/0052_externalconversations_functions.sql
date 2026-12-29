-- description: Queue an item's changes for its linked conversations, and show changed links on open item pages
-- migrate: up
CREATE FUNCTION queue_external_conversation_post() RETURNS trigger
    LANGUAGE plpgsql
    AS $$
BEGIN
 INSERT INTO external_conversation_posts(item_id,object_id,activity_id)
 SELECT l.item_id,l.object_id,NEW.id FROM item_external_conversation_links l
 WHERE l.item_id=NEW.item_id AND l.updates_by IS NOT NULL AND NEW.field IN ('state','assignee');
 RETURN NEW;
END $$;

CREATE TRIGGER queue_external_conversation_post AFTER INSERT ON item_activities FOR EACH ROW WHEN ((new.via <> 'import'::text)) EXECUTE FUNCTION queue_external_conversation_post();

CREATE TRIGGER announce_delete AFTER DELETE ON item_external_conversation_links REFERENCING OLD TABLE AS changed FOR EACH STATEMENT EXECUTE FUNCTION items_changed();

CREATE TRIGGER announce_insert AFTER INSERT ON item_external_conversation_links REFERENCING NEW TABLE AS changed FOR EACH STATEMENT EXECUTE FUNCTION items_changed();

CREATE TRIGGER announce_update AFTER UPDATE ON item_external_conversation_links REFERENCING NEW TABLE AS changed FOR EACH STATEMENT EXECUTE FUNCTION items_changed();

-- migrate: down
DROP TRIGGER announce_delete ON item_external_conversation_links;
DROP TRIGGER announce_insert ON item_external_conversation_links;
DROP TRIGGER announce_update ON item_external_conversation_links;
DROP TRIGGER queue_external_conversation_post ON item_activities;
DROP FUNCTION queue_external_conversation_post();
