-- description: Web push is switched on and off as its channel, like every channel
-- migrate: up
-- Off only where Root set web push up and turned it off: unset, the notices of open pages go on as before.
UPDATE notification_providers SET enabled=NOT EXISTS(SELECT FROM delivery_settings d WHERE NOT d.push_enabled AND d.public_key<>'')
WHERE provider='web';
ALTER TABLE delivery_settings DROP COLUMN push_enabled;

-- migrate: down
-- The table is made again, so its columns come in their first order.
ALTER TABLE delivery_settings RENAME TO delivery_settings_later;
ALTER TABLE delivery_settings_later RENAME CONSTRAINT delivery_settings_pkey TO delivery_settings_later_pkey;
ALTER TABLE delivery_settings_later RENAME CONSTRAINT delivery_settings_one_check TO delivery_settings_later_one_check;
CREATE TABLE delivery_settings (
    one boolean DEFAULT true NOT NULL,
    push_enabled boolean DEFAULT false NOT NULL,
    contact text DEFAULT ''::text NOT NULL,
    public_key text DEFAULT ''::text NOT NULL,
    sealed_key bytea DEFAULT '\x'::bytea NOT NULL,
    CONSTRAINT delivery_settings_one_check CHECK (one),
    CONSTRAINT delivery_settings_pkey PRIMARY KEY (one)
);
INSERT INTO delivery_settings(one,push_enabled,contact,public_key,sealed_key)
SELECT d.one,coalesce((SELECT c.enabled FROM notification_providers c WHERE c.provider='web'),false) AND d.public_key<>'',d.contact,d.public_key,d.sealed_key
FROM delivery_settings_later d;
DROP TABLE delivery_settings_later;
UPDATE notification_providers SET enabled=true WHERE provider='web';
