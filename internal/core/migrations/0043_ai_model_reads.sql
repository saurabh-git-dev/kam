-- description: AI: the files each model reads, in place of whether it sees images
-- migrate: up
-- A list of objects: types (media types), maxSize (bytes of the stored file) and maxPages (of a PDF). A limit that is
-- left out is not stated by the provider. Null is not known. Without a type in the list, the model is not shown it.
ALTER TABLE ai_models ADD COLUMN reads jsonb;

-- The models that came with kam read what their provider says. For one that an admin set, all kam knows is the switch.
UPDATE ai_models SET reads=CASE
 WHEN origin='default' AND provider='anthropic' THEN '[
  {"types":["image/png","image/jpeg","image/gif","image/webp"],"maxSize":7500000},
  {"types":["application/pdf"],"maxPages":600}]'::jsonb
 WHEN origin='default' AND provider='openai' THEN '[
  {"types":["image/png","image/jpeg","image/gif","image/webp"],"maxSize":15700000},
  {"types":["application/pdf"],"maxSize":50000000},
  {"types":["application/vnd.openxmlformats-officedocument.wordprocessingml.document",
   "application/vnd.openxmlformats-officedocument.presentationml.presentation",
   "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet"],"maxSize":50000000}]'::jsonb
 WHEN origin='default' AND provider='gemini' THEN '[
  {"types":["image/png","image/jpeg","image/webp"]},
  {"types":["application/pdf"],"maxSize":50000000,"maxPages":1000}]'::jsonb
 WHEN vision THEN '[{"types":["image/png","image/jpeg","image/gif","image/webp"]}]'::jsonb
 WHEN NOT vision THEN '[]'::jsonb
END;

ALTER TABLE ai_models DROP COLUMN vision;

-- migrate: down
ALTER TABLE ai_models ADD COLUMN vision boolean;
UPDATE ai_models SET vision=reads @> '[{"types":["image/png"]}]'::jsonb WHERE reads IS NOT NULL;
ALTER TABLE ai_models DROP COLUMN reads;
