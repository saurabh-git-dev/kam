-- description: Pilot's limits are allowances in dollars: per person a day and a month, and for everyone a month
-- migrate: up
-- An empty allowance is no limit. The limits in tokens go: a model's price now says what its tokens cost.
ALTER TABLE pilot_settings
    ADD COLUMN person_daily_allowance double precision DEFAULT 2,
    ADD COLUMN person_monthly_allowance double precision,
    ADD COLUMN team_monthly_allowance double precision DEFAULT 50,
    ADD CONSTRAINT pilot_settings_allowances_check CHECK (((COALESCE(person_daily_allowance, 0) >= 0) AND (COALESCE(person_monthly_allowance, 0) >= 0) AND (COALESCE(team_monthly_allowance, 0) >= 0))),
    DROP COLUMN person_daily_tokens,
    DROP COLUMN monthly_tokens;
-- migrate: down
ALTER TABLE pilot_settings
    DROP COLUMN person_daily_allowance,
    DROP COLUMN person_monthly_allowance,
    DROP COLUMN team_monthly_allowance,
    ADD COLUMN person_daily_tokens bigint DEFAULT 2000000 NOT NULL,
    ADD COLUMN monthly_tokens bigint DEFAULT 50000000 NOT NULL,
    ADD CONSTRAINT pilot_settings_monthly_tokens_check CHECK ((monthly_tokens >= 0)),
    ADD CONSTRAINT pilot_settings_person_daily_tokens_check CHECK ((person_daily_tokens >= 0));
