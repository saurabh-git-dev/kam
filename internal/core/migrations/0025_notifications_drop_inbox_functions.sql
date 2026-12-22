-- description: Reminders and held merges are told of through the notification job, so the functions that filled the inbox go
-- migrate: up
DROP FUNCTION send_reminders(),
 note_merge_held(uuid, uuid, uuid),
 fill_inbox(bigint),
 collect(item_activities, uuid, bigint, timestamp with time zone),
 notification_wanted(item_activities, uuid),
 continues(item_activities, item_activities);

-- migrate: down
CREATE FUNCTION continues(a item_activities, b item_activities) RETURNS boolean
    LANGUAGE sql IMMUTABLE
    AS $$
 SELECT a.item_id=b.item_id AND a.field=b.field AND a.id<b.id AND CASE
  WHEN a.field IN ('priority','state','title','description','cycle','module','start date','due date','archive','snooze','blocked') OR a.field LIKE 'field:%' THEN true
  WHEN a.field IN ('assignee','also assigned','label') THEN
   coalesce(nullif(a.new_value,''),a.old_value)=coalesce(nullif(b.new_value,''),b.old_value) OR a.new_value<>'' AND a.new_value=b.old_value
  ELSE false END
$$;

CREATE FUNCTION notification_wanted(change item_activities, person uuid) RETURNS boolean
    LANGUAGE sql STABLE
    AS $$
 SELECT EXISTS(SELECT 1 FROM notification_providers c
  WHERE rule_minutes(person,c.provider,change) IS NOT NULL
   AND (NOT c.needs_account OR EXISTS(SELECT 1 FROM notification_accounts n WHERE n.person_id=person AND n.provider=c.provider)))
$$;

CREATE FUNCTION collect(change item_activities, person uuid, first_id bigint, since timestamp with time zone) RETURNS void
    LANGUAGE plpgsql
    AS $$
DECLARE what text := notification_kind(change.field,change.new_value,change.mentions,person); start timestamptz; ready timestamptz;
BEGIN
 IF NOT notification_wanted(change,person) THEN RETURN; END IF;
 IF what IN ('comment','mention','assignment') THEN
  start := now(); ready := now();
 ELSE
  SELECT least(now(),since,min(w.started_at)) INTO start FROM inbox_queue w JOIN item_activities a ON a.id=w.activity_id
   WHERE w.recipient=person AND a.item_id=change.item_id;
  ready := least(start+interval '2 minutes',now()+interval '20 seconds');
  UPDATE inbox_queue w SET ready_at=ready FROM item_activities a WHERE a.id=w.activity_id AND w.recipient=person AND a.item_id=change.item_id;
 END IF;
 INSERT INTO inbox_queue(recipient,activity_id,first_activity_id,started_at,ready_at) VALUES(person,change.id,first_id,start,ready)
  ON CONFLICT DO NOTHING;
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

CREATE FUNCTION note_merge_held(item uuid, who uuid, bot uuid) RETURNS void
    LANGUAGE plpgsql
    AS $$
DECLARE change item_activities;
BEGIN
 INSERT INTO item_activities(item_id,actor,field,new_value,on_behalf_of) VALUES(item,bot,'merge','blocked',who) RETURNING * INTO change;
 PERFORM collect(change,who,NULL,NULL);
END $$;

CREATE FUNCTION send_reminders() RETURNS integer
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
