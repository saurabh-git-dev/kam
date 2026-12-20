-- description: Slack's copies of comments point at item_comments
-- needs: core/0041_items_comments
-- migrate: up
ALTER TABLE slack_comment_messages DROP CONSTRAINT slack_comment_messages_comment_id_fkey,
 ADD CONSTRAINT slack_comment_messages_comment_id_fkey FOREIGN KEY (comment_id) REFERENCES item_comments(id) ON DELETE CASCADE;
ALTER TABLE slack_files DROP CONSTRAINT slack_files_comment_id_fkey,
 ADD CONSTRAINT slack_files_comment_id_fkey FOREIGN KEY (comment_id) REFERENCES item_comments(id) ON DELETE CASCADE;
-- migrate: down
-- A comment deleted since has no log row to point at, so its copies go.
DELETE FROM slack_comment_messages x WHERE NOT EXISTS(SELECT 1 FROM item_activity a WHERE a.id=x.comment_id);
DELETE FROM slack_files x WHERE comment_id IS NOT NULL AND NOT EXISTS(SELECT 1 FROM item_activity a WHERE a.id=x.comment_id);
ALTER TABLE slack_comment_messages DROP CONSTRAINT slack_comment_messages_comment_id_fkey,
 ADD CONSTRAINT slack_comment_messages_comment_id_fkey FOREIGN KEY (comment_id) REFERENCES item_activity(id) ON DELETE CASCADE;
ALTER TABLE slack_files DROP CONSTRAINT slack_files_comment_id_fkey,
 ADD CONSTRAINT slack_files_comment_id_fkey FOREIGN KEY (comment_id) REFERENCES item_activity(id) ON DELETE CASCADE;
