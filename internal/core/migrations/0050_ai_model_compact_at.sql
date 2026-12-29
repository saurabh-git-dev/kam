-- description: A model says at how many tokens a chat on it is summarised
-- migrate: up
ALTER TABLE ai_models ADD COLUMN compact_at integer;
-- migrate: down
ALTER TABLE ai_models DROP COLUMN compact_at;
