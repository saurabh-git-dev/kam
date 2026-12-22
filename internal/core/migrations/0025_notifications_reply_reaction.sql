-- description: Replies and reactions to one's comments are events of the rules, and the switch of reactions goes
-- migrate: up
CREATE OR REPLACE FUNCTION notification_event(change item_activities, person uuid) RETURNS text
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

-- Whether the person wants a note of what, such as a reaction to their comment on the item, in the channel that keeps
-- every notice: a rule of theirs, or of the defaults, lists it and its filters match the item.
CREATE OR REPLACE FUNCTION inbox_wants(item uuid, person uuid, what text) RETURNS boolean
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

-- Who turned reactions off keeps them off: their own inbox place, a copy of the defaults without them, unless they
-- have one. Who turned them on and has their own place hears of them there.
INSERT INTO notification_places(person_id,provider)
SELECT p.person_id,p.provider FROM notification_preferences p
WHERE p.provider='inbox' AND p.kind='reaction' AND NOT p.enabled
 AND NOT EXISTS(SELECT 1 FROM notification_places own WHERE own.person_id=p.person_id AND own.provider='inbox');
INSERT INTO notification_rules(place_id,position,every_minutes,events,priorities,relations,projects,scope,enabled)
SELECT own.id,r.position,r.every_minutes,r.events,r.priorities,r.relations,r.projects,r.scope,r.enabled
FROM notification_places own JOIN notification_places d ON d.person_id IS NULL AND d.provider='inbox'
JOIN notification_rules r ON r.place_id=d.id
WHERE own.provider='inbox' AND NOT EXISTS(SELECT 1 FROM notification_rules x WHERE x.place_id=own.id)
 AND EXISTS(SELECT 1 FROM notification_preferences p WHERE p.person_id=own.person_id AND p.provider='inbox' AND p.kind='reaction' AND NOT p.enabled);
UPDATE notification_rules r SET events=r.events||'{reaction}'
FROM notification_places own JOIN notification_preferences p ON p.person_id=own.person_id AND p.provider='inbox' AND p.kind='reaction' AND p.enabled
WHERE own.provider='inbox' AND r.place_id=own.id
 AND r.position=(SELECT min(x.position) FROM notification_rules x WHERE x.place_id=own.id) AND NOT 'reaction'=ANY(r.events);
DELETE FROM notification_preferences WHERE provider='inbox' AND kind='reaction';

-- The inbox's default tells of replies and reactions, and of other activity such as a merge that other work blocks.
UPDATE notification_rules r SET events=r.events||'{reply,reaction,other}'
FROM notification_places d WHERE d.id=r.place_id AND d.person_id IS NULL AND d.provider='inbox' AND r.position=0;

-- migrate: down
-- The switch of reactions comes back from the inbox rules of whoever has their own.
INSERT INTO notification_preferences(person_id,provider,kind,enabled)
SELECT own.person_id,'inbox','reaction',EXISTS(SELECT 1 FROM notification_rules r WHERE r.place_id=own.id AND 'reaction'=ANY(r.events))
FROM notification_places own WHERE own.person_id IS NOT NULL AND own.provider='inbox';
UPDATE notification_rules SET events=array_remove(array_remove(events,'reply'),'reaction') WHERE events&&'{reply,reaction}';
UPDATE notification_rules r SET events=array_remove(r.events,'other')
FROM notification_places d WHERE d.id=r.place_id AND d.person_id IS NULL AND d.provider='inbox' AND r.position=0;
DELETE FROM notification_rules WHERE events='{}';

CREATE OR REPLACE FUNCTION notification_event(change item_activities, person uuid) RETURNS text
    LANGUAGE sql STABLE
    AS $$
 SELECT CASE WHEN k<>'mention' THEN k
  WHEN EXISTS(SELECT 1 FROM item_followers(change.item_id) f WHERE f.person_id=person AND f.watching) THEN 'mention watched'
  ELSE 'mention unwatched' END
 FROM (SELECT notification_kind(change.field,change.new_value,change.mentions,person) AS k) x
$$;

CREATE OR REPLACE FUNCTION inbox_wants(item uuid, person uuid, what text) RETURNS boolean
    LANGUAGE sql STABLE
    AS $$
 SELECT coalesce((SELECT pref.enabled FROM work_items w JOIN notification_preferences pref
   ON pref.person_id=person AND pref.provider='inbox' AND pref.kind=what WHERE w.id=item),
  (SELECT t.inbox_default FROM notification_types t WHERE t.kind=what))
$$;
