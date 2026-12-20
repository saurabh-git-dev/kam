-- description: A deleted comment leaves a "comment deleted" row in the history, and one brought back tells nobody again
-- migrate: up
-- A comment that comes back gets its log row again with via 'restore': it notifies nobody and calls no webhook, as
-- that happened when it was first written. The row that says it was deleted does neither either.
ALTER TABLE item_activity DROP CONSTRAINT item_activity_via_check,
 ADD CONSTRAINT item_activity_via_check CHECK ((via IN ('', 'slack', 'pilot', 'merge', 'import', 'mention', 'restore')) OR (via ~~ 'app:_%'));
CREATE OR REPLACE TRIGGER notify_item AFTER INSERT ON item_activity FOR EACH ROW
 WHEN (new.field NOT IN ('reminder', 'code', 'comment deleted') AND new.via NOT IN ('import', 'restore')) EXECUTE FUNCTION notify_item();
CREATE OR REPLACE TRIGGER queue_webhooks AFTER INSERT ON item_activity FOR EACH ROW
 WHEN (new.field NOT IN ('reminder', 'code', 'comment deleted') AND new.via NOT IN ('import', 'restore')) EXECUTE FUNCTION queue_webhooks();

-- Comments deleted until now get their row.
ALTER TABLE item_activity DISABLE TRIGGER USER;
INSERT INTO item_activity(item_id,actor,field,new_value,comment_id,at)
SELECT item_id,coalesce(deleted_by,author),'comment deleted','',id,deleted_at FROM item_comments WHERE deleted_at IS NOT NULL;
ALTER TABLE item_activity ENABLE TRIGGER USER;

-- migrate: down
ALTER TABLE item_activity DISABLE TRIGGER USER;
DELETE FROM item_activity WHERE field='comment deleted';
UPDATE item_activity SET via='' WHERE via='restore';
ALTER TABLE item_activity ENABLE TRIGGER USER;
CREATE OR REPLACE TRIGGER notify_item AFTER INSERT ON item_activity FOR EACH ROW
 WHEN (new.field NOT IN ('reminder', 'code') AND new.via <> 'import') EXECUTE FUNCTION notify_item();
CREATE OR REPLACE TRIGGER queue_webhooks AFTER INSERT ON item_activity FOR EACH ROW
 WHEN (new.field NOT IN ('reminder', 'code') AND new.via <> 'import') EXECUTE FUNCTION queue_webhooks();
ALTER TABLE item_activity DROP CONSTRAINT item_activity_via_check,
 ADD CONSTRAINT item_activity_via_check CHECK ((via IN ('', 'slack', 'pilot', 'merge', 'import', 'mention')) OR (via ~~ 'app:_%'));
