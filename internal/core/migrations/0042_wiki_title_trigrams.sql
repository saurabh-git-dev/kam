-- description: Trigrams of wiki page titles, so a search finds a title with a misspelled word
-- migrate: up
CREATE INDEX wiki_pages_title_trigrams ON wiki_pages USING gin (lower(title) gin_trgm_ops) WHERE (deleted_at IS NULL);

-- migrate: down
DROP INDEX wiki_pages_title_trigrams;
