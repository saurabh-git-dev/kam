-- description: How many Pilot reminders each person may have running, and who may have reminders
-- migrate: up
ALTER TABLE pilot_settings ADD COLUMN reminder_cap integer DEFAULT 10 NOT NULL;
ALTER TABLE pilot_settings ADD CONSTRAINT pilot_settings_reminder_cap_check CHECK (((reminder_cap >= 0) AND (reminder_cap <= 100)));
-- area: accounts
-- Admins and members keep their own reminders; viewers and custom roles get them when an admin ticks them.
INSERT INTO role_permissions (kind, role, permission) VALUES ('instance', 'admin', 'reminders.read'), ('instance', 'admin', 'reminders.write'),
    ('instance', 'member', 'reminders.read'), ('instance', 'member', 'reminders.write') ON CONFLICT DO NOTHING;
-- migrate: down
DELETE FROM role_permissions WHERE kind = 'instance' AND permission IN ('reminders.read', 'reminders.write');
ALTER TABLE pilot_settings DROP COLUMN reminder_cap;
