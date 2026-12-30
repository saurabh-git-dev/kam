-- description: The notification channels are notification_channels, and each person's settings of one notification_channel_settings
-- migrate: up
ALTER TABLE notification_providers RENAME TO notification_channels;
ALTER TABLE notification_channels RENAME CONSTRAINT notification_providers_pkey TO notification_channels_pkey;
ALTER TABLE notification_places RENAME TO notification_channel_settings;
ALTER TABLE notification_channel_settings RENAME CONSTRAINT notification_places_pkey TO notification_channel_settings_pkey;
ALTER TABLE notification_channel_settings RENAME CONSTRAINT notification_places_person_id_provider_key TO notification_channel_settings_person_id_provider_key;
ALTER TABLE notification_channel_settings RENAME CONSTRAINT notification_places_person_id_fkey TO notification_channel_settings_person_id_fkey;
ALTER TABLE notification_channel_settings RENAME CONSTRAINT notification_places_provider_fkey TO notification_channel_settings_provider_fkey;
ALTER SEQUENCE notification_places_id_seq RENAME TO notification_channel_settings_id_seq;

UPDATE schema_history SET down=regexp_replace(regexp_replace(down,
 '\mnotification_providers\M','notification_channels','g'),'\mnotification_places\M','notification_channel_settings','g');
UPDATE schema_detached SET on_table='notification_channels' WHERE on_table='notification_providers';
UPDATE schema_detached SET on_table='notification_channel_settings' WHERE on_table='notification_places';
UPDATE schema_detached SET definition=regexp_replace(regexp_replace(definition,
 '\mnotification_providers\M','notification_channels','g'),'\mnotification_places\M','notification_channel_settings','g');
-- migrate: down
UPDATE schema_history SET down=regexp_replace(regexp_replace(down,
 '\mnotification_channels\M','notification_providers','g'),'\mnotification_channel_settings\M','notification_places','g');
UPDATE schema_detached SET on_table='notification_providers' WHERE on_table='notification_channels';
UPDATE schema_detached SET on_table='notification_places' WHERE on_table='notification_channel_settings';
UPDATE schema_detached SET definition=regexp_replace(regexp_replace(definition,
 '\mnotification_channels\M','notification_providers','g'),'\mnotification_channel_settings\M','notification_places','g');

ALTER SEQUENCE notification_channel_settings_id_seq RENAME TO notification_places_id_seq;
ALTER TABLE notification_channel_settings RENAME CONSTRAINT notification_channel_settings_provider_fkey TO notification_places_provider_fkey;
ALTER TABLE notification_channel_settings RENAME CONSTRAINT notification_channel_settings_person_id_fkey TO notification_places_person_id_fkey;
ALTER TABLE notification_channel_settings RENAME CONSTRAINT notification_channel_settings_person_id_provider_key TO notification_places_person_id_provider_key;
ALTER TABLE notification_channel_settings RENAME CONSTRAINT notification_channel_settings_pkey TO notification_places_pkey;
ALTER TABLE notification_channel_settings RENAME TO notification_places;
ALTER TABLE notification_channels RENAME CONSTRAINT notification_channels_pkey TO notification_providers_pkey;
ALTER TABLE notification_channels RENAME TO notification_providers;
