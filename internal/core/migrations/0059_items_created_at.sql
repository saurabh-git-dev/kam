-- description: The time a row was made is created_at, no longer at
-- migrate: up
ALTER TABLE admin_notices RENAME COLUMN at TO created_at;
ALTER TABLE comment_reactions RENAME COLUMN at TO created_at;
ALTER TABLE instance_history RENAME COLUMN at TO created_at;
ALTER TABLE integration_errors RENAME COLUMN at TO created_at;
ALTER TABLE item_activities RENAME COLUMN at TO created_at;
ALTER TABLE item_code_links RENAME COLUMN at TO created_at;
ALTER TABLE pilot_tool_calls RENAME COLUMN at TO created_at;
ALTER TABLE seen_changes RENAME COLUMN at TO created_at;
ALTER INDEX item_activities_at RENAME TO item_activities_created_at;
ALTER INDEX seen_changes_at RENAME TO seen_changes_created_at;
-- migrate: down
ALTER INDEX seen_changes_created_at RENAME TO seen_changes_at;
ALTER INDEX item_activities_created_at RENAME TO item_activities_at;
ALTER TABLE seen_changes RENAME COLUMN created_at TO at;
ALTER TABLE pilot_tool_calls RENAME COLUMN created_at TO at;
ALTER TABLE item_code_links RENAME COLUMN created_at TO at;
ALTER TABLE item_activities RENAME COLUMN created_at TO at;
ALTER TABLE integration_errors RENAME COLUMN created_at TO at;
ALTER TABLE instance_history RENAME COLUMN created_at TO at;
ALTER TABLE comment_reactions RENAME COLUMN created_at TO at;
ALTER TABLE admin_notices RENAME COLUMN created_at TO at;
