-- description: Inbox entries and their deliveries are shown, scheduled and marked alerted by the notification job in Go
-- migrate: up
DROP TRIGGER fan_out_inbox ON inbox_entries;
DROP TRIGGER inbox_people_only ON inbox_entries;
DROP TRIGGER inbox_shown ON inbox_entries;
DROP TRIGGER mark_alerted ON notification_deliveries;
DROP TRIGGER schedule_delivery ON notification_deliveries;
DROP FUNCTION fan_out_inbox(),
 inbox_shown(),
 mark_alerted(),
 schedule_delivery();

-- Only an assignee is checked here now: the job leaves machines out of the inbox.
CREATE OR REPLACE FUNCTION people_only() RETURNS trigger
    LANGUAGE plpgsql
    AS $$
BEGIN
 IF EXISTS(SELECT 1 FROM people WHERE id=NEW.person_id AND machine) THEN
  RAISE EXCEPTION 'a machine cannot be assigned' USING ERRCODE='check_violation';
 END IF;
 RETURN NEW;
END $$;

-- migrate: down
CREATE OR REPLACE FUNCTION people_only() RETURNS trigger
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

CREATE FUNCTION mark_alerted() RETURNS trigger
    LANGUAGE plpgsql
    AS $$
BEGIN
 UPDATE inbox_entries SET alerted=true WHERE recipient=NEW.person_id AND activity_id=NEW.activity_id AND NOT alerted;
 RETURN NULL;
END $$;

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

CREATE TRIGGER fan_out_inbox AFTER INSERT ON inbox_entries FOR EACH ROW EXECUTE FUNCTION fan_out_inbox();

CREATE TRIGGER inbox_people_only BEFORE INSERT ON inbox_entries FOR EACH ROW EXECUTE FUNCTION people_only();

CREATE TRIGGER inbox_shown BEFORE INSERT ON inbox_entries FOR EACH ROW EXECUTE FUNCTION inbox_shown();

CREATE TRIGGER mark_alerted AFTER UPDATE OF attempts ON notification_deliveries FOR EACH ROW WHEN (((old.attempts = 0) AND (new.attempts > 0))) EXECUTE FUNCTION mark_alerted();

CREATE TRIGGER schedule_delivery BEFORE INSERT ON notification_deliveries FOR EACH ROW EXECUTE FUNCTION schedule_delivery();
