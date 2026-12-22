-- description: Changes are told of by the notification job in Go, which reads the queue, instead of a trigger
-- migrate: up
DROP TRIGGER notify_edited_mention ON item_activities;
DROP TRIGGER notify_item ON item_activities;
DROP FUNCTION notify_edited_mention(),
 notify_item();

-- migrate: down
CREATE FUNCTION notify_edited_mention() RETURNS trigger
    LANGUAGE plpgsql
    AS $$
DECLARE person uuid;
BEGIN
 FOR person IN SELECT x FROM unnest(NEW.mentions) x WHERE x<>ALL(OLD.mentions) LOOP
  DELETE FROM inbox_queue WHERE activity_id=NEW.id AND recipient=person;
  DELETE FROM inbox_entries WHERE activity_id=NEW.id AND recipient=person;
  PERFORM collect(NEW,person,NULL,NULL);
 END LOOP;
 PERFORM fill_inbox(NEW.id);
 RETURN NEW;
END $$;

CREATE FUNCTION notify_item() RETURNS trigger
    LANGUAGE plpgsql
    AS $$
DECLARE prev record; person uuid; undone uuid[] := '{}'; told uuid[] := '{}'; waited jsonb := '{}';
BEGIN
 -- A deleted module or cycle only leaves its items: that is in their history, and nobody is told of each item.
 IF NEW.field IN ('module','cycle') AND NEW.new_value='' AND coalesce(NEW.old_value,'')<>''
  AND NOT EXISTS(SELECT 1 FROM modules m WHERE NEW.field='module' AND m.id::text=NEW.old_value)
  AND NOT EXISTS(SELECT 1 FROM cycles c WHERE NEW.field='cycle' AND c.id::text=NEW.old_value) THEN
  RETURN NEW;
 END IF;
 -- What still waits and goes on with this change. Someone who was unassigned may not follow the item any more, so this
 -- looks at everyone who was going to hear of it.
 FOR prev IN
  WITH gone AS (
   DELETE FROM inbox_queue w USING item_activities a,item_activities f
   WHERE a.id=w.activity_id AND f.id=coalesce(w.first_activity_id,w.activity_id) AND a.item_id=NEW.item_id
    AND continues(a,NEW) AND w.recipient<>ALL(a.mentions)
   RETURNING w.recipient,w.activity_id,w.started_at,f.id AS first_id,
    (coalesce(f.old_value,'')=NEW.new_value OR a.field<>'label' AND a.new_value=w.recipient::text) AS undone
  ) SELECT * FROM gone ORDER BY activity_id
 LOOP
  IF prev.undone THEN undone := undone||prev.recipient;
  ELSE waited := jsonb_build_object(prev.recipient,jsonb_build_object('first',prev.first_id,'since',prev.started_at))||waited;
  END IF;
 END LOOP;
 -- An unread entry that this change undoes goes away. If an alert already told it, the way back is told too.
 FOR prev IN
  WITH gone AS (
   DELETE FROM inbox_entries e USING item_activities a,item_activities f
   WHERE a.id=e.activity_id AND f.id=coalesce(e.first_activity_id,e.activity_id) AND e.read_at IS NULL AND a.item_id=NEW.item_id
    AND continues(a,NEW) AND e.recipient<>ALL(a.mentions)
    AND (coalesce(f.old_value,'')=NEW.new_value OR a.field<>'label' AND a.new_value=e.recipient::text)
   RETURNING e.recipient,e.alerted
  ) SELECT * FROM gone
 LOOP
  IF prev.alerted THEN told := told||prev.recipient; ELSE undone := undone||prev.recipient; END IF;
 END LOOP;
 FOR person IN
  SELECT f.person_id FROM item_followers(NEW.item_id) f
   WHERE (NEW.field<>'blocked' OR NEW.new_value='unblocked') AND f.person_id<>NEW.actor AND f.person_id<>ALL(undone) AND (f.watching OR (NEW.field IN ('assignee','also assigned') AND NEW.new_value=f.person_id::text))
  UNION SELECT x FROM unnest(told) x WHERE x<>NEW.actor
  UNION SELECT unnest(NEW.mentions)
  UNION SELECT x.author FROM item_comments reply JOIN item_comments x ON x.item_id=reply.item_id AND (x.id=reply.reply_to OR x.reply_to=reply.reply_to)
   JOIN people who ON who.id=x.author AND who.active AND who.kind='person' AND NOT who.machine JOIN work_items w ON w.id=x.item_id
   WHERE NEW.field='comment' AND reply.id=NEW.comment_id AND x.deleted_at IS NULL
    AND x.author<>NEW.actor AND project_can(w.project_id,x.author,'project.read')
 LOOP
  PERFORM collect(NEW,person,(waited->person::text->>'first')::bigint,(waited->person::text->>'since')::timestamptz);
 END LOOP;
 PERFORM fill_inbox(NEW.id);
 RETURN NEW;
END $$;

CREATE TRIGGER notify_edited_mention AFTER UPDATE OF mentions ON item_activities FOR EACH ROW WHEN ((old.mentions IS DISTINCT FROM new.mentions)) EXECUTE FUNCTION notify_edited_mention();

CREATE TRIGGER notify_item AFTER INSERT ON item_activities FOR EACH ROW WHEN (((new.field <> ALL (ARRAY['reminder'::text, 'code'::text, 'comment deleted'::text, 'comment edited'::text])) AND (new.via <> ALL (ARRAY['import'::text, 'restore'::text])))) EXECUTE FUNCTION notify_item();
