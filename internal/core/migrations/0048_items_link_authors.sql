-- description: An item's link keeps who added it and when; links added before this know neither
-- migrate: up
ALTER TABLE work_item_links ADD COLUMN added_by uuid REFERENCES people(id) ON DELETE SET NULL,
 ADD COLUMN created_at timestamptz;
ALTER TABLE work_item_links ALTER COLUMN created_at SET DEFAULT now();

-- migrate: down
ALTER TABLE work_item_links DROP COLUMN added_by, DROP COLUMN created_at;
