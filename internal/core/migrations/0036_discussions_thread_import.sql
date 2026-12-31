-- description: Discussions: a synced thread waits for its earlier messages as a channel does
-- migrate: up
ALTER TABLE item_discussion_links
 ADD COLUMN import_cursor text,
 ADD COLUMN import_due_at timestamp with time zone;
-- The import round claims the next thread that waits.
CREATE INDEX item_discussion_links_import ON item_discussion_links (import_due_at) WHERE (import_due_at IS NOT NULL);

-- migrate: down
DROP INDEX item_discussion_links_import;
ALTER TABLE item_discussion_links
 DROP COLUMN import_due_at,
 DROP COLUMN import_cursor;
