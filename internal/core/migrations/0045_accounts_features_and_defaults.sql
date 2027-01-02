-- description: Feature switches, the brand colour and the defaults for new people and new projects
-- migrate: up
ALTER TABLE instance_settings
    ADD cycles boolean DEFAULT true NOT NULL,
    ADD modules boolean DEFAULT true NOT NULL,
    ADD wiki boolean DEFAULT true NOT NULL,
    ADD schedule_views boolean DEFAULT true NOT NULL,
    ADD templates boolean DEFAULT true NOT NULL,
    ADD custom_fields boolean DEFAULT true NOT NULL,
    ADD decisions boolean DEFAULT true NOT NULL,
    ADD brand_color text DEFAULT ''::text NOT NULL,
    ADD person_defaults jsonb DEFAULT '{}'::jsonb NOT NULL,
    ADD project_defaults jsonb DEFAULT '{}'::jsonb NOT NULL;

INSERT INTO role_permissions (kind, role, permission) VALUES ('instance', 'admin', 'features.manage') ON CONFLICT DO NOTHING;

-- migrate: down
DELETE FROM role_permissions WHERE permission = 'features.manage';
ALTER TABLE instance_settings
    DROP cycles, DROP modules, DROP wiki, DROP schedule_views, DROP templates, DROP custom_fields, DROP decisions,
    DROP brand_color, DROP person_defaults, DROP project_defaults;
