-- description: The tools a model runs on the provider's side, and their calls and cost in usage
-- migrate: up
-- Null is not known: kam fills it from what the provider ships with when it starts.
ALTER TABLE ai_models ADD COLUMN builtin_tools jsonb;
-- The calls of each such tool by its name, and what they cost on top of the tokens, which cost holds too.
ALTER TABLE ai_usage ADD COLUMN tool_calls jsonb, ADD COLUMN tool_cost double precision;

-- migrate: down
ALTER TABLE ai_usage DROP COLUMN tool_calls, DROP COLUMN tool_cost;
ALTER TABLE ai_models DROP COLUMN builtin_tools;
