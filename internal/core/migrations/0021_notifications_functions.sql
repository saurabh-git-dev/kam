-- description: The functions and triggers of the inbox, notification rules and deliveries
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

CREATE FUNCTION queue_notification() RETURNS trigger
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

CREATE TRIGGER queue_notification AFTER INSERT ON item_activities FOR EACH ROW WHEN (((new.field <> ALL (ARRAY['reminder'::text, 'code'::text, 'comment deleted'::text, 'comment restored'::text])) AND ((new.field <> 'comment edited'::text) OR (cardinality(new.mentions) > 0)) AND (new.via <> ALL (ARRAY['import'::text, 'restore'::text])))) EXECUTE FUNCTION queue_notification();
CREATE TRIGGER assign_people_only BEFORE INSERT ON item_assignees FOR EACH ROW EXECUTE FUNCTION people_only();

-- migrate: down
DROP TRIGGER queue_notification ON item_activities;
DROP TRIGGER assign_people_only ON item_assignees;
DROP FUNCTION queue_notification();
DROP FUNCTION people_only();
