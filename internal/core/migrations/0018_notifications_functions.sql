-- description: The functions and triggers of the notification queue, and the rule that keeps machines from being assigned
-- migrate: up
CREATE FUNCTION people_only() RETURNS trigger
    LANGUAGE plpgsql
    AS $$
BEGIN
 IF EXISTS(SELECT 1 FROM people WHERE id=NEW.person_id AND machine) THEN
  RAISE EXCEPTION 'a machine cannot be assigned' USING ERRCODE='check_violation';
 END IF;
 RETURN NEW;
END $$;

-- A change is queued in its own transaction; the notification job decides who hears of it.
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

CREATE TRIGGER assign_people_only BEFORE INSERT ON item_assignees FOR EACH ROW EXECUTE FUNCTION people_only();

CREATE TRIGGER queue_edited_mention AFTER UPDATE OF mentions ON item_activities FOR EACH ROW WHEN ((old.mentions IS DISTINCT FROM new.mentions)) EXECUTE FUNCTION queue_notification();

CREATE TRIGGER queue_notification AFTER INSERT ON item_activities FOR EACH ROW WHEN (((new.field <> ALL (ARRAY['reminder'::text, 'code'::text, 'comment deleted'::text, 'comment edited'::text])) AND (new.via <> ALL (ARRAY['import'::text, 'restore'::text])))) EXECUTE FUNCTION queue_notification();

-- migrate: down
DROP TRIGGER assign_people_only ON item_assignees;
DROP TRIGGER queue_edited_mention ON item_activities;
DROP TRIGGER queue_notification ON item_activities;
DROP FUNCTION people_only(),
 queue_notification();
