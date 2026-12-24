-- description: The one key each AI provider had becomes its first account, and Pilot is on when an account is
-- migrate: up
-- OpenRouter is no longer a provider, so its key is not carried over.
INSERT INTO ai_accounts(provider,name,sealed_key,key_hint,all_models,enabled,"position",failed_at,failure)
SELECT kind,'Default',sealed_key,key_hint,true,enabled,"position",failed_at,failure FROM pilot_providers WHERE kind<>'openrouter'
ON CONFLICT (provider,name) DO NOTHING;

CREATE OR REPLACE FUNCTION pilot_on(project uuid) RETURNS boolean
    LANGUAGE sql STABLE
    AS $$
 SELECT EXISTS(SELECT 1 FROM projects p JOIN pilot_settings a ON a.enabled AND EXISTS(SELECT 1 FROM ai_accounts v WHERE v.enabled)
  LEFT JOIN pilot_project_settings s ON s.project_id=p.id WHERE p.id=project AND coalesce(s.mode,'propose')<>'off')
$$;

DROP TABLE pilot_providers;
-- migrate: down
CREATE TABLE pilot_providers (
    kind text NOT NULL,
    sealed_key bytea NOT NULL,
    key_hint text NOT NULL,
    model text DEFAULT ''::text NOT NULL,
    enabled boolean DEFAULT true NOT NULL,
    "position" integer NOT NULL,
    failed_at timestamp with time zone,
    failure text DEFAULT ''::text NOT NULL,
    CONSTRAINT pilot_providers_failure_check CHECK ((failure = ANY (ARRAY[''::text, 'key'::text, 'balance'::text, 'busy'::text, 'model'::text, 'down'::text]))),
    CONSTRAINT pilot_providers_model_check CHECK ((length(model) <= 200)),
    CONSTRAINT pilot_providers_sealed_key_check CHECK ((sealed_key <> '\x'::bytea)),
    CONSTRAINT pilot_providers_pkey PRIMARY KEY (kind)
);

-- A provider keeps the key of its first account. Its other accounts stay in ai_accounts.
INSERT INTO pilot_providers(kind,sealed_key,key_hint,enabled,"position")
SELECT DISTINCT ON (provider) provider,sealed_key,key_hint,enabled,"position" FROM ai_accounts ORDER BY provider,"position",created_at,id;

CREATE OR REPLACE FUNCTION pilot_on(project uuid) RETURNS boolean
    LANGUAGE sql STABLE
    AS $$
 SELECT EXISTS(SELECT 1 FROM projects p JOIN pilot_settings a ON a.enabled AND EXISTS(SELECT 1 FROM pilot_providers v WHERE v.enabled)
  LEFT JOIN pilot_project_settings s ON s.project_id=p.id WHERE p.id=project AND coalesce(s.mode,'propose')<>'off')
$$;
