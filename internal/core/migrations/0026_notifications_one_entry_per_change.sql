-- description: Each change keeps its own inbox entry; the two queues are named for what waits in them
-- migrate: up
-- A change waiting for the job to work out who hears of it.
ALTER TABLE notification_queue RENAME TO item_change_queue;
ALTER TABLE item_change_queue RENAME CONSTRAINT notification_queue_pkey TO item_change_queue_pkey;
ALTER TABLE item_change_queue RENAME CONSTRAINT notification_queue_activity_id_fkey TO item_change_queue_activity_id_fkey;
ALTER INDEX notification_queue_activity RENAME TO item_change_queue_activity;
ALTER SEQUENCE notification_queue_id_seq RENAME TO item_change_queue_id_seq;

-- A change waiting to be told to one person.
ALTER TABLE inbox_queue RENAME TO notification_queue;
ALTER TABLE notification_queue DROP COLUMN first_activity_id;
ALTER TABLE notification_queue RENAME COLUMN activity_id TO item_activity_id;
ALTER TABLE notification_queue RENAME CONSTRAINT inbox_queue_pkey TO notification_queue_pkey;
ALTER TABLE notification_queue RENAME CONSTRAINT inbox_queue_activity_id_fkey TO notification_queue_item_activity_id_fkey;
ALTER TABLE notification_queue RENAME CONSTRAINT inbox_queue_recipient_id_fkey TO notification_queue_recipient_id_fkey;
ALTER INDEX inbox_queue_ready RENAME TO notification_queue_ready;

DROP INDEX inbox_entries_first_activity;
ALTER TABLE inbox_entries DROP COLUMN first_activity_id;

CREATE OR REPLACE FUNCTION queue_notification() RETURNS trigger
    LANGUAGE plpgsql
    AS $$
BEGIN
 IF NEW.field='comment edited' THEN
  INSERT INTO item_change_queue(activity_id,recipients) VALUES(NEW.id,NEW.mentions);
 ELSE
  INSERT INTO item_change_queue(activity_id) VALUES(NEW.id);
 END IF;
 RETURN NULL;
END $$;

-- migrate: down
CREATE OR REPLACE FUNCTION queue_notification() RETURNS trigger
    LANGUAGE plpgsql
    AS $$
BEGIN
 IF NEW.field='comment edited' THEN
  INSERT INTO notification_queue(activity_id,recipients) VALUES(NEW.id,NEW.mentions);
 ELSE
  INSERT INTO notification_queue(activity_id) VALUES(NEW.id);
 END IF;
 RETURN NULL;
END $$;

-- The start of a run comes back empty: each entry tells of its own change.
ALTER TABLE inbox_entries ADD COLUMN first_activity_id bigint,
 ADD CONSTRAINT inbox_entries_first_activity_id_fkey FOREIGN KEY (first_activity_id) REFERENCES item_activities(id) ON DELETE SET NULL;
CREATE INDEX inbox_entries_first_activity ON inbox_entries (first_activity_id) WHERE (first_activity_id IS NOT NULL);

ALTER INDEX notification_queue_ready RENAME TO inbox_queue_ready;
ALTER TABLE notification_queue RENAME CONSTRAINT notification_queue_recipient_id_fkey TO inbox_queue_recipient_id_fkey;
ALTER TABLE notification_queue RENAME CONSTRAINT notification_queue_item_activity_id_fkey TO inbox_queue_activity_id_fkey;
ALTER TABLE notification_queue RENAME CONSTRAINT notification_queue_pkey TO inbox_queue_pkey;
ALTER TABLE notification_queue RENAME COLUMN item_activity_id TO activity_id;
ALTER TABLE notification_queue ADD COLUMN first_activity_id bigint,
 ADD CONSTRAINT inbox_queue_first_activity_id_fkey FOREIGN KEY (first_activity_id) REFERENCES item_activities(id) ON DELETE SET NULL;
ALTER TABLE notification_queue RENAME TO inbox_queue;

ALTER SEQUENCE item_change_queue_id_seq RENAME TO notification_queue_id_seq;
ALTER INDEX item_change_queue_activity RENAME TO notification_queue_activity;
ALTER TABLE item_change_queue RENAME CONSTRAINT item_change_queue_activity_id_fkey TO notification_queue_activity_id_fkey;
ALTER TABLE item_change_queue RENAME CONSTRAINT item_change_queue_pkey TO notification_queue_pkey;
ALTER TABLE item_change_queue RENAME TO notification_queue;
