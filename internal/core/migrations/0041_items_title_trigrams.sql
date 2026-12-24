-- description: Trigrams of work item titles, so a search finds a title with a misspelled word
-- migrate: up
CREATE EXTENSION IF NOT EXISTS pg_trgm;
CREATE INDEX work_items_title_trigrams ON work_items USING gin (lower(title) gin_trgm_ops);

-- migrate: down
DROP INDEX work_items_title_trigrams;
DROP EXTENSION pg_trgm;
