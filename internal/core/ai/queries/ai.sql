-- name: AIModels :many
SELECT id,provider,model,name,context_window,max_input_tokens,max_output_tokens,effort_levels,tools,vision,input_price,output_price,
 cache_read_price,cache_write_price,price_tiers,enabled,origin,updated_at
FROM ai_models WHERE provider=sqlc.arg(provider)::text ORDER BY lower(CASE WHEN name='' THEN model ELSE name END),model;

-- name: AIModelProviders :many
SELECT DISTINCT provider FROM ai_models;

-- name: AddAIModel :one
-- A model the provider already has stays as it is, and nothing comes back.
INSERT INTO ai_models(provider,model,name,context_window,max_input_tokens,max_output_tokens,effort_levels,tools,vision,input_price,output_price,
 cache_read_price,cache_write_price,price_tiers,enabled,origin)
VALUES(sqlc.arg(provider)::text,sqlc.arg(model)::text,sqlc.arg(name)::text,sqlc.narg(context_window)::integer,sqlc.narg(max_input_tokens)::integer,
 sqlc.narg(max_output_tokens)::integer,sqlc.narg(effort_levels)::jsonb,sqlc.narg(tools)::boolean,sqlc.narg(vision)::boolean,
 sqlc.narg(input_price)::double precision,sqlc.narg(output_price)::double precision,sqlc.narg(cache_read_price)::double precision,
 sqlc.narg(cache_write_price)::double precision,sqlc.arg(price_tiers)::jsonb,sqlc.arg(enabled)::boolean,sqlc.arg(origin)::text)
ON CONFLICT (provider,model) DO NOTHING RETURNING id;

-- name: ChangeAIModel :one
UPDATE ai_models SET name=sqlc.arg(name)::text,context_window=sqlc.narg(context_window)::integer,max_input_tokens=sqlc.narg(max_input_tokens)::integer,
 max_output_tokens=sqlc.narg(max_output_tokens)::integer,effort_levels=sqlc.narg(effort_levels)::jsonb,tools=sqlc.narg(tools)::boolean,
 vision=sqlc.narg(vision)::boolean,input_price=sqlc.narg(input_price)::double precision,output_price=sqlc.narg(output_price)::double precision,
 cache_read_price=sqlc.narg(cache_read_price)::double precision,cache_write_price=sqlc.narg(cache_write_price)::double precision,
 price_tiers=sqlc.arg(price_tiers)::jsonb,enabled=sqlc.arg(enabled)::boolean,origin='manual',updated_at=now()
WHERE id=sqlc.arg(id)::uuid AND provider=sqlc.arg(provider)::text RETURNING model;

-- name: RemoveAIModel :one
DELETE FROM ai_models WHERE id=sqlc.arg(id)::uuid AND provider=sqlc.arg(provider)::text RETURNING model;
