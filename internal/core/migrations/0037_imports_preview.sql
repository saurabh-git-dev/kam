-- description: Imports: one preview of what an import will bring, in place of its statuses, missing people and columns
-- migrate: up
ALTER TABLE item_imports
 ADD COLUMN preview jsonb,
 DROP COLUMN statuses,
 DROP COLUMN people_missing,
 DROP COLUMN columns;

-- migrate: down
ALTER TABLE item_imports
 DROP COLUMN preview,
 ADD COLUMN statuses jsonb DEFAULT '[]'::jsonb NOT NULL,
 ADD COLUMN people_missing text[] DEFAULT '{}'::text[] NOT NULL,
 ADD COLUMN columns jsonb;
