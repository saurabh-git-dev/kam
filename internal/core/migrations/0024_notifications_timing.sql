-- description: When a channel sends reads its rows, and rules their scope and switch
-- migrate: up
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

-- migrate: down
CREATE OR REPLACE FUNCTION rule_minutes(person uuid, place text, change item_activities) RETURNS integer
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
 FROM item_activities a JOIN work_items w ON w.id=a.item_id WHERE a.id=NEW.activity_id;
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
 FROM notification_deliveries d JOIN item_activities a ON a.id=d.activity_id
 WHERE d.person_id=NEW.person_id AND d.provider=NEW.provider AND d.every_minutes=0
 AND d.attempts=0 AND d.due_at>now() AND d.due_at<=now()+interval '60 seconds' AND (NEW.provider<>'slack' OR a.item_id=item);
 NEW.batch_started:=coalesce(first_at,now());
 NEW.due_at:=least(NEW.batch_started+interval '60 seconds',greatest(now()+interval '10 seconds',
 NEW.batch_started+CASE WHEN NEW.provider='slack' THEN interval '30 seconds' ELSE interval '10 seconds' END));
 IF first_at IS NOT NULL THEN
  UPDATE notification_deliveries d SET due_at=NEW.due_at
  FROM item_activities a WHERE d.activity_id=a.id
  AND d.person_id=NEW.person_id AND d.provider=NEW.provider AND d.attempts=0 AND d.every_minutes=0
  AND d.batch_started=first_at AND d.due_at>now() AND d.due_at<=now()+interval '60 seconds' AND d.due_at<>NEW.due_at
  AND (NEW.provider<>'slack' OR a.item_id=item);
 END IF;
 RETURN NEW;
END $$;
