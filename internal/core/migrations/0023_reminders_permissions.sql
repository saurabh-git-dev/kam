-- description: Who may have reminders
-- migrate: up
-- area: accounts
-- Admins and members keep their own reminders; viewers and custom roles get them when an admin ticks them.
INSERT INTO role_permissions (kind, role, permission) VALUES ('instance', 'admin', 'reminders.read'), ('instance', 'admin', 'reminders.write'),
    ('instance', 'member', 'reminders.read'), ('instance', 'member', 'reminders.write') ON CONFLICT DO NOTHING;
-- migrate: down
DELETE FROM role_permissions WHERE kind = 'instance' AND permission IN ('reminders.read', 'reminders.write');
