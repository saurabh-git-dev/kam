-- description: How long a new kam may be set up without a code, and the step its onboarding is at
-- migrate: up
-- A kam that is there already has nothing to onboard, so its onboarding is done. Setting up a new one starts it.
ALTER TABLE instance_settings
    ADD COLUMN setup_open_until timestamp with time zone,
    ADD COLUMN onboarding text DEFAULT 'done'::text NOT NULL;

-- migrate: down
ALTER TABLE instance_settings DROP COLUMN setup_open_until, DROP COLUMN onboarding;
