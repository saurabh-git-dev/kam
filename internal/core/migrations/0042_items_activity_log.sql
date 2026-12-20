-- description: item_activity keeps only the log: a comment's thread and edit time are in item_comments
-- migrate: up
CREATE OR REPLACE FUNCTION notify_item() RETURNS trigger
    LANGUAGE plpgsql
    AS $$
DECLARE prev record; person uuid; undone uuid[] := '{}'; told uuid[] := '{}'; waited jsonb := '{}';
BEGIN
 -- A deleted module or cycle only leaves its items: that is in their history, and nobody is told of each item (ATL-224).
 IF NEW.field IN ('module','cycle') AND NEW.new_value='' AND coalesce(NEW.old_value,'')<>''
  AND NOT EXISTS(SELECT 1 FROM modules m WHERE NEW.field='module' AND m.id::text=NEW.old_value)
  AND NOT EXISTS(SELECT 1 FROM cycles c WHERE NEW.field='cycle' AND c.id::text=NEW.old_value) THEN
  RETURN NEW;
 END IF;
 -- What still waits and goes on with this change. Someone who was unassigned may not follow the item any more, so this
 -- looks at everyone who was going to hear of it.
 FOR prev IN
  WITH gone AS (
   DELETE FROM inbox_queue w USING item_activity a,item_activity f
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
   DELETE FROM inbox_entries e USING item_activity a,item_activity f
   WHERE a.id=e.activity_id AND f.id=coalesce(e.first_activity_id,e.activity_id) AND e.read_at IS NULL AND a.item_id=NEW.item_id
    AND continues(a,NEW) AND e.recipient<>ALL(a.mentions)
    AND (coalesce(f.old_value,'')=NEW.new_value OR a.field<>'label' AND a.new_value=e.recipient::text)
   RETURNING e.recipient,e.alerted
  ) SELECT * FROM gone
 LOOP
  IF prev.alerted THEN told := told||prev.recipient; ELSE undone := undone||prev.recipient; END IF;
 END LOOP;
 -- Someone who does not watch still hears that they were assigned or mentioned.
 FOR person IN
  SELECT f.person_id FROM item_followers(NEW.item_id) f
   -- Only good news is told. That something blocks the item is in its history.
   WHERE (NEW.field<>'blocked' OR NEW.new_value='unblocked') AND f.person_id<>NEW.actor AND f.person_id<>ALL(undone) AND (f.watching OR (NEW.field IN ('assignee','also assigned') AND NEW.new_value=f.person_id::text))
  UNION SELECT x FROM unnest(told) x WHERE x<>NEW.actor
  UNION SELECT unnest(NEW.mentions)
  -- A reply is also for everyone who already wrote in that thread.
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

ALTER TABLE item_activity DROP COLUMN edited_at, DROP COLUMN reply_to, DROP COLUMN answers;
-- migrate: down
ALTER TABLE item_activity ADD COLUMN edited_at timestamp with time zone, ADD COLUMN reply_to bigint, ADD COLUMN answers bigint;
UPDATE item_activity a SET edited_at=c.edited_at,reply_to=c.reply_to,answers=c.answers FROM item_comments c WHERE a.comment_id=c.id AND a.field='comment';
ALTER TABLE item_activity ADD CHECK ((reply_to IS NULL) OR (field = 'comment')), ADD CHECK ((answers IS NULL) OR (reply_to IS NOT NULL));
CREATE INDEX item_activity_replies ON item_activity (reply_to) WHERE (reply_to IS NOT NULL);

CREATE OR REPLACE FUNCTION notify_item() RETURNS trigger
    LANGUAGE plpgsql
    AS $$
DECLARE prev record; person uuid; undone uuid[] := '{}'; told uuid[] := '{}'; waited jsonb := '{}';
BEGIN
 -- A deleted module or cycle only leaves its items: that is in their history, and nobody is told of each item (ATL-224).
 IF NEW.field IN ('module','cycle') AND NEW.new_value='' AND coalesce(NEW.old_value,'')<>''
  AND NOT EXISTS(SELECT 1 FROM modules m WHERE NEW.field='module' AND m.id::text=NEW.old_value)
  AND NOT EXISTS(SELECT 1 FROM cycles c WHERE NEW.field='cycle' AND c.id::text=NEW.old_value) THEN
  RETURN NEW;
 END IF;
 -- What still waits and goes on with this change. Someone who was unassigned may not follow the item any more, so this
 -- looks at everyone who was going to hear of it.
 FOR prev IN
  WITH gone AS (
   DELETE FROM inbox_queue w USING item_activity a,item_activity f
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
   DELETE FROM inbox_entries e USING item_activity a,item_activity f
   WHERE a.id=e.activity_id AND f.id=coalesce(e.first_activity_id,e.activity_id) AND e.read_at IS NULL AND a.item_id=NEW.item_id
    AND continues(a,NEW) AND e.recipient<>ALL(a.mentions)
    AND (coalesce(f.old_value,'')=NEW.new_value OR a.field<>'label' AND a.new_value=e.recipient::text)
   RETURNING e.recipient,e.alerted
  ) SELECT * FROM gone
 LOOP
  IF prev.alerted THEN told := told||prev.recipient; ELSE undone := undone||prev.recipient; END IF;
 END LOOP;
 -- Someone who does not watch still hears that they were assigned or mentioned.
 FOR person IN
  SELECT f.person_id FROM item_followers(NEW.item_id) f
   -- Only good news is told. That something blocks the item is in its history.
   WHERE (NEW.field<>'blocked' OR NEW.new_value='unblocked') AND f.person_id<>NEW.actor AND f.person_id<>ALL(undone) AND (f.watching OR (NEW.field IN ('assignee','also assigned') AND NEW.new_value=f.person_id::text))
  UNION SELECT x FROM unnest(told) x WHERE x<>NEW.actor
  UNION SELECT unnest(NEW.mentions)
  -- A reply is also for everyone who already wrote in that thread.
  UNION SELECT x.actor FROM item_activity x JOIN people who ON who.id=x.actor AND who.active AND who.kind='person' AND NOT who.machine
   JOIN work_items w ON w.id=x.item_id
   WHERE NEW.reply_to IS NOT NULL AND x.item_id=NEW.item_id AND (x.id=NEW.reply_to OR x.reply_to=NEW.reply_to) AND x.field='comment'
    AND x.actor<>NEW.actor AND project_can(w.project_id,x.actor,'project.read')
 LOOP
  PERFORM collect(NEW,person,(waited->person::text->>'first')::bigint,(waited->person::text->>'since')::timestamptz);
 END LOOP;
 PERFORM fill_inbox(NEW.id);
 RETURN NEW;
END $$;
