-- description: The functions and triggers of externalconversations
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

-- migrate: down
DROP TRIGGER queue_external_conversation_post ON item_activities;
DROP FUNCTION queue_external_conversation_post();
