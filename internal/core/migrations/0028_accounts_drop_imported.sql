-- description: Sign-in is no longer copied from the environment, so nothing notes that it was
-- migrate: up
ALTER TABLE instance_settings DROP COLUMN imported;

-- migrate: down
-- The table is made again, so its columns come in their first order. The copy counts as done.
ALTER TABLE instance_settings RENAME TO instance_settings_later;
ALTER TABLE instance_settings_later RENAME CONSTRAINT instance_settings_pkey TO instance_settings_later_pkey;
ALTER TABLE instance_settings_later RENAME CONSTRAINT instance_settings_one_check TO instance_settings_later_one_check;
CREATE TABLE instance_settings (
    one boolean DEFAULT true NOT NULL,
    password_login boolean DEFAULT true NOT NULL,
    imported boolean DEFAULT false NOT NULL,
    setup_code bytea,
    two_step_required boolean DEFAULT false NOT NULL,
    email_failure text DEFAULT ''::text NOT NULL,
    email_failed_at timestamp with time zone,
    root_two_step boolean DEFAULT false NOT NULL,
    step_app boolean DEFAULT true NOT NULL,
    step_passkey boolean DEFAULT false NOT NULL,
    step_email boolean DEFAULT false NOT NULL,
    mcp boolean DEFAULT true NOT NULL,
    own_apps boolean DEFAULT true NOT NULL,
    calendar_links boolean DEFAULT true NOT NULL,
    name text DEFAULT ''::text NOT NULL,
    setup_open_until timestamp with time zone,
    onboarding text DEFAULT 'done'::text NOT NULL,
    secret_key_fingerprint text DEFAULT ''::text NOT NULL,
    CONSTRAINT instance_settings_one_check CHECK (one),
    CONSTRAINT instance_settings_pkey PRIMARY KEY (one)
);
INSERT INTO instance_settings (one, password_login, imported, setup_code, two_step_required, email_failure, email_failed_at,
 root_two_step, step_app, step_passkey, step_email, mcp, own_apps, calendar_links, name, setup_open_until, onboarding,
 secret_key_fingerprint)
SELECT one, password_login, true, setup_code, two_step_required, email_failure, email_failed_at, root_two_step, step_app,
 step_passkey, step_email, mcp, own_apps, calendar_links, name, setup_open_until, onboarding, secret_key_fingerprint
FROM instance_settings_later;
DROP TABLE instance_settings_later;
