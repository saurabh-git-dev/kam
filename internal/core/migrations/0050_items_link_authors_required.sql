-- description: Every link of an item names who added it and when. The links from before, which knew neither, are
-- removed, as the team asked; a way down does not bring them back.
-- migrate: up
DELETE FROM work_item_links;
ALTER TABLE work_item_links ALTER COLUMN added_by SET NOT NULL, ALTER COLUMN created_at SET NOT NULL,
 DROP CONSTRAINT work_item_links_added_by_fkey,
 -- People are only ever marked deleted, so the link keeps its author.
 ADD CONSTRAINT work_item_links_added_by_fkey FOREIGN KEY (added_by) REFERENCES people(id);

-- migrate: down
ALTER TABLE work_item_links ALTER COLUMN added_by DROP NOT NULL, ALTER COLUMN created_at DROP NOT NULL,
 DROP CONSTRAINT work_item_links_added_by_fkey,
 ADD CONSTRAINT work_item_links_added_by_fkey FOREIGN KEY (added_by) REFERENCES people(id) ON DELETE SET NULL;
