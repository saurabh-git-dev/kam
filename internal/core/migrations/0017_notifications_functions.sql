-- description: The functions and triggers of the inbox, notification rules and deliveries
-- migrate: up
-- A note of a reaction is weighed as the reaction, by whoever made it.
CREATE FUNCTION fan_out_inbox() RETURNS trigger
    LANGUAGE plpgsql
    AS $$
DECLARE change item_activities;
BEGIN
 SELECT * INTO change FROM item_activities WHERE id=NEW.activity_id;
 IF NEW.reaction IS NOT NULL THEN
  change.field := 'reaction';
  change.mentions := '{}';
  change.actor := NEW.reacted_by;
 END IF;
 INSERT INTO notification_deliveries(person_id,provider,activity_id,due_at,minutes,schedule,day,at)
 SELECT NEW.recipient,x.provider,NEW.activity_id,now(),r.minutes,r.schedule,r.day,r.at
 FROM (
  SELECT c.provider,rule_minutes(NEW.recipient,c.provider,change) AS position
  FROM members m CROSS JOIN notification_providers c
  WHERE m.person_id=NEW.recipient AND change.id IS NOT NULL AND NEW.read_at IS NULL AND NOT c.keeps
   AND (NOT c.needs_account OR EXISTS(SELECT 1 FROM notification_accounts n
    WHERE n.person_id=NEW.recipient AND n.provider=c.provider))
 ) x JOIN notification_rules r ON r.place_id=(notification_place(NEW.recipient,x.provider)).id AND r.position=x.position;
 RETURN NEW;
END $$;

CREATE FUNCTION fill_inbox(only_activity bigint) RETURNS integer
    LANGUAGE plpgsql
    AS $$
DECLARE q record; prev record; change item_activities; first_id bigint; told boolean; filled integer := 0;
BEGIN
 FOR q IN
  WITH due AS (
   SELECT recipient,activity_id FROM inbox_queue WHERE ready_at<=now() AND (only_activity IS NULL OR activity_id=only_activity)
   ORDER BY activity_id,recipient LIMIT 500 FOR UPDATE SKIP LOCKED
  ), gone AS (
   DELETE FROM inbox_queue w USING due WHERE w.recipient=due.recipient AND w.activity_id=due.activity_id RETURNING w.*
  ) SELECT * FROM gone ORDER BY activity_id,recipient
 LOOP
  SELECT * INTO change FROM item_activities WHERE id=q.activity_id;
  first_id := q.first_activity_id; told := false;
  FOR prev IN
   SELECT e.activity_id,e.alerted,f.id AS first_id FROM inbox_entries e JOIN item_activities a ON a.id=e.activity_id
   JOIN item_activities f ON f.id=coalesce(e.first_activity_id,e.activity_id)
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

CREATE FUNCTION inbox_shown() RETURNS trigger
    LANGUAGE plpgsql
    AS $$
DECLARE change item_activities; minutes integer;
BEGIN
 IF NEW.reaction IS NOT NULL THEN
  NEW.shown_at := now();
  RETURN NEW;
 END IF;
 SELECT * INTO change FROM item_activities WHERE id=NEW.activity_id;
 SELECT r.minutes INTO minutes FROM notification_providers c
 JOIN notification_rules r ON r.place_id=(notification_place(NEW.recipient,c.provider)).id
  AND r.position=rule_minutes(NEW.recipient,c.provider,change)
 WHERE c.keeps LIMIT 1;
 NEW.shown_at := CASE WHEN minutes IS NULL THEN NULL WHEN minutes=0 THEN now() ELSE next_bundle(NEW.recipient,minutes) END;
 IF NEW.read_at IS NULL AND EXISTS(SELECT 1 FROM seen_changes s WHERE s.person_id=NEW.recipient AND s.activity_id=NEW.activity_id) THEN
  NEW.read_at := now();
 END IF;
 RETURN NEW;
END $$;

-- Whether the person wants a note of what, such as a reaction to their comment on the item, in the channel that keeps
-- every notice: a rule of theirs, or of the defaults, lists it and its filters match the item.
CREATE FUNCTION inbox_wants(item uuid, person uuid, what text) RETURNS boolean
    LANGUAGE sql STABLE
    AS $$
 SELECT EXISTS(SELECT 1 FROM notification_providers c
  CROSS JOIN LATERAL notification_place(person,c.provider) pl
  JOIN notification_rules r ON r.place_id=pl.id
  JOIN work_items i ON i.id=item
  WHERE c.keeps AND c.enabled AND NOT c.hidden AND r.enabled AND what=ANY(r.events)
   AND (r.priorities='{}' OR i.priority=ANY(r.priorities))
   AND (r.scope='all' OR i.project_id=ANY(r.projects)))
$$;

CREATE FUNCTION mark_alerted() RETURNS trigger
    LANGUAGE plpgsql
    AS $$
BEGIN
 UPDATE inbox_entries SET alerted=true WHERE recipient=NEW.person_id AND activity_id=NEW.activity_id AND NOT alerted;
 RETURN NULL;
END $$;

CREATE FUNCTION next_bundle(person uuid, minutes integer) RETURNS timestamp with time zone
    LANGUAGE sql STABLE
    AS $$
 SELECT date_bin(make_interval(mins=>minutes),now(),today(person)::timestamp AT TIME ZONE time_zone(person))
  +make_interval(mins=>minutes)
$$;

CREATE FUNCTION notification_event(change item_activities, person uuid) RETURNS text
    LANGUAGE sql STABLE
    AS $$
 SELECT CASE
  WHEN k='mention' AND EXISTS(SELECT 1 FROM item_followers(change.item_id) f WHERE f.person_id=person AND f.watching) THEN 'mention watched'
  WHEN k='mention' THEN 'mention unwatched'
  -- A reply in a thread where the person wrote, as notify_item tells them of it.
  WHEN k='comment' AND EXISTS(SELECT 1 FROM item_comments reply JOIN item_comments x ON x.item_id=reply.item_id
   AND (x.id=reply.reply_to OR x.reply_to=reply.reply_to)
   WHERE reply.id=change.comment_id AND x.author=person AND x.deleted_at IS NULL) THEN 'reply'
  ELSE k END
 FROM (SELECT notification_kind(change.field,change.new_value,change.mentions,person) AS k) x
$$;

CREATE FUNCTION notification_kind(field text, value text, mentions uuid[], recipient uuid) RETURNS text
    LANGUAGE sql IMMUTABLE
    AS $$
 SELECT CASE
 WHEN recipient=ANY(mentions) THEN 'mention'
 WHEN field='created' OR (field IN ('assignee','also assigned') AND value=recipient::text) THEN 'assignment'
 WHEN field IN ('assignee','also assigned') THEN 'assignee'
 WHEN field='blocked' THEN 'unblocked'
 WHEN field='reminder' THEN 'reminder'
 WHEN field IN ('comment','state','priority','start date','due date','label','title','description','cycle','module','archive','snooze','reaction') THEN field
 ELSE 'other' END
$$;

CREATE FUNCTION notification_place(person uuid, place text) RETURNS notification_places
    LANGUAGE sql STABLE
    AS $$
 SELECT * FROM notification_places WHERE provider=place AND (person_id=person OR person_id IS NULL)
 ORDER BY person_id NULLS LAST LIMIT 1
$$;

CREATE FUNCTION notification_relations(change item_activities, person uuid) RETURNS text[]
    LANGUAGE sql STABLE
    AS $$
 SELECT array_remove(ARRAY[
  CASE WHEN EXISTS(SELECT 1 FROM item_assignees a WHERE a.item_id=change.item_id AND a.person_id=person)
   OR change.field IN ('assignee','also assigned') AND change.new_value=person::text THEN 'assigned' END,
  CASE WHEN EXISTS(SELECT 1 FROM item_followers(change.item_id) f WHERE f.person_id=person AND f.watching) THEN 'watching' END,
  CASE WHEN person=ANY(change.mentions) THEN 'mentioned' END,
  CASE WHEN EXISTS(SELECT 1 FROM work_items w WHERE w.id=change.item_id AND w.created_by=person) THEN 'created' END],NULL)
$$;

CREATE FUNCTION notification_wanted(change item_activities, person uuid) RETURNS boolean
    LANGUAGE sql STABLE
    AS $$
 SELECT EXISTS(SELECT 1 FROM notification_providers c
  WHERE rule_minutes(person,c.provider,change) IS NOT NULL
   AND (NOT c.needs_account OR EXISTS(SELECT 1 FROM notification_accounts n WHERE n.person_id=person AND n.provider=c.provider)))
$$;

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

CREATE FUNCTION people_only() RETURNS trigger
    LANGUAGE plpgsql
    AS $$
BEGIN
 IF TG_TABLE_NAME='inbox_entries' THEN
  IF EXISTS(SELECT 1 FROM people WHERE id=NEW.recipient AND machine AND NOT (kind='bot'
   AND EXISTS(SELECT 1 FROM item_activities a WHERE a.id=NEW.activity_id AND NEW.recipient=ANY(a.mentions)))) THEN RETURN NULL; END IF;
 ELSIF EXISTS(SELECT 1 FROM people WHERE id=NEW.person_id AND machine) THEN
  RAISE EXCEPTION 'a machine cannot be assigned' USING ERRCODE='check_violation';
 END IF;
 RETURN NEW;
END $$;

CREATE FUNCTION quiet_until(person uuid, priority text, at timestamp with time zone) RETURNS timestamp with time zone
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

-- The rule of the person's place that decides when a change goes out there, by its position; NULL when none matches.
-- Right away wins, else the rule that sends soonest. The name is from when a rule had only its minutes.
CREATE FUNCTION rule_minutes(person uuid, place text, change item_activities) RETURNS integer
    LANGUAGE sql STABLE
    AS $$
 SELECT r.position FROM notification_providers c
 CROSS JOIN LATERAL notification_place(person,c.provider) pl
 JOIN notification_rules r ON r.place_id=pl.id
 JOIN work_items i ON i.id=change.item_id
 CROSS JOIN LATERAL (SELECT notification_event(change,person) AS event,time_zone(person) AS tz) e
 CROSS JOIN LATERAL (SELECT now() AT TIME ZONE e.tz AS local) l
 WHERE c.provider=place AND c.enabled AND NOT c.hidden AND r.enabled
  AND e.event=ANY(r.events)
  AND (r.priorities='{}' OR i.priority=ANY(r.priorities))
  AND (r.scope='all' OR i.project_id=ANY(r.projects))
  AND (r.relations='{}' OR r.relations && notification_relations(change,person))
  AND CASE WHEN r.schedule='every_minute' THEN c.least_minutes=0 OR r.minutes>0 ELSE r.schedule=ANY(c.digests) END
 ORDER BY r.schedule='every_minute' AND r.minutes=0 DESC,
  CASE WHEN r.schedule='every_minute' THEN next_bundle(person,greatest(r.minutes,c.least_minutes,15))
  ELSE (CASE r.schedule
  WHEN 'every_day' THEN date_bin('1 day',l.local,date '2000-01-01'+r.at)+interval '1 day'
  WHEN 'every_week' THEN date_bin('7 days',l.local,date '2000-01-02'+r.day+r.at)+interval '7 days'
  ELSE (SELECT min(x.t) FROM unnest(ARRAY[date_trunc('month',l.local),date_trunc('month',l.local)+interval '1 month']) m
   CROSS JOIN LATERAL (SELECT m::date+least(r.day,(m+interval '1 month')::date-m::date)-1+r.at AS t) x WHERE x.t>l.local)
  END) AT TIME ZONE e.tz END,
  r.position
 LIMIT 1
$$;

-- A digest goes at its next moment in the person's time zone, whatever their quiet hours.
CREATE FUNCTION schedule_delivery() RETURNS trigger
    LANGUAGE plpgsql
    AS $$
DECLARE
 c notification_providers;
 item uuid;
 first_at timestamptz;
 quiet timestamptz;
 tz text;
BEGIN
 SELECT * INTO c FROM notification_providers WHERE provider=NEW.provider;
 IF c.provider IS NULL OR c.keeps THEN RETURN NEW; END IF;
 IF NEW.schedule<>'every_minute' THEN
  tz:=time_zone(NEW.person_id);
  NEW.batch_started:=now();
  SELECT (CASE NEW.schedule
  WHEN 'every_day' THEN date_bin('1 day',l.local,date '2000-01-01'+NEW.at)+interval '1 day'
  WHEN 'every_week' THEN date_bin('7 days',l.local,date '2000-01-02'+NEW.day+NEW.at)+interval '7 days'
  ELSE (SELECT min(x.t) FROM unnest(ARRAY[date_trunc('month',l.local),date_trunc('month',l.local)+interval '1 month']) m
   CROSS JOIN LATERAL (SELECT m::date+least(NEW.day,(m+interval '1 month')::date-m::date)-1+NEW.at AS t) x WHERE x.t>l.local)
  END) AT TIME ZONE tz INTO NEW.due_at
  FROM (SELECT now() AT TIME ZONE tz AS local) l;
  RETURN NEW;
 END IF;
 SELECT a.item_id,quiet_until(NEW.person_id,w.priority,now()) INTO item,quiet
 FROM item_activities a JOIN work_items w ON w.id=a.item_id WHERE a.id=NEW.activity_id;
 IF c.least_minutes>0 OR NEW.minutes>0 THEN
  NEW.batch_started:=now();
  NEW.due_at:=greatest(next_bundle(NEW.person_id,greatest(NEW.minutes,c.least_minutes,15)),quiet);
  RETURN NEW;
 END IF;
 IF quiet IS NOT NULL THEN
  NEW.batch_started:=now();
  NEW.due_at:=quiet;
  RETURN NEW;
 END IF;
 -- What is sent right away waits for more to go out with it: of the same item, or of any, as the channel bundles.
 SELECT min(d.batch_started) INTO first_at
 FROM notification_deliveries d JOIN item_activities a ON a.id=d.activity_id
 WHERE d.person_id=NEW.person_id AND d.provider=NEW.provider AND d.schedule='every_minute' AND d.minutes=0
 AND d.attempts=0 AND d.due_at>now() AND d.due_at<=now()+interval '60 seconds' AND (c.bundle<>'item' OR a.item_id=item);
 NEW.batch_started:=coalesce(first_at,now());
 NEW.due_at:=least(NEW.batch_started+interval '60 seconds',greatest(now()+interval '10 seconds',
 NEW.batch_started+make_interval(secs=>c.gather_seconds)));
 IF first_at IS NOT NULL THEN
  UPDATE notification_deliveries d SET due_at=NEW.due_at
  FROM item_activities a WHERE d.activity_id=a.id
  AND d.person_id=NEW.person_id AND d.provider=NEW.provider AND d.attempts=0 AND d.schedule='every_minute' AND d.minutes=0
  AND d.batch_started=first_at AND d.due_at>now() AND d.due_at<=now()+interval '60 seconds' AND d.due_at<>NEW.due_at
  AND (c.bundle<>'item' OR a.item_id=item);
 END IF;
 RETURN NEW;
END $$;

CREATE TRIGGER assign_people_only BEFORE INSERT ON item_assignees FOR EACH ROW EXECUTE FUNCTION people_only();

CREATE TRIGGER fan_out_inbox AFTER INSERT ON inbox_entries FOR EACH ROW EXECUTE FUNCTION fan_out_inbox();

CREATE TRIGGER inbox_people_only BEFORE INSERT ON inbox_entries FOR EACH ROW EXECUTE FUNCTION people_only();

CREATE TRIGGER inbox_shown BEFORE INSERT ON inbox_entries FOR EACH ROW EXECUTE FUNCTION inbox_shown();

CREATE TRIGGER mark_alerted AFTER UPDATE OF attempts ON notification_deliveries FOR EACH ROW WHEN (((old.attempts = 0) AND (new.attempts > 0))) EXECUTE FUNCTION mark_alerted();

CREATE TRIGGER notify_edited_mention AFTER UPDATE OF mentions ON item_activities FOR EACH ROW WHEN ((old.mentions IS DISTINCT FROM new.mentions)) EXECUTE FUNCTION notify_edited_mention();

CREATE TRIGGER notify_item AFTER INSERT ON item_activities FOR EACH ROW WHEN (((new.field <> ALL (ARRAY['reminder'::text, 'code'::text, 'comment deleted'::text, 'comment edited'::text])) AND (new.via <> ALL (ARRAY['import'::text, 'restore'::text])))) EXECUTE FUNCTION notify_item();

CREATE TRIGGER schedule_delivery BEFORE INSERT ON notification_deliveries FOR EACH ROW EXECUTE FUNCTION schedule_delivery();

-- migrate: down
DROP TRIGGER assign_people_only ON item_assignees;
DROP TRIGGER fan_out_inbox ON inbox_entries;
DROP TRIGGER inbox_people_only ON inbox_entries;
DROP TRIGGER inbox_shown ON inbox_entries;
DROP TRIGGER mark_alerted ON notification_deliveries;
DROP TRIGGER notify_edited_mention ON item_activities;
DROP TRIGGER notify_item ON item_activities;
DROP TRIGGER schedule_delivery ON notification_deliveries;
DROP FUNCTION notification_event(item_activities, uuid),
 notification_place(uuid, text),
 notification_relations(item_activities, uuid),
 notification_wanted(item_activities, uuid),
 rule_minutes(uuid, text, item_activities);
DROP FUNCTION fan_out_inbox(),
 fill_inbox(bigint),
 inbox_shown(),
 inbox_wants(uuid, uuid, text),
 mark_alerted(),
 next_bundle(uuid, integer),
 notification_kind(text, text, uuid[], uuid),
 notify_edited_mention(),
 notify_item(),
 people_only(),
 quiet_until(uuid, text, timestamp with time zone),
 schedule_delivery();
