-- description: Who hears of a change through which channel reads the channels' rows
-- migrate: up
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

CREATE OR REPLACE FUNCTION notification_wanted(change item_activities, person uuid) RETURNS boolean
    LANGUAGE sql STABLE
    AS $$
 SELECT EXISTS(SELECT 1 FROM notification_providers c
  WHERE rule_minutes(person,c.provider,change) IS NOT NULL
   AND (NOT c.needs_account OR EXISTS(SELECT 1 FROM notification_accounts n WHERE n.person_id=person AND n.provider=c.provider)))
$$;

-- migrate: down
CREATE OR REPLACE FUNCTION fan_out_inbox() RETURNS trigger
    LANGUAGE plpgsql
    AS $$
BEGIN
 IF NEW.reaction IS NOT NULL THEN
  RETURN NEW;
 END IF;
 INSERT INTO notification_deliveries(person_id,provider,activity_id,due_at,every_minutes)
 SELECT NEW.recipient,x.provider,NEW.activity_id,
  CASE WHEN x.provider='web' THEN now() ELSE now()+interval '20 seconds' END,x.minutes
 FROM (
  SELECT c.provider,rule_minutes(NEW.recipient,c.provider,a) AS minutes
  FROM item_activities a JOIN work_items w ON w.id=a.item_id JOIN projects p ON p.id=w.project_id
  JOIN members m ON m.person_id=NEW.recipient
  CROSS JOIN notification_providers c
  WHERE a.id=NEW.activity_id AND NEW.read_at IS NULL AND c.provider IN ('slack','web','email')
   AND (c.provider IN ('web','email') OR EXISTS(SELECT 1 FROM notification_accounts n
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
 minutes := rule_minutes(NEW.recipient,'inbox',change);
 NEW.shown_at := CASE WHEN minutes IS NULL THEN NULL WHEN minutes=0 THEN now() ELSE next_bundle(NEW.recipient,minutes) END;
 IF NEW.read_at IS NULL AND EXISTS(SELECT 1 FROM seen_changes s WHERE s.person_id=NEW.recipient AND s.activity_id=NEW.activity_id) THEN
  NEW.read_at := now();
 END IF;
 RETURN NEW;
END $$;

CREATE OR REPLACE FUNCTION notification_wanted(change item_activities, person uuid) RETURNS boolean
    LANGUAGE sql STABLE
    AS $$
 SELECT EXISTS(SELECT 1 FROM work_items i CROSS JOIN notification_providers c
  WHERE i.id=change.item_id AND rule_minutes(person,c.provider,change) IS NOT NULL
   AND (c.provider IN ('web','email','inbox') OR EXISTS(SELECT 1 FROM notification_accounts n WHERE n.person_id=person AND n.provider=c.provider)))
$$;
