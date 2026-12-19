-- description: An inbox note to a comment's author when someone reacts to it, which they can turn off
-- migrate: up
-- The note is an entry about the comment itself, with who reacted and with what. It shows at once and only in the
-- inbox: no rule of a place applies to it, and nothing is delivered elsewhere.
ALTER TABLE inbox_entries ADD COLUMN reaction text;
ALTER TABLE inbox_entries ADD COLUMN reacted_by uuid REFERENCES people(id) ON DELETE CASCADE;
ALTER TABLE inbox_entries ADD COLUMN reacted_at timestamp with time zone;

INSERT INTO notification_types (kind, slack_default, inbox_default) VALUES ('reaction', false, true);

CREATE OR REPLACE FUNCTION inbox_shown() RETURNS trigger
    LANGUAGE plpgsql
    AS $$
DECLARE change item_activity; minutes integer;
BEGIN
 IF NEW.reaction IS NOT NULL THEN
  NEW.shown_at := now();
  RETURN NEW;
 END IF;
 SELECT * INTO change FROM item_activity WHERE id=NEW.activity_id;
 minutes := rule_minutes(NEW.recipient,'inbox',change);
 NEW.shown_at := CASE WHEN minutes IS NULL THEN NULL WHEN minutes=0 THEN now() ELSE next_bundle(NEW.recipient,minutes) END;
 -- A change already shown on a screen in front of them was seen, so no place tells them again.
 IF NEW.read_at IS NULL AND EXISTS(SELECT 1 FROM seen_changes s WHERE s.person_id=NEW.recipient AND s.activity_id=NEW.activity_id) THEN
  NEW.read_at := now();
 END IF;
 RETURN NEW;
END $$;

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
  FROM item_activity a JOIN work_items w ON w.id=a.item_id JOIN projects p ON p.id=w.project_id
  JOIN members m ON m.person_id=NEW.recipient
  CROSS JOIN notification_providers c
  WHERE a.id=NEW.activity_id AND NEW.read_at IS NULL AND c.provider IN ('slack','web','email')
   AND (c.provider IN ('web','email') OR EXISTS(SELECT 1 FROM notification_accounts n
    WHERE n.person_id=NEW.recipient AND n.provider=c.provider))
 ) x WHERE x.minutes IS NOT NULL;
 RETURN NEW;
END $$;
-- migrate: down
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

DELETE FROM inbox_entries WHERE reaction IS NOT NULL;
ALTER TABLE inbox_entries DROP COLUMN reacted_at;
ALTER TABLE inbox_entries DROP COLUMN reacted_by;
ALTER TABLE inbox_entries DROP COLUMN reaction;
DELETE FROM notification_preferences WHERE kind='reaction';
DELETE FROM notification_types WHERE kind='reaction';
