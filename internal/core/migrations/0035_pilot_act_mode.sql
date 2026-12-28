-- description: A project may let Pilot act, up to the highest mode the team allows
-- migrate: up
ALTER TABLE pilot_project_settings DROP CONSTRAINT pilot_project_settings_mode_check,
 ADD CONSTRAINT pilot_project_settings_mode_check CHECK ((mode = ANY (ARRAY['off'::text, 'read'::text, 'propose'::text, 'act'::text])));
ALTER TABLE pilot_settings ADD COLUMN highest_mode text DEFAULT 'act'::text NOT NULL,
 ADD CONSTRAINT pilot_settings_highest_mode_check CHECK ((highest_mode = ANY (ARRAY['read'::text, 'propose'::text, 'act'::text])));
-- migrate: down
ALTER TABLE pilot_settings DROP COLUMN highest_mode;
UPDATE pilot_project_settings SET mode='propose' WHERE mode='act';
ALTER TABLE pilot_project_settings DROP CONSTRAINT pilot_project_settings_mode_check,
 ADD CONSTRAINT pilot_project_settings_mode_check CHECK ((mode = ANY (ARRAY['off'::text, 'read'::text, 'propose'::text])));
