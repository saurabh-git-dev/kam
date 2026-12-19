-- description: The functions and triggers of the inbox, notification rules and deliveries
-- migrate: up
CREATE OR REPLACE FUNCTION fan_out_inbox() RETURNS trigger
    LANGUAGE plpgsql
    AS $$
BEGIN
 INSERT INTO notification_deliveries(person_id,provider,activity_id,due_at,every_minutes)
 SELECT NEW.recipient,x.provider,NEW.activity_id,
  CASE WHEN x.provider='web' THEN now() ELSE now()+interval '20 seconds' END,x.minutes
 FROM (
  SELECT c.provider,rule_minutes(NEW.recipient,c.provider,a) AS minutes
  FROM item_activity a JOIN work_items w ON w.id=a.item_id JOIN projects p ON p.id=w.project_id
  JOIN members m ON m.person_id=NEW.recipient
  CROSS JOIN notification_providers c
  WHERE a.id=NEW.activity_id AND NEW.read_at IS NULL AND c.provider IN ('slack','web','email')
   AND (c.provider IN ('web','email') OR EXISTS(SELECT 1 FROM notification_accounts n
    WHERE n.person_id=NEW.recipient AND n.provider=c.provider))
 ) x WHERE x.minutes IS NOT NULL;
 RETURN NEW;
END $$;

CREATE OR REPLACE TRIGGER fan_out_inbox AFTER INSERT ON inbox_entries FOR EACH ROW EXECUTE FUNCTION fan_out_inbox();

CREATE OR REPLACE FUNCTION fill_inbox(only_activity bigint) RETURNS integer
    LANGUAGE plpgsql
    AS $$
DECLARE q record; prev record; change item_activity; first_id bigint; told boolean; filled integer := 0;
BEGIN
 FOR q IN
  WITH due AS (
   SELECT recipient,activity_id FROM inbox_queue WHERE ready_at<=now() AND (only_activity IS NULL OR activity_id=only_activity)
   ORDER BY activity_id,recipient LIMIT 500 FOR UPDATE SKIP LOCKED
  ), gone AS (
   DELETE FROM inbox_queue w USING due WHERE w.recipient=due.recipient AND w.activity_id=due.activity_id RETURNING w.*
  ) SELECT * FROM gone ORDER BY activity_id,recipient
 LOOP
  SELECT * INTO change FROM item_activity WHERE id=q.activity_id;
  first_id := q.first_activity_id; told := false;
  -- An unread entry about the same thing grows instead of getting a second one next to it.
  FOR prev IN
   SELECT e.activity_id,e.alerted,f.id AS first_id FROM inbox_entries e JOIN item_activity a ON a.id=e.activity_id
   JOIN item_activity f ON f.id=coalesce(e.first_activity_id,e.activity_id)
   WHERE e.recipient=q.recipient AND e.read_at IS NULL AND a.item_id=change.item_id AND continues(a,change)
    AND q.recipient<>ALL(a.mentions) AND q.recipient<>ALL(change.mentions) AND coalesce(f.old_value,'')<>change.new_value
   ORDER BY e.activity_id DESC
  LOOP
   first_id := prev.first_id; told := told OR prev.alerted;
   DELETE FROM inbox_entries WHERE recipient=q.recipient AND activity_id=prev.activity_id;
  END LOOP;
  INSERT INTO inbox_entries(recipient,activity_id,first_activity_id,alerted) VALUES(q.recipient,q.activity_id,first_id,told)
   ON CONFLICT DO NOTHING;
  filled := filled+1;
 END LOOP;
 RETURN filled;
END $$;

CREATE OR REPLACE FUNCTION inbox_shown() RETURNS trigger
    LANGUAGE plpgsql
    AS $$
DECLARE change item_activity; minutes integer;
BEGIN
 SELECT * INTO change FROM item_activity WHERE id=NEW.activity_id;
 minutes := rule_minutes(NEW.recipient,'inbox',change);
 NEW.shown_at := CASE WHEN minutes IS NULL THEN NULL WHEN minutes=0 THEN now() ELSE next_bundle(NEW.recipient,minutes) END;
 -- A change already shown on a screen in front of them was seen, so no place tells them again.
 IF NEW.read_at IS NULL AND EXISTS(SELECT 1 FROM seen_changes s WHERE s.person_id=NEW.recipient AND s.activity_id=NEW.activity_id) THEN
  NEW.read_at := now();
 END IF;
 RETURN NEW;
END $$;

CREATE OR REPLACE TRIGGER inbox_shown BEFORE INSERT ON inbox_entries FOR EACH ROW EXECUTE FUNCTION inbox_shown();

CREATE OR REPLACE FUNCTION inbox_wants(item uuid, person uuid, what text) RETURNS boolean
    LANGUAGE sql STABLE
    AS $$
 SELECT coalesce((SELECT pref.enabled FROM work_items w JOIN notification_preferences pref
   ON pref.person_id=person AND pref.provider='inbox' AND pref.kind=what WHERE w.id=item),
  (SELECT t.inbox_default FROM notification_types t WHERE t.kind=what))
$$;

CREATE OR REPLACE FUNCTION mark_alerted() RETURNS trigger
    LANGUAGE plpgsql
    AS $$
BEGIN
 UPDATE inbox_entries SET alerted=true WHERE recipient=NEW.person_id AND activity_id=NEW.activity_id AND NOT alerted;
 RETURN NULL;
END $$;

CREATE OR REPLACE TRIGGER mark_alerted AFTER UPDATE OF attempts ON notification_deliveries FOR EACH ROW WHEN (((old.attempts = 0) AND (new.attempts > 0))) EXECUTE FUNCTION mark_alerted();

CREATE OR REPLACE FUNCTION next_bundle(person uuid, minutes integer) RETURNS timestamp with time zone
    LANGUAGE sql STABLE
    AS $$
 SELECT date_bin(make_interval(mins=>minutes),now(),o)+make_interval(mins=>minutes) FROM (
  SELECT ((today(person)::timestamp+CASE WHEN minutes>=1440 THEN interval '8 hours' ELSE interval '0' END)
   AT TIME ZONE time_zone(person)) AS o
 ) x
$$;

CREATE OR REPLACE FUNCTION notification_event(change public.item_activity, person uuid) RETURNS text
    LANGUAGE sql STABLE
    AS $$
 SELECT CASE WHEN k<>'mention' THEN k
  WHEN EXISTS(SELECT 1 FROM item_followers(change.item_id) f WHERE f.person_id=person AND f.watching) THEN 'mention watched'
  ELSE 'mention unwatched' END
 FROM (SELECT notification_kind(change.field,change.new_value,change.mentions,person) AS k) x
$$;

CREATE OR REPLACE FUNCTION notification_kind(field text, value text, mentions uuid[], recipient uuid) RETURNS text
    LANGUAGE sql IMMUTABLE
    AS $$
 SELECT CASE
 WHEN recipient=ANY(mentions) THEN 'mention'
 WHEN field='created' OR (field IN ('assignee','also assigned') AND value=recipient::text) THEN 'assignment'
 WHEN field IN ('assignee','also assigned') THEN 'assignee'
 WHEN field='blocked' THEN 'unblocked'
 WHEN field='reminder' THEN 'reminder'
 WHEN field IN ('comment','state','priority','start date','due date','label','title','description','cycle','module','archive','snooze') THEN field
 ELSE 'other' END
$$;

CREATE OR REPLACE FUNCTION notification_place(person uuid, place text) RETURNS public.notification_places
    LANGUAGE sql STABLE
    AS $$
 SELECT * FROM notification_places WHERE provider=place AND (person_id=person OR person_id IS NULL)
 ORDER BY person_id NULLS LAST LIMIT 1
$$;

CREATE OR REPLACE FUNCTION notification_relations(change public.item_activity, person uuid) RETURNS text[]
    LANGUAGE sql STABLE
    AS $$
 SELECT array_remove(ARRAY[
  CASE WHEN EXISTS(SELECT 1 FROM item_assignees a WHERE a.item_id=change.item_id AND a.person_id=person)
   OR change.field IN ('assignee','also assigned') AND change.new_value=person::text THEN 'assigned' END,
  CASE WHEN EXISTS(SELECT 1 FROM item_followers(change.item_id) f WHERE f.person_id=person AND f.watching) THEN 'watching' END,
  CASE WHEN person=ANY(change.mentions) THEN 'mentioned' END,
  CASE WHEN EXISTS(SELECT 1 FROM work_items w WHERE w.id=change.item_id AND w.created_by=person) THEN 'created' END],NULL)
$$;

CREATE OR REPLACE FUNCTION notification_wanted(change public.item_activity, person uuid) RETURNS boolean
    LANGUAGE sql STABLE
    AS $$
 SELECT EXISTS(SELECT 1 FROM work_items i CROSS JOIN notification_providers c
  WHERE i.id=change.item_id AND rule_minutes(person,c.provider,change) IS NOT NULL
   AND (c.provider IN ('web','email','inbox') OR EXISTS(SELECT 1 FROM notification_accounts n WHERE n.person_id=person AND n.provider=c.provider)))
$$;

CREATE OR REPLACE FUNCTION notify_edited_mention() RETURNS trigger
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

CREATE OR REPLACE TRIGGER notify_edited_mention AFTER UPDATE OF new_value ON item_activity FOR EACH ROW WHEN ((old.mentions IS DISTINCT FROM new.mentions)) EXECUTE FUNCTION notify_edited_mention();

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

CREATE OR REPLACE TRIGGER notify_item AFTER INSERT ON item_activity FOR EACH ROW WHEN (((new.field <> 'reminder'::text) AND (new.via <> 'import'::text))) EXECUTE FUNCTION notify_item();

CREATE OR REPLACE FUNCTION people_only() RETURNS trigger
    LANGUAGE plpgsql
    AS $$
BEGIN
 IF TG_TABLE_NAME='inbox_entries' THEN
  IF EXISTS(SELECT 1 FROM people WHERE id=NEW.recipient AND machine AND NOT (kind='bot'
   AND EXISTS(SELECT 1 FROM item_activity a WHERE a.id=NEW.activity_id AND NEW.recipient=ANY(a.mentions)))) THEN RETURN NULL; END IF;
 ELSIF EXISTS(SELECT 1 FROM people WHERE id=NEW.person_id AND machine) THEN
  RAISE EXCEPTION 'a machine cannot be assigned' USING ERRCODE='check_violation';
 END IF;
 RETURN NEW;
END $$;

CREATE OR REPLACE TRIGGER assign_people_only BEFORE INSERT ON item_assignees FOR EACH ROW EXECUTE FUNCTION people_only();
CREATE OR REPLACE TRIGGER inbox_people_only BEFORE INSERT ON inbox_entries FOR EACH ROW EXECUTE FUNCTION people_only();

CREATE OR REPLACE FUNCTION quiet_until(person uuid, priority text, at timestamp with time zone) RETURNS timestamp with time zone
    LANGUAGE sql STABLE
    AS $$
 SELECT greatest(
   CASE WHEN q.snoozed_until>at THEN q.snoozed_until END,
   (SELECT max((d+q.end_time+CASE WHEN q.end_time<=q.start_time THEN interval '1 day' ELSE interval '0' END) AT TIME ZONE tz)
    FROM (SELECT time_zone(person) AS tz) z
    CROSS JOIN LATERAL (SELECT (at AT TIME ZONE z.tz)::date AS today) t
    CROSS JOIN LATERAL unnest(ARRAY[t.today-1,t.today]) d
    WHERE q.enabled AND extract(dow FROM d)::int=ANY(q.days)
     AND at>=(d+q.start_time) AT TIME ZONE tz
     AND at<(d+q.end_time+CASE WHEN q.end_time<=q.start_time THEN interval '1 day' ELSE interval '0' END) AT TIME ZONE tz)
  )
 FROM quiet_hours q WHERE q.person_id=person AND NOT (q.urgent_through AND priority='urgent')
$$;

CREATE OR REPLACE FUNCTION rule_minutes(person uuid, place text, change public.item_activity) RETURNS integer
    LANGUAGE sql STABLE
    AS $$
 SELECT r.every_minutes FROM notification_place(person,place) pl
 JOIN notification_rules r ON r.place_id=pl.id
 JOIN work_items i ON i.id=change.item_id
 CROSS JOIN LATERAL (SELECT notification_event(change,person) AS event) e
 WHERE e.event=ANY(r.events)
  AND (r.priorities='{}' OR i.priority=ANY(r.priorities))
  AND (r.projects='{}' OR i.project_id=ANY(r.projects))
  AND (r.relations='{}' OR r.relations && notification_relations(change,person))
  AND (place<>'email' OR r.every_minutes>0)
 ORDER BY r.every_minutes>0, CASE WHEN r.every_minutes>0 THEN next_bundle(person,greatest(r.every_minutes,15)) END,
  r.every_minutes
 LIMIT 1
$$;

CREATE OR REPLACE FUNCTION schedule_delivery() RETURNS trigger
    LANGUAGE plpgsql
    AS $$
DECLARE
 item uuid;
 first_at timestamptz;
 quiet timestamptz;
BEGIN
 IF NEW.provider NOT IN ('web','slack','email') THEN RETURN NEW; END IF;
 SELECT a.item_id,quiet_until(NEW.person_id,w.priority,now()) INTO item,quiet
 FROM item_activity a JOIN work_items w ON w.id=a.item_id WHERE a.id=NEW.activity_id;
 IF NEW.provider='email' OR NEW.every_minutes>0 THEN
  NEW.batch_started:=now();
  NEW.due_at:=greatest(next_bundle(NEW.person_id,greatest(NEW.every_minutes,15)),quiet);
  RETURN NEW;
 END IF;
 IF quiet IS NOT NULL THEN
  NEW.batch_started:=now();
  NEW.due_at:=quiet;
  RETURN NEW;
 END IF;
 SELECT min(d.batch_started) INTO first_at
 FROM notification_deliveries d JOIN item_activity a ON a.id=d.activity_id
 WHERE d.person_id=NEW.person_id AND d.provider=NEW.provider AND d.every_minutes=0
 AND d.attempts=0 AND d.due_at>now() AND d.due_at<=now()+interval '60 seconds' AND (NEW.provider<>'slack' OR a.item_id=item);
 NEW.batch_started:=coalesce(first_at,now());
 NEW.due_at:=least(NEW.batch_started+interval '60 seconds',greatest(now()+interval '10 seconds',
 NEW.batch_started+CASE WHEN NEW.provider='slack' THEN interval '30 seconds' ELSE interval '10 seconds' END));
 IF first_at IS NOT NULL THEN
  UPDATE notification_deliveries d SET due_at=NEW.due_at
  FROM item_activity a WHERE d.activity_id=a.id
  AND d.person_id=NEW.person_id AND d.provider=NEW.provider AND d.attempts=0 AND d.every_minutes=0
  AND d.batch_started=first_at AND d.due_at>now() AND d.due_at<=now()+interval '60 seconds' AND d.due_at<>NEW.due_at
  AND (NEW.provider<>'slack' OR a.item_id=item);
 END IF;
 RETURN NEW;
END $$;

CREATE OR REPLACE TRIGGER schedule_delivery BEFORE INSERT ON notification_deliveries FOR EACH ROW EXECUTE FUNCTION schedule_delivery();

-- migrate: down
DROP TRIGGER IF EXISTS fan_out_inbox ON inbox_entries;
DROP TRIGGER IF EXISTS inbox_shown ON inbox_entries;
DROP TRIGGER IF EXISTS mark_alerted ON notification_deliveries;
DROP TRIGGER IF EXISTS notify_edited_mention ON item_activity;
DROP TRIGGER IF EXISTS notify_item ON item_activity;
DROP TRIGGER IF EXISTS assign_people_only ON item_assignees;
DROP TRIGGER IF EXISTS inbox_people_only ON inbox_entries;
DROP TRIGGER IF EXISTS schedule_delivery ON notification_deliveries;
DROP FUNCTION IF EXISTS fan_out_inbox;
DROP FUNCTION IF EXISTS fill_inbox;
DROP FUNCTION IF EXISTS inbox_shown;
DROP FUNCTION IF EXISTS inbox_wants;
DROP FUNCTION IF EXISTS mark_alerted;
DROP FUNCTION IF EXISTS next_bundle;
DROP FUNCTION IF EXISTS notification_event;
DROP FUNCTION IF EXISTS notification_kind;
DROP FUNCTION IF EXISTS notification_place;
DROP FUNCTION IF EXISTS notification_relations;
DROP FUNCTION IF EXISTS notification_wanted;
DROP FUNCTION IF EXISTS notify_edited_mention;
DROP FUNCTION IF EXISTS notify_item;
DROP FUNCTION IF EXISTS people_only;
DROP FUNCTION IF EXISTS quiet_until;
DROP FUNCTION IF EXISTS rule_minutes;
DROP FUNCTION IF EXISTS schedule_delivery;
