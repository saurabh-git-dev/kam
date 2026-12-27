-- description: A comment's history only grows: an edit's row tells the people it newly mentions
-- migrate: up
-- An edit of a comment is a row of its own, carrying the people it mentions that the comment's earlier rows did not.
CREATE OR REPLACE FUNCTION find_mentions() RETURNS trigger
    LANGUAGE plpgsql
    AS $$
BEGIN
 IF NEW.field IN ('comment','comment edited') THEN RETURN NEW; END IF;
 IF NEW.field<>'description' THEN
  NEW.mentions := '{}';
  RETURN NEW;
 END IF;
 NEW.mentions := text_mentions(NEW.item_id,NEW.actor,NEW.new_value,
  CASE WHEN TG_OP='UPDATE' THEN OLD.new_value ELSE coalesce(NEW.old_value,'') END,
  CASE WHEN TG_OP='UPDATE' THEN OLD.mentions ELSE '{}' END);
 RETURN NEW;
END
$$;

-- An edit of a comment tells only the people it newly mentions; a change otherwise goes to the notification job, which
-- decides who hears of it.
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

DROP TRIGGER queue_edited_mention ON item_activities;
DROP TRIGGER queue_notification ON item_activities;
CREATE TRIGGER queue_notification AFTER INSERT ON item_activities FOR EACH ROW WHEN (((new.field <> ALL (ARRAY['reminder'::text, 'code'::text, 'comment deleted'::text, 'comment restored'::text])) AND ((new.field <> 'comment edited'::text) OR (cardinality(new.mentions) > 0)) AND (new.via <> ALL (ARRAY['import'::text, 'restore'::text])))) EXECUTE FUNCTION queue_notification();

-- migrate: down
DROP TRIGGER queue_notification ON item_activities;
CREATE TRIGGER queue_notification AFTER INSERT ON item_activities FOR EACH ROW WHEN (((new.field <> ALL (ARRAY['reminder'::text, 'code'::text, 'comment deleted'::text, 'comment edited'::text])) AND (new.via <> ALL (ARRAY['import'::text, 'restore'::text])))) EXECUTE FUNCTION queue_notification();
CREATE TRIGGER queue_edited_mention AFTER UPDATE OF mentions ON item_activities FOR EACH ROW WHEN ((old.mentions IS DISTINCT FROM new.mentions)) EXECUTE FUNCTION queue_notification();

CREATE OR REPLACE FUNCTION queue_notification() RETURNS trigger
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

CREATE OR REPLACE FUNCTION find_mentions() RETURNS trigger
    LANGUAGE plpgsql
    AS $$
BEGIN
 IF NEW.field='comment' THEN RETURN NEW; END IF;
 IF NEW.field<>'description' THEN
  NEW.mentions := '{}';
  RETURN NEW;
 END IF;
 NEW.mentions := text_mentions(NEW.item_id,NEW.actor,NEW.new_value,
  CASE WHEN TG_OP='UPDATE' THEN OLD.new_value ELSE coalesce(NEW.old_value,'') END,
  CASE WHEN TG_OP='UPDATE' THEN OLD.mentions ELSE '{}' END);
 RETURN NEW;
END
$$;
