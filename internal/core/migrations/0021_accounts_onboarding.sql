-- description: How a new kam is set up: how long without a code, at which step, and with no forced second step
-- migrate: up
-- A kam that is there already has nothing to onboard, so its onboarding is done. Setting up a new one starts it.
ALTER TABLE instance_settings
    ADD COLUMN setup_open_until timestamp with time zone,
    ADD COLUMN onboarding text DEFAULT 'done'::text NOT NULL,
    ALTER COLUMN root_two_step SET DEFAULT false;
-- Only a kam that nobody uses yet: elsewhere the rule may be on because someone wants it.
UPDATE instance_settings SET root_two_step=false WHERE NOT EXISTS (SELECT 1 FROM people WHERE kind NOT IN ('bot','system'));

-- migrate: down
ALTER TABLE instance_settings DROP COLUMN setup_open_until, DROP COLUMN onboarding, ALTER COLUMN root_two_step SET DEFAULT true;
