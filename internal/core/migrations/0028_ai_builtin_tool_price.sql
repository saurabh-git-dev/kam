-- description: The unit in the name of a built-in tool's price
-- migrate: up
-- The price of a built-in tool is named for its unit: US dollars per 1,000 calls.
UPDATE ai_models SET builtin_tools = (
    SELECT jsonb_agg(CASE WHEN tool ? 'price'
        THEN (tool - 'price') || jsonb_build_object('pricePer1kCalls', tool -> 'price') ELSE tool END)
    FROM jsonb_array_elements(builtin_tools) AS tool)
WHERE builtin_tools IS NOT NULL AND jsonb_array_length(builtin_tools) > 0;

-- migrate: down
UPDATE ai_models SET builtin_tools = (
    SELECT jsonb_agg(CASE WHEN tool ? 'pricePer1kCalls'
        THEN (tool - 'pricePer1kCalls') || jsonb_build_object('price', tool -> 'pricePer1kCalls') ELSE tool END)
    FROM jsonb_array_elements(builtin_tools) AS tool)
WHERE builtin_tools IS NOT NULL AND jsonb_array_length(builtin_tools) > 0;
