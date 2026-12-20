-- description: A comment's text is only in item_comments. Its log row keeps no copy: the mentions it tells people of
-- are found from the comment as it is written or edited, and copied to the row.
-- migrate: up
-- The people a text newly mentions who may read the item. `kept` are mentioned already and stay so. Only a person
-- wakes a bot, so two programs cannot answer each other forever.
CREATE FUNCTION text_mentions(item uuid, actor uuid, body text, before text, kept uuid[]) RETURNS uuid[]
    LANGUAGE sql STABLE
    AS $$
 SELECT CASE WHEN strpos(body,'](person:')=0 THEN '{}'::uuid[] ELSE ARRAY(
  SELECT u.id FROM work_items w JOIN projects p ON p.id=w.project_id
  CROSS JOIN members m JOIN people u ON u.id=m.person_id AND u.active
  WHERE w.id=item AND u.id=ANY(mentioned(body)) AND u.id<>actor
   AND (u.id<>ALL(mentioned(before)) OR u.id=ANY(kept))
   AND (NOT u.machine OR u.kind='bot' AND NOT EXISTS(SELECT 1 FROM people a WHERE a.id=actor AND a.machine))
   AND project_can(p.id,u.id,'project.read')) END
$$;

-- A comment's row comes with the mentions its writer found; a description's are found here.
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

-- An edit that mentions someone new sets the row's mentions, which tells them.
DROP TRIGGER notify_edited_mention ON item_activity;
CREATE TRIGGER notify_edited_mention AFTER UPDATE OF mentions ON item_activity FOR EACH ROW
 WHEN (OLD.mentions IS DISTINCT FROM NEW.mentions) EXECUTE FUNCTION notify_edited_mention();

ALTER TABLE item_activity DISABLE TRIGGER USER;
UPDATE item_activity SET new_value='' WHERE field IN ('comment','comment deleted') AND new_value<>'';
ALTER TABLE item_activity ENABLE TRIGGER USER;

-- migrate: down
ALTER TABLE item_activity DISABLE TRIGGER USER;
UPDATE item_activity a SET new_value=c.body FROM item_comments c WHERE a.field='comment' AND c.id=a.comment_id;
ALTER TABLE item_activity ENABLE TRIGGER USER;

DROP TRIGGER notify_edited_mention ON item_activity;
CREATE TRIGGER notify_edited_mention AFTER UPDATE OF new_value ON item_activity FOR EACH ROW
 WHEN (OLD.mentions IS DISTINCT FROM NEW.mentions) EXECUTE FUNCTION notify_edited_mention();

CREATE OR REPLACE FUNCTION find_mentions() RETURNS trigger
    LANGUAGE plpgsql
    AS $$
DECLARE before text := CASE WHEN TG_OP='UPDATE' THEN OLD.new_value ELSE coalesce(NEW.old_value,'') END;
BEGIN
 IF NEW.field NOT IN ('comment','description') OR strpos(NEW.new_value,'](person:')=0 THEN
  NEW.mentions := '{}';
  RETURN NEW;
 END IF;
 NEW.mentions := ARRAY(
  SELECT u.id FROM work_items w JOIN projects p ON p.id=w.project_id
  CROSS JOIN members m JOIN people u ON u.id=m.person_id AND u.active
  WHERE w.id=NEW.item_id AND u.id=ANY(mentioned(NEW.new_value)) AND u.id<>NEW.actor
   AND (u.id<>ALL(mentioned(before)) OR TG_OP='UPDATE' AND u.id=ANY(OLD.mentions))
   -- Only a person wakes a bot, so two programs cannot answer each other forever.
   AND (NOT u.machine OR u.kind='bot' AND NOT EXISTS(SELECT 1 FROM people a WHERE a.id=NEW.actor AND a.machine))
   AND project_can(p.id,u.id,'project.read'));
 RETURN NEW;
END
$$;

DROP FUNCTION text_mentions(uuid, uuid, text, text, uuid[]);
