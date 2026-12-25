-- description: The tables of the AI service: each provider's models, its accounts and every call made
-- migrate: up
-- The models each provider offers. An empty limit, ability or price is unknown, which is not the same as none. Prices
-- are US dollars per million tokens.
CREATE TABLE ai_models (
    id uuid DEFAULT gen_random_uuid() NOT NULL,
    provider text NOT NULL,
    model text NOT NULL,
    name text DEFAULT ''::text NOT NULL,
    context_window integer,
    max_input_tokens integer,
    max_output_tokens integer,
    effort_levels jsonb,
    tools boolean,
    vision boolean,
    input_price double precision,
    output_price double precision,
    cache_read_price double precision,
    cache_write_price double precision,
    price_tiers jsonb DEFAULT '[]'::jsonb NOT NULL,
    enabled boolean DEFAULT false NOT NULL,
    origin text DEFAULT 'manual'::text NOT NULL,
    updated_at timestamp with time zone DEFAULT now() NOT NULL,
    -- The tools the model runs on the provider's side. Null is not known: kam fills it from what the provider ships
    -- with when it starts. Each tool's price is in US dollars per 1,000 calls (pricePer1kCalls).
    builtin_tools jsonb,
    CONSTRAINT ai_models_model_check CHECK (((length(model) >= 1) AND (length(model) <= 200))),
    CONSTRAINT ai_models_name_check CHECK ((length(name) <= 200)),
    -- What a model costs is the only limit on its use, so one without a price stays off.
    CONSTRAINT ai_models_priced_check CHECK (((NOT enabled) OR ((input_price IS NOT NULL) AND (output_price IS NOT NULL)))),
    CONSTRAINT ai_models_pkey PRIMARY KEY (id),
    CONSTRAINT ai_models_model_key UNIQUE (provider, model)
);

-- A provider can have several accounts, each with its own key.
CREATE TABLE ai_accounts (
    id uuid DEFAULT gen_random_uuid() NOT NULL,
    provider text NOT NULL,
    name text NOT NULL,
    sealed_key bytea NOT NULL,
    key_hint text NOT NULL,
    -- With all models, the account may use every model of its provider, also those added later.
    all_models boolean DEFAULT true NOT NULL,
    enabled boolean DEFAULT true NOT NULL,
    "position" integer NOT NULL,
    failed_at timestamp with time zone,
    failure text DEFAULT ''::text NOT NULL,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    CONSTRAINT ai_accounts_name_check CHECK (((char_length(name) >= 1) AND (char_length(name) <= 40))),
    CONSTRAINT ai_accounts_sealed_key_check CHECK ((sealed_key <> '\x'::bytea)),
    CONSTRAINT ai_accounts_pkey PRIMARY KEY (id),
    CONSTRAINT ai_accounts_name_key UNIQUE (provider, name)
);

-- The models an account may use when it is not for all of them.
CREATE TABLE ai_account_models (
    account_id uuid NOT NULL,
    model_id uuid NOT NULL,
    CONSTRAINT ai_account_models_pkey PRIMARY KEY (account_id, model_id),
    CONSTRAINT ai_account_models_account_id_fkey FOREIGN KEY (account_id) REFERENCES ai_accounts(id) ON DELETE CASCADE,
    CONSTRAINT ai_account_models_model_id_fkey FOREIGN KEY (model_id) REFERENCES ai_models(id) ON DELETE CASCADE
);
CREATE INDEX ai_account_models_model ON ai_account_models (model_id);

-- One row for each call to a provider. The AI service knows nothing of who asked or why: what asked keeps that and
-- points at the calls it made. A call stays when its account is removed. Prices are what was charged, for a million
-- tokens, with the step of the prompt's size already chosen; they and the cost are in dollars, and empty when the
-- model had no price. Tokens are empty when the provider reported none.
CREATE TABLE ai_usage (
    id bigint GENERATED ALWAYS AS IDENTITY,
    provider text NOT NULL,
    model text NOT NULL,
    ai_account_id uuid,
    effort text DEFAULT ''::text NOT NULL,
    status text NOT NULL,
    failure text DEFAULT ''::text NOT NULL,
    input_tokens bigint,
    output_tokens bigint,
    cache_read_tokens bigint,
    cache_write_tokens bigint,
    input_price double precision,
    output_price double precision,
    cache_read_price double precision,
    cache_write_price double precision,
    cost double precision,
    duration_ms bigint,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    -- What the provider said when the call failed.
    failure_detail text DEFAULT ''::text NOT NULL,
    -- The calls of each built-in tool by its name, and what they cost on top of the tokens, which cost holds too.
    tool_calls jsonb,
    tool_cost double precision,
    CONSTRAINT ai_usage_pkey PRIMARY KEY (id),
    CONSTRAINT ai_usage_ai_account_id_fkey FOREIGN KEY (ai_account_id) REFERENCES ai_accounts(id) ON DELETE SET NULL
);
CREATE INDEX ai_usage_period ON ai_usage (created_at);

-- migrate: down
DROP TABLE ai_usage,
 ai_account_models,
 ai_accounts,
 ai_models;
