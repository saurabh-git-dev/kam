-- description: A file of an item is marked deleted and can be restored; the save code keeps the files its text shows
-- migrate: up
-- A removed file's stored bytes were already queued for deletion, so its row goes.
DELETE FROM item_attachments WHERE removed;
ALTER TABLE item_attachments DROP COLUMN removed,
 ADD COLUMN deleted_at timestamp with time zone,
 ADD COLUMN deleted_by uuid REFERENCES people(id) ON DELETE SET NULL;

DROP TRIGGER keep_item_files ON item_activity;
DROP FUNCTION keep_item_files;
DROP TRIGGER discard_comment_files ON item_activity;
DROP FUNCTION discard_comment_files;
-- migrate: down
-- A deleted file is removed again, and its stored bytes wait to be deleted.
ALTER TABLE item_attachments ADD COLUMN removed boolean DEFAULT false NOT NULL;
UPDATE item_attachments SET removed=true WHERE deleted_at IS NOT NULL;
INSERT INTO discarded_files(id) SELECT id FROM item_attachments WHERE removed ON CONFLICT DO NOTHING;
ALTER TABLE item_attachments DROP COLUMN deleted_at, DROP COLUMN deleted_by;

CREATE OR REPLACE FUNCTION keep_item_files() RETURNS trigger
    LANGUAGE plpgsql
    AS $$
BEGIN
 UPDATE item_attachments SET draft=false
 WHERE item_id=NEW.item_id AND draft AND uploaded_by=NEW.actor AND id=ANY(text_files(NEW.new_value));
 RETURN NULL;
END $$;

CREATE OR REPLACE TRIGGER keep_item_files AFTER INSERT OR UPDATE OF new_value ON item_activity FOR EACH ROW WHEN (((new.field = ANY (ARRAY['comment'::text, 'description'::text])) AND (strpos(new.new_value, '](file:'::text) > 0))) EXECUTE FUNCTION keep_item_files();

CREATE OR REPLACE FUNCTION discard_comment_files() RETURNS trigger
    LANGUAGE plpgsql
    AS $$
BEGIN
 WITH gone AS (
  UPDATE item_attachments SET removed=true WHERE comment_id=OLD.id AND NOT removed RETURNING id
 ) INSERT INTO discarded_files(id) SELECT id FROM gone ON CONFLICT DO NOTHING;
 RETURN OLD;
END $$;

CREATE OR REPLACE TRIGGER discard_comment_files BEFORE DELETE ON item_activity FOR EACH ROW WHEN ((old.field = 'comment'::text)) EXECUTE FUNCTION discard_comment_files();
