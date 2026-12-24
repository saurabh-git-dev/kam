-- description: The models each AI provider offers, with their limits and prices
-- migrate: up
-- An empty limit, ability or price is unknown, which is not the same as none. Prices are US dollars per million tokens.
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
    CONSTRAINT ai_models_pkey PRIMARY KEY (id),
    CONSTRAINT ai_models_model_key UNIQUE (provider, model),
    CONSTRAINT ai_models_model_check CHECK (((length(model) >= 1) AND (length(model) <= 200))),
    CONSTRAINT ai_models_name_check CHECK ((length(name) <= 200)),
    -- What a model costs is the only limit on its use, so one without a price stays off.
    CONSTRAINT ai_models_priced_check CHECK (((NOT enabled) OR ((input_price IS NOT NULL) AND (output_price IS NOT NULL))))
);
-- migrate: down
DROP TABLE ai_models;
