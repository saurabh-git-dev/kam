-- description: The rules that chose a channel's timing are read in Go, so their database functions go
-- migrate: up
DROP FUNCTION inbox_wants(uuid, uuid, text),
 rule_minutes(uuid, text, item_activities),
 notification_event(item_activities, uuid),
 notification_relations(item_activities, uuid),
 notification_place(uuid, text),
 notification_kind(text, text, uuid[], uuid),
 quiet_until(uuid, text, timestamp with time zone),
 next_bundle(uuid, integer);

-- migrate: down
CREATE FUNCTION next_bundle(person uuid, minutes integer) RETURNS timestamp with time zone
    LANGUAGE sql STABLE
    AS $$
 SELECT date_bin(make_interval(mins=>minutes),now(),today(person)::timestamp AT TIME ZONE time_zone(person))
  +make_interval(mins=>minutes)
$$;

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
