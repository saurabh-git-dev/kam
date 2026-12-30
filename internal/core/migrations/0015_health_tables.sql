-- description: The tables of integration errors and background work
-- migrate: up
-- What Settings shows about background work and integrations that failed.

CREATE TABLE background_work (
    name text NOT NULL,
    ran_at timestamp with time zone DEFAULT now() NOT NULL,
    ok_at timestamp with time zone,
    failures integer DEFAULT 0 NOT NULL,
    doing text DEFAULT ''::text NOT NULL,
    error text DEFAULT ''::text NOT NULL,
    error_at timestamp with time zone,
    CONSTRAINT background_work_name_check CHECK (((length(name) >= 1) AND (length(name) <= 40))),
    CONSTRAINT background_work_pkey PRIMARY KEY (name)
);

CREATE TABLE integration_errors (
    integration text NOT NULL,
    doing text NOT NULL,
    message text NOT NULL,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    CONSTRAINT integration_errors_integration_check CHECK (((length(integration) >= 1) AND (length(integration) <= 80))),
    CONSTRAINT integration_errors_pkey PRIMARY KEY (integration)
);

-- migrate: down
DROP TABLE integration_errors,
 background_work;
