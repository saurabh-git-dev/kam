-- description: Rules send every few minutes, or as a digest every day, week or month at a time of the person's day
-- migrate: up
ALTER TABLE notification_rules DROP CONSTRAINT notification_rules_every_minutes_check;
ALTER TABLE notification_rules RENAME COLUMN every_minutes TO minutes;
ALTER TABLE notification_rules ALTER COLUMN minutes DROP NOT NULL;
ALTER TABLE notification_rules ADD COLUMN schedule text DEFAULT 'every_minute' NOT NULL, ADD COLUMN day smallint,
 ADD COLUMN at time;
UPDATE notification_rules SET schedule='every_day',minutes=NULL,at='08:00' WHERE minutes=1440;
ALTER TABLE notification_deliveries RENAME COLUMN every_minutes TO minutes;
ALTER TABLE notification_deliveries ALTER COLUMN minutes DROP NOT NULL;
ALTER TABLE notification_deliveries ADD COLUMN schedule text DEFAULT 'every_minute' NOT NULL, ADD COLUMN day smallint,
 ADD COLUMN at time;
UPDATE notification_deliveries SET schedule='every_day',minutes=NULL,at='08:00' WHERE minutes=1440;
UPDATE notification_providers SET digests='{every_day,every_week,every_month}' WHERE provider='email';

CREATE OR REPLACE FUNCTION next_bundle(person uuid, minutes integer) RETURNS timestamp with time zone
    LANGUAGE sql STABLE
    AS $$
 SELECT date_bin(make_interval(mins=>minutes),now(),today(person)::timestamp AT TIME ZONE time_zone(person))
  +make_interval(mins=>minutes)
$$;

-- The rule of the person's place that decides when a change goes out there, by its position; NULL when none matches.
-- Right away wins, else the rule that sends soonest. The name is from when a rule had only its minutes.
CREATE OR REPLACE FUNCTION rule_minutes(person uuid, place text, change item_activities) RETURNS integer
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

CREATE OR REPLACE FUNCTION fan_out_inbox() RETURNS trigger
    LANGUAGE plpgsql
    AS $$
BEGIN
 IF NEW.reaction IS NOT NULL THEN
  RETURN NEW;
 END IF;
 INSERT INTO notification_deliveries(person_id,provider,activity_id,due_at,minutes,schedule,day,at)
 SELECT NEW.recipient,x.provider,NEW.activity_id,now(),r.minutes,r.schedule,r.day,r.at
 FROM (
  SELECT c.provider,rule_minutes(NEW.recipient,c.provider,a) AS position
  FROM item_activities a JOIN work_items w ON w.id=a.item_id JOIN projects p ON p.id=w.project_id
  JOIN members m ON m.person_id=NEW.recipient
  CROSS JOIN notification_providers c
  WHERE a.id=NEW.activity_id AND NEW.read_at IS NULL AND NOT c.keeps
   AND (NOT c.needs_account OR EXISTS(SELECT 1 FROM notification_accounts n
    WHERE n.person_id=NEW.recipient AND n.provider=c.provider))
 ) x JOIN notification_rules r ON r.place_id=(notification_place(NEW.recipient,x.provider)).id AND r.position=x.position;
 RETURN NEW;
END $$;

CREATE OR REPLACE FUNCTION inbox_shown() RETURNS trigger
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

-- A digest goes at its next moment in the person's time zone, whatever their quiet hours.
CREATE OR REPLACE FUNCTION schedule_delivery() RETURNS trigger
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

-- migrate: down
-- A digest becomes a summary once a day.
UPDATE notification_rules SET minutes=1440 WHERE schedule<>'every_minute';
UPDATE notification_deliveries SET minutes=1440 WHERE schedule<>'every_minute';
UPDATE notification_providers SET digests='{}';
ALTER TABLE notification_rules DROP COLUMN schedule, DROP COLUMN day, DROP COLUMN at;
ALTER TABLE notification_rules RENAME COLUMN minutes TO every_minutes;
ALTER TABLE notification_rules ALTER COLUMN every_minutes SET NOT NULL;
ALTER TABLE notification_rules ADD CONSTRAINT notification_rules_every_minutes_check
 CHECK (every_minutes = ANY (ARRAY[0, 15, 30, 60, 180, 1440]));
ALTER TABLE notification_deliveries DROP COLUMN schedule, DROP COLUMN day, DROP COLUMN at;
ALTER TABLE notification_deliveries RENAME COLUMN minutes TO every_minutes;
ALTER TABLE notification_deliveries ALTER COLUMN every_minutes SET NOT NULL;

CREATE OR REPLACE FUNCTION next_bundle(person uuid, minutes integer) RETURNS timestamp with time zone
    LANGUAGE sql STABLE
    AS $$
 SELECT date_bin(make_interval(mins=>minutes),now(),o)+make_interval(mins=>minutes) FROM (
  SELECT ((today(person)::timestamp+CASE WHEN minutes>=1440 THEN interval '8 hours' ELSE interval '0' END)
   AT TIME ZONE time_zone(person)) AS o
 ) x
$$;

CREATE OR REPLACE FUNCTION rule_minutes(person uuid, place text, change item_activities) RETURNS integer
    LANGUAGE sql STABLE
    AS $$
 SELECT r.every_minutes FROM notification_providers c
 CROSS JOIN LATERAL notification_place(person,c.provider) pl
 JOIN notification_rules r ON r.place_id=pl.id
 JOIN work_items i ON i.id=change.item_id
 CROSS JOIN LATERAL (SELECT notification_event(change,person) AS event) e
 WHERE c.provider=place AND c.enabled AND NOT c.hidden AND r.enabled
  AND e.event=ANY(r.events)
  AND (r.priorities='{}' OR i.priority=ANY(r.priorities))
  AND (r.scope='all' OR i.project_id=ANY(r.projects))
  AND (r.relations='{}' OR r.relations && notification_relations(change,person))
  AND (c.least_minutes=0 OR r.every_minutes>0)
 ORDER BY r.every_minutes>0, CASE WHEN r.every_minutes>0 THEN next_bundle(person,greatest(r.every_minutes,c.least_minutes,15)) END,
  r.every_minutes
 LIMIT 1
$$;

CREATE OR REPLACE FUNCTION fan_out_inbox() RETURNS trigger
    LANGUAGE plpgsql
    AS $$
BEGIN
 IF NEW.reaction IS NOT NULL THEN
  RETURN NEW;
 END IF;
 INSERT INTO notification_deliveries(person_id,provider,activity_id,due_at,every_minutes)
 SELECT NEW.recipient,x.provider,NEW.activity_id,now(),x.minutes
 FROM (
  SELECT c.provider,rule_minutes(NEW.recipient,c.provider,a) AS minutes
  FROM item_activities a JOIN work_items w ON w.id=a.item_id JOIN projects p ON p.id=w.project_id
  JOIN members m ON m.person_id=NEW.recipient
  CROSS JOIN notification_providers c
  WHERE a.id=NEW.activity_id AND NEW.read_at IS NULL AND NOT c.keeps
   AND (NOT c.needs_account OR EXISTS(SELECT 1 FROM notification_accounts n
    WHERE n.person_id=NEW.recipient AND n.provider=c.provider))
 ) x WHERE x.minutes IS NOT NULL;
 RETURN NEW;
END $$;

CREATE OR REPLACE FUNCTION inbox_shown() RETURNS trigger
    LANGUAGE plpgsql
    AS $$
DECLARE change item_activities; minutes integer;
BEGIN
 IF NEW.reaction IS NOT NULL THEN
  NEW.shown_at := now();
  RETURN NEW;
 END IF;
 SELECT * INTO change FROM item_activities WHERE id=NEW.activity_id;
 SELECT rule_minutes(NEW.recipient,c.provider,change) INTO minutes FROM notification_providers c WHERE c.keeps LIMIT 1;
 NEW.shown_at := CASE WHEN minutes IS NULL THEN NULL WHEN minutes=0 THEN now() ELSE next_bundle(NEW.recipient,minutes) END;
 IF NEW.read_at IS NULL AND EXISTS(SELECT 1 FROM seen_changes s WHERE s.person_id=NEW.recipient AND s.activity_id=NEW.activity_id) THEN
  NEW.read_at := now();
 END IF;
 RETURN NEW;
END $$;

CREATE OR REPLACE FUNCTION schedule_delivery() RETURNS trigger
    LANGUAGE plpgsql
    AS $$
DECLARE
 c notification_providers;
 item uuid;
 first_at timestamptz;
 quiet timestamptz;
BEGIN
 SELECT * INTO c FROM notification_providers WHERE provider=NEW.provider;
 IF c.provider IS NULL OR c.keeps THEN RETURN NEW; END IF;
 SELECT a.item_id,quiet_until(NEW.person_id,w.priority,now()) INTO item,quiet
 FROM item_activities a JOIN work_items w ON w.id=a.item_id WHERE a.id=NEW.activity_id;
 IF c.least_minutes>0 OR NEW.every_minutes>0 THEN
  NEW.batch_started:=now();
  NEW.due_at:=greatest(next_bundle(NEW.person_id,greatest(NEW.every_minutes,c.least_minutes,15)),quiet);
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
 WHERE d.person_id=NEW.person_id AND d.provider=NEW.provider AND d.every_minutes=0
 AND d.attempts=0 AND d.due_at>now() AND d.due_at<=now()+interval '60 seconds' AND (c.bundle<>'item' OR a.item_id=item);
 NEW.batch_started:=coalesce(first_at,now());
 NEW.due_at:=least(NEW.batch_started+interval '60 seconds',greatest(now()+interval '10 seconds',
 NEW.batch_started+make_interval(secs=>c.gather_seconds)));
 IF first_at IS NOT NULL THEN
  UPDATE notification_deliveries d SET due_at=NEW.due_at
  FROM item_activities a WHERE d.activity_id=a.id
  AND d.person_id=NEW.person_id AND d.provider=NEW.provider AND d.attempts=0 AND d.every_minutes=0
  AND d.batch_started=first_at AND d.due_at>now() AND d.due_at<=now()+interval '60 seconds' AND d.due_at<>NEW.due_at
  AND (c.bundle<>'item' OR a.item_id=item);
 END IF;
 RETURN NEW;
END $$;
