-- description: The inbox holds every kind of entry, each with its own id: item changes and reminder runs
-- migrate: up
ALTER TABLE notification_deliveries DROP CONSTRAINT notification_deliveries_person_id_activity_id_fkey;
ALTER TABLE inbox_entries DROP CONSTRAINT inbox_entries_pkey;
ALTER TABLE inbox_entries RENAME COLUMN activity_id TO item_activity_id;
-- When the entry shows and where it sorts; NULL is a notice only other channels deliver.
ALTER TABLE inbox_entries RENAME COLUMN shown_at TO at;
ALTER TABLE inbox_entries RENAME CONSTRAINT inbox_entries_activity_id_fkey TO inbox_entries_item_activity_id_fkey;
ALTER INDEX inbox_entries_activity RENAME TO inbox_entries_item_activity;
ALTER TABLE inbox_entries
 ADD COLUMN id bigint GENERATED ALWAYS AS IDENTITY NOT NULL,
 ADD COLUMN kind text DEFAULT 'item'::text NOT NULL,
 ADD COLUMN reminder_run_id bigint,
 ALTER COLUMN item_activity_id DROP NOT NULL,
 ADD CONSTRAINT inbox_entries_pkey PRIMARY KEY (id),
 ADD CONSTRAINT inbox_entries_item_activity_key UNIQUE (recipient_id, item_activity_id),
 ADD CONSTRAINT inbox_entries_reminder_run_id_fkey FOREIGN KEY (reminder_run_id) REFERENCES reminder_runs(id) ON DELETE CASCADE,
 -- Each kind has its own reference, and an entry has exactly one.
 ADD CONSTRAINT inbox_entries_one_reference CHECK (num_nonnulls(item_activity_id, reminder_run_id) = 1),
 ADD CONSTRAINT inbox_entries_kind_reference CHECK ((kind = 'item') = (item_activity_id IS NOT NULL) AND (kind = 'reminder') = (reminder_run_id IS NOT NULL));
ALTER TABLE notification_deliveries ADD CONSTRAINT notification_deliveries_person_id_activity_id_fkey
 FOREIGN KEY (person_id, activity_id) REFERENCES inbox_entries(recipient_id, item_activity_id) ON DELETE CASCADE;
CREATE UNIQUE INDEX inbox_entries_reminder_run ON inbox_entries (reminder_run_id) WHERE (reminder_run_id IS NOT NULL);
CREATE INDEX inbox_entries_feed ON inbox_entries (recipient_id, at DESC, id DESC) WHERE (at IS NOT NULL);
CREATE INDEX inbox_entries_unread ON inbox_entries (recipient_id, at DESC, id DESC) WHERE (at IS NOT NULL AND read_at IS NULL);

-- Every run the inbox showed gets its entry, at the time it showed, read or not as it was.
INSERT INTO inbox_entries(recipient_id,kind,reminder_run_id,at,read_at)
SELECT person_id,'reminder',id,greatest(created_at,coalesce(deliver_at,created_at)),read_at FROM reminder_runs WHERE status<>'running';
DROP INDEX reminder_runs_inbox;
ALTER TABLE reminder_runs DROP COLUMN read_at;

-- migrate: down
ALTER TABLE reminder_runs ADD COLUMN read_at timestamp with time zone;
UPDATE reminder_runs x SET read_at=e.read_at FROM inbox_entries e WHERE e.reminder_run_id=x.id;
CREATE INDEX reminder_runs_inbox ON reminder_runs (person_id, created_at DESC);
DELETE FROM inbox_entries WHERE kind<>'item';

DROP INDEX inbox_entries_unread;
DROP INDEX inbox_entries_feed;
DROP INDEX inbox_entries_reminder_run;
ALTER TABLE notification_deliveries DROP CONSTRAINT notification_deliveries_person_id_activity_id_fkey;
ALTER TABLE inbox_entries
 DROP CONSTRAINT inbox_entries_kind_reference,
 DROP CONSTRAINT inbox_entries_one_reference,
 DROP CONSTRAINT inbox_entries_reminder_run_id_fkey,
 DROP CONSTRAINT inbox_entries_item_activity_key,
 DROP CONSTRAINT inbox_entries_pkey,
 DROP COLUMN reminder_run_id,
 DROP COLUMN kind,
 DROP COLUMN id,
 ALTER COLUMN item_activity_id SET NOT NULL;
ALTER INDEX inbox_entries_item_activity RENAME TO inbox_entries_activity;
ALTER TABLE inbox_entries RENAME CONSTRAINT inbox_entries_item_activity_id_fkey TO inbox_entries_activity_id_fkey;
ALTER TABLE inbox_entries RENAME COLUMN at TO shown_at;
ALTER TABLE inbox_entries RENAME COLUMN item_activity_id TO activity_id;
ALTER TABLE inbox_entries ADD CONSTRAINT inbox_entries_pkey PRIMARY KEY (recipient_id, activity_id);
ALTER TABLE notification_deliveries ADD CONSTRAINT notification_deliveries_person_id_activity_id_fkey
 FOREIGN KEY (person_id, activity_id) REFERENCES inbox_entries(recipient_id, activity_id) ON DELETE CASCADE;
