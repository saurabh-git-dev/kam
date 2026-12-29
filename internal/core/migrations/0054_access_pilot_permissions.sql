-- description: Pilot has its own permissions: ai.use becomes pilot.use, and whoever manages AI also manages Pilot
-- migrate: up
UPDATE role_permissions SET permission = 'pilot.use' WHERE permission = 'ai.use';
INSERT INTO role_permissions (kind, role, permission)
SELECT kind, role, 'pilot.manage' FROM role_permissions WHERE permission = 'ai.manage' ON CONFLICT DO NOTHING;
UPDATE oauth_apps SET rights = array_replace(rights, 'ai.use', 'pilot.use') WHERE 'ai.use' = ANY (rights);
UPDATE oauth_codes SET rights = array_replace(rights, 'ai.use', 'pilot.use') WHERE 'ai.use' = ANY (rights);
UPDATE oauth_grants SET rights = array_replace(rights, 'ai.use', 'pilot.use') WHERE 'ai.use' = ANY (rights);
-- migrate: down
UPDATE oauth_grants SET rights = array_replace(rights, 'pilot.use', 'ai.use') WHERE 'pilot.use' = ANY (rights);
UPDATE oauth_codes SET rights = array_replace(rights, 'pilot.use', 'ai.use') WHERE 'pilot.use' = ANY (rights);
UPDATE oauth_apps SET rights = array_replace(rights, 'pilot.use', 'ai.use') WHERE 'pilot.use' = ANY (rights);
DELETE FROM role_permissions WHERE permission = 'pilot.manage';
UPDATE role_permissions SET permission = 'ai.use' WHERE permission = 'pilot.use';
