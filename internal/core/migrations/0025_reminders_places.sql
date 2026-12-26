-- description: Where a reminder posts for everyone, and the work item it is about
-- migrate: up
-- For each channel kind, the place where that channel posts the reminder for everyone there instead of to the owner
-- alone, such as a chat thread: {"at": ..., "mention": ["Alex Doe"]}. "at" is the channel's own and core never looks
-- inside it; "mention" are the names the post mentions besides the owner.
ALTER TABLE reminders ADD COLUMN places jsonb DEFAULT '{}'::jsonb NOT NULL;
ALTER TABLE reminders ADD CONSTRAINT reminders_places_check CHECK (jsonb_typeof(places) = 'object');
-- The work item it is about, for its row, buttons and title. Read with the owner's access at run time.
ALTER TABLE reminders ADD COLUMN item_id uuid REFERENCES work_items(id) ON DELETE SET NULL;
CREATE INDEX reminders_item ON reminders (item_id) WHERE item_id IS NOT NULL;
-- migrate: down
DROP INDEX reminders_item;
ALTER TABLE reminders DROP COLUMN item_id;
ALTER TABLE reminders DROP CONSTRAINT reminders_places_check;
ALTER TABLE reminders DROP COLUMN places;
