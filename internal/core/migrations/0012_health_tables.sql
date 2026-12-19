-- description: The tables of integration errors and background work
-- migrate: up
-- What Settings shows about background work and integrations that failed.

CREATE TABLE integration_errors (
    integration text PRIMARY KEY,
    doing text NOT NULL,
    message text NOT NULL,
    at timestamp with time zone DEFAULT now() NOT NULL,
    CHECK ((length(integration) >= 1) AND (length(integration) <= 80))
);

CREATE TABLE background_work (
    name text PRIMARY KEY,
    ran_at timestamp with time zone DEFAULT now() NOT NULL,
    ok_at timestamp with time zone,
    failures integer DEFAULT 0 NOT NULL,
    doing text DEFAULT '' NOT NULL,
    error text DEFAULT '' NOT NULL,
    error_at timestamp with time zone,
    CHECK ((length(name) >= 1) AND (length(name) <= 40))
);

-- migrate: down
DROP TABLE IF EXISTS background_work CASCADE;
DROP TABLE IF EXISTS integration_errors CASCADE;
