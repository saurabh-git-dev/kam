-- description: An edit of a comment is a row of the item's log, "comment edited", as its writing and its deletion
-- are. Edits until now get theirs from the comment's later versions, with each version's own time and author. An edit
-- tells nobody and changes nothing about the item, as before: it stays out of notifications, webhooks and the item's
-- updated time.
-- migrate: up
CREATE OR REPLACE TRIGGER notify_item AFTER INSERT ON item_activity FOR EACH ROW
 WHEN (new.field NOT IN ('reminder', 'code', 'comment deleted', 'comment edited') AND new.via NOT IN ('import', 'restore')) EXECUTE FUNCTION notify_item();
CREATE OR REPLACE TRIGGER queue_webhooks AFTER INSERT ON item_activity FOR EACH ROW
 WHEN (new.field NOT IN ('reminder', 'code', 'comment deleted', 'comment edited') AND new.via NOT IN ('import', 'restore')) EXECUTE FUNCTION queue_webhooks();
CREATE OR REPLACE TRIGGER touch_item AFTER INSERT ON item_activity FOR EACH ROW
 WHEN (new.field NOT IN ('reminder', 'code', 'comment edited')) EXECUTE FUNCTION touch_item();

INSERT INTO item_activity(item_id,actor,field,new_value,comment_id,at,via)
SELECT v.item_id,v.edited_by,'comment edited','',v.comment_id,v.edited_at,''
FROM item_text_versions v WHERE v.comment_id IS NOT NULL AND v.version>1
ORDER BY v.edited_at,v.id;
-- migrate: down
DELETE FROM item_activity WHERE field='comment edited';
CREATE OR REPLACE TRIGGER notify_item AFTER INSERT ON item_activity FOR EACH ROW
 WHEN (new.field NOT IN ('reminder', 'code', 'comment deleted') AND new.via NOT IN ('import', 'restore')) EXECUTE FUNCTION notify_item();
CREATE OR REPLACE TRIGGER queue_webhooks AFTER INSERT ON item_activity FOR EACH ROW
 WHEN (new.field NOT IN ('reminder', 'code', 'comment deleted') AND new.via NOT IN ('import', 'restore')) EXECUTE FUNCTION queue_webhooks();
CREATE OR REPLACE TRIGGER touch_item AFTER INSERT ON item_activity FOR EACH ROW
 WHEN (new.field NOT IN ('reminder', 'code')) EXECUTE FUNCTION touch_item();
