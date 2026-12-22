-- description: Chats get a category and can be archived; a summary answer keeps what it was written from
-- migrate: up
ALTER TABLE pilot_chats ADD COLUMN category text DEFAULT ''::text NOT NULL,
    ADD COLUMN archived_at timestamp with time zone,
    ADD CONSTRAINT pilot_chats_category_check CHECK ((length(category) <= 60));
CREATE INDEX pilot_chats_archived ON pilot_chats (used_at) WHERE archived_at IS NOT NULL AND category <> ''::text;
CREATE INDEX pilot_chats_item ON pilot_chats (item_id) WHERE item_id IS NOT NULL;

ALTER TABLE pilot_messages ADD COLUMN summary jsonb,
    ADD COLUMN source_hash bytea;

ALTER TABLE pilot_settings ADD COLUMN archived_days integer DEFAULT 90 NOT NULL,
    ADD CONSTRAINT pilot_settings_archived_days_check CHECK (((archived_days >= 1) AND (archived_days <= 3650)));
-- migrate: down
ALTER TABLE pilot_settings DROP COLUMN archived_days;
ALTER TABLE pilot_messages DROP COLUMN source_hash, DROP COLUMN summary;
DROP INDEX pilot_chats_item;
DROP INDEX pilot_chats_archived;
ALTER TABLE pilot_chats DROP COLUMN archived_at, DROP COLUMN category;
