-- description: An import's source is any importer's kind
-- migrate: up
-- The importers are registered, not listed here, so a new one needs no migration. imported_items.source has no check.
ALTER TABLE item_imports DROP CONSTRAINT item_imports_source_check;
ALTER TABLE item_imports ADD CONSTRAINT item_imports_source_check CHECK (source ~ '^[a-z0-9]{1,40}$');
-- migrate: down
-- An import from another importer has no place in the old check, which then stops the way down.
ALTER TABLE item_imports DROP CONSTRAINT item_imports_source_check;
ALTER TABLE item_imports ADD CONSTRAINT item_imports_source_check CHECK ((source = ANY (ARRAY['linear'::text, 'jira'::text, 'github'::text, 'csv'::text])));
