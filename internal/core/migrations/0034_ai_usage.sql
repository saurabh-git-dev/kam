-- description: Usage is the AI service's: one row for each call to a provider
-- migrate: up
-- What was used before is not carried over.
DROP TABLE pilot_usage;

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
    CONSTRAINT ai_usage_pkey PRIMARY KEY (id),
    CONSTRAINT ai_usage_ai_account_id_fkey FOREIGN KEY (ai_account_id) REFERENCES ai_accounts(id) ON DELETE SET NULL
);
CREATE INDEX ai_usage_period ON ai_usage (created_at);
-- migrate: down
DROP TABLE ai_usage;
CREATE TABLE pilot_usage (
    id bigint GENERATED ALWAYS AS IDENTITY,
    person_id uuid NOT NULL,
    project_id uuid,
    feature text NOT NULL,
    status text DEFAULT 'running'::text NOT NULL,
    model text DEFAULT ''::text NOT NULL,
    input_tokens bigint DEFAULT 0 NOT NULL,
    output_tokens bigint DEFAULT 0 NOT NULL,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    provider text DEFAULT ''::text NOT NULL,
    cache_read_tokens bigint DEFAULT 0 NOT NULL,
    cache_write_tokens bigint DEFAULT 0 NOT NULL,
    reserved_tokens bigint DEFAULT 0 NOT NULL,
    input_cost double precision,
    output_cost double precision,
    total_cost double precision,
    CONSTRAINT pilot_usage_status_check CHECK ((status = ANY (ARRAY['running'::text, 'done'::text, 'failed'::text]))),
    CONSTRAINT pilot_usage_pkey PRIMARY KEY (id),
    CONSTRAINT pilot_usage_person_id_fkey FOREIGN KEY (person_id) REFERENCES people(id) ON DELETE CASCADE,
    CONSTRAINT pilot_usage_project_id_fkey FOREIGN KEY (project_id) REFERENCES projects(id) ON DELETE SET NULL
);
CREATE INDEX pilot_usage_period ON pilot_usage (created_at);
