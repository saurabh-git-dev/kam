-- description: A reaction to a comment is an activity of its own: inbox entries lose the columns of a reaction notice
-- migrate: up
-- Reaction notices sat on the comment's activity; they are dropped, not converted.
DELETE FROM inbox_entries WHERE reaction IS NOT NULL;
ALTER TABLE inbox_entries DROP CONSTRAINT inbox_entries_reacted_by_fkey,
 DROP COLUMN reaction,DROP COLUMN reacted_by,DROP COLUMN reacted_at;

-- A reaction queues itself for the comment's author only, and does not count as a change of the item.
DROP TRIGGER queue_notification ON item_activities;
CREATE TRIGGER queue_notification AFTER INSERT ON item_activities FOR EACH ROW WHEN (((new.field <> ALL (ARRAY['reminder'::text, 'code'::text, 'comment deleted'::text, 'comment restored'::text, 'reaction'::text])) AND ((new.field <> 'comment edited'::text) OR (cardinality(new.mentions) > 0)) AND (new.via <> ALL (ARRAY['import'::text, 'restore'::text])))) EXECUTE FUNCTION queue_notification();
DROP TRIGGER touch_item ON item_activities;
CREATE TRIGGER touch_item AFTER INSERT ON item_activities FOR EACH ROW WHEN ((new.field <> ALL (ARRAY['reminder'::text, 'code'::text, 'comment edited'::text, 'reaction'::text]))) EXECUTE FUNCTION touch_item();

-- migrate: down
DROP TRIGGER touch_item ON item_activities;
CREATE TRIGGER touch_item AFTER INSERT ON item_activities FOR EACH ROW WHEN ((new.field <> ALL (ARRAY['reminder'::text, 'code'::text, 'comment edited'::text]))) EXECUTE FUNCTION touch_item();
DROP TRIGGER queue_notification ON item_activities;
CREATE TRIGGER queue_notification AFTER INSERT ON item_activities FOR EACH ROW WHEN (((new.field <> ALL (ARRAY['reminder'::text, 'code'::text, 'comment deleted'::text, 'comment restored'::text])) AND ((new.field <> 'comment edited'::text) OR (cardinality(new.mentions) > 0)) AND (new.via <> ALL (ARRAY['import'::text, 'restore'::text])))) EXECUTE FUNCTION queue_notification();

-- Reaction activities stay; the notices they made are not brought back.
ALTER TABLE inbox_entries ADD COLUMN reaction text,ADD COLUMN reacted_by uuid,ADD COLUMN reacted_at timestamp with time zone,
 ADD CONSTRAINT inbox_entries_reacted_by_fkey FOREIGN KEY (reacted_by) REFERENCES people(id) ON DELETE CASCADE;
