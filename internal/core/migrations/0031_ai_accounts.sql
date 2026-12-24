-- description: A provider can have several accounts, each with its own key and the models it may use
-- migrate: up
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
    CONSTRAINT ai_accounts_pkey PRIMARY KEY (id),
    CONSTRAINT ai_accounts_name_key UNIQUE (provider, name),
    CONSTRAINT ai_accounts_name_check CHECK (((char_length(name) >= 1) AND (char_length(name) <= 40))),
    CONSTRAINT ai_accounts_sealed_key_check CHECK ((sealed_key <> '\x'::bytea))
);

-- The models an account may use when it is not for all of them.
CREATE TABLE ai_account_models (
    account_id uuid NOT NULL,
    model_id uuid NOT NULL,
    CONSTRAINT ai_account_models_pkey PRIMARY KEY (account_id, model_id),
    CONSTRAINT ai_account_models_account_id_fkey FOREIGN KEY (account_id) REFERENCES ai_accounts(id) ON DELETE CASCADE,
    CONSTRAINT ai_account_models_model_id_fkey FOREIGN KEY (model_id) REFERENCES ai_models(id) ON DELETE CASCADE
);
-- Which accounts may run a model.
CREATE INDEX ai_account_models_model ON ai_account_models (model_id);
-- migrate: down
DROP TABLE ai_account_models;
DROP TABLE ai_accounts;
