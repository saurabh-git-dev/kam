-- name: AIModels :many
SELECT id,provider,model,name,context_window,max_input_tokens,max_output_tokens,effort_levels,tools,vision,input_price,output_price,
 cache_read_price,cache_write_price,price_tiers,enabled,origin,updated_at,builtin_tools,compact_at
FROM ai_models WHERE provider=sqlc.arg(provider)::text ORDER BY lower(CASE WHEN name='' THEN model ELSE name END),model;

-- name: AIModelProviders :many
SELECT DISTINCT provider FROM ai_models;

-- name: AddAIModel :one
-- A model the provider already has stays as it is, and nothing comes back.
INSERT INTO ai_models(provider,model,name,context_window,max_input_tokens,max_output_tokens,effort_levels,tools,vision,input_price,output_price,
 cache_read_price,cache_write_price,price_tiers,enabled,origin,builtin_tools,compact_at)
VALUES(sqlc.arg(provider)::text,sqlc.arg(model)::text,sqlc.arg(name)::text,sqlc.narg(context_window)::integer,sqlc.narg(max_input_tokens)::integer,
 sqlc.narg(max_output_tokens)::integer,sqlc.narg(effort_levels)::jsonb,sqlc.narg(tools)::boolean,sqlc.narg(vision)::boolean,
 sqlc.narg(input_price)::double precision,sqlc.narg(output_price)::double precision,sqlc.narg(cache_read_price)::double precision,
 sqlc.narg(cache_write_price)::double precision,sqlc.arg(price_tiers)::jsonb,sqlc.arg(enabled)::boolean,sqlc.arg(origin)::text,
 sqlc.narg(builtin_tools)::jsonb,sqlc.narg(compact_at)::integer)
ON CONFLICT (provider,model) DO NOTHING RETURNING id;

-- name: ChangeAIModel :one
UPDATE ai_models SET name=sqlc.arg(name)::text,context_window=sqlc.narg(context_window)::integer,max_input_tokens=sqlc.narg(max_input_tokens)::integer,
 max_output_tokens=sqlc.narg(max_output_tokens)::integer,effort_levels=sqlc.narg(effort_levels)::jsonb,tools=sqlc.narg(tools)::boolean,
 vision=sqlc.narg(vision)::boolean,input_price=sqlc.narg(input_price)::double precision,output_price=sqlc.narg(output_price)::double precision,
 cache_read_price=sqlc.narg(cache_read_price)::double precision,cache_write_price=sqlc.narg(cache_write_price)::double precision,
 price_tiers=sqlc.arg(price_tiers)::jsonb,builtin_tools=sqlc.narg(builtin_tools)::jsonb,enabled=sqlc.arg(enabled)::boolean,origin='manual',
 compact_at=sqlc.narg(compact_at)::integer,updated_at=now()
WHERE id=sqlc.arg(id)::uuid AND provider=sqlc.arg(provider)::text RETURNING model;

-- name: FillAIModelTools :exec
-- Only a model whose built-in tools are not known yet.
UPDATE ai_models SET builtin_tools=sqlc.arg(builtin_tools)::jsonb
WHERE provider=sqlc.arg(provider)::text AND model=sqlc.arg(model)::text AND builtin_tools IS NULL;

-- name: FillAIModelCompactAt :exec
-- Only a model that has none, so what an admin set stays.
UPDATE ai_models SET compact_at=sqlc.arg(compact_at)::integer
WHERE provider=sqlc.arg(provider)::text AND model=sqlc.arg(model)::text AND compact_at IS NULL;

-- name: RemoveAIModel :one
DELETE FROM ai_models WHERE id=sqlc.arg(id)::uuid AND provider=sqlc.arg(provider)::text RETURNING model;

-- name: AIAccounts :many
SELECT a.id,a.provider,a.name,a.key_hint,a.all_models,a.enabled,a.failed_at,a.failure,
 ARRAY(SELECT m.model_id FROM ai_account_models m WHERE m.account_id=a.id ORDER BY m.model_id)::uuid[] AS models
FROM ai_accounts a WHERE a.provider=sqlc.arg(provider)::text ORDER BY a.position,a.created_at,a.id;

-- name: AIAccountKey :one
SELECT sealed_key FROM ai_accounts WHERE id=sqlc.arg(id)::uuid AND provider=sqlc.arg(provider)::text;

-- name: AddAIAccount :one
INSERT INTO ai_accounts(provider,name,sealed_key,key_hint,all_models,enabled,position)
SELECT sqlc.arg(provider)::text,sqlc.arg(name)::text,sqlc.arg(sealed_key)::bytea,sqlc.arg(key_hint)::text,sqlc.arg(all_models)::boolean,
 sqlc.arg(enabled)::boolean,coalesce(max(position),0)+1 FROM ai_accounts WHERE provider=sqlc.arg(provider)::text
RETURNING id;

-- name: ChangeAIAccount :one
-- A new key starts without the failure of the one before it.
UPDATE ai_accounts SET name=sqlc.arg(name)::text,all_models=sqlc.arg(all_models)::boolean,enabled=sqlc.arg(enabled)::boolean,
 sealed_key=coalesce(sqlc.narg(sealed_key)::bytea,sealed_key),key_hint=coalesce(sqlc.narg(key_hint)::text,key_hint),
 failure=CASE WHEN sqlc.narg(sealed_key)::bytea IS NULL THEN failure ELSE '' END,
 failed_at=CASE WHEN sqlc.narg(sealed_key)::bytea IS NULL THEN failed_at END
WHERE id=sqlc.arg(id)::uuid AND provider=sqlc.arg(provider)::text RETURNING name;

-- name: RemoveAIAccount :one
DELETE FROM ai_accounts WHERE id=sqlc.arg(id)::uuid AND provider=sqlc.arg(provider)::text RETURNING name;

-- name: ClearAIAccountModels :exec
DELETE FROM ai_account_models WHERE account_id=sqlc.arg(id)::uuid;

-- name: AddAIAccountModels :execrows
-- Only models of the account's own provider.
INSERT INTO ai_account_models(account_id,model_id)
SELECT a.id,m.id FROM ai_accounts a JOIN ai_models m ON m.provider=a.provider AND m.id=ANY(sqlc.arg(models)::uuid[])
WHERE a.id=sqlc.arg(id)::uuid;

-- name: OrderAIAccounts :exec
UPDATE ai_accounts SET position=coalesce(array_position(sqlc.arg(ids)::uuid[],id),1000) WHERE provider=sqlc.arg(provider)::text;

-- name: ReportAIAccount :exec
UPDATE ai_accounts SET failure=sqlc.arg(failure)::text,failed_at=CASE WHEN sqlc.arg(failure)::text='' THEN NULL ELSE now() END
WHERE id=sqlc.arg(id)::uuid;

-- name: SealedAIAccounts :many
SELECT provider,name,sealed_key FROM ai_accounts ORDER BY provider,name;

-- name: AvailableAIModels :many
-- The models that can answer now: turned on, and with an account that is on and may use them.
SELECT m.id,m.provider,m.model,m.name,m.context_window,m.max_input_tokens,m.max_output_tokens,m.effort_levels,m.tools,m.vision,
 m.builtin_tools,m.compact_at
FROM ai_models m WHERE m.enabled AND EXISTS(SELECT 1 FROM ai_accounts a WHERE a.provider=m.provider AND a.enabled
 AND (a.all_models OR EXISTS(SELECT 1 FROM ai_account_models x WHERE x.account_id=a.id AND x.model_id=m.id)))
ORDER BY m.provider,lower(CASE WHEN m.name='' THEN m.model ELSE m.name END),m.model;

-- name: AIAccountsFor :many
-- The accounts that may run a model, in their order. One that failed a moment ago comes last, so people do not wait
-- for it each time.
SELECT a.id,a.name,a.provider,a.sealed_key,a.failure FROM ai_accounts a JOIN ai_models m ON m.id=sqlc.arg(model)::uuid AND m.provider=a.provider
WHERE a.enabled AND m.enabled AND (a.all_models OR EXISTS(SELECT 1 FROM ai_account_models x WHERE x.account_id=a.id AND x.model_id=m.id))
ORDER BY (a.failed_at IS NOT NULL AND a.failed_at>now()-interval '5 minutes'),a."position",a.created_at,a.id;

-- name: RecordAIUsage :one
INSERT INTO ai_usage(provider,model,ai_account_id,effort,status,failure,failure_detail,input_tokens,output_tokens,cache_read_tokens,cache_write_tokens,
 input_price,output_price,cache_read_price,cache_write_price,cost,duration_ms,tool_calls,tool_cost)
VALUES(sqlc.arg(provider)::text,sqlc.arg(model)::text,sqlc.narg(ai_account_id)::uuid,sqlc.arg(effort)::text,sqlc.arg(status)::text,
 sqlc.arg(failure)::text,sqlc.arg(failure_detail)::text,sqlc.narg(input_tokens)::bigint,sqlc.narg(output_tokens)::bigint,sqlc.narg(cache_read_tokens)::bigint,
 sqlc.narg(cache_write_tokens)::bigint,sqlc.narg(input_price)::double precision,sqlc.narg(output_price)::double precision,
 sqlc.narg(cache_read_price)::double precision,sqlc.narg(cache_write_price)::double precision,sqlc.narg(cost)::double precision,
 sqlc.arg(duration_ms)::bigint,sqlc.narg(tool_calls)::jsonb,sqlc.narg(tool_cost)::double precision)
RETURNING id;

-- name: AISpentThisMonth :one
-- What every call cost this month, in dollars. Months begin at midnight UTC.
SELECT coalesce(sum(cost),0)::double precision FROM ai_usage WHERE created_at>=date_trunc('month',now(),'UTC');

-- name: AIModelPrices :one
SELECT input_price,output_price,cache_read_price,cache_write_price,price_tiers,builtin_tools FROM ai_models WHERE id=sqlc.arg(id)::uuid;

-- name: AIUsageTotals :one
-- The calls between two times, narrowed to a provider, an account and a model when given. Fresh input is what was
-- neither read from nor written to the cache. Savings is what reading and writing the cache saved against paying
-- the input price for all of it; negative when writing cost more.
SELECT count(*)::bigint AS calls,(count(*) FILTER (WHERE u.status='failed'))::bigint AS failed,
 (count(*) FILTER (WHERE u.input_tokens IS NULL))::bigint AS unreported,
 (count(*) FILTER (WHERE u.input_tokens IS NOT NULL AND u.cost IS NULL))::bigint AS unpriced,
 coalesce(sum(u.input_tokens-u.cache_read_tokens-u.cache_write_tokens),0)::bigint AS fresh_tokens,
 coalesce(sum(u.cache_read_tokens),0)::bigint AS cache_read_tokens,coalesce(sum(u.cache_write_tokens),0)::bigint AS cache_write_tokens,
 coalesce(sum(u.output_tokens),0)::bigint AS output_tokens,coalesce(sum(u.cost),0)::double precision AS cost,
 (coalesce(sum((u.input_tokens-u.cache_read_tokens-u.cache_write_tokens)*u.input_price),0)/1e6)::double precision AS fresh_cost,
 (coalesce(sum(u.cache_read_tokens*u.cache_read_price),0)/1e6)::double precision AS cache_read_cost,
 (coalesce(sum(u.cache_write_tokens*u.cache_write_price),0)/1e6)::double precision AS cache_write_cost,
 (coalesce(sum(u.output_tokens*u.output_price),0)/1e6)::double precision AS output_cost,
 coalesce(sum(u.tool_cost),0)::double precision AS tool_cost,
 coalesce(sum((u.tool_calls->>'web_search')::bigint),0)::bigint AS web_searches,
 coalesce(sum((u.tool_calls->>'web_fetch')::bigint),0)::bigint AS web_fetches,
 (coalesce(sum(u.cache_read_tokens*(u.input_price-u.cache_read_price)+u.cache_write_tokens*(u.input_price-u.cache_write_price)),0)/1e6)::double precision AS cache_savings,
 coalesce(sum(u.duration_ms) FILTER (WHERE u.output_tokens>0),0)::bigint AS timed_ms,
 coalesce(sum(u.output_tokens) FILTER (WHERE u.duration_ms>0),0)::bigint AS timed_output
FROM ai_usage u
WHERE u.created_at>=sqlc.arg(since)::timestamptz AND u.created_at<sqlc.arg(until)::timestamptz
 AND (sqlc.arg(provider)::text='' OR u.provider=sqlc.arg(provider)::text)
 AND (sqlc.narg(account)::uuid IS NULL OR u.ai_account_id=sqlc.narg(account)::uuid)
 AND (sqlc.arg(model)::text='' OR u.model=sqlc.arg(model)::text);

-- name: AIUsageDaily :many
-- The same, day by day in UTC, with every day of the time in it.
SELECT d.day::date AS day,count(u.id)::bigint AS calls,coalesce(sum(u.input_tokens+u.output_tokens),0)::bigint AS tokens,
 coalesce(sum(u.cost),0)::double precision AS cost
FROM generate_series((sqlc.arg(since)::timestamptz AT TIME ZONE 'UTC')::date,((sqlc.arg(until)::timestamptz AT TIME ZONE 'UTC')-interval '1 second')::date,interval '1 day') AS d(day)
LEFT JOIN ai_usage u ON (u.created_at AT TIME ZONE 'UTC')::date=d.day::date
 AND u.created_at>=sqlc.arg(since)::timestamptz AND u.created_at<sqlc.arg(until)::timestamptz
 AND (sqlc.arg(provider)::text='' OR u.provider=sqlc.arg(provider)::text)
 AND (sqlc.narg(account)::uuid IS NULL OR u.ai_account_id=sqlc.narg(account)::uuid)
 AND (sqlc.arg(model)::text='' OR u.model=sqlc.arg(model)::text)
GROUP BY d.day ORDER BY d.day;

-- name: AIUsageGroups :many
-- The same, by model, provider, account and effort. A removed account has no name.
SELECT g.kind::text AS kind,g.key::text AS key,g.label::text AS label,g.provider::text AS provider,count(*)::bigint AS calls,
 (count(*) FILTER (WHERE u.status='failed'))::bigint AS failed,
 coalesce(sum(u.input_tokens),0)::bigint AS input_tokens,coalesce(sum(u.output_tokens),0)::bigint AS output_tokens,
 coalesce(sum(u.cost),0)::double precision AS cost
FROM ai_usage u LEFT JOIN ai_accounts a ON a.id=u.ai_account_id
LEFT JOIN ai_models m ON m.provider=u.provider AND m.model=u.model
CROSS JOIN LATERAL (VALUES ('model',u.provider||'/'||u.model,coalesce(nullif(m.name,''),u.model),u.provider),('provider',u.provider,u.provider,u.provider),
 ('account',coalesce(u.ai_account_id::text,''),coalesce(a.name,''),u.provider),('effort',u.effort,u.effort,'')) AS g(kind,key,label,provider)
WHERE u.created_at>=sqlc.arg(since)::timestamptz AND u.created_at<sqlc.arg(until)::timestamptz
 AND (sqlc.arg(provider)::text='' OR u.provider=sqlc.arg(provider)::text)
 AND (sqlc.narg(account)::uuid IS NULL OR u.ai_account_id=sqlc.narg(account)::uuid)
 AND (sqlc.arg(model)::text='' OR u.model=sqlc.arg(model)::text)
GROUP BY g.kind,g.key,g.label,g.provider ORDER BY g.kind,coalesce(sum(u.cost),0) DESC,count(*) DESC,g.label;

-- name: AIUsageCalls :many
-- The newest calls of the same.
SELECT u.id,u.created_at,u.provider,u.model,coalesce(nullif(m.name,''),u.model)::text AS model_name,
 coalesce(a.name,'')::text AS account,u.effort,u.status,u.failure,u.failure_detail,
 u.input_tokens,u.output_tokens,u.cache_read_tokens,u.cache_write_tokens,u.cost,u.duration_ms,
 coalesce((u.tool_calls->>'web_search')::bigint,0)::bigint AS web_searches,coalesce((u.tool_calls->>'web_fetch')::bigint,0)::bigint AS web_fetches
FROM ai_usage u LEFT JOIN ai_accounts a ON a.id=u.ai_account_id
LEFT JOIN ai_models m ON m.provider=u.provider AND m.model=u.model
WHERE u.created_at>=sqlc.arg(since)::timestamptz AND u.created_at<sqlc.arg(until)::timestamptz
 AND (sqlc.arg(provider)::text='' OR u.provider=sqlc.arg(provider)::text)
 AND (sqlc.narg(account)::uuid IS NULL OR u.ai_account_id=sqlc.narg(account)::uuid)
 AND (sqlc.arg(model)::text='' OR u.model=sqlc.arg(model)::text)
ORDER BY u.id DESC LIMIT 100;

-- name: AIUsageChoices :many
-- What usage can be narrowed to: every provider, account and model that was ever used, the account and the model by
-- their names now.
SELECT DISTINCT g.kind::text AS kind,g.key::text AS key,g.label::text AS label,g.provider::text AS provider
FROM ai_usage u LEFT JOIN ai_accounts a ON a.id=u.ai_account_id
LEFT JOIN ai_models m ON m.provider=u.provider AND m.model=u.model
CROSS JOIN LATERAL (VALUES ('provider',u.provider,u.provider,u.provider),('model',u.model,coalesce(nullif(m.name,''),u.model),u.provider),
 ('account',coalesce(u.ai_account_id::text,''),coalesce(a.name,''),u.provider)) AS g(kind,key,label,provider)
WHERE g.key<>'' AND g.label<>''
ORDER BY 1,4,3;
