-- description: A queue of the changes that the notification job tells people of, filled in the change's transaction
-- migrate: up
-- Each change waits here until the notification job decides who hears of it. Recipients NULL is everyone the rules
-- find; a list is only those people, such as whom an edit newly mentions.
CREATE TABLE notification_queue (
    id bigint GENERATED ALWAYS AS IDENTITY,
    activity_id bigint NOT NULL,
    recipients uuid[],
    queued_at timestamp with time zone DEFAULT now() NOT NULL,
    CONSTRAINT notification_queue_pkey PRIMARY KEY (id),
    CONSTRAINT notification_queue_activity_id_fkey FOREIGN KEY (activity_id) REFERENCES item_activities(id) ON DELETE CASCADE
);
CREATE INDEX notification_queue_activity ON notification_queue (activity_id);

CREATE FUNCTION queue_notification() RETURNS trigger
    LANGUAGE plpgsql
    AS $$
BEGIN
 IF TG_OP='INSERT' THEN
  INSERT INTO notification_queue(activity_id) VALUES(NEW.id);
 ELSE
  INSERT INTO notification_queue(activity_id,recipients)
  SELECT NEW.id,array_agg(x) FROM unnest(NEW.mentions) x WHERE x<>ALL(OLD.mentions) HAVING count(*)>0;
 END IF;
 RETURN NULL;
END $$;

CREATE TRIGGER queue_notification AFTER INSERT ON item_activities FOR EACH ROW WHEN (((new.field <> ALL (ARRAY['reminder'::text, 'code'::text, 'comment deleted'::text, 'comment edited'::text])) AND (new.via <> ALL (ARRAY['import'::text, 'restore'::text])))) EXECUTE FUNCTION queue_notification();

CREATE TRIGGER queue_edited_mention AFTER UPDATE OF mentions ON item_activities FOR EACH ROW WHEN ((old.mentions IS DISTINCT FROM new.mentions)) EXECUTE FUNCTION queue_notification();

-- migrate: down
DROP TRIGGER queue_edited_mention ON item_activities;
DROP TRIGGER queue_notification ON item_activities;
DROP FUNCTION queue_notification();
DROP TABLE notification_queue;
