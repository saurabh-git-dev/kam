-- description: AI usage and limits count tokens; costs only as providers report them, and no prices set by hand
-- migrate: up
-- Which provider answered, the cached part of the input, and what the provider said it cost, in US dollars. The
-- costs stay empty when the provider did not report them. reserved_tokens holds a call that is still running, or one
-- that failed when it is unknown whether it was billed. The old cost was mostly an estimate, so it goes.
ALTER TABLE ai_usage
    ADD COLUMN provider text DEFAULT '' NOT NULL,
    ADD COLUMN cache_read_tokens bigint DEFAULT 0 NOT NULL,
    ADD COLUMN cache_write_tokens bigint DEFAULT 0 NOT NULL,
    ADD COLUMN reserved_tokens bigint DEFAULT 0 NOT NULL,
    ADD COLUMN input_cost double precision,
    ADD COLUMN output_cost double precision,
    ADD COLUMN total_cost double precision,
    DROP COLUMN cost;

-- The limits were in millionths of a dollar. They are dropped, and an admin is asked to set them in tokens.
ALTER TABLE ai_settings
    DROP COLUMN person_daily_limit,
    DROP COLUMN monthly_limit,
    ADD COLUMN person_daily_tokens bigint DEFAULT 2000000 NOT NULL CHECK (person_daily_tokens >= 0),
    ADD COLUMN monthly_tokens bigint DEFAULT 50000000 NOT NULL CHECK (monthly_tokens >= 0);

INSERT INTO admin_notices(kind,title,body,link)
SELECT 'ai_token_limits','Set Pilot''s AI limits in tokens',
 'AI limits now count tokens instead of dollars, and the dollar limits were dropped. Until you save new ones, each person may use 2,000,000 tokens a day and everyone together 50,000,000 a month.',
 '/settings/pilot'
FROM ai_settings WHERE enabled
ON CONFLICT DO NOTHING;

ALTER TABLE ai_providers
    DROP COLUMN input_price,
    DROP COLUMN output_price;

-- migrate: down
UPDATE admin_notices SET dismissed_at=now() WHERE kind='ai_token_limits' AND dismissed_at IS NULL;

ALTER TABLE ai_providers
    ADD COLUMN input_price double precision DEFAULT 0 NOT NULL CHECK ((input_price >= (0)::double precision) AND (input_price <= (10000)::double precision)),
    ADD COLUMN output_price double precision DEFAULT 0 NOT NULL CHECK ((output_price >= (0)::double precision) AND (output_price <= (10000)::double precision));

ALTER TABLE ai_settings
    DROP COLUMN person_daily_tokens,
    DROP COLUMN monthly_tokens,
    ADD COLUMN person_daily_limit bigint DEFAULT 2000000 NOT NULL CHECK (person_daily_limit >= 0),
    ADD COLUMN monthly_limit bigint DEFAULT 50000000 NOT NULL CHECK (monthly_limit >= 0);

-- A reported cost is kept, in millionths of a dollar. Without one, nothing is known.
ALTER TABLE ai_usage ADD COLUMN cost bigint DEFAULT 0 NOT NULL;
UPDATE ai_usage SET cost=coalesce(ceil(total_cost*1000000)::bigint,0);
ALTER TABLE ai_usage ALTER COLUMN cost DROP DEFAULT,
    DROP COLUMN provider,
    DROP COLUMN cache_read_tokens,
    DROP COLUMN cache_write_tokens,
    DROP COLUMN reserved_tokens,
    DROP COLUMN input_cost,
    DROP COLUMN output_cost,
    DROP COLUMN total_cost;
