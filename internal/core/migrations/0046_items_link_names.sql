-- description: The name of an item's link is optional; without one the link shows its address
-- migrate: up
ALTER TABLE work_item_links ALTER COLUMN title DROP NOT NULL;
UPDATE work_item_links SET title=NULL WHERE title=url;

-- migrate: down
UPDATE work_item_links SET title=left(url,200) WHERE title IS NULL;
ALTER TABLE work_item_links ALTER COLUMN title SET NOT NULL;
