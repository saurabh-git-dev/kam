-- description: Admins may manage discussions
-- migrate: up
INSERT INTO role_permissions (kind, role, permission) VALUES ('instance', 'admin', 'discussions.manage') ON CONFLICT DO NOTHING;

-- migrate: down
DELETE FROM role_permissions WHERE permission = 'discussions.manage';
