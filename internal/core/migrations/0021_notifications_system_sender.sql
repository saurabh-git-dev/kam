-- description: Reminders are sent in kam's name, not Pilot's
-- migrate: up
INSERT INTO people (id, email, name, active, machine, kind, password_allowed, time_zone)
VALUES ('00000000-0000-4000-8000-000000000003', 'kam@system.invalid', 'kam', true, true, 'system', true, '');

CREATE OR REPLACE FUNCTION send_reminders() RETURNS integer
    LANGUAGE plpgsql
    AS $$
DECLARE r record; change item_activities; changes bigint[] := '{}'; one bigint; sent integer := 0;
BEGIN
 FOR r IN
  WITH due AS (
   SELECT w.id,w.due_date,a.person_id,today(a.person_id) AS today
   FROM work_items w JOIN project_states s ON s.id=w.state_id JOIN projects p ON p.id=w.project_id
   JOIN item_assignees a ON a.item_id=w.id JOIN people u ON u.id=a.person_id
   -- Wide enough for every time zone; each person's own day decides below.
   WHERE w.due_date BETWEEN current_date-4 AND current_date+2 AND w.archived_at IS NULL AND p.archived_at IS NULL
    AND s.state_group NOT IN ('completed','cancelled') AND (w.snoozed_until IS NULL OR w.snoozed_until<=now())
    AND u.active AND u.kind='person' AND NOT u.machine AND project_can(w.project_id,a.person_id,'project.read')
  ), fresh AS (
   INSERT INTO item_reminders(item_id,person_id,kind,due_on)
   SELECT id,person_id,CASE WHEN due_date<today THEN 'overdue' ELSE 'due soon' END,due_date FROM due
   WHERE due_date BETWEEN today-3 AND today+1
   ON CONFLICT DO NOTHING RETURNING *
  ) SELECT * FROM fresh ORDER BY item_id,kind,person_id
 LOOP
  SELECT * INTO change FROM item_activities WHERE item_id=r.item_id AND field='reminder' AND new_value=r.kind AND old_value=r.due_on::text
   ORDER BY id DESC LIMIT 1;
  IF change.id IS NULL THEN
   INSERT INTO item_activities(item_id,actor,field,old_value,new_value)
    VALUES(r.item_id,'00000000-0000-4000-8000-000000000003','reminder',r.due_on::text,r.kind) RETURNING * INTO change;
  END IF;
  PERFORM collect(change,r.person_id,NULL,NULL);
  changes := changes||change.id;
  change := NULL;
  sent := sent+1;
 END LOOP;
 FOREACH one IN ARRAY ARRAY(SELECT DISTINCT x FROM unnest(changes) x) LOOP
  PERFORM fill_inbox(one);
 END LOOP;
 RETURN sent;
END $$;

UPDATE item_activities SET actor='00000000-0000-4000-8000-000000000003'
WHERE field='reminder' AND actor='00000000-0000-4000-8000-000000000001';

-- migrate: down
UPDATE item_activities SET actor='00000000-0000-4000-8000-000000000001'
WHERE field='reminder' AND actor='00000000-0000-4000-8000-000000000003';

CREATE OR REPLACE FUNCTION send_reminders() RETURNS integer
    LANGUAGE plpgsql
    AS $$
DECLARE r record; change item_activities; changes bigint[] := '{}'; one bigint; sent integer := 0;
BEGIN
 FOR r IN
  WITH due AS (
   SELECT w.id,w.due_date,a.person_id,today(a.person_id) AS today
   FROM work_items w JOIN project_states s ON s.id=w.state_id JOIN projects p ON p.id=w.project_id
   JOIN item_assignees a ON a.item_id=w.id JOIN people u ON u.id=a.person_id
   -- Wide enough for every time zone; each person's own day decides below.
   WHERE w.due_date BETWEEN current_date-4 AND current_date+2 AND w.archived_at IS NULL AND p.archived_at IS NULL
    AND s.state_group NOT IN ('completed','cancelled') AND (w.snoozed_until IS NULL OR w.snoozed_until<=now())
    AND u.active AND u.kind='person' AND NOT u.machine AND project_can(w.project_id,a.person_id,'project.read')
  ), fresh AS (
   INSERT INTO item_reminders(item_id,person_id,kind,due_on)
   SELECT id,person_id,CASE WHEN due_date<today THEN 'overdue' ELSE 'due soon' END,due_date FROM due
   WHERE due_date BETWEEN today-3 AND today+1
   ON CONFLICT DO NOTHING RETURNING *
  ) SELECT * FROM fresh ORDER BY item_id,kind,person_id
 LOOP
  SELECT * INTO change FROM item_activities WHERE item_id=r.item_id AND field='reminder' AND new_value=r.kind AND old_value=r.due_on::text
   ORDER BY id DESC LIMIT 1;
  IF change.id IS NULL THEN
   INSERT INTO item_activities(item_id,actor,field,old_value,new_value)
    VALUES(r.item_id,pilot(),'reminder',r.due_on::text,r.kind) RETURNING * INTO change;
  END IF;
  PERFORM collect(change,r.person_id,NULL,NULL);
  changes := changes||change.id;
  change := NULL;
  sent := sent+1;
 END LOOP;
 FOREACH one IN ARRAY ARRAY(SELECT DISTINCT x FROM unnest(changes) x) LOOP
  PERFORM fill_inbox(one);
 END LOOP;
 RETURN sent;
END $$;

DELETE FROM people WHERE id='00000000-0000-4000-8000-000000000003';
