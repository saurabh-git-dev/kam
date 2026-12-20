-- description: The schema of core, as the migrations up to 0054 left it, with item_activity named
-- item_activities. Each table says which area of docs/schema it belongs to.
-- migrate: up
-- area accounts: People, their roles and how they sign in.
-- area apps: Apps that act for people over OAuth, and their grants.
-- area projects: Projects, their states, labels, fields, cycles and modules, and who saw which changes.
-- area items: Work items, their activity, people, values and links.
-- area wiki: Wiki pages, their versions, drafts and files.
-- area notifications: What tells people about changes: the inbox, deliveries, rules and quiet hours.
-- area pilot: Pilot: AI providers, chats, suggestions, replies, usage and outside connections.
-- area codehosts: Code hosts: accounts, repositories, deliveries and what items link to.
-- area webhooks: Outgoing webhooks and their deliveries.
-- area imports: Imports of items from other tools.
-- area backups: Backups, where they go, and notices to admins.
-- area health: What Settings shows about background work and integrations that failed.

CREATE FUNCTION ai_chat_files_discard() RETURNS trigger
    LANGUAGE plpgsql
    AS $$
BEGIN
    INSERT INTO discarded_files(id) VALUES (OLD.id) ON CONFLICT DO NOTHING;
    RETURN OLD;
END
$$;

CREATE FUNCTION ai_on(project uuid) RETURNS boolean
    LANGUAGE sql STABLE
    AS $$
 SELECT EXISTS(SELECT 1 FROM projects p JOIN ai_settings a ON a.enabled AND EXISTS(SELECT 1 FROM ai_providers v WHERE v.enabled)
  LEFT JOIN ai_project_settings s ON s.project_id=p.id WHERE p.id=project AND coalesce(s.mode,'propose')<>'off')
$$;

CREATE FUNCTION announce_project(project uuid) RETURNS void
    LANGUAGE sql
    AS $$
 SELECT pg_notify('project_changes',p.key) FROM projects p WHERE p.id=project
$$;

CREATE FUNCTION assignee_names(item uuid) RETURNS text
    LANGUAGE sql STABLE
    AS $$
 SELECT coalesce(string_agg(coalesce(nullif(u.name,''),u.email),', ' ORDER BY u.name,u.id),'')
 FROM item_assignees a JOIN people u ON u.id=a.person_id WHERE a.item_id=item
$$;

CREATE FUNCTION blocker_changed() RETURNS trigger
    LANGUAGE plpgsql
    AS $$
BEGIN
 PERFORM note_blocked(r.target_id,NEW.actor) FROM (SELECT target_id FROM item_relations WHERE source_id=NEW.item_id AND kind='blocks' ORDER BY target_id) r;
 RETURN NULL;
END $$;

CREATE FUNCTION can(actor uuid, wanted text) RETURNS boolean
    LANGUAGE sql STABLE
    AS $$
 SELECT EXISTS(SELECT 1 FROM members m JOIN role_permissions r ON r.kind=m.role_kind AND r.role=m.role
  WHERE m.person_id=actor AND r.permission IN ('*',wanted))
$$;

CREATE FUNCTION change_text(field text, value text) RETURNS text
    LANGUAGE sql STABLE
    AS $$
 SELECT CASE WHEN coalesce(value,'')='' OR field IN ('comment','description') THEN ''
  WHEN field='state' THEN coalesce((SELECT s.name FROM project_states s WHERE s.id::text=value),'')
  WHEN field IN ('assignee','also assigned') THEN coalesce((SELECT p.name FROM people p WHERE p.id::text=value),'')
  WHEN field='cycle' THEN coalesce((SELECT c.name FROM cycles c WHERE c.id::text=value),'')
  WHEN field='module' THEN coalesce((SELECT m.name FROM modules m WHERE m.id::text=value),'')
  ELSE value END
$$;

CREATE FUNCTION check_relation_parent() RETURNS trigger
    LANGUAGE plpgsql
    AS $$
BEGIN
 -- Serialize changes to parents before reading the proposed parent's chain.
 PERFORM pg_advisory_xact_lock(hashtextextended('item_parents', 1));
 IF EXISTS (
   WITH RECURSIVE ancestors(id) AS (
     SELECT NEW.target_id
     UNION
     SELECT r.target_id FROM ancestors a JOIN item_relations r ON r.source_id=a.id
     WHERE r.kind='parent'
   )
   SELECT 1 FROM ancestors WHERE id=NEW.source_id
 ) THEN
   RAISE EXCEPTION 'Circular work item hierarchy' USING ERRCODE='23514', CONSTRAINT='item_parent_acyclic';
 END IF;
 RETURN NEW;
END;
$$;


SET default_tablespace = '';

SET default_table_access_method = heap;

-- area: items
CREATE TABLE item_activities (
    id bigint NOT NULL,
    item_id uuid NOT NULL,
    actor uuid NOT NULL,
    field text NOT NULL,
    old_value text,
    new_value text NOT NULL,
    at timestamp with time zone DEFAULT now() NOT NULL,
    via text DEFAULT COALESCE(current_setting('app.via'::text, true), ''::text) NOT NULL,
    mentions uuid[] DEFAULT '{}'::uuid[] NOT NULL,
    on_behalf_of uuid,
    comment_id bigint,
    code_object_id bigint,
    CONSTRAINT item_activities_comment_row CHECK (((field <> 'comment'::text) OR (comment_id IS NOT NULL))),
    CONSTRAINT item_activities_via_check CHECK (((via = ANY (ARRAY[''::text, 'slack'::text, 'pilot'::text, 'merge'::text, 'import'::text, 'mention'::text, 'restore'::text])) OR (via ~~ 'app:_%'::text)))
);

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

CREATE FUNCTION connection_can(connection uuid, actor uuid) RETURNS boolean
    LANGUAGE sql STABLE
    AS $$
 SELECT EXISTS(SELECT 1 FROM pilot_connections c JOIN members m ON m.person_id=actor
  WHERE c.id=connection AND (can(actor,'*')
   OR EXISTS(SELECT 1 FROM pilot_connection_access a WHERE a.connection_id=c.id AND (a.role=m.role OR a.person_id=actor))))
$$;

CREATE FUNCTION connection_tool_can(connection uuid, tool text, actor uuid) RETURNS boolean
    LANGUAGE sql STABLE
    AS $$
 SELECT EXISTS(SELECT 1 FROM pilot_connections c JOIN members m ON m.person_id=actor
  WHERE c.id=connection AND c.enabled AND connection_can(c.id,actor)
   AND EXISTS(SELECT 1 FROM jsonb_array_elements(c.tools) t WHERE t->>'name'=connection_tool_can.tool AND (t->>'on')::boolean)
   AND (can(actor,'*')
    OR NOT EXISTS(SELECT 1 FROM pilot_connection_tool_access a WHERE a.connection_id=c.id AND a.tool=connection_tool_can.tool)
    OR EXISTS(SELECT 1 FROM pilot_connection_tool_access a WHERE a.connection_id=c.id AND a.tool=connection_tool_can.tool AND a.role=m.role)))
$$;

CREATE FUNCTION continues(a item_activities, b item_activities) RETURNS boolean
    LANGUAGE sql IMMUTABLE
    AS $$
 SELECT a.item_id=b.item_id AND a.field=b.field AND a.id<b.id AND CASE
  WHEN a.field IN ('priority','state','title','description','cycle','module','start date','due date','archive','snooze','blocked') OR a.field LIKE 'field:%' THEN true
  WHEN a.field IN ('assignee','also assigned','label') THEN
   coalesce(nullif(a.new_value,''),a.old_value)=coalesce(nullif(b.new_value,''),b.old_value) OR a.new_value<>'' AND a.new_value=b.old_value
  ELSE false END
$$;

CREATE FUNCTION count_suggestion() RETURNS trigger
    LANGUAGE plpgsql
    AS $$
BEGIN
 INSERT INTO pilot_counts(topic,name) VALUES ('suggestion',CASE WHEN TG_OP='INSERT' THEN 'made' ELSE NEW.status END)
 ON CONFLICT(day,topic,name) DO UPDATE SET count=pilot_counts.count+1;
 RETURN NULL;
END $$;

CREATE FUNCTION default_state_aliases(state_group text) RETURNS text[]
    LANGUAGE sql IMMUTABLE
    AS $$
 SELECT CASE WHEN state_group='started' THEN ARRAY['in progress','open','inprogress','in-progress','progress']::text[]
 ELSE ARRAY[]::text[] END
$$;

CREATE FUNCTION fan_out_inbox() RETURNS trigger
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

CREATE FUNCTION field_words(field uuid, kind text, value text[]) RETURNS text
    LANGUAGE sql STABLE
    AS $$
 SELECT CASE WHEN value IS NULL THEN ''
  WHEN kind IN ('choice','choices') THEN coalesce((SELECT string_agg(o.name,', ' ORDER BY o.position,o.name) FROM project_field_options o WHERE o.field_id=field AND o.id::text=ANY(value)),'')
  WHEN kind='person' THEN coalesce((SELECT p.name FROM people p WHERE p.id::text=value[1]),'')
  WHEN kind='checkbox' THEN 'Yes'
  ELSE value[1] END
$$;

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
  -- An unread entry about the same thing grows instead of getting a second one next to it.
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

CREATE FUNCTION find_mentions() RETURNS trigger
    LANGUAGE plpgsql
    AS $$
BEGIN
 IF NEW.field='comment' THEN RETURN NEW; END IF;
 IF NEW.field<>'description' THEN
  NEW.mentions := '{}';
  RETURN NEW;
 END IF;
 NEW.mentions := text_mentions(NEW.item_id,NEW.actor,NEW.new_value,
  CASE WHEN TG_OP='UPDATE' THEN OLD.new_value ELSE coalesce(NEW.old_value,'') END,
  CASE WHEN TG_OP='UPDATE' THEN OLD.mentions ELSE '{}' END);
 RETURN NEW;
END
$$;

CREATE FUNCTION forget_code_host() RETURNS trigger
    LANGUAGE plpgsql
    AS $$
BEGIN
 DELETE FROM code_host_objects WHERE host=OLD.id::text;
 PERFORM retire_host_bot(OLD.id::text);
 RETURN NULL;
END;
$$;

CREATE FUNCTION host_bot(which text) RETURNS uuid
    LANGUAGE plpgsql
    AS $$
DECLARE named text; sort text; bot uuid;
BEGIN
 SELECT h.name,h.kind INTO named,sort FROM code_hosts h WHERE h.id::text=which;
 SELECT b.person_id INTO bot FROM code_host_bots b WHERE b.host=which AND b.retired_at IS NULL;
 IF named IS NULL THEN
  RETURN bot;
 END IF;
 IF bot IS NULL THEN
  -- A bot from before a way back keeps its history. Its address was made when kam still had a workspace,
  -- named default, so the same text finds it.
  UPDATE people SET active=true,name=named WHERE email='host-'||md5('default/'||which)||'@bot.invalid' AND kind='bot' RETURNING id INTO bot;
  IF bot IS NULL THEN
   INSERT INTO people(id,email,name,machine,kind) VALUES (gen_random_uuid(),'host-'||md5('default/'||which)||'@bot.invalid',named,true,'bot')
   RETURNING id INTO bot;
  END IF;
  INSERT INTO code_host_bots(host,kind,person_id) VALUES (which,sort,bot);
 ELSE
  UPDATE people SET name=named WHERE id=bot AND name<>named;
 END IF;
 RETURN bot;
END $$;

CREATE FUNCTION host_on(which text) RETURNS boolean
    LANGUAGE sql STABLE
    AS $$
 SELECT EXISTS(SELECT 1 FROM code_hosts h WHERE h.id::text=which
  AND (NOT h.app OR EXISTS(SELECT 1 FROM code_host_sites s WHERE s.kind=h.kind AND s.installation_id IS NOT NULL)))
$$;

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
 minutes := rule_minutes(NEW.recipient,'inbox',change);
 NEW.shown_at := CASE WHEN minutes IS NULL THEN NULL WHEN minutes=0 THEN now() ELSE next_bundle(NEW.recipient,minutes) END;
 -- A change already shown on a screen in front of them was seen, so no place tells them again.
 IF NEW.read_at IS NULL AND EXISTS(SELECT 1 FROM seen_changes s WHERE s.person_id=NEW.recipient AND s.activity_id=NEW.activity_id) THEN
  NEW.read_at := now();
 END IF;
 RETURN NEW;
END $$;

CREATE FUNCTION inbox_wants(item uuid, person uuid, what text) RETURNS boolean
    LANGUAGE sql STABLE
    AS $$
 SELECT coalesce((SELECT pref.enabled FROM work_items w JOIN notification_preferences pref
   ON pref.person_id=person AND pref.provider='inbox' AND pref.kind=what WHERE w.id=item),
  (SELECT t.inbox_default FROM notification_types t WHERE t.kind=what))
$$;

CREATE FUNCTION is_blocked(item uuid) RETURNS boolean
    LANGUAGE sql STABLE
    AS $$
 SELECT EXISTS(SELECT 1 FROM item_relations r JOIN work_items b ON b.id=r.source_id JOIN project_states s ON s.id=b.state_id
  WHERE r.target_id=item AND r.kind='blocks' AND b.archived_at IS NULL AND s.state_group NOT IN ('completed','cancelled'))
$$;

CREATE FUNCTION item_by_key(project_key text, item_number bigint) RETURNS uuid
    LANGUAGE sql STABLE
    AS $$
 SELECT coalesce(
  (SELECT w.id FROM work_items w JOIN projects p ON p.id=w.project_id WHERE p.key=project_key AND w.number=item_number),
  (SELECT f.item_id FROM item_former_keys f JOIN projects p ON p.id=f.project_id WHERE p.key=project_key AND f.number=item_number))
$$;

CREATE FUNCTION item_changed() RETURNS trigger
    LANGUAGE plpgsql
    AS $$
BEGIN
 PERFORM announce_project((SELECT w.project_id FROM work_items w WHERE w.id=CASE WHEN TG_OP='DELETE' THEN OLD.item_id ELSE NEW.item_id END));
 RETURN NULL;
END $$;

CREATE FUNCTION item_closed_at() RETURNS trigger
    LANGUAGE plpgsql
    AS $$
DECLARE
 closed boolean;
BEGIN
 SELECT s.state_group IN ('completed','cancelled') INTO closed FROM project_states s WHERE s.id=NEW.state_id;
 IF NOT coalesce(closed,false) THEN
  NEW.closed_at := NULL;
 ELSIF TG_OP='INSERT' THEN
  NEW.closed_at := coalesce(NEW.closed_at,NEW.completed_at,now());
 ELSIF NEW.state_id IS DISTINCT FROM OLD.state_id OR OLD.closed_at IS NULL THEN
  -- A completion time given with the change, as an import does, is when it closed.
  NEW.closed_at := CASE WHEN NEW.completed_at IS NOT NULL AND NEW.completed_at IS DISTINCT FROM OLD.completed_at
   THEN NEW.completed_at ELSE now() END;
 END IF;
 RETURN NEW;
END $$;

CREATE FUNCTION item_followers(item uuid) RETURNS TABLE(person_id uuid, watching boolean)
    LANGUAGE sql STABLE
    AS $$
 SELECT x.person_id,coalesce(k.watching,true) FROM (
  SELECT a.person_id FROM item_assignees a WHERE a.item_id=item
  UNION SELECT o.person_id FROM item_watchers o WHERE o.item_id=item
 ) x LEFT JOIN item_watchers k ON k.item_id=item AND k.person_id=x.person_id
$$;

CREATE FUNCTION items_changed() RETURNS trigger
    LANGUAGE plpgsql
    AS $$
BEGIN
 PERFORM announce_project(x.project_id) FROM (SELECT DISTINCT w.project_id FROM changed c JOIN work_items w ON w.id=c.item_id) x;
 RETURN NULL;
END $$;

CREATE FUNCTION keep_app_host() RETURNS trigger
    LANGUAGE plpgsql
    AS $$
BEGIN
 UPDATE code_hosts SET address=NEW.address WHERE app AND kind=NEW.kind;
 IF NOT FOUND THEN
  INSERT INTO code_hosts(id,kind,name,address,login,encrypted_token,encrypted_secret,app)
  VALUES (gen_random_uuid(),NEW.kind,NEW.name,NEW.address,'','\x','\x',true);
 END IF;
 RETURN NULL;
END $$;

CREATE FUNCTION keep_known_time_zone() RETURNS trigger
    LANGUAGE plpgsql
    AS $$
BEGIN
 IF NEW.time_zone<>'' AND NOT known_time_zone(NEW.time_zone) THEN
  NEW.time_zone := '';
 END IF;
 RETURN NEW;
END $$;

CREATE FUNCTION keep_wiki_files() RETURNS trigger
    LANGUAGE plpgsql
    AS $$
BEGIN
 UPDATE wiki_files SET page_id=NEW.id
 WHERE page_id IS NULL AND uploaded_by=NEW.updated_by AND id=ANY(text_files(NEW.body));
 RETURN NULL;
END $$;

CREATE FUNCTION keep_wiki_version() RETURNS trigger
    LANGUAGE plpgsql
    AS $$
BEGIN
 INSERT INTO wiki_versions(page_id,revision,title,body,edited_by,edited_at,private_to)
 VALUES(NEW.id,NEW.revision,NEW.title,NEW.body,NEW.updated_by,NEW.updated_at,NEW.private_to)
 ON CONFLICT(page_id,revision) DO UPDATE SET private_to=CASE WHEN excluded.private_to IS NULL THEN NULL ELSE wiki_versions.private_to END;
 RETURN NULL;
END $$;

CREATE FUNCTION keys_changed() RETURNS trigger
    LANGUAGE plpgsql
    AS $$
BEGIN
 PERFORM pg_notify('key_changes','');
 RETURN NULL;
END $$;

CREATE FUNCTION known_time_zone(zone text) RETURNS boolean
    LANGUAGE sql STABLE
    AS $$ SELECT EXISTS(SELECT 1 FROM pg_timezone_names WHERE name=zone) $$;

CREATE FUNCTION mark_alerted() RETURNS trigger
    LANGUAGE plpgsql
    AS $$
BEGIN
 UPDATE inbox_entries SET alerted=true WHERE recipient=NEW.person_id AND activity_id=NEW.activity_id AND NOT alerted;
 RETURN NULL;
END $$;

CREATE FUNCTION member_role_kind() RETURNS trigger
    LANGUAGE plpgsql
    AS $$
BEGIN
 NEW.role_kind := CASE WHEN (SELECT kind FROM people WHERE id=NEW.person_id)='machine' THEN 'machine' ELSE 'instance' END;
 RETURN NEW;
END $$;

CREATE FUNCTION mentioned(body text) RETURNS uuid[]
    LANGUAGE sql IMMUTABLE
    AS $$
 SELECT coalesce(array_agg(DISTINCT m[1]::uuid),'{}') FROM regexp_matches(body,
  '\[@[^]\n]+\]\(person:([0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12})\)','g') m
$$;

CREATE FUNCTION moved_state(state uuid, project uuid) RETURNS uuid
    LANGUAGE sql STABLE
    AS $$
 SELECT t.id FROM project_states t LEFT JOIN project_states s ON s.id=state
 WHERE t.project_id=project
 ORDER BY lower(t.name)=lower(s.name) DESC NULLS LAST,t.state_group=s.state_group DESC NULLS LAST,t.position,t.id LIMIT 1
$$;

CREATE FUNCTION must_link(provider uuid, person uuid) RETURNS boolean
    LANGUAGE sql STABLE
    AS $$SELECT EXISTS(SELECT 1 FROM sign_in_providers o JOIN members m ON m.person_id=person
 WHERE o.id=provider AND o.enabled AND m.role<>'root' AND m.role=ANY(o.required_roles))$$;

CREATE FUNCTION names_one_file(file_name text) RETURNS boolean
    LANGUAGE sql IMMUTABLE
    AS $_$ SELECT lower(file_name) !~ '^(image\.(png|jpe?g|gif|webp)|drawing\.excalidraw\.png)$' $_$;

CREATE FUNCTION next_bundle(person uuid, minutes integer) RETURNS timestamp with time zone
    LANGUAGE sql STABLE
    AS $$
 SELECT date_bin(make_interval(mins=>minutes),now(),o)+make_interval(mins=>minutes) FROM (
  SELECT ((today(person)::timestamp+CASE WHEN minutes>=1440 THEN interval '8 hours' ELSE interval '0' END)
   AT TIME ZONE time_zone(person)) AS o
 ) x
$$;

CREATE FUNCTION note_blocked(item uuid, who uuid) RETURNS void
    LANGUAGE plpgsql
    AS $$
DECLARE is_now boolean; is_open boolean;
BEGIN
 -- Two blockers that are completed at the same time must not both see the other one open.
 PERFORM 1 FROM work_items WHERE id=item FOR NO KEY UPDATE;
 is_now := is_blocked(item);
 UPDATE work_items w SET blocked=is_now FROM project_states s,projects p WHERE w.id=item AND s.id=w.state_id AND p.id=w.project_id AND w.blocked<>is_now
  RETURNING w.archived_at IS NULL AND p.archived_at IS NULL AND s.state_group NOT IN ('completed','cancelled') INTO is_open;
 IF is_open THEN
  INSERT INTO item_activities(item_id,actor,field,old_value,new_value)
   VALUES(item,who,'blocked',CASE WHEN is_now THEN 'unblocked' ELSE 'blocked' END,CASE WHEN is_now THEN 'blocked' ELSE 'unblocked' END);
 END IF;
END $$;

CREATE FUNCTION note_merge_held(item uuid, who uuid, bot uuid) RETURNS void
    LANGUAGE plpgsql
    AS $$
DECLARE change item_activities;
BEGIN
 INSERT INTO item_activities(item_id,actor,field,new_value,on_behalf_of) VALUES(item,bot,'merge','blocked',who) RETURNING * INTO change;
 -- The person whose rule it is hears of it too.
 PERFORM collect(change,who,NULL,NULL);
END $$;

CREATE FUNCTION notification_event(change item_activities, person uuid) RETURNS text
    LANGUAGE sql STABLE
    AS $$
 SELECT CASE WHEN k<>'mention' THEN k
  WHEN EXISTS(SELECT 1 FROM item_followers(change.item_id) f WHERE f.person_id=person AND f.watching) THEN 'mention watched'
  ELSE 'mention unwatched' END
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
 WHEN field IN ('comment','state','priority','start date','due date','label','title','description','cycle','module','archive','snooze') THEN field
 ELSE 'other' END
$$;

-- area: notifications
CREATE TABLE notification_places (
    id bigint NOT NULL,
    person_id uuid,
    provider text NOT NULL
);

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
 SELECT EXISTS(SELECT 1 FROM work_items i CROSS JOIN notification_providers c
  WHERE i.id=change.item_id AND rule_minutes(person,c.provider,change) IS NOT NULL
   AND (c.provider IN ('web','email','inbox') OR EXISTS(SELECT 1 FROM notification_accounts n WHERE n.person_id=person AND n.provider=c.provider)))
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
 -- A deleted module or cycle only leaves its items: that is in their history, and nobody is told of each item (ATL-224).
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
 -- Someone who does not watch still hears that they were assigned or mentioned.
 FOR person IN
  SELECT f.person_id FROM item_followers(NEW.item_id) f
   -- Only good news is told. That something blocks the item is in its history.
   WHERE (NEW.field<>'blocked' OR NEW.new_value='unblocked') AND f.person_id<>NEW.actor AND f.person_id<>ALL(undone) AND (f.watching OR (NEW.field IN ('assignee','also assigned') AND NEW.new_value=f.person_id::text))
  UNION SELECT x FROM unnest(told) x WHERE x<>NEW.actor
  UNION SELECT unnest(NEW.mentions)
  -- A reply is also for everyone who already wrote in that thread.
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

CREATE FUNCTION number_wiki_file() RETURNS trigger
    LANGUAGE plpgsql
    AS $$
DECLARE other uuid;
BEGIN
 NEW.version_of := coalesce(NEW.version_of, NEW.id);
 IF NEW.version_of = NEW.id AND NEW.page_id IS NOT NULL AND names_one_file(NEW.file_name) THEN
  SELECT f.version_of INTO other FROM wiki_files f
  WHERE f.page_id = NEW.page_id AND f.id <> NEW.id AND lower(f.file_name) = lower(NEW.file_name) ORDER BY f.created_at DESC, f.version DESC LIMIT 1;
  NEW.version_of := coalesce(other, NEW.id);
 END IF;
 IF NEW.version_of <> NEW.id AND (TG_OP = 'INSERT' OR other IS NOT NULL) THEN
  NEW.version := 1 + coalesce((SELECT max(f.version) FROM wiki_files f WHERE f.version_of = NEW.version_of AND f.id <> NEW.id), 0);
 END IF;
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

CREATE FUNCTION pilot() RETURNS uuid
    LANGUAGE sql IMMUTABLE
    AS $$ SELECT '00000000-0000-4000-8000-000000000001'::uuid $$;

CREATE FUNCTION plain_mentions(body text) RETURNS text
    LANGUAGE sql IMMUTABLE
    AS $$
 SELECT regexp_replace(regexp_replace(body,'\[([@#][^]\n]+)\]\((?:person|item):[0-9a-f-]{36}\)','\1','g'),
  '!\[([^]\n]*)\]\(file:[0-9a-f-]{36}\)','\1','g')
$$;

CREATE FUNCTION project_allows(project uuid, actor uuid, wanted text) RETURNS boolean
    LANGUAGE sql STABLE
    AS $$
 SELECT EXISTS(SELECT 1 FROM projects p JOIN members m ON m.person_id=actor
  WHERE p.id=project AND (
   EXISTS(SELECT 1 FROM role_permissions r WHERE r.kind='instance' AND r.role=m.role AND r.permission IN ('*',wanted))
   OR EXISTS(SELECT 1 FROM project_members pm JOIN role_permissions r ON r.kind='project' AND r.role=pm.role AND r.permission=wanted
    WHERE pm.project_id=p.id AND pm.person_id=actor)))
$$;

CREATE FUNCTION project_can(project uuid, actor uuid, wanted text) RETURNS boolean
    LANGUAGE sql STABLE
    AS $$
 SELECT EXISTS(SELECT 1 FROM projects p JOIN members m ON m.person_id=actor
  WHERE p.id=project AND (p.archived_at IS NULL OR wanted='project.read') AND (
   EXISTS(SELECT 1 FROM role_permissions r WHERE r.kind=m.role_kind AND r.role=m.role AND r.permission IN ('*',wanted))
   OR EXISTS(SELECT 1 FROM project_members pm JOIN role_permissions r ON r.kind='project' AND r.role=pm.role AND r.permission=wanted
    WHERE pm.project_id=p.id AND pm.person_id=actor)))
$$;

CREATE FUNCTION project_changed() RETURNS trigger
    LANGUAGE plpgsql
    AS $$
BEGIN
 PERFORM announce_project(CASE WHEN TG_OP='DELETE' THEN OLD.project_id ELSE NEW.project_id END);
 RETURN NULL;
END $$;

CREATE FUNCTION projects_changed() RETURNS trigger
    LANGUAGE plpgsql
    AS $$
BEGIN
 PERFORM announce_project(x.project_id) FROM (SELECT DISTINCT c.project_id FROM changed c) x;
 RETURN NULL;
END $$;

CREATE FUNCTION queue_webhooks() RETURNS trigger
    LANGUAGE plpgsql
    AS $$
DECLARE what text := CASE NEW.field WHEN 'created' THEN 'item.created' WHEN 'comment' THEN 'comment.created' ELSE 'item.changed' END;
BEGIN
 IF NOT EXISTS(SELECT 1 FROM webhooks WHERE enabled) THEN RETURN NULL; END IF;
 INSERT INTO webhook_deliveries(webhook_id,activity_id,event)
 SELECT h.id,NEW.id,what FROM webhooks h JOIN work_items w ON w.id=NEW.item_id
 WHERE h.enabled AND what=ANY(h.events) AND (webhook_reads(h,w.project_id) OR NEW.field='moved' AND EXISTS(
  SELECT 1 FROM item_former_keys f JOIN projects p ON p.id=f.project_id
  WHERE f.item_id=NEW.item_id AND p.key||'-'||f.number::text=NEW.old_value AND webhook_reads(h,f.project_id)));
 RETURN NULL;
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

CREATE FUNCTION rank_item() RETURNS trigger
    LANGUAGE plpgsql
    AS $$
BEGIN
 IF NEW.rank IS NULL THEN
  SELECT floor(coalesce(min(rank),2))-1 INTO NEW.rank FROM work_items WHERE project_id=NEW.project_id;
 END IF;
 RETURN NEW;
END $$;

CREATE FUNCTION reactions_changed() RETURNS trigger
    LANGUAGE plpgsql
    AS $$
BEGIN
 PERFORM announce_project(x.project_id) FROM (
  SELECT DISTINCT w.project_id FROM changed c JOIN item_comments a ON a.id=c.comment_id JOIN work_items w ON w.id=a.item_id
 ) x;
 RETURN NULL;
END $$;

CREATE FUNCTION relation_scope() RETURNS trigger
    LANGUAGE plpgsql
    AS $$
BEGIN
 SELECT project_id INTO NEW.target_project_id FROM work_items WHERE id=NEW.target_id;
 RETURN NEW;
END;
$$;

CREATE FUNCTION retire_app_host_bot() RETURNS trigger
    LANGUAGE plpgsql
    AS $$
BEGIN
 PERFORM retire_host_bot(h.id::text) FROM code_hosts h WHERE h.app AND h.kind=OLD.kind;
 RETURN NULL;
END;
$$;

CREATE FUNCTION retire_host_bot(which text) RETURNS void
    LANGUAGE sql
    AS $$
 WITH gone AS (UPDATE code_host_bots SET retired_at=now() WHERE host=which AND retired_at IS NULL RETURNING person_id)
 UPDATE people u SET active=false,email='host-retired-'||u.id||'@bot.invalid' FROM gone WHERE u.id=gone.person_id;
$$;

CREATE FUNCTION rule_minutes(person uuid, place text, change item_activities) RETURNS integer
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

CREATE FUNCTION saved_view_slug() RETURNS trigger
    LANGUAGE plpgsql
    AS $$
DECLARE
 base text;
 candidate text;
 n int := 1;
BEGIN
 IF TG_OP = 'UPDATE' AND NEW.name IS NOT DISTINCT FROM OLD.name AND NEW.slug IS NOT NULL THEN
  RETURN NEW;
 END IF;
 base := trim(both '-' FROM left(trim(both '-' FROM regexp_replace(lower(NEW.name), '[^a-z0-9]+', '-', 'g')), 60));
 base := coalesce(nullif(base, ''), 'view');
 candidate := base;
 WHILE EXISTS (SELECT 1 FROM saved_views WHERE project_id = NEW.project_id AND slug = candidate AND id <> NEW.id) LOOP
  n := n + 1;
  candidate := base || '-' || n;
 END LOOP;
 NEW.slug := candidate;
 RETURN NEW;
END $$;

CREATE FUNCTION schedule_delivery() RETURNS trigger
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

CREATE FUNCTION seed_labels(pid uuid) RETURNS integer
    LANGUAGE plpgsql
    AS $$
DECLARE d workflow_label_defaults; candidate text; i integer; added integer := 0;
BEGIN
 FOR d IN SELECT * FROM workflow_label_defaults ORDER BY position LOOP
   IF EXISTS(SELECT 1 FROM labels WHERE project_id=pid AND default_key=d.default_key) THEN CONTINUE; END IF;
   candidate := d.name; i := 0;
   WHILE EXISTS(SELECT 1 FROM labels WHERE project_id=pid AND lower(name)=lower(candidate)) LOOP
     i := i+1; candidate := d.name || ' (' || i || ')';
   END LOOP;
   INSERT INTO labels(project_id,name,color,icon,position,default_key)
   VALUES(pid,candidate,d.color,d.icon,d.position,d.default_key);
   added := added+1;
 END LOOP;
 RETURN added;
END $$;

CREATE FUNCTION seed_project_view(pid uuid) RETURNS void
    LANGUAGE sql
    AS $$
 WITH s AS (
  SELECT id,name,icon,color,state_group,position,
   CASE lower(name) WHEN 'in review' THEN 'in progress' WHEN 'review' THEN 'in progress' ELSE lower(name) END AS k
  FROM project_states WHERE project_id=pid
 ), c AS (
  SELECT k,min(position) AS pos,array_agg(id::text ORDER BY position) AS ids,bool_and(state_group='cancelled') AS hide,
   (array_agg(id::text ORDER BY (lower(name)=k) DESC,position))[1] AS id,
   (array_agg(name ORDER BY (lower(name)=k) DESC,position))[1] AS name,
   (array_agg(icon ORDER BY (lower(name)=k) DESC,position))[1] AS icon,
   (array_agg(color ORDER BY (lower(name)=k) DESC,position))[1] AS color
  FROM s GROUP BY k
 )
 INSERT INTO saved_views(project_id,owner_id,name,icon,layout,search,priority,only_mine,visibility,project_default,display)
 SELECT pid,NULL,'All work','layers','board','','',false,'project',true,
  jsonb_build_object('columns',coalesce((SELECT jsonb_agg(jsonb_build_object(
   'id',c.id,
   'name',CASE c.k WHEN 'done' THEN 'Completed' WHEN 'in progress' THEN 'Working On' ELSE c.name END,
   'icon',c.icon,'color',c.color,'states',to_jsonb(c.ids),'hidden',c.hide) ORDER BY c.pos) FROM c),'[]'::jsonb))
 WHERE NOT EXISTS(SELECT 1 FROM saved_views v WHERE v.project_id=pid AND v.project_default);
$$;

CREATE FUNCTION seed_project_views() RETURNS trigger
    LANGUAGE plpgsql
    AS $$
BEGIN
 PERFORM seed_project_view(p) FROM (SELECT DISTINCT project_id AS p FROM added) n;
 RETURN NULL;
END $$;

CREATE FUNCTION seed_state_aliases() RETURNS trigger
    LANGUAGE plpgsql
    AS $$
BEGIN
 IF NEW.aliases IS NULL THEN NEW.aliases=default_state_aliases(NEW.state_group); END IF;
 RETURN NEW;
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

CREATE FUNCTION standalone_file(file_id uuid, item uuid, comment bigint) RETURNS boolean
    LANGUAGE sql STABLE
    AS $$
 SELECT comment IS NULL
  AND NOT EXISTS(SELECT 1 FROM item_text_version_files f WHERE f.file_id=standalone_file.file_id AND f.placement='inline')
  AND NOT EXISTS(SELECT 1 FROM work_items w WHERE w.id=item AND file_id=ANY(text_files(w.description)))
  AND NOT EXISTS(SELECT 1 FROM item_comments c WHERE c.item_id=item AND file_id=ANY(text_files(c.body)))
$$;

CREATE FUNCTION text_files(body text) RETURNS uuid[]
    LANGUAGE sql IMMUTABLE
    AS $$
 SELECT coalesce(array_agg(DISTINCT m[1]::uuid),'{}') FROM regexp_matches(body,
  '\]\(file:([0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12})\)','g') m
$$;

CREATE FUNCTION text_mentions(item uuid, actor uuid, body text, before text, kept uuid[]) RETURNS uuid[]
    LANGUAGE sql STABLE
    AS $$
 SELECT CASE WHEN strpos(body,'](person:')=0 THEN '{}'::uuid[] ELSE ARRAY(
  SELECT u.id FROM work_items w JOIN projects p ON p.id=w.project_id
  CROSS JOIN members m JOIN people u ON u.id=m.person_id AND u.active
  WHERE w.id=item AND u.id=ANY(mentioned(body)) AND u.id<>actor
   AND (u.id<>ALL(mentioned(before)) OR u.id=ANY(kept))
   AND (NOT u.machine OR u.kind='bot' AND NOT EXISTS(SELECT 1 FROM people a WHERE a.id=actor AND a.machine))
   AND project_can(p.id,u.id,'project.read')) END
$$;

CREATE FUNCTION time_zone(person uuid) RETURNS text
    LANGUAGE sql STABLE
    AS $$
 SELECT coalesce((SELECT nullif(p.time_zone,'') FROM people p WHERE p.id=person),current_setting('TimeZone'))
$$;

CREATE FUNCTION time_zones() RETURNS SETOF text
    LANGUAGE sql STABLE
    AS $$
 SELECT name FROM pg_timezone_names WHERE name ~ '^(Africa|America|Antarctica|Asia|Atlantic|Australia|Europe|Indian|Pacific)/' ORDER BY name
$$;

CREATE FUNCTION today(person uuid) RETURNS date
    LANGUAGE sql STABLE
    AS $$
 SELECT (now() AT TIME ZONE coalesce((SELECT nullif(p.time_zone,'') FROM people p WHERE p.id=person),'UTC'))::date
$$;

CREATE FUNCTION touch_item() RETURNS trigger
    LANGUAGE plpgsql
    AS $$
BEGIN
 UPDATE work_items SET updated_at=now() WHERE id=NEW.item_id AND updated_at<now();
 RETURN NEW;
END $$;

-- area: webhooks
CREATE TABLE webhooks (
    id uuid DEFAULT gen_random_uuid() NOT NULL,
    owner uuid NOT NULL,
    name text NOT NULL,
    url text NOT NULL,
    sealed_secret bytea NOT NULL,
    events text[] NOT NULL,
    texts boolean DEFAULT false NOT NULL,
    enabled boolean DEFAULT true NOT NULL,
    all_projects boolean DEFAULT false NOT NULL,
    stopped text DEFAULT ''::text NOT NULL,
    failing_since timestamp with time zone,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    CONSTRAINT webhooks_events_check CHECK (((events <@ ARRAY['item.created'::text, 'item.changed'::text, 'comment.created'::text]) AND (cardinality(events) > 0))),
    CONSTRAINT webhooks_name_check CHECK (((char_length(name) >= 1) AND (char_length(name) <= 40))),
    CONSTRAINT webhooks_stopped_check CHECK ((stopped = ANY (ARRAY[''::text, 'gone'::text, 'failing'::text]))),
    CONSTRAINT webhooks_url_check CHECK ((char_length(url) <= 500))
);

CREATE FUNCTION webhook_reads(hook webhooks, project uuid) RETURNS boolean
    LANGUAGE sql STABLE
    AS $$
 SELECT EXISTS(SELECT 1 FROM people p WHERE p.id=hook.owner AND p.active) AND project_can(project,hook.owner,'project.read')
  AND EXISTS(SELECT 1 FROM projects p WHERE p.id=project)
  AND (hook.all_projects OR EXISTS(SELECT 1 FROM webhook_projects w WHERE w.webhook_id=hook.id AND w.project_id=project))
$$;

-- area: accounts
CREATE TABLE account_keys (
    id text NOT NULL,
    person_id uuid NOT NULL,
    secret_hash bytea NOT NULL,
    created_by text NOT NULL,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    expires_at timestamp with time zone,
    last_used_at timestamp with time zone,
    CONSTRAINT account_keys_id_check CHECK ((char_length(id) <= 40))
);

-- area: backups
CREATE TABLE admin_notices (
    id bigint NOT NULL,
    kind text NOT NULL,
    title text NOT NULL,
    body text DEFAULT ''::text NOT NULL,
    link text DEFAULT ''::text NOT NULL,
    at timestamp with time zone DEFAULT now() NOT NULL,
    dismissed_at timestamp with time zone,
    CONSTRAINT admin_notices_body_check CHECK ((length(body) <= 2000)),
    CONSTRAINT admin_notices_kind_check CHECK (((length(kind) >= 1) AND (length(kind) <= 40))),
    CONSTRAINT admin_notices_title_check CHECK (((length(title) >= 1) AND (length(title) <= 200)))
);

ALTER TABLE admin_notices ALTER COLUMN id ADD GENERATED ALWAYS AS IDENTITY (
    SEQUENCE NAME admin_notices_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1
);

-- area: pilot
CREATE TABLE ai_chat_files (
    id uuid NOT NULL,
    chat_id uuid NOT NULL,
    file_name text NOT NULL,
    size_bytes bigint NOT NULL,
    media_type text DEFAULT ''::text NOT NULL,
    sha256 text DEFAULT ''::text NOT NULL,
    created_at timestamp with time zone DEFAULT now() NOT NULL
);

-- area: pilot
CREATE TABLE ai_chat_projects (
    chat_id uuid NOT NULL,
    project_id uuid NOT NULL
);

-- area: pilot
CREATE TABLE ai_chats (
    id uuid DEFAULT gen_random_uuid() NOT NULL,
    person_id uuid NOT NULL,
    title text DEFAULT ''::text NOT NULL,
    scope uuid[],
    item_id uuid,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    used_at timestamp with time zone DEFAULT now() NOT NULL,
    read_only boolean DEFAULT false NOT NULL,
    page_id uuid,
    research text DEFAULT ''::text NOT NULL,
    working_until timestamp with time zone,
    working_on bigint,
    CONSTRAINT ai_chats_research_check CHECK ((research = ANY (ARRAY[''::text, 'cause'::text, 'plan'::text]))),
    CONSTRAINT ai_chats_title_check CHECK ((length(title) <= 120))
);

-- area: pilot
CREATE TABLE ai_messages (
    id bigint NOT NULL,
    chat_id uuid NOT NULL,
    role text NOT NULL,
    content json NOT NULL,
    ending text DEFAULT ''::text NOT NULL,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    CONSTRAINT ai_messages_ending_check CHECK ((ending = ANY (ARRAY[''::text, 'stopped'::text, 'cut_off'::text, 'declined'::text, 'limit'::text, 'failed'::text]))),
    CONSTRAINT ai_messages_role_check CHECK ((role = ANY (ARRAY['user'::text, 'assistant'::text])))
);

ALTER TABLE ai_messages ALTER COLUMN id ADD GENERATED ALWAYS AS IDENTITY (
    SEQUENCE NAME ai_messages_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1
);

-- area: pilot
CREATE TABLE ai_project_settings (
    project_id uuid NOT NULL,
    mode text NOT NULL,
    read_files boolean DEFAULT false NOT NULL,
    read_code boolean DEFAULT false NOT NULL,
    read_source boolean DEFAULT false NOT NULL,
    in_comments boolean DEFAULT true NOT NULL,
    CONSTRAINT ai_project_settings_mode_check CHECK ((mode = ANY (ARRAY['off'::text, 'read'::text, 'propose'::text])))
);

-- area: pilot
CREATE TABLE ai_providers (
    kind text NOT NULL,
    sealed_key bytea NOT NULL,
    key_hint text NOT NULL,
    model text DEFAULT ''::text NOT NULL,
    enabled boolean DEFAULT true NOT NULL,
    "position" integer NOT NULL,
    failed_at timestamp with time zone,
    failure text DEFAULT ''::text NOT NULL,
    CONSTRAINT ai_providers_failure_check CHECK ((failure = ANY (ARRAY[''::text, 'key'::text, 'balance'::text, 'busy'::text, 'model'::text, 'down'::text]))),
    CONSTRAINT ai_providers_model_check CHECK ((length(model) <= 200)),
    CONSTRAINT ai_providers_sealed_key_check CHECK ((sealed_key <> '\x'::bytea))
);

-- area: pilot
CREATE TABLE ai_ratings (
    id bigint NOT NULL,
    message_id bigint,
    good boolean NOT NULL,
    reason text DEFAULT ''::text NOT NULL,
    note text DEFAULT ''::text NOT NULL,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    CONSTRAINT ai_ratings_note_check CHECK ((length(note) <= 500)),
    CONSTRAINT ai_ratings_reason_check CHECK ((reason = ANY (ARRAY[''::text, 'wrong'::text, 'missing'::text, 'long'::text, 'other'::text])))
);

ALTER TABLE ai_ratings ALTER COLUMN id ADD GENERATED ALWAYS AS IDENTITY (
    SEQUENCE NAME ai_ratings_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1
);

-- area: pilot
CREATE TABLE ai_replies (
    question_id bigint NOT NULL,
    item_id uuid NOT NULL,
    person_id uuid NOT NULL,
    chat_id uuid,
    answer_id bigint,
    status text DEFAULT 'running'::text NOT NULL,
    message text DEFAULT ''::text NOT NULL,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    private_answer text,
    CONSTRAINT ai_replies_status_check CHECK ((status = ANY (ARRAY['running'::text, 'done'::text, 'failed'::text])))
);

-- area: pilot
CREATE TABLE ai_settings (
    one boolean DEFAULT true NOT NULL,
    enabled boolean DEFAULT false NOT NULL,
    web_mode text DEFAULT 'off'::text NOT NULL,
    web_sites text[] DEFAULT '{}'::text[] NOT NULL,
    keep_unclear boolean DEFAULT false NOT NULL,
    chat_instructions text DEFAULT ''::text NOT NULL,
    summary_instructions text DEFAULT ''::text NOT NULL,
    person_daily_tokens bigint DEFAULT 2000000 NOT NULL,
    monthly_tokens bigint DEFAULT 50000000 NOT NULL,
    CONSTRAINT ai_settings_chat_instructions_check CHECK ((length(chat_instructions) <= 4000)),
    CONSTRAINT ai_settings_monthly_tokens_check CHECK ((monthly_tokens >= 0)),
    CONSTRAINT ai_settings_one_check CHECK (one),
    CONSTRAINT ai_settings_person_daily_tokens_check CHECK ((person_daily_tokens >= 0)),
    CONSTRAINT ai_settings_summary_instructions_check CHECK ((length(summary_instructions) <= 4000)),
    CONSTRAINT ai_settings_web_mode_check CHECK ((web_mode = ANY (ARRAY['off'::text, 'list'::text, 'any'::text])))
);

-- area: pilot
CREATE TABLE ai_suggestions (
    id uuid NOT NULL,
    chat_id uuid NOT NULL,
    call_id text NOT NULL,
    "position" integer NOT NULL,
    project_id uuid NOT NULL,
    item_id uuid,
    is_new boolean NOT NULL,
    fields jsonb NOT NULL,
    status text DEFAULT 'open'::text NOT NULL,
    activity bigint[] DEFAULT '{}'::bigint[] NOT NULL,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    CONSTRAINT ai_suggestions_check CHECK ((is_new OR (item_id IS NOT NULL))),
    CONSTRAINT ai_suggestions_status_check CHECK ((status = ANY (ARRAY['open'::text, 'applied'::text, 'dismissed'::text, 'undone'::text])))
);

-- area: pilot
CREATE TABLE ai_summaries (
    item_id uuid NOT NULL,
    body text NOT NULL,
    source_hash bytea NOT NULL,
    created_at timestamp with time zone DEFAULT now() NOT NULL
);

-- area: pilot
CREATE TABLE ai_usage (
    id bigint NOT NULL,
    person_id uuid NOT NULL,
    project_id uuid,
    feature text NOT NULL,
    status text DEFAULT 'running'::text NOT NULL,
    model text DEFAULT ''::text NOT NULL,
    input_tokens bigint DEFAULT 0 NOT NULL,
    output_tokens bigint DEFAULT 0 NOT NULL,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    provider text DEFAULT ''::text NOT NULL,
    cache_read_tokens bigint DEFAULT 0 NOT NULL,
    cache_write_tokens bigint DEFAULT 0 NOT NULL,
    reserved_tokens bigint DEFAULT 0 NOT NULL,
    input_cost double precision,
    output_cost double precision,
    total_cost double precision,
    CONSTRAINT ai_usage_status_check CHECK ((status = ANY (ARRAY['running'::text, 'done'::text, 'failed'::text])))
);

ALTER TABLE ai_usage ALTER COLUMN id ADD GENERATED ALWAYS AS IDENTITY (
    SEQUENCE NAME ai_usage_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1
);

-- area: health
CREATE TABLE background_work (
    name text NOT NULL,
    ran_at timestamp with time zone DEFAULT now() NOT NULL,
    ok_at timestamp with time zone,
    failures integer DEFAULT 0 NOT NULL,
    doing text DEFAULT ''::text NOT NULL,
    error text DEFAULT ''::text NOT NULL,
    error_at timestamp with time zone,
    CONSTRAINT background_work_name_check CHECK (((length(name) >= 1) AND (length(name) <= 40)))
);

-- area: backups
CREATE TABLE backup_runs (
    kind text NOT NULL,
    started_at timestamp with time zone,
    finished_at timestamp with time zone,
    ok_at timestamp with time zone,
    error text DEFAULT ''::text NOT NULL,
    detail text DEFAULT ''::text NOT NULL,
    requested_at timestamp with time zone,
    notified_at timestamp with time zone,
    CONSTRAINT backup_runs_kind_check CHECK ((kind = ANY (ARRAY['database'::text, 'files'::text])))
);

-- area: backups
CREATE TABLE backup_settings (
    one boolean DEFAULT true NOT NULL,
    database_on boolean DEFAULT false NOT NULL,
    database_every_hours integer DEFAULT 12 NOT NULL,
    keep_by text DEFAULT 'days'::text NOT NULL,
    keep_days integer DEFAULT 14 NOT NULL,
    keep_count integer DEFAULT 14 NOT NULL,
    files_on boolean DEFAULT false NOT NULL,
    files_every_hours integer DEFAULT 12 NOT NULL,
    files_same_storage boolean DEFAULT true NOT NULL,
    sealed_passphrase bytea,
    changed_at timestamp with time zone DEFAULT now() NOT NULL,
    CONSTRAINT backup_settings_database_every_hours_check CHECK (((database_every_hours >= 1) AND (database_every_hours <= 168))),
    CONSTRAINT backup_settings_files_every_hours_check CHECK (((files_every_hours >= 1) AND (files_every_hours <= 168))),
    CONSTRAINT backup_settings_keep_by_check CHECK ((keep_by = ANY (ARRAY['days'::text, 'count'::text]))),
    CONSTRAINT backup_settings_keep_count_check CHECK (((keep_count >= 1) AND (keep_count <= 1000))),
    CONSTRAINT backup_settings_keep_days_check CHECK (((keep_days >= 1) AND (keep_days <= 3650))),
    CONSTRAINT backup_settings_one_check CHECK (one)
);

-- area: backups
CREATE TABLE backup_storages (
    purpose text NOT NULL,
    endpoint text NOT NULL,
    bucket text NOT NULL,
    region text DEFAULT ''::text NOT NULL,
    prefix text DEFAULT ''::text NOT NULL,
    addressing text DEFAULT 'path'::text NOT NULL,
    access_key text NOT NULL,
    sealed_secret bytea NOT NULL,
    CONSTRAINT backup_storages_addressing_check CHECK ((addressing = ANY (ARRAY['path'::text, 'virtual'::text]))),
    CONSTRAINT backup_storages_prefix_check CHECK ((length(prefix) <= 200)),
    CONSTRAINT backup_storages_purpose_check CHECK ((purpose = ANY (ARRAY['database'::text, 'files'::text])))
);

-- area: notifications
CREATE TABLE browser_notification_windows (
    person_id uuid NOT NULL,
    next_at timestamp with time zone NOT NULL
);

-- area: accounts
CREATE TABLE calendar_links (
    person_id uuid NOT NULL,
    token_hash bytea NOT NULL,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    used_at timestamp with time zone
);

-- area: notifications
CREATE TABLE notification_deliveries (
    person_id uuid NOT NULL,
    activity_id bigint NOT NULL,
    due_at timestamp with time zone DEFAULT (now() + '00:00:20'::interval) NOT NULL,
    attempts integer DEFAULT 0 NOT NULL,
    provider text DEFAULT 'slack'::text NOT NULL,
    batch_started timestamp with time zone DEFAULT now() NOT NULL,
    every_minutes integer DEFAULT 0 NOT NULL
);

-- area: notifications
CREATE VIEW chat_notifications AS
 SELECT person_id,
    activity_id,
    due_at,
    attempts
   FROM notification_deliveries
  WHERE (provider = 'slack'::text)
  WITH LOCAL CHECK OPTION;

-- area: codehosts
CREATE TABLE code_host_accounts (
    host_id uuid NOT NULL,
    person_id uuid NOT NULL,
    login text NOT NULL,
    encrypted_token bytea NOT NULL
);

-- area: codehosts
CREATE TABLE code_host_bots (
    host text NOT NULL,
    kind text NOT NULL,
    person_id uuid NOT NULL,
    may_comment boolean DEFAULT false NOT NULL,
    mentionable boolean DEFAULT false NOT NULL,
    retired_at timestamp with time zone,
    CONSTRAINT code_host_bots_check CHECK (((NOT mentionable) OR may_comment))
);

-- area: codehosts
CREATE TABLE code_host_deliveries (
    host_id uuid NOT NULL,
    delivery text NOT NULL,
    received_at timestamp with time zone DEFAULT now() NOT NULL,
    CONSTRAINT code_host_deliveries_delivery_check CHECK ((delivery ~ '^[A-Za-z0-9._:-]{1,100}$'::text))
);

-- area: codehosts
CREATE TABLE code_host_objects (
    id bigint NOT NULL,
    host text NOT NULL,
    repository_id bigint NOT NULL,
    kind text NOT NULL,
    ref text NOT NULL,
    number bigint GENERATED ALWAYS AS (
CASE
    WHEN (kind = ANY (ARRAY['issue'::text, 'pull_request'::text])) THEN (ref)::bigint
    ELSE NULL::bigint
END) STORED,
    title text DEFAULT ''::text NOT NULL,
    state text DEFAULT ''::text NOT NULL,
    source_updated_at timestamp with time zone,
    CONSTRAINT code_host_objects_repository_id_check CHECK ((repository_id > 0))
);

ALTER TABLE code_host_objects ALTER COLUMN id ADD GENERATED ALWAYS AS IDENTITY (
    SEQUENCE NAME code_host_objects_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1
);

-- area: codehosts
CREATE TABLE code_host_people (
    site text NOT NULL,
    person_id uuid NOT NULL,
    login text NOT NULL
);

-- area: codehosts
CREATE TABLE code_host_repositories (
    host_id uuid NOT NULL,
    repository_id bigint NOT NULL,
    name text NOT NULL,
    hook_id bigint NOT NULL,
    last_event text,
    last_event_at timestamp with time zone,
    own_secret boolean DEFAULT true NOT NULL,
    CONSTRAINT code_host_repositories_repository_id_check CHECK ((repository_id > 0))
);

-- area: codehosts
CREATE TABLE code_host_sites (
    kind text NOT NULL,
    name text NOT NULL,
    installation_id bigint,
    address text NOT NULL,
    CONSTRAINT code_host_sites_installation_id_check CHECK ((installation_id > 0))
);

-- area: codehosts
CREATE TABLE code_hosts (
    id uuid NOT NULL,
    kind text NOT NULL,
    name text NOT NULL,
    address text NOT NULL,
    login text NOT NULL,
    encrypted_token bytea NOT NULL,
    encrypted_secret bytea NOT NULL,
    last_rejected_at timestamp with time zone,
    app boolean DEFAULT false NOT NULL
);

-- area: items
CREATE TABLE comment_reactions (
    comment_id bigint NOT NULL,
    person_id uuid NOT NULL,
    emoji text NOT NULL,
    via text DEFAULT ''::text NOT NULL,
    at timestamp with time zone DEFAULT now() NOT NULL
);

-- area: projects
CREATE TABLE cycles (
    id uuid DEFAULT gen_random_uuid() NOT NULL,
    project_id uuid NOT NULL,
    name text NOT NULL,
    starts_on date NOT NULL,
    ends_on date NOT NULL,
    CONSTRAINT cycles_check CHECK ((ends_on >= starts_on))
);

-- area: notifications
CREATE TABLE delivery_settings (
    one boolean DEFAULT true NOT NULL,
    push_enabled boolean DEFAULT false NOT NULL,
    contact text DEFAULT ''::text NOT NULL,
    public_key text DEFAULT ''::text NOT NULL,
    sealed_key bytea DEFAULT '\x'::bytea NOT NULL,
    CONSTRAINT delivery_settings_one_check CHECK (one)
);

-- area: items
CREATE TABLE discarded_files (
    id uuid NOT NULL,
    due_at timestamp with time zone DEFAULT now() NOT NULL
);

-- area: imports
CREATE TABLE imported_comments (
    item_id uuid NOT NULL,
    source_id text NOT NULL,
    comment_id bigint NOT NULL
);

-- area: imports
CREATE TABLE imported_items (
    project_id uuid NOT NULL,
    source text NOT NULL,
    site text NOT NULL,
    source_key text NOT NULL,
    item_id uuid NOT NULL,
    source_url text DEFAULT ''::text NOT NULL,
    import_id uuid
);

-- area: notifications
CREATE TABLE inbox_entries (
    activity_id bigint NOT NULL,
    recipient uuid NOT NULL,
    read_at timestamp with time zone,
    first_activity_id bigint,
    alerted boolean DEFAULT false NOT NULL,
    shown_at timestamp with time zone,
    reaction text,
    reacted_by uuid,
    reacted_at timestamp with time zone
);

-- area: notifications
CREATE TABLE inbox_queue (
    recipient uuid NOT NULL,
    activity_id bigint NOT NULL,
    first_activity_id bigint,
    started_at timestamp with time zone DEFAULT now() NOT NULL,
    ready_at timestamp with time zone NOT NULL
);

-- area: accounts
CREATE TABLE instance_history (
    id bigint NOT NULL,
    at timestamp with time zone DEFAULT now() NOT NULL,
    actor text NOT NULL,
    action text NOT NULL,
    detail text DEFAULT ''::text NOT NULL,
    actor_id uuid,
    subject_id uuid
);

ALTER TABLE instance_history ALTER COLUMN id ADD GENERATED ALWAYS AS IDENTITY (
    SEQUENCE NAME instance_history_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1
);

-- area: accounts
CREATE TABLE instance_settings (
    one boolean DEFAULT true NOT NULL,
    password_login boolean DEFAULT true NOT NULL,
    imported boolean DEFAULT false NOT NULL,
    setup_code bytea,
    two_step_required boolean DEFAULT false NOT NULL,
    email_failure text DEFAULT ''::text NOT NULL,
    email_failed_at timestamp with time zone,
    root_two_step boolean DEFAULT true NOT NULL,
    step_app boolean DEFAULT true NOT NULL,
    step_passkey boolean DEFAULT false NOT NULL,
    step_email boolean DEFAULT false NOT NULL,
    mcp boolean DEFAULT true NOT NULL,
    own_apps boolean DEFAULT true NOT NULL,
    calendar_links boolean DEFAULT true NOT NULL,
    name text DEFAULT ''::text NOT NULL,
    CONSTRAINT instance_settings_one_check CHECK (one)
);

-- area: health
CREATE TABLE integration_errors (
    integration text NOT NULL,
    doing text NOT NULL,
    message text NOT NULL,
    at timestamp with time zone DEFAULT now() NOT NULL,
    CONSTRAINT integration_errors_integration_check CHECK (((length(integration) >= 1) AND (length(integration) <= 80)))
);

ALTER TABLE item_activities ALTER COLUMN id ADD GENERATED ALWAYS AS IDENTITY (
    SEQUENCE NAME item_activities_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1
);

-- area: items
CREATE TABLE item_assignees (
    item_id uuid NOT NULL,
    person_id uuid NOT NULL
);

-- area: items
CREATE TABLE item_attachments (
    id uuid NOT NULL,
    item_id uuid NOT NULL,
    file_name text NOT NULL,
    size_bytes bigint NOT NULL,
    uploaded_by uuid NOT NULL,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    media_type text DEFAULT ''::text NOT NULL,
    sha256 text DEFAULT ''::text NOT NULL,
    modified_ms bigint,
    comment_id bigint,
    draft boolean DEFAULT false NOT NULL,
    deleted_at timestamp with time zone,
    deleted_by uuid,
    CONSTRAINT item_attachments_file_name_check CHECK (((length(file_name) >= 1) AND (length(file_name) <= 200))),
    CONSTRAINT item_attachments_size_bytes_check CHECK ((size_bytes >= 0))
);

-- area: codehosts
CREATE TABLE item_code_links (
    item_id uuid NOT NULL,
    object_id bigint NOT NULL,
    source text NOT NULL,
    dismissed boolean DEFAULT false NOT NULL,
    changed_by uuid,
    at timestamp with time zone DEFAULT now() NOT NULL
);

-- area: items
CREATE TABLE item_comments (
    id bigint NOT NULL,
    item_id uuid NOT NULL,
    author uuid NOT NULL,
    body text NOT NULL,
    reply_to bigint,
    answers bigint,
    via text DEFAULT ''::text NOT NULL,
    mentions uuid[] DEFAULT '{}'::uuid[] NOT NULL,
    on_behalf_of uuid,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    edited_at timestamp with time zone,
    deleted_at timestamp with time zone,
    deleted_by uuid,
    CONSTRAINT item_comments_check CHECK (((answers IS NULL) OR (reply_to IS NOT NULL)))
);

-- area: items
CREATE TABLE item_field_values (
    project_id uuid NOT NULL,
    item_id uuid NOT NULL,
    field_id uuid NOT NULL,
    value text[] NOT NULL,
    CONSTRAINT item_field_values_value_check CHECK ((cardinality(value) > 0))
);

-- area: items
CREATE TABLE item_former_keys (
    project_id uuid NOT NULL,
    number bigint NOT NULL,
    item_id uuid NOT NULL,
    moved_at timestamp with time zone DEFAULT now() NOT NULL
);

-- area: imports
CREATE TABLE item_imports (
    id uuid DEFAULT gen_random_uuid() NOT NULL,
    project_id uuid NOT NULL,
    started_by uuid NOT NULL,
    source text NOT NULL,
    label text DEFAULT ''::text NOT NULL,
    phase text DEFAULT 'fetching'::text NOT NULL,
    found integer DEFAULT 0 NOT NULL,
    done integer DEFAULT 0 NOT NULL,
    created integer DEFAULT 0 NOT NULL,
    updated integer DEFAULT 0 NOT NULL,
    statuses jsonb DEFAULT '[]'::jsonb NOT NULL,
    mapping jsonb,
    people_missing text[] DEFAULT '{}'::text[] NOT NULL,
    skipped jsonb DEFAULT '[]'::jsonb NOT NULL,
    columns jsonb,
    error text DEFAULT ''::text NOT NULL,
    stop_asked boolean DEFAULT false NOT NULL,
    started_at timestamp with time zone DEFAULT now() NOT NULL,
    alive_at timestamp with time zone DEFAULT now() NOT NULL,
    finished_at timestamp with time zone,
    inputs jsonb DEFAULT '{}'::jsonb NOT NULL,
    CONSTRAINT item_imports_label_check CHECK ((length(label) <= 300)),
    CONSTRAINT item_imports_phase_check CHECK ((phase = ANY (ARRAY['fetching'::text, 'mapping'::text, 'importing'::text, 'done'::text, 'failed'::text, 'stopped'::text]))),
    CONSTRAINT item_imports_source_check CHECK ((source = ANY (ARRAY['linear'::text, 'jira'::text, 'github'::text, 'csv'::text])))
);

-- area: items
CREATE TABLE item_labels (
    project_id uuid NOT NULL,
    item_id uuid NOT NULL,
    label_id uuid NOT NULL
);

-- area: items
CREATE TABLE item_links (
    id uuid DEFAULT gen_random_uuid() NOT NULL,
    item_id uuid NOT NULL,
    title text,
    url text NOT NULL,
    added_by uuid NOT NULL,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    CONSTRAINT item_links_title_check CHECK (((length(title) >= 1) AND (length(title) <= 200))),
    CONSTRAINT item_links_url_check CHECK (((octet_length(url) >= 1) AND (octet_length(url) <= 2048)))
);

-- area: items
CREATE TABLE item_merge_rules (
    item_id uuid NOT NULL,
    set_by uuid NOT NULL
);

-- area: items
CREATE TABLE item_relations (
    id uuid DEFAULT gen_random_uuid() NOT NULL,
    project_id uuid NOT NULL,
    source_id uuid NOT NULL,
    target_id uuid NOT NULL,
    kind text NOT NULL,
    duplicate_item_id uuid,
    target_project_id uuid NOT NULL,
    CONSTRAINT item_relations_check CHECK ((source_id <> target_id)),
    CONSTRAINT item_relations_check1 CHECK (((kind <> ALL (ARRAY['related'::text, 'duplicate'::text])) OR (source_id < target_id))),
    CONSTRAINT item_relations_check2 CHECK (((duplicate_item_id IS NULL) OR ((kind = 'duplicate'::text) AND ((duplicate_item_id = source_id) OR (duplicate_item_id = target_id))))),
    CONSTRAINT item_relations_kind_check CHECK ((kind = ANY (ARRAY['blocks'::text, 'implements'::text, 'related'::text, 'duplicate'::text, 'parent'::text])))
);

-- area: items
CREATE TABLE item_reminders (
    item_id uuid NOT NULL,
    kind text NOT NULL,
    due_on date NOT NULL,
    sent_at timestamp with time zone DEFAULT now() NOT NULL,
    person_id uuid NOT NULL,
    CONSTRAINT item_reminders_kind_check CHECK ((kind = ANY (ARRAY['due soon'::text, 'overdue'::text])))
);

-- area: items
CREATE TABLE item_templates (
    id uuid DEFAULT gen_random_uuid() NOT NULL,
    project_id uuid NOT NULL,
    name text NOT NULL,
    title text DEFAULT ''::text NOT NULL,
    priority text NOT NULL,
    description text DEFAULT ''::text NOT NULL,
    label_ids uuid[] DEFAULT '{}'::uuid[] NOT NULL,
    CONSTRAINT item_templates_name_check CHECK (((length(name) >= 1) AND (length(name) <= 120))),
    CONSTRAINT item_templates_priority_check CHECK ((priority = ANY (ARRAY['urgent'::text, 'high'::text, 'medium'::text, 'low'::text, 'none'::text]))),
    CONSTRAINT item_templates_title_check CHECK ((length(title) <= 250))
);

-- area: items
CREATE TABLE item_text_version_files (
    version_id bigint NOT NULL,
    file_id uuid NOT NULL,
    placement text NOT NULL
);

-- area: items
CREATE TABLE item_text_versions (
    id bigint NOT NULL,
    item_id uuid NOT NULL,
    comment_id bigint,
    version integer NOT NULL,
    body text NOT NULL,
    edited_by uuid NOT NULL,
    edited_at timestamp with time zone DEFAULT now() NOT NULL,
    CONSTRAINT item_text_versions_version_check CHECK ((version >= 1))
);

ALTER TABLE item_text_versions ALTER COLUMN id ADD GENERATED ALWAYS AS IDENTITY (
    SEQUENCE NAME item_text_versions_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1
);

-- area: items
CREATE TABLE item_watchers (
    item_id uuid NOT NULL,
    person_id uuid NOT NULL,
    watching boolean NOT NULL
);

-- area: projects
CREATE TABLE labels (
    id uuid DEFAULT gen_random_uuid() NOT NULL,
    project_id uuid NOT NULL,
    name text NOT NULL,
    color text NOT NULL,
    "position" integer DEFAULT 0 NOT NULL,
    default_key text,
    icon text DEFAULT 'tag'::text NOT NULL
);

-- area: projects
CREATE TABLE live_change_settings (
    person_id uuid NOT NULL,
    show_on_board boolean DEFAULT true NOT NULL,
    sound boolean DEFAULT false NOT NULL,
    sound_minutes integer DEFAULT 5 NOT NULL,
    CONSTRAINT live_change_settings_sound_minutes_check CHECK ((sound_minutes = ANY (ARRAY[1, 5, 15])))
);

-- area: accounts
CREATE TABLE members (
    person_id uuid NOT NULL,
    role text NOT NULL,
    provider_id uuid,
    role_kind text NOT NULL
);

-- area: backups
CREATE TABLE missing_backup_files (
    key text NOT NULL,
    gone_at timestamp with time zone DEFAULT now() NOT NULL
);

-- area: items
CREATE TABLE missing_files (
    id uuid NOT NULL,
    found_at timestamp with time zone DEFAULT now() NOT NULL
);

-- area: projects
CREATE TABLE modules (
    id uuid DEFAULT gen_random_uuid() NOT NULL,
    project_id uuid NOT NULL,
    name text NOT NULL
);

-- area: notifications
CREATE TABLE notification_accounts (
    person_id uuid NOT NULL,
    provider text NOT NULL
);

ALTER TABLE notification_places ALTER COLUMN id ADD GENERATED ALWAYS AS IDENTITY (
    SEQUENCE NAME notification_places_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1
);

-- area: notifications
CREATE TABLE notification_preferences (
    person_id uuid NOT NULL,
    provider text NOT NULL,
    kind text NOT NULL,
    enabled boolean NOT NULL
);

-- area: notifications
CREATE TABLE notification_providers (
    provider text NOT NULL
);

-- area: notifications
CREATE TABLE notification_rules (
    place_id bigint NOT NULL,
    "position" integer NOT NULL,
    every_minutes integer NOT NULL,
    events text[] DEFAULT '{}'::text[] NOT NULL,
    priorities text[] DEFAULT '{}'::text[] NOT NULL,
    relations text[] DEFAULT '{}'::text[] NOT NULL,
    projects uuid[] DEFAULT '{}'::uuid[] NOT NULL,
    CONSTRAINT notification_rules_events CHECK ((events <> '{}'::text[])),
    CONSTRAINT notification_rules_every_minutes_check CHECK ((every_minutes = ANY (ARRAY[0, 15, 30, 60, 180, 1440])))
);

-- area: notifications
CREATE TABLE notification_types (
    kind text NOT NULL,
    slack_default boolean DEFAULT false NOT NULL,
    inbox_default boolean DEFAULT false NOT NULL
);

-- area: apps
CREATE TABLE oauth_apps (
    id text NOT NULL,
    kind text NOT NULL,
    name text NOT NULL,
    redirects text[] DEFAULT '{}'::text[] NOT NULL,
    machine_id uuid,
    ends_at timestamp with time zone,
    created_by text DEFAULT ''::text NOT NULL,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    rights text[] DEFAULT '{}'::text[] NOT NULL,
    owner uuid,
    CONSTRAINT oauth_apps_check CHECK (((kind = 'machine'::text) = (machine_id IS NOT NULL))),
    CONSTRAINT oauth_apps_kind_check CHECK ((kind = ANY (ARRAY['web'::text, 'registered'::text, 'address'::text, 'machine'::text])))
);

-- area: apps
CREATE TABLE oauth_codes (
    code_hash bytea NOT NULL,
    app_id text NOT NULL,
    person_id uuid NOT NULL,
    redirect text NOT NULL,
    challenge text NOT NULL,
    used boolean DEFAULT false NOT NULL,
    grant_id uuid,
    expires_at timestamp with time zone DEFAULT (now() + '00:01:00'::interval) NOT NULL,
    only_mcp boolean DEFAULT false NOT NULL,
    rights text[] DEFAULT '{}'::text[] NOT NULL
);

-- area: apps
CREATE TABLE oauth_grants (
    id uuid DEFAULT gen_random_uuid() NOT NULL,
    app_id text NOT NULL,
    person_id uuid NOT NULL,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    idle_until timestamp with time zone DEFAULT (now() + '4 days'::interval) NOT NULL,
    expires_at timestamp with time zone DEFAULT (now() + '30 days'::interval) NOT NULL,
    proved_at timestamp with time zone,
    only_mcp boolean DEFAULT false NOT NULL,
    rights text[] DEFAULT '{}'::text[] NOT NULL,
    provider_id uuid,
    provider_session text,
    sealed_id_token bytea,
    sealed_refresh_token bytea,
    provider_checked_at timestamp with time zone,
    device text
);

-- area: apps
CREATE TABLE oauth_secrets (
    hash bytea NOT NULL,
    app_id text NOT NULL,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    expires_at timestamp with time zone
);

-- area: apps
CREATE TABLE oauth_tokens (
    token_hash bytea NOT NULL,
    grant_id uuid NOT NULL,
    refresh boolean NOT NULL,
    replaced_at timestamp with time zone,
    expires_at timestamp with time zone NOT NULL
);

-- area: accounts
CREATE TABLE oidc_identities (
    issuer text NOT NULL,
    subject text NOT NULL,
    person_id uuid NOT NULL,
    account text DEFAULT ''::text NOT NULL
);

-- area: accounts
CREATE TABLE passkeys (
    id uuid DEFAULT gen_random_uuid() NOT NULL,
    person_id uuid NOT NULL,
    name text NOT NULL,
    credential_id bytea NOT NULL,
    credential jsonb NOT NULL,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    used_at timestamp with time zone,
    CONSTRAINT passkeys_name_check CHECK (((length(name) >= 1) AND (length(name) <= 60)))
);

-- area: accounts
CREATE TABLE password_links (
    token_hash bytea NOT NULL,
    person_id uuid NOT NULL,
    expires_at timestamp with time zone NOT NULL,
    by_email boolean DEFAULT false NOT NULL,
    created_at timestamp with time zone DEFAULT now() NOT NULL
);

-- area: accounts
CREATE TABLE pending_sign_in_links (
    token_hash bytea NOT NULL,
    provider_id uuid NOT NULL,
    person_id uuid NOT NULL,
    issuer text NOT NULL,
    subject text NOT NULL,
    account text DEFAULT ''::text NOT NULL,
    expires_at timestamp with time zone DEFAULT (now() + '00:10:00'::interval) NOT NULL
);

-- area: accounts
CREATE TABLE people (
    id uuid DEFAULT gen_random_uuid() NOT NULL,
    email text NOT NULL,
    name text NOT NULL,
    password_hash text,
    active boolean DEFAULT true NOT NULL,
    username text,
    machine boolean DEFAULT false NOT NULL,
    deleted_at timestamp with time zone,
    kind text DEFAULT 'person'::text NOT NULL,
    password_allowed boolean DEFAULT true NOT NULL,
    time_zone text DEFAULT ''::text NOT NULL,
    CONSTRAINT deleted_is_off CHECK (((deleted_at IS NULL) OR (NOT active))),
    CONSTRAINT machine_without_password CHECK (((NOT machine) OR (password_hash IS NULL))),
    CONSTRAINT people_email_check CHECK ((email = lower(email))),
    CONSTRAINT people_kind CHECK (((kind <> 'person'::text) = machine)),
    CONSTRAINT people_kind_check CHECK ((kind = ANY (ARRAY['person'::text, 'machine'::text, 'bot'::text, 'system'::text]))),
    CONSTRAINT people_username_check CHECK ((username ~ '^[a-z0-9][a-z0-9._-]{1,39}$'::text))
);

-- area: pilot
CREATE TABLE pilot_connection_access (
    connection_id uuid NOT NULL,
    role_kind text GENERATED ALWAYS AS ('instance'::text) STORED NOT NULL,
    role text,
    person_id uuid,
    CONSTRAINT pilot_connection_access_check CHECK ((num_nonnulls(role, person_id) = 1))
);

-- area: pilot
CREATE TABLE pilot_connection_accounts (
    connection_id uuid NOT NULL,
    person_id uuid NOT NULL,
    sealed_token bytea NOT NULL,
    created_at timestamp with time zone DEFAULT now() NOT NULL
);

-- area: pilot
CREATE TABLE pilot_connection_projects (
    connection_id uuid NOT NULL,
    project_id uuid NOT NULL
);

-- area: pilot
CREATE TABLE pilot_connection_states (
    state_hash bytea NOT NULL,
    connection_id uuid NOT NULL,
    person_id uuid NOT NULL,
    sealed bytea NOT NULL,
    expires_at timestamp with time zone DEFAULT (now() + '00:10:00'::interval) NOT NULL
);

-- area: pilot
CREATE TABLE pilot_connection_tool_access (
    connection_id uuid NOT NULL,
    tool text NOT NULL,
    role_kind text GENERATED ALWAYS AS ('instance'::text) STORED NOT NULL,
    role text NOT NULL,
    CONSTRAINT pilot_connection_tool_access_tool_check CHECK ((char_length(tool) <= 4000))
);

-- area: pilot
CREATE TABLE pilot_connections (
    id uuid DEFAULT gen_random_uuid() NOT NULL,
    name text NOT NULL,
    url text NOT NULL,
    sign_in text NOT NULL,
    header text DEFAULT 'Authorization'::text NOT NULL,
    sealed_key bytea,
    sealed_app bytea,
    enabled boolean DEFAULT true NOT NULL,
    for_everyone boolean DEFAULT false NOT NULL,
    all_projects boolean DEFAULT true NOT NULL,
    tools jsonb DEFAULT '[]'::jsonb NOT NULL,
    loaded_at timestamp with time zone,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    sealed_headers bytea,
    own_form jsonb DEFAULT '{}'::jsonb NOT NULL,
    scopes text DEFAULT ''::text NOT NULL,
    authorize_url text DEFAULT ''::text NOT NULL,
    token_url text DEFAULT ''::text NOT NULL,
    CONSTRAINT pilot_connections_authorize_url_check CHECK ((char_length(authorize_url) <= 500)),
    CONSTRAINT pilot_connections_check CHECK (((NOT for_everyone) OR (sign_in <> ALL (ARRAY['personal'::text, 'own_key'::text])))),
    CONSTRAINT pilot_connections_name_check CHECK (((char_length(name) >= 1) AND (char_length(name) <= 40))),
    CONSTRAINT pilot_connections_scopes_check CHECK ((char_length(scopes) <= 1000)),
    CONSTRAINT pilot_connections_sign_in_check CHECK ((sign_in = ANY (ARRAY['none'::text, 'key'::text, 'own_key'::text, 'personal'::text, 'app'::text]))),
    CONSTRAINT pilot_connections_token_url_check CHECK ((char_length(token_url) <= 500)),
    CONSTRAINT pilot_connections_url_check CHECK ((char_length(url) <= 500))
);

-- area: pilot
CREATE TABLE pilot_counts (
    day date DEFAULT ((now() AT TIME ZONE 'UTC'::text))::date NOT NULL,
    topic text NOT NULL,
    name text NOT NULL,
    count bigint DEFAULT 1 NOT NULL,
    CONSTRAINT pilot_counts_name_check CHECK ((length(name) <= 40)),
    CONSTRAINT pilot_counts_topic_check CHECK ((topic = ANY (ARRAY['slack'::text, 'request'::text, 'suggestion'::text])))
);

-- area: pilot
CREATE TABLE pilot_tool_calls (
    id bigint NOT NULL,
    connection_id uuid,
    connection_name text NOT NULL,
    tool text NOT NULL,
    tool_title text NOT NULL,
    person_id uuid,
    outcome text NOT NULL,
    at timestamp with time zone DEFAULT now() NOT NULL,
    CONSTRAINT pilot_tool_calls_connection_name_check CHECK ((char_length(connection_name) <= 40)),
    CONSTRAINT pilot_tool_calls_tool_check CHECK ((char_length(tool) <= 4000)),
    CONSTRAINT pilot_tool_calls_tool_title_check CHECK ((char_length(tool_title) <= 4000))
);

ALTER TABLE pilot_tool_calls ALTER COLUMN id ADD GENERATED ALWAYS AS IDENTITY (
    SEQUENCE NAME pilot_tool_calls_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1
);

-- area: pilot
CREATE TABLE pilot_unclear_questions (
    id bigint NOT NULL,
    body text NOT NULL,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    CONSTRAINT pilot_unclear_questions_body_check CHECK ((length(body) <= 1000))
);

ALTER TABLE pilot_unclear_questions ALTER COLUMN id ADD GENERATED ALWAYS AS IDENTITY (
    SEQUENCE NAME pilot_unclear_questions_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1
);

-- area: projects
CREATE TABLE project_counters (
    project_id uuid NOT NULL,
    last_number bigint NOT NULL
);

-- area: projects
CREATE TABLE project_field_options (
    id uuid DEFAULT gen_random_uuid() NOT NULL,
    field_id uuid NOT NULL,
    name text NOT NULL,
    "position" integer DEFAULT 0 NOT NULL,
    archived boolean DEFAULT false NOT NULL,
    CONSTRAINT project_field_options_name_check CHECK (((char_length(name) >= 1) AND (char_length(name) <= 60)))
);

-- area: projects
CREATE TABLE project_fields (
    id uuid DEFAULT gen_random_uuid() NOT NULL,
    project_id uuid NOT NULL,
    name text NOT NULL,
    kind text NOT NULL,
    hint text DEFAULT ''::text NOT NULL,
    "position" integer DEFAULT 0 NOT NULL,
    archived_at timestamp with time zone,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    CONSTRAINT project_fields_hint_check CHECK ((char_length(hint) <= 200)),
    CONSTRAINT project_fields_kind_check CHECK ((kind = ANY (ARRAY['text'::text, 'number'::text, 'date'::text, 'choice'::text, 'choices'::text, 'person'::text, 'checkbox'::text, 'link'::text]))),
    CONSTRAINT project_fields_name_check CHECK (((char_length(name) >= 1) AND (char_length(name) <= 40)))
);

-- area: projects
CREATE TABLE project_members (
    project_id uuid NOT NULL,
    person_id uuid NOT NULL,
    role text NOT NULL,
    role_kind text GENERATED ALWAYS AS ('project'::text) STORED NOT NULL
);

-- area: codehosts
CREATE TABLE project_repositories (
    project_id uuid NOT NULL,
    host text NOT NULL,
    repository_id bigint NOT NULL,
    name text DEFAULT ''::text NOT NULL,
    installation_id bigint,
    unreachable_at timestamp with time zone,
    added_by uuid,
    added_at timestamp with time zone DEFAULT now() NOT NULL,
    host_id uuid GENERATED ALWAYS AS (
CASE
    WHEN ((installation_id IS NULL) AND (host ~ '^[0-9a-f]{8}-[0-9a-f]{4}-'::text)) THEN (host)::uuid
    ELSE NULL::uuid
END) STORED,
    link_pull_requests boolean DEFAULT false NOT NULL,
    link_issues boolean DEFAULT false NOT NULL,
    link_branches boolean DEFAULT false NOT NULL,
    link_commits boolean DEFAULT false NOT NULL,
    CONSTRAINT project_repositories_installation_id_check CHECK ((installation_id > 0)),
    CONSTRAINT project_repositories_reach_check CHECK (((host ~ '^[0-9a-f]{8}-[0-9a-f]{4}-'::text) AND ((installation_id IS NOT NULL) OR (unreachable_at IS NULL)))),
    CONSTRAINT project_repositories_repository_id_check CHECK ((repository_id > 0))
);

-- area: projects
CREATE TABLE project_states (
    id uuid DEFAULT gen_random_uuid() NOT NULL,
    project_id uuid NOT NULL,
    name text NOT NULL,
    state_group text NOT NULL,
    "position" integer NOT NULL,
    aliases text[] NOT NULL,
    icon text DEFAULT 'circle'::text NOT NULL,
    color text DEFAULT '#64748b'::text NOT NULL,
    CONSTRAINT project_states_state_group_check CHECK ((state_group = ANY (ARRAY['backlog'::text, 'unstarted'::text, 'started'::text, 'completed'::text, 'cancelled'::text])))
);

-- area: projects
CREATE TABLE projects (
    id uuid DEFAULT gen_random_uuid() NOT NULL,
    key text NOT NULL,
    name text NOT NULL,
    blocked_rule text DEFAULT 'warn'::text NOT NULL,
    archived_at timestamp with time zone,
    description text DEFAULT ''::text NOT NULL,
    CONSTRAINT projects_blocked_rule_check CHECK ((blocked_rule = ANY (ARRAY['inform'::text, 'warn'::text, 'strict'::text])))
);

-- area: notifications
CREATE TABLE push_devices (
    person_id uuid NOT NULL,
    endpoint_hash bytea NOT NULL,
    subscription bytea NOT NULL,
    grant_id uuid NOT NULL
);

-- area: notifications
CREATE TABLE quiet_hours (
    person_id uuid NOT NULL,
    enabled boolean DEFAULT false NOT NULL,
    days integer[] DEFAULT '{0,1,2,3,4,5,6}'::integer[] NOT NULL,
    start_time time without time zone DEFAULT '22:00:00'::time without time zone NOT NULL,
    end_time time without time zone DEFAULT '08:00:00'::time without time zone NOT NULL,
    urgent_through boolean DEFAULT true NOT NULL,
    snoozed_until timestamp with time zone,
    CONSTRAINT quiet_hours_days_check CHECK ((days <@ '{0,1,2,3,4,5,6}'::integer[]))
);

-- area: projects
CREATE TABLE retired_triage_states (
    id uuid NOT NULL,
    project_id uuid,
    name text NOT NULL,
    "position" integer NOT NULL,
    aliases text[]
);

-- area: projects
CREATE TABLE retired_workflow_states (
    id uuid NOT NULL,
    project_id uuid,
    name text,
    state_group text,
    "position" integer,
    aliases text[],
    is_duplicate boolean,
    icon text,
    color text
);

-- area: accounts
CREATE TABLE role_permissions (
    kind text NOT NULL,
    role text NOT NULL,
    permission text NOT NULL,
    CONSTRAINT role_permissions_check CHECK (((permission = '*'::text) = ((kind = 'instance'::text) AND (role = 'root'::text))))
);

-- area: accounts
CREATE TABLE roles (
    kind text NOT NULL,
    id text NOT NULL,
    name text NOT NULL,
    about text DEFAULT ''::text NOT NULL,
    fixed boolean DEFAULT false NOT NULL,
    "position" integer DEFAULT 100 NOT NULL,
    CONSTRAINT roles_about_check CHECK ((length(about) <= 200)),
    CONSTRAINT roles_kind_check CHECK ((kind = ANY (ARRAY['instance'::text, 'project'::text, 'machine'::text]))),
    CONSTRAINT roles_name_check CHECK (((length(name) >= 1) AND (length(name) <= 60)))
);

-- area: items
CREATE TABLE saved_view_choices (
    project_id uuid NOT NULL,
    person_id uuid NOT NULL,
    view_id uuid NOT NULL
);

-- area: items
CREATE TABLE saved_views (
    id uuid DEFAULT gen_random_uuid() NOT NULL,
    project_id uuid NOT NULL,
    owner_id uuid,
    name text NOT NULL,
    layout text NOT NULL,
    search text NOT NULL,
    priority text NOT NULL,
    only_mine boolean NOT NULL,
    display jsonb DEFAULT '{}'::jsonb NOT NULL,
    icon text DEFAULT 'layers'::text NOT NULL,
    "position" integer DEFAULT 0 NOT NULL,
    visibility text DEFAULT 'private'::text NOT NULL,
    project_default boolean DEFAULT false NOT NULL,
    updated_at timestamp with time zone DEFAULT now() NOT NULL,
    slug text NOT NULL,
    CONSTRAINT saved_views_default_unowned CHECK (((NOT project_default) OR (owner_id IS NULL))),
    CONSTRAINT saved_views_layout_check CHECK ((layout = ANY (ARRAY['board'::text, 'list'::text, 'table'::text, 'calendar'::text, 'timeline'::text]))),
    CONSTRAINT saved_views_owned CHECK ((project_default OR (owner_id IS NOT NULL)))
);

-- area: projects
CREATE TABLE seen_changes (
    person_id uuid NOT NULL,
    activity_id bigint NOT NULL,
    place text NOT NULL,
    at timestamp with time zone DEFAULT now() NOT NULL,
    CONSTRAINT seen_changes_place_check CHECK ((place = ANY (ARRAY['item'::text, 'read'::text])))
);

-- area: accounts
CREATE TABLE sign_in_attempts (
    key text NOT NULL,
    count integer NOT NULL,
    until timestamp with time zone NOT NULL
);

-- area: accounts
CREATE TABLE sign_in_pauses (
    id bigint NOT NULL,
    kind text NOT NULL,
    person_id uuid,
    provider_id uuid,
    data jsonb DEFAULT '{}'::jsonb NOT NULL,
    paused_at timestamp with time zone DEFAULT now() NOT NULL,
    CONSTRAINT sign_in_pauses_kind_check CHECK ((kind = ANY (ARRAY['provider'::text, 'passkey'::text, 'two_step'::text, 'rules'::text])))
);

ALTER TABLE sign_in_pauses ALTER COLUMN id ADD GENERATED ALWAYS AS IDENTITY (
    SEQUENCE NAME sign_in_pauses_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1
);

-- area: accounts
CREATE TABLE sign_in_providers (
    id uuid DEFAULT gen_random_uuid() NOT NULL,
    kind text DEFAULT 'oidc'::text NOT NULL,
    name text NOT NULL,
    issuer text NOT NULL,
    client_id text NOT NULL,
    sealed_secret bytea,
    scopes text DEFAULT 'openid profile email'::text NOT NULL,
    roles_path text DEFAULT ''::text NOT NULL,
    enabled boolean DEFAULT false NOT NULL,
    create_people boolean DEFAULT false NOT NULL,
    changed_at timestamp with time zone DEFAULT now() NOT NULL,
    only_from text DEFAULT ''::text NOT NULL,
    sync_roles boolean DEFAULT true NOT NULL,
    sync_name boolean DEFAULT false NOT NULL,
    required_roles text[] DEFAULT '{}'::text[] NOT NULL,
    sign_out_there boolean DEFAULT false NOT NULL,
    follow_session boolean DEFAULT false NOT NULL,
    CONSTRAINT sign_in_providers_name_check CHECK (((length(name) >= 1) AND (length(name) <= 60)))
);

-- area: accounts
CREATE TABLE sign_in_roles (
    provider_id uuid NOT NULL,
    value text NOT NULL,
    role text NOT NULL,
    "position" integer DEFAULT 0 NOT NULL,
    role_kind text GENERATED ALWAYS AS ('instance'::text) STORED NOT NULL,
    CONSTRAINT sign_in_roles_no_root CHECK ((role <> 'root'::text))
);

-- area: accounts
CREATE TABLE sign_in_steps (
    token_hash bytea NOT NULL,
    person_id uuid NOT NULL,
    expires_at timestamp with time zone DEFAULT (now() + '00:10:00'::interval) NOT NULL
);

-- area: accounts
CREATE TABLE two_step_challenges (
    person_id uuid NOT NULL,
    kind text NOT NULL,
    data bytea NOT NULL,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    expires_at timestamp with time zone DEFAULT (now() + '00:10:00'::interval) NOT NULL,
    CONSTRAINT two_step_challenges_kind_check CHECK ((kind = ANY (ARRAY['email'::text, 'passkey-use'::text, 'passkey-add'::text])))
);

-- area: accounts
CREATE TABLE two_steps (
    person_id uuid NOT NULL,
    sealed_secret bytea,
    confirmed boolean DEFAULT false NOT NULL,
    last_step bigint DEFAULT 0 NOT NULL,
    recovery bytea[] DEFAULT '{}'::bytea[] NOT NULL,
    email boolean DEFAULT false NOT NULL,
    prefer text DEFAULT ''::text NOT NULL,
    CONSTRAINT two_steps_app CHECK (((NOT confirmed) OR (sealed_secret IS NOT NULL))),
    CONSTRAINT two_steps_prefer_check CHECK ((prefer = ANY (ARRAY[''::text, 'app'::text, 'passkey'::text, 'email'::text])))
);

-- area: projects
CREATE TABLE unread_starts (
    at timestamp with time zone DEFAULT now() NOT NULL
);

-- area: webhooks
CREATE TABLE webhook_deliveries (
    id uuid DEFAULT gen_random_uuid() NOT NULL,
    webhook_id uuid NOT NULL,
    activity_id bigint,
    event text NOT NULL,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    due_at timestamp with time zone DEFAULT now(),
    attempts integer DEFAULT 0 NOT NULL,
    status integer DEFAULT 0 NOT NULL,
    problem text DEFAULT ''::text NOT NULL,
    sent_at timestamp with time zone
);

-- area: webhooks
CREATE TABLE webhook_projects (
    webhook_id uuid NOT NULL,
    project_id uuid NOT NULL
);

-- area: wiki
CREATE TABLE wiki_draft_people (
    draft uuid NOT NULL,
    client bigint NOT NULL,
    person uuid NOT NULL,
    place text DEFAULT ''::text NOT NULL,
    seen_at timestamp with time zone DEFAULT now() NOT NULL,
    CONSTRAINT wiki_draft_people_place_check CHECK ((length(place) <= 2000))
);

-- area: wiki
CREATE TABLE wiki_draft_steps (
    id bigint NOT NULL,
    draft uuid NOT NULL,
    author uuid NOT NULL,
    data bytea NOT NULL,
    at timestamp with time zone DEFAULT now() NOT NULL
);

ALTER TABLE wiki_draft_steps ALTER COLUMN id ADD GENERATED BY DEFAULT AS IDENTITY (
    SEQUENCE NAME wiki_draft_steps_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1
);

-- area: wiki
CREATE TABLE wiki_drafts (
    id uuid DEFAULT gen_random_uuid() NOT NULL,
    page_id uuid NOT NULL,
    revision integer NOT NULL,
    published bigint DEFAULT 0 NOT NULL,
    started_at timestamp with time zone DEFAULT now() NOT NULL
);

-- area: wiki
CREATE TABLE wiki_files (
    id uuid NOT NULL,
    page_id uuid,
    file_name text NOT NULL,
    size_bytes bigint NOT NULL,
    uploaded_by uuid NOT NULL,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    media_type text NOT NULL,
    sha256 text NOT NULL,
    modified_ms bigint,
    version_of uuid NOT NULL,
    version integer DEFAULT 1 NOT NULL,
    CONSTRAINT wiki_files_file_name_check CHECK (((length(file_name) >= 1) AND (length(file_name) <= 200))),
    CONSTRAINT wiki_files_size_bytes_check CHECK ((size_bytes >= 0)),
    CONSTRAINT wiki_files_version_check CHECK ((version > 0))
);

-- area: wiki
CREATE TABLE wiki_pages (
    id uuid DEFAULT gen_random_uuid() NOT NULL,
    parent_id uuid,
    title text NOT NULL,
    body text DEFAULT ''::text NOT NULL,
    revision integer DEFAULT 1 NOT NULL,
    updated_by uuid NOT NULL,
    updated_at timestamp with time zone DEFAULT now() NOT NULL,
    deleted_at timestamp with time zone,
    deleted_by uuid,
    private_to uuid,
    created_by uuid,
    doc tsvector GENERATED ALWAYS AS ((setweight(to_tsvector('english'::regconfig, title), 'A'::"char") || to_tsvector('english'::regconfig, body))) STORED,
    CONSTRAINT wiki_pages_body_check CHECK ((length(body) <= 500000)),
    CONSTRAINT wiki_pages_title_check CHECK (((length(TRIM(BOTH FROM title)) >= 1) AND (length(TRIM(BOTH FROM title)) <= 200)))
);

-- area: wiki
CREATE TABLE wiki_versions (
    page_id uuid NOT NULL,
    revision integer NOT NULL,
    title text NOT NULL,
    body text NOT NULL,
    edited_by uuid NOT NULL,
    edited_at timestamp with time zone NOT NULL,
    private_to uuid
);

-- area: items
CREATE TABLE work_items (
    id uuid DEFAULT gen_random_uuid() NOT NULL,
    project_id uuid NOT NULL,
    number bigint NOT NULL,
    title text NOT NULL,
    state_id uuid NOT NULL,
    created_by uuid NOT NULL,
    completed_at timestamp with time zone,
    module_id uuid,
    cycle_id uuid,
    description text DEFAULT ''::text NOT NULL,
    priority text DEFAULT 'none'::text NOT NULL,
    snoozed_until timestamp with time zone,
    start_date date,
    due_date date,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    updated_at timestamp with time zone DEFAULT now() NOT NULL,
    archived_at timestamp with time zone,
    rank numeric NOT NULL,
    blocked boolean DEFAULT false NOT NULL,
    closed_at timestamp with time zone,
    CONSTRAINT work_item_dates CHECK ((start_date <= due_date)),
    CONSTRAINT work_items_priority_check CHECK ((priority = ANY (ARRAY['urgent'::text, 'high'::text, 'medium'::text, 'low'::text, 'none'::text]))),
    CONSTRAINT work_items_title_check CHECK (((length(title) >= 1) AND (length(title) <= 250)))
);

-- area: projects
CREATE TABLE workflow_label_defaults (
    default_key text NOT NULL,
    name text NOT NULL,
    color text NOT NULL,
    icon text NOT NULL,
    "position" integer NOT NULL
);

-- area: accounts
CREATE TABLE workspace_logos (
    name text NOT NULL,
    image bytea NOT NULL,
    type text NOT NULL,
    uploaded_at timestamp with time zone DEFAULT now() NOT NULL
);

-- The first rows.
INSERT INTO people (id, email, name, password_hash, active, username, machine, deleted_at, kind, password_allowed, time_zone) VALUES ('00000000-0000-4000-8000-000000000001', 'pilot@bot.invalid', 'Pilot', NULL, true, NULL, true, NULL, 'bot', true, '');
INSERT INTO people (id, email, name, password_hash, active, username, machine, deleted_at, kind, password_allowed, time_zone) VALUES ('00000000-0000-4000-8000-000000000002', 'imported@system.invalid', 'Imported', NULL, true, NULL, true, NULL, 'system', true, '');
INSERT INTO backup_runs (kind, started_at, finished_at, ok_at, error, detail, requested_at, notified_at) VALUES ('database', NULL, NULL, NULL, '', '', NULL, NULL);
INSERT INTO backup_runs (kind, started_at, finished_at, ok_at, error, detail, requested_at, notified_at) VALUES ('files', NULL, NULL, NULL, '', '', NULL, NULL);
INSERT INTO backup_settings (one, database_on, database_every_hours, keep_by, keep_days, keep_count, files_on, files_every_hours, files_same_storage, sealed_passphrase, changed_at) VALUES (true, false, 12, 'days', 14, 14, false, 12, true, NULL, now());
INSERT INTO roles (kind, id, name, about, fixed, "position") VALUES ('instance', 'root', 'Root', 'Everything, including sign-in methods and rules', true, 0);
INSERT INTO roles (kind, id, name, about, fixed, "position") VALUES ('instance', 'admin', 'Admin', 'People, settings and every project', false, 1);
INSERT INTO roles (kind, id, name, about, fixed, "position") VALUES ('instance', 'member', 'Member', 'The wiki, Pilot, and projects they are added to', false, 2);
INSERT INTO roles (kind, id, name, about, fixed, "position") VALUES ('instance', 'viewer', 'Viewer', 'Reads the wiki, and projects they are added to', false, 3);
INSERT INTO roles (kind, id, name, about, fixed, "position") VALUES ('project', 'admin', 'Project admin', 'Everything in the project', true, 0);
INSERT INTO roles (kind, id, name, about, fixed, "position") VALUES ('project', 'member', 'Member', 'Works on items and plans', false, 1);
INSERT INTO roles (kind, id, name, about, fixed, "position") VALUES ('project', 'viewer', 'Viewer', 'Only reads', false, 2);
INSERT INTO instance_settings (one, password_login, imported, setup_code, two_step_required, email_failure, email_failed_at, root_two_step, step_app, step_passkey, step_email, mcp, own_apps, calendar_links, name) VALUES (true, true, false, NULL, false, '', NULL, true, true, false, false, true, true, true, '');
INSERT INTO notification_providers (provider) VALUES ('slack');
INSERT INTO notification_providers (provider) VALUES ('web');
INSERT INTO notification_providers (provider) VALUES ('email');
INSERT INTO notification_providers (provider) VALUES ('inbox');
INSERT INTO notification_places (id, person_id, provider) OVERRIDING SYSTEM VALUE VALUES (1, NULL, 'inbox');
INSERT INTO notification_places (id, person_id, provider) OVERRIDING SYSTEM VALUE VALUES (2, NULL, 'slack');
INSERT INTO notification_places (id, person_id, provider) OVERRIDING SYSTEM VALUE VALUES (3, NULL, 'email');
INSERT INTO notification_places (id, person_id, provider) OVERRIDING SYSTEM VALUE VALUES (4, NULL, 'web');
INSERT INTO notification_types (kind, slack_default, inbox_default) VALUES ('priority', false, false);
INSERT INTO notification_types (kind, slack_default, inbox_default) VALUES ('start date', false, false);
INSERT INTO notification_types (kind, slack_default, inbox_default) VALUES ('label', false, false);
INSERT INTO notification_types (kind, slack_default, inbox_default) VALUES ('title', false, false);
INSERT INTO notification_types (kind, slack_default, inbox_default) VALUES ('description', false, false);
INSERT INTO notification_types (kind, slack_default, inbox_default) VALUES ('cycle', false, false);
INSERT INTO notification_types (kind, slack_default, inbox_default) VALUES ('module', false, false);
INSERT INTO notification_types (kind, slack_default, inbox_default) VALUES ('archive', false, false);
INSERT INTO notification_types (kind, slack_default, inbox_default) VALUES ('snooze', false, false);
INSERT INTO notification_types (kind, slack_default, inbox_default) VALUES ('assignment', true, true);
INSERT INTO notification_types (kind, slack_default, inbox_default) VALUES ('comment', true, true);
INSERT INTO notification_types (kind, slack_default, inbox_default) VALUES ('state', true, true);
INSERT INTO notification_types (kind, slack_default, inbox_default) VALUES ('assignee', false, true);
INSERT INTO notification_types (kind, slack_default, inbox_default) VALUES ('due date', false, true);
INSERT INTO notification_types (kind, slack_default, inbox_default) VALUES ('other', false, true);
INSERT INTO notification_types (kind, slack_default, inbox_default) VALUES ('mention', true, true);
INSERT INTO notification_types (kind, slack_default, inbox_default) VALUES ('unblocked', true, true);
INSERT INTO notification_types (kind, slack_default, inbox_default) VALUES ('reminder', true, true);
INSERT INTO notification_types (kind, slack_default, inbox_default) VALUES ('reaction', false, true);
INSERT INTO notification_rules (place_id, "position", every_minutes, events, priorities, relations, projects) VALUES (1, 0, 0, '{"mention watched","mention unwatched",assignment,reminder,unblocked,state,comment,assignee,"due date",other}', '{}', '{}', '{}');
INSERT INTO notification_rules (place_id, "position", every_minutes, events, priorities, relations, projects) VALUES (2, 0, 0, '{"mention watched","mention unwatched",assignment,reminder,unblocked,state,comment}', '{}', '{}', '{}');
INSERT INTO notification_rules (place_id, "position", every_minutes, events, priorities, relations, projects) VALUES (3, 0, 60, '{"mention watched","mention unwatched",assignment,reminder,unblocked,state,comment,assignee,"due date",archive,other,priority}', '{}', '{}', '{}');
INSERT INTO notification_rules (place_id, "position", every_minutes, events, priorities, relations, projects) VALUES (4, 0, 0, '{"mention watched","mention unwatched",reminder}', '{}', '{}', '{}');
INSERT INTO notification_rules (place_id, "position", every_minutes, events, priorities, relations, projects) VALUES (4, 1, 0, '{"mention watched","mention unwatched",assignment,reminder,unblocked,state,comment,assignee,"due date",archive,other}', '{}', '{watching}', '{}');
INSERT INTO notification_rules (place_id, "position", every_minutes, events, priorities, relations, projects) VALUES (4, 2, 0, '{"mention watched","mention unwatched",assignment,reminder,unblocked,state,comment,assignee,"due date",archive,other,priority}', '{urgent}', '{}', '{}');
INSERT INTO oauth_apps (id, kind, name, redirects, machine_id, ends_at, created_by, created_at, rights, owner) VALUES ('web', 'web', 'Web app', '{}', NULL, NULL, '', now(), '{}', NULL);
INSERT INTO role_permissions (kind, role, permission) VALUES ('instance', 'root', '*');
INSERT INTO role_permissions (kind, role, permission) VALUES ('instance', 'admin', 'people.manage');
INSERT INTO role_permissions (kind, role, permission) VALUES ('instance', 'admin', 'roles.manage');
INSERT INTO role_permissions (kind, role, permission) VALUES ('instance', 'admin', 'apps.manage');
INSERT INTO role_permissions (kind, role, permission) VALUES ('instance', 'admin', 'integrations.manage');
INSERT INTO role_permissions (kind, role, permission) VALUES ('instance', 'admin', 'ai.manage');
INSERT INTO role_permissions (kind, role, permission) VALUES ('instance', 'admin', 'ai.use');
INSERT INTO role_permissions (kind, role, permission) VALUES ('instance', 'admin', 'history.read');
INSERT INTO role_permissions (kind, role, permission) VALUES ('instance', 'admin', 'projects.create');
INSERT INTO role_permissions (kind, role, permission) VALUES ('instance', 'admin', 'wiki.read');
INSERT INTO role_permissions (kind, role, permission) VALUES ('instance', 'admin', 'wiki.write');
INSERT INTO role_permissions (kind, role, permission) VALUES ('instance', 'admin', 'wiki.manage');
INSERT INTO role_permissions (kind, role, permission) VALUES ('instance', 'admin', 'project.read');
INSERT INTO role_permissions (kind, role, permission) VALUES ('instance', 'admin', 'comments.write');
INSERT INTO role_permissions (kind, role, permission) VALUES ('instance', 'admin', 'items.write');
INSERT INTO role_permissions (kind, role, permission) VALUES ('instance', 'admin', 'project.manage');
INSERT INTO role_permissions (kind, role, permission) VALUES ('instance', 'admin', 'members.manage');
INSERT INTO role_permissions (kind, role, permission) VALUES ('instance', 'member', 'ai.use');
INSERT INTO role_permissions (kind, role, permission) VALUES ('instance', 'member', 'projects.create');
INSERT INTO role_permissions (kind, role, permission) VALUES ('instance', 'member', 'wiki.read');
INSERT INTO role_permissions (kind, role, permission) VALUES ('instance', 'member', 'wiki.write');
INSERT INTO role_permissions (kind, role, permission) VALUES ('instance', 'viewer', 'ai.use');
INSERT INTO role_permissions (kind, role, permission) VALUES ('instance', 'viewer', 'wiki.read');
INSERT INTO role_permissions (kind, role, permission) VALUES ('project', 'admin', 'project.read');
INSERT INTO role_permissions (kind, role, permission) VALUES ('project', 'admin', 'comments.write');
INSERT INTO role_permissions (kind, role, permission) VALUES ('project', 'admin', 'items.write');
INSERT INTO role_permissions (kind, role, permission) VALUES ('project', 'admin', 'project.manage');
INSERT INTO role_permissions (kind, role, permission) VALUES ('project', 'admin', 'members.manage');
INSERT INTO role_permissions (kind, role, permission) VALUES ('project', 'member', 'project.read');
INSERT INTO role_permissions (kind, role, permission) VALUES ('project', 'member', 'comments.write');
INSERT INTO role_permissions (kind, role, permission) VALUES ('project', 'member', 'items.write');
INSERT INTO role_permissions (kind, role, permission) VALUES ('project', 'viewer', 'project.read');
INSERT INTO role_permissions (kind, role, permission) VALUES ('instance', 'admin', 'mcp.use');
INSERT INTO role_permissions (kind, role, permission) VALUES ('instance', 'member', 'mcp.use');
INSERT INTO role_permissions (kind, role, permission) VALUES ('instance', 'admin', 'apps.create');
INSERT INTO role_permissions (kind, role, permission) VALUES ('instance', 'admin', 'repositories.manage');
INSERT INTO role_permissions (kind, role, permission) VALUES ('project', 'admin', 'repositories.manage');
INSERT INTO unread_starts (at) VALUES (now());
INSERT INTO workflow_label_defaults (default_key, name, color, icon, "position") VALUES ('triage', 'Triage', '#9333ea', 'inbox', 0);
INSERT INTO workflow_label_defaults (default_key, name, color, icon, "position") VALUES ('blocked', 'Blocked', '#dc2626', 'ban', 1);
INSERT INTO workflow_label_defaults (default_key, name, color, icon, "position") VALUES ('on_hold', 'On Hold', '#ea580c', 'pause', 2);
INSERT INTO workflow_label_defaults (default_key, name, color, icon, "position") VALUES ('needs_information', 'Needs Information', '#2563eb', 'question', 3);
INSERT INTO workflow_label_defaults (default_key, name, color, icon, "position") VALUES ('duplicate', 'Duplicate', '#64748b', 'copy', 5);
INSERT INTO workflow_label_defaults (default_key, name, color, icon, "position") VALUES ('features', 'Features', '#2563eb', 'star', 6);
INSERT INTO workflow_label_defaults (default_key, name, color, icon, "position") VALUES ('bug', 'Bug', '#dc2626', 'bug', 7);
INSERT INTO workflow_label_defaults (default_key, name, color, icon, "position") VALUES ('improvements', 'Improvements', '#16a34a', 'flag', 8);
INSERT INTO workflow_label_defaults (default_key, name, color, icon, "position") VALUES ('parked', 'Parked', '#0d9488', 'moon', 4);
SELECT setval('admin_notices_id_seq', 1, false);
SELECT setval('ai_messages_id_seq', 1, false);
SELECT setval('ai_ratings_id_seq', 1, false);
SELECT setval('ai_usage_id_seq', 1, false);
SELECT setval('code_host_objects_id_seq', 1, false);
SELECT setval('instance_history_id_seq', 1, false);
SELECT setval('item_activities_id_seq', 1, false);
SELECT setval('item_text_versions_id_seq', 1, false);
SELECT setval('notification_places_id_seq', 4, true);
SELECT setval('pilot_tool_calls_id_seq', 1, false);
SELECT setval('pilot_unclear_questions_id_seq', 1, false);
SELECT setval('sign_in_pauses_id_seq', 1, false);
SELECT setval('wiki_draft_steps_id_seq', 1, false);

ALTER TABLE ONLY account_keys
    ADD CONSTRAINT account_keys_person_id_key UNIQUE (person_id);

ALTER TABLE ONLY account_keys
    ADD CONSTRAINT account_keys_pkey PRIMARY KEY (id);

ALTER TABLE ONLY admin_notices
    ADD CONSTRAINT admin_notices_pkey PRIMARY KEY (id);

ALTER TABLE ONLY ai_chat_files
    ADD CONSTRAINT ai_chat_files_pkey PRIMARY KEY (id);

ALTER TABLE ONLY ai_chat_projects
    ADD CONSTRAINT ai_chat_projects_pkey PRIMARY KEY (chat_id, project_id);

ALTER TABLE ONLY ai_chats
    ADD CONSTRAINT ai_chats_pkey PRIMARY KEY (id);

ALTER TABLE ONLY ai_messages
    ADD CONSTRAINT ai_messages_pkey PRIMARY KEY (id);

ALTER TABLE ONLY ai_project_settings
    ADD CONSTRAINT ai_project_settings_pkey PRIMARY KEY (project_id);

ALTER TABLE ONLY ai_providers
    ADD CONSTRAINT ai_providers_pkey PRIMARY KEY (kind);

ALTER TABLE ONLY ai_ratings
    ADD CONSTRAINT ai_ratings_message_id_key UNIQUE (message_id);

ALTER TABLE ONLY ai_ratings
    ADD CONSTRAINT ai_ratings_pkey PRIMARY KEY (id);

ALTER TABLE ONLY ai_replies
    ADD CONSTRAINT ai_replies_answer_id_key UNIQUE (answer_id);

ALTER TABLE ONLY ai_replies
    ADD CONSTRAINT ai_replies_pkey PRIMARY KEY (question_id);

ALTER TABLE ONLY ai_settings
    ADD CONSTRAINT ai_settings_pkey PRIMARY KEY (one);

ALTER TABLE ONLY ai_suggestions
    ADD CONSTRAINT ai_suggestions_pkey PRIMARY KEY (id);

ALTER TABLE ONLY ai_summaries
    ADD CONSTRAINT ai_summaries_pkey PRIMARY KEY (item_id);

ALTER TABLE ONLY ai_usage
    ADD CONSTRAINT ai_usage_pkey PRIMARY KEY (id);

ALTER TABLE ONLY background_work
    ADD CONSTRAINT background_work_pkey PRIMARY KEY (name);

ALTER TABLE ONLY backup_runs
    ADD CONSTRAINT backup_runs_pkey PRIMARY KEY (kind);

ALTER TABLE ONLY backup_settings
    ADD CONSTRAINT backup_settings_pkey PRIMARY KEY (one);

ALTER TABLE ONLY backup_storages
    ADD CONSTRAINT backup_storages_pkey PRIMARY KEY (purpose);

ALTER TABLE ONLY browser_notification_windows
    ADD CONSTRAINT browser_notification_windows_pkey PRIMARY KEY (person_id);

ALTER TABLE ONLY calendar_links
    ADD CONSTRAINT calendar_links_pkey PRIMARY KEY (person_id);

ALTER TABLE ONLY calendar_links
    ADD CONSTRAINT calendar_links_token_hash_key UNIQUE (token_hash);

ALTER TABLE ONLY code_host_accounts
    ADD CONSTRAINT code_host_accounts_pkey PRIMARY KEY (host_id, person_id);

ALTER TABLE ONLY code_host_bots
    ADD CONSTRAINT code_host_bots_person_id_key UNIQUE (person_id);

ALTER TABLE ONLY code_host_deliveries
    ADD CONSTRAINT code_host_deliveries_pkey PRIMARY KEY (host_id, delivery);

ALTER TABLE ONLY code_host_objects
    ADD CONSTRAINT code_host_objects_host_repository_id_kind_ref_key UNIQUE (host, repository_id, kind, ref);

ALTER TABLE ONLY code_host_objects
    ADD CONSTRAINT code_host_objects_pkey PRIMARY KEY (id);

ALTER TABLE ONLY code_host_people
    ADD CONSTRAINT code_host_people_pkey PRIMARY KEY (site, person_id);

ALTER TABLE ONLY code_host_repositories
    ADD CONSTRAINT code_host_repositories_pkey PRIMARY KEY (host_id, repository_id);

ALTER TABLE ONLY code_host_sites
    ADD CONSTRAINT code_host_sites_pkey PRIMARY KEY (kind);

ALTER TABLE ONLY code_hosts
    ADD CONSTRAINT code_hosts_address_key UNIQUE (address);

ALTER TABLE ONLY code_hosts
    ADD CONSTRAINT code_hosts_pkey PRIMARY KEY (id);

ALTER TABLE ONLY comment_reactions
    ADD CONSTRAINT comment_reactions_pkey PRIMARY KEY (comment_id, person_id, emoji);

ALTER TABLE ONLY cycles
    ADD CONSTRAINT cycles_pkey PRIMARY KEY (id);

ALTER TABLE ONLY cycles
    ADD CONSTRAINT cycles_project_id_id_key UNIQUE (project_id, id);

ALTER TABLE ONLY cycles
    ADD CONSTRAINT cycles_project_id_name_key UNIQUE (project_id, name);

ALTER TABLE ONLY delivery_settings
    ADD CONSTRAINT delivery_settings_pkey PRIMARY KEY (one);

ALTER TABLE ONLY discarded_files
    ADD CONSTRAINT discarded_files_pkey PRIMARY KEY (id);

ALTER TABLE ONLY imported_comments
    ADD CONSTRAINT imported_comments_pkey PRIMARY KEY (item_id, source_id);

ALTER TABLE ONLY imported_items
    ADD CONSTRAINT imported_items_pkey PRIMARY KEY (project_id, source, site, source_key);

ALTER TABLE ONLY inbox_entries
    ADD CONSTRAINT inbox_entries_pkey PRIMARY KEY (recipient, activity_id);

ALTER TABLE ONLY inbox_queue
    ADD CONSTRAINT inbox_queue_pkey PRIMARY KEY (recipient, activity_id);

ALTER TABLE ONLY instance_history
    ADD CONSTRAINT instance_history_pkey PRIMARY KEY (id);

ALTER TABLE ONLY instance_settings
    ADD CONSTRAINT instance_settings_pkey PRIMARY KEY (one);

ALTER TABLE ONLY integration_errors
    ADD CONSTRAINT integration_errors_pkey PRIMARY KEY (integration);

ALTER TABLE ONLY item_activities
    ADD CONSTRAINT item_activities_pkey PRIMARY KEY (id);

ALTER TABLE ONLY item_assignees
    ADD CONSTRAINT item_assignees_pkey PRIMARY KEY (item_id, person_id);

ALTER TABLE ONLY item_attachments
    ADD CONSTRAINT item_attachments_pkey PRIMARY KEY (id);

ALTER TABLE ONLY item_code_links
    ADD CONSTRAINT item_code_links_pkey1 PRIMARY KEY (item_id, object_id);

ALTER TABLE ONLY item_comments
    ADD CONSTRAINT item_comments_pkey PRIMARY KEY (id);

ALTER TABLE ONLY item_field_values
    ADD CONSTRAINT item_field_values_pkey PRIMARY KEY (item_id, field_id);

ALTER TABLE ONLY item_former_keys
    ADD CONSTRAINT item_former_keys_pkey PRIMARY KEY (project_id, number);

ALTER TABLE ONLY item_imports
    ADD CONSTRAINT item_imports_pkey PRIMARY KEY (id);

ALTER TABLE ONLY item_labels
    ADD CONSTRAINT item_labels_pkey PRIMARY KEY (item_id, label_id);

ALTER TABLE ONLY item_links
    ADD CONSTRAINT item_links_item_id_url_key UNIQUE (item_id, url);

ALTER TABLE ONLY item_links
    ADD CONSTRAINT item_links_pkey PRIMARY KEY (id);

ALTER TABLE ONLY item_merge_rules
    ADD CONSTRAINT item_merge_rules_pkey PRIMARY KEY (item_id);

ALTER TABLE ONLY item_relations
    ADD CONSTRAINT item_relations_pkey PRIMARY KEY (id);

ALTER TABLE ONLY item_relations
    ADD CONSTRAINT item_relations_source_id_target_id_kind_key UNIQUE (source_id, target_id, kind);

ALTER TABLE ONLY item_reminders
    ADD CONSTRAINT item_reminders_pkey PRIMARY KEY (item_id, person_id, kind, due_on);

ALTER TABLE ONLY item_templates
    ADD CONSTRAINT item_templates_pkey PRIMARY KEY (id);

ALTER TABLE ONLY item_templates
    ADD CONSTRAINT item_templates_project_id_name_key UNIQUE (project_id, name);

ALTER TABLE ONLY item_text_version_files
    ADD CONSTRAINT item_text_version_files_pkey PRIMARY KEY (version_id, file_id);

ALTER TABLE ONLY item_text_versions
    ADD CONSTRAINT item_text_versions_pkey PRIMARY KEY (id);

ALTER TABLE ONLY item_watchers
    ADD CONSTRAINT item_watchers_pkey PRIMARY KEY (item_id, person_id);

ALTER TABLE ONLY labels
    ADD CONSTRAINT labels_pkey PRIMARY KEY (id);

ALTER TABLE ONLY labels
    ADD CONSTRAINT labels_project_id_default_key_key UNIQUE (project_id, default_key);

ALTER TABLE ONLY labels
    ADD CONSTRAINT labels_project_id_id_key UNIQUE (project_id, id);

ALTER TABLE ONLY labels
    ADD CONSTRAINT labels_project_id_name_key UNIQUE (project_id, name);

ALTER TABLE ONLY live_change_settings
    ADD CONSTRAINT live_change_settings_pkey PRIMARY KEY (person_id);

ALTER TABLE ONLY members
    ADD CONSTRAINT members_pkey PRIMARY KEY (person_id);

ALTER TABLE ONLY missing_backup_files
    ADD CONSTRAINT missing_backup_files_pkey PRIMARY KEY (key);

ALTER TABLE ONLY missing_files
    ADD CONSTRAINT missing_files_pkey PRIMARY KEY (id);

ALTER TABLE ONLY modules
    ADD CONSTRAINT modules_pkey PRIMARY KEY (id);

ALTER TABLE ONLY modules
    ADD CONSTRAINT modules_project_id_id_key UNIQUE (project_id, id);

ALTER TABLE ONLY modules
    ADD CONSTRAINT modules_project_id_name_key UNIQUE (project_id, name);

ALTER TABLE ONLY notification_accounts
    ADD CONSTRAINT notification_accounts_pkey PRIMARY KEY (person_id, provider);

ALTER TABLE ONLY notification_deliveries
    ADD CONSTRAINT notification_deliveries_pkey PRIMARY KEY (person_id, provider, activity_id);

ALTER TABLE ONLY notification_places
    ADD CONSTRAINT notification_places_person_id_provider_key UNIQUE NULLS NOT DISTINCT (person_id, provider);

ALTER TABLE ONLY notification_places
    ADD CONSTRAINT notification_places_pkey PRIMARY KEY (id);

ALTER TABLE ONLY notification_preferences
    ADD CONSTRAINT notification_preferences_pkey PRIMARY KEY (person_id, provider, kind);

ALTER TABLE ONLY notification_providers
    ADD CONSTRAINT notification_providers_pkey PRIMARY KEY (provider);

ALTER TABLE ONLY notification_rules
    ADD CONSTRAINT notification_rules_pkey PRIMARY KEY (place_id, "position");

ALTER TABLE ONLY notification_types
    ADD CONSTRAINT notification_types_pkey PRIMARY KEY (kind);

ALTER TABLE ONLY oauth_apps
    ADD CONSTRAINT oauth_apps_machine_id_key UNIQUE (machine_id);

ALTER TABLE ONLY oauth_apps
    ADD CONSTRAINT oauth_apps_pkey PRIMARY KEY (id);

ALTER TABLE ONLY oauth_codes
    ADD CONSTRAINT oauth_codes_pkey PRIMARY KEY (code_hash);

ALTER TABLE ONLY oauth_grants
    ADD CONSTRAINT oauth_grants_pkey PRIMARY KEY (id);

ALTER TABLE ONLY oauth_secrets
    ADD CONSTRAINT oauth_secrets_pkey PRIMARY KEY (hash);

ALTER TABLE ONLY oauth_tokens
    ADD CONSTRAINT oauth_tokens_pkey PRIMARY KEY (token_hash);

ALTER TABLE ONLY oidc_identities
    ADD CONSTRAINT oidc_identities_issuer_person_id_key UNIQUE (issuer, person_id);

ALTER TABLE ONLY oidc_identities
    ADD CONSTRAINT oidc_identities_pkey PRIMARY KEY (issuer, subject);

ALTER TABLE ONLY passkeys
    ADD CONSTRAINT passkeys_credential_id_key UNIQUE (credential_id);

ALTER TABLE ONLY passkeys
    ADD CONSTRAINT passkeys_pkey PRIMARY KEY (id);

ALTER TABLE ONLY password_links
    ADD CONSTRAINT password_links_pkey PRIMARY KEY (token_hash);

ALTER TABLE ONLY pending_sign_in_links
    ADD CONSTRAINT pending_sign_in_links_pkey PRIMARY KEY (token_hash);

ALTER TABLE ONLY people
    ADD CONSTRAINT people_email_key UNIQUE (email);

ALTER TABLE ONLY people
    ADD CONSTRAINT people_pkey PRIMARY KEY (id);

ALTER TABLE ONLY people
    ADD CONSTRAINT people_username_key UNIQUE (username);

ALTER TABLE ONLY pilot_connection_access
    ADD CONSTRAINT pilot_connection_access_connection_id_role_person_id_key UNIQUE NULLS NOT DISTINCT (connection_id, role, person_id);

ALTER TABLE ONLY pilot_connection_accounts
    ADD CONSTRAINT pilot_connection_accounts_pkey PRIMARY KEY (connection_id, person_id);

ALTER TABLE ONLY pilot_connection_projects
    ADD CONSTRAINT pilot_connection_projects_pkey PRIMARY KEY (connection_id, project_id);

ALTER TABLE ONLY pilot_connection_states
    ADD CONSTRAINT pilot_connection_states_pkey PRIMARY KEY (state_hash);

ALTER TABLE ONLY pilot_connection_tool_access
    ADD CONSTRAINT pilot_connection_tool_access_pkey PRIMARY KEY (connection_id, tool, role);

ALTER TABLE ONLY pilot_connections
    ADD CONSTRAINT pilot_connections_pkey PRIMARY KEY (id);

ALTER TABLE ONLY pilot_counts
    ADD CONSTRAINT pilot_counts_pkey PRIMARY KEY (day, topic, name);

ALTER TABLE ONLY pilot_tool_calls
    ADD CONSTRAINT pilot_tool_calls_pkey PRIMARY KEY (id);

ALTER TABLE ONLY pilot_unclear_questions
    ADD CONSTRAINT pilot_unclear_questions_pkey PRIMARY KEY (id);

ALTER TABLE ONLY project_counters
    ADD CONSTRAINT project_counters_pkey PRIMARY KEY (project_id);

ALTER TABLE ONLY project_field_options
    ADD CONSTRAINT project_field_options_pkey PRIMARY KEY (id);

ALTER TABLE ONLY project_fields
    ADD CONSTRAINT project_fields_pkey PRIMARY KEY (id);

ALTER TABLE ONLY project_fields
    ADD CONSTRAINT project_fields_project_id_id_key UNIQUE (project_id, id);

ALTER TABLE ONLY work_items
    ADD CONSTRAINT project_item_identity UNIQUE (project_id, id);

ALTER TABLE ONLY project_members
    ADD CONSTRAINT project_members_pkey PRIMARY KEY (project_id, person_id);

ALTER TABLE ONLY project_repositories
    ADD CONSTRAINT project_repositories_pkey PRIMARY KEY (project_id, host, repository_id);

ALTER TABLE ONLY project_states
    ADD CONSTRAINT project_state_identity UNIQUE (project_id, id);

ALTER TABLE ONLY project_states
    ADD CONSTRAINT project_states_pkey PRIMARY KEY (id);

ALTER TABLE ONLY project_states
    ADD CONSTRAINT project_states_project_id_name_key UNIQUE (project_id, name);

ALTER TABLE ONLY projects
    ADD CONSTRAINT projects_key_key UNIQUE (key);

ALTER TABLE ONLY projects
    ADD CONSTRAINT projects_pkey PRIMARY KEY (id);

ALTER TABLE ONLY push_devices
    ADD CONSTRAINT push_devices_endpoint_hash_key UNIQUE (endpoint_hash);

ALTER TABLE ONLY push_devices
    ADD CONSTRAINT push_devices_pkey PRIMARY KEY (grant_id);

ALTER TABLE ONLY quiet_hours
    ADD CONSTRAINT quiet_hours_pkey PRIMARY KEY (person_id);

ALTER TABLE ONLY retired_triage_states
    ADD CONSTRAINT retired_triage_states_pkey PRIMARY KEY (id);

ALTER TABLE ONLY retired_workflow_states
    ADD CONSTRAINT retired_workflow_states_pkey PRIMARY KEY (id);

ALTER TABLE ONLY role_permissions
    ADD CONSTRAINT role_permissions_pkey PRIMARY KEY (kind, role, permission);

ALTER TABLE ONLY roles
    ADD CONSTRAINT roles_pkey PRIMARY KEY (kind, id);

ALTER TABLE ONLY saved_view_choices
    ADD CONSTRAINT saved_view_choices_pkey PRIMARY KEY (project_id, person_id);

ALTER TABLE ONLY saved_views
    ADD CONSTRAINT saved_views_pkey PRIMARY KEY (id);

ALTER TABLE ONLY saved_views
    ADD CONSTRAINT saved_views_project_id_owner_id_name_key UNIQUE (project_id, owner_id, name);

ALTER TABLE ONLY seen_changes
    ADD CONSTRAINT seen_changes_pkey PRIMARY KEY (person_id, activity_id);

ALTER TABLE ONLY sign_in_attempts
    ADD CONSTRAINT sign_in_attempts_pkey PRIMARY KEY (key);

ALTER TABLE ONLY sign_in_pauses
    ADD CONSTRAINT sign_in_pauses_pkey PRIMARY KEY (id);

ALTER TABLE ONLY sign_in_providers
    ADD CONSTRAINT sign_in_providers_issuer_key UNIQUE (issuer);

ALTER TABLE ONLY sign_in_providers
    ADD CONSTRAINT sign_in_providers_pkey PRIMARY KEY (id);

ALTER TABLE ONLY sign_in_roles
    ADD CONSTRAINT sign_in_roles_pkey PRIMARY KEY (provider_id, value);

ALTER TABLE ONLY sign_in_steps
    ADD CONSTRAINT sign_in_steps_pkey PRIMARY KEY (token_hash);

ALTER TABLE ONLY two_step_challenges
    ADD CONSTRAINT two_step_challenges_pkey PRIMARY KEY (person_id, kind);

ALTER TABLE ONLY two_steps
    ADD CONSTRAINT two_steps_person_id_key UNIQUE (person_id);

ALTER TABLE ONLY webhook_deliveries
    ADD CONSTRAINT webhook_deliveries_pkey PRIMARY KEY (id);

ALTER TABLE ONLY webhook_projects
    ADD CONSTRAINT webhook_projects_pkey PRIMARY KEY (webhook_id, project_id);

ALTER TABLE ONLY webhooks
    ADD CONSTRAINT webhooks_pkey PRIMARY KEY (id);

ALTER TABLE ONLY wiki_draft_people
    ADD CONSTRAINT wiki_draft_people_pkey PRIMARY KEY (draft, client);

ALTER TABLE ONLY wiki_draft_steps
    ADD CONSTRAINT wiki_draft_steps_pkey PRIMARY KEY (id);

ALTER TABLE ONLY wiki_drafts
    ADD CONSTRAINT wiki_drafts_page_id_key UNIQUE (page_id);

ALTER TABLE ONLY wiki_drafts
    ADD CONSTRAINT wiki_drafts_pkey PRIMARY KEY (id);

ALTER TABLE ONLY wiki_files
    ADD CONSTRAINT wiki_files_pkey PRIMARY KEY (id);

ALTER TABLE ONLY wiki_pages
    ADD CONSTRAINT wiki_pages_pkey PRIMARY KEY (id);

ALTER TABLE ONLY wiki_versions
    ADD CONSTRAINT wiki_versions_pkey PRIMARY KEY (page_id, revision);

ALTER TABLE ONLY work_items
    ADD CONSTRAINT work_items_pkey PRIMARY KEY (id);

ALTER TABLE ONLY work_items
    ADD CONSTRAINT work_items_project_id_number_key UNIQUE (project_id, number);

ALTER TABLE ONLY workflow_label_defaults
    ADD CONSTRAINT workflow_label_defaults_pkey PRIMARY KEY (default_key);

ALTER TABLE ONLY workspace_logos
    ADD CONSTRAINT workspace_logos_pkey PRIMARY KEY (name);

CREATE UNIQUE INDEX admin_notices_open ON admin_notices USING btree (kind) WHERE (dismissed_at IS NULL);

CREATE INDEX ai_chat_files_chat ON ai_chat_files USING btree (chat_id);

CREATE INDEX ai_chats_owner ON ai_chats USING btree (person_id, used_at DESC);

CREATE INDEX ai_chats_used ON ai_chats USING btree (used_at);

CREATE INDEX ai_messages_chat ON ai_messages USING btree (chat_id, id);

CREATE INDEX ai_ratings_created ON ai_ratings USING btree (created_at);

CREATE INDEX ai_replies_chat ON ai_replies USING btree (chat_id);

CREATE INDEX ai_replies_item ON ai_replies USING btree (item_id);

CREATE INDEX ai_suggestions_chat ON ai_suggestions USING btree (chat_id, created_at, call_id, "position");

CREATE INDEX ai_suggestions_item ON ai_suggestions USING btree (item_id);

CREATE INDEX ai_suggestions_project ON ai_suggestions USING btree (project_id);

CREATE INDEX ai_usage_period ON ai_usage USING btree (created_at);

CREATE INDEX chat_notifications_due ON notification_deliveries USING btree (due_at);

CREATE UNIQUE INDEX code_host_bots_current ON code_host_bots USING btree (host) WHERE (retired_at IS NULL);

CREATE INDEX code_host_deliveries_received_at ON code_host_deliveries USING btree (received_at);

CREATE UNIQUE INDEX code_host_objects_number ON code_host_objects USING btree (host, repository_id, number) WHERE (number IS NOT NULL);

CREATE UNIQUE INDEX code_hosts_app_kind ON code_hosts USING btree (kind) WHERE app;

CREATE INDEX imported_items_item ON imported_items USING btree (item_id);

CREATE INDEX inbox_entries_activity ON inbox_entries USING btree (activity_id);

CREATE INDEX inbox_entries_first_activity ON inbox_entries USING btree (first_activity_id) WHERE (first_activity_id IS NOT NULL);

CREATE INDEX inbox_queue_ready ON inbox_queue USING btree (ready_at);

CREATE INDEX item_activities_at ON item_activities USING btree (at);

CREATE INDEX item_activities_code_object ON item_activities USING btree (code_object_id) WHERE (code_object_id IS NOT NULL);

CREATE INDEX item_activities_comment ON item_activities USING btree (comment_id) WHERE (comment_id IS NOT NULL);

CREATE INDEX item_activities_comments ON item_activities USING btree (item_id) WHERE (field = 'comment'::text);

CREATE INDEX item_activities_latest ON item_activities USING btree (item_id, at DESC, id DESC);

CREATE INDEX item_assignees_person ON item_assignees USING btree (person_id);

CREATE INDEX item_attachments_comment ON item_attachments USING btree (comment_id) WHERE (comment_id IS NOT NULL);

CREATE INDEX item_attachments_draft ON item_attachments USING btree (created_at) WHERE draft;

CREATE INDEX item_attachments_item ON item_attachments USING btree (item_id);

CREATE INDEX item_code_links_object ON item_code_links USING btree (object_id);

CREATE INDEX item_comments_item ON item_comments USING btree (item_id) WHERE (deleted_at IS NULL);

CREATE INDEX item_comments_replies ON item_comments USING btree (reply_to) WHERE (reply_to IS NOT NULL);

CREATE INDEX item_comments_words ON item_comments USING gin (to_tsvector('english'::regconfig, body)) WHERE (deleted_at IS NULL);

CREATE INDEX item_field_values_field ON item_field_values USING btree (project_id, field_id);

CREATE INDEX item_former_keys_item ON item_former_keys USING btree (item_id);

CREATE UNIQUE INDEX item_imports_one_at_a_time ON item_imports USING btree (project_id) WHERE (phase = ANY (ARRAY['fetching'::text, 'mapping'::text, 'importing'::text]));

CREATE INDEX item_imports_project ON item_imports USING btree (project_id, started_at DESC);

CREATE INDEX item_labels_label ON item_labels USING btree (label_id);

CREATE INDEX item_merge_rules_set_by ON item_merge_rules USING btree (set_by);

CREATE INDEX item_relations_target ON item_relations USING btree (target_id);

CREATE INDEX item_text_version_files_file ON item_text_version_files USING btree (file_id);

CREATE INDEX item_text_versions_comment ON item_text_versions USING btree (comment_id) WHERE (comment_id IS NOT NULL);

CREATE UNIQUE INDEX item_text_versions_text ON item_text_versions USING btree (item_id, comment_id, version) NULLS NOT DISTINCT;

CREATE UNIQUE INDEX members_machine_role ON members USING btree (role) WHERE (role_kind = 'machine'::text);

CREATE INDEX notification_deliveries_entry ON notification_deliveries USING btree (person_id, activity_id);

CREATE INDEX notification_due ON notification_deliveries USING btree (provider, due_at);

CREATE INDEX oauth_apps_owner ON oauth_apps USING btree (owner);

CREATE INDEX oauth_grants_app ON oauth_grants USING btree (app_id);

CREATE INDEX oauth_grants_person ON oauth_grants USING btree (person_id);

CREATE INDEX oauth_grants_provider ON oauth_grants USING btree (provider_id, provider_session) WHERE (provider_id IS NOT NULL);

CREATE INDEX oauth_secrets_app ON oauth_secrets USING btree (app_id);

CREATE INDEX oauth_tokens_grant ON oauth_tokens USING btree (grant_id);

CREATE INDEX passkeys_person ON passkeys USING btree (person_id);

CREATE INDEX pending_sign_in_links_expires ON pending_sign_in_links USING btree (expires_at);

CREATE UNIQUE INDEX pilot_connections_name ON pilot_connections USING btree (lower(name));

CREATE INDEX pilot_tool_calls_connection ON pilot_tool_calls USING btree (connection_id, id DESC);

CREATE INDEX pilot_unclear_questions_time ON pilot_unclear_questions USING btree (created_at);

CREATE UNIQUE INDEX project_field_options_name ON project_field_options USING btree (field_id, lower(name));

CREATE UNIQUE INDEX project_fields_name ON project_fields USING btree (project_id, lower(name));

CREATE INDEX project_repositories_source_idx ON project_repositories USING btree (host, repository_id);

CREATE INDEX push_recipient ON push_devices USING btree (person_id);

CREATE UNIQUE INDEX roles_name ON roles USING btree (kind, lower(name));

CREATE UNIQUE INDEX saved_views_project_default ON saved_views USING btree (project_id) WHERE project_default;

CREATE UNIQUE INDEX saved_views_slug ON saved_views USING btree (project_id, slug);

CREATE INDEX seen_changes_at ON seen_changes USING btree (at);

CREATE INDEX webhook_deliveries_activity ON webhook_deliveries USING btree (activity_id);

CREATE INDEX webhook_deliveries_due ON webhook_deliveries USING btree (due_at) WHERE (due_at IS NOT NULL);

CREATE INDEX webhook_deliveries_latest ON webhook_deliveries USING btree (webhook_id, created_at DESC);

CREATE INDEX wiki_draft_steps_draft ON wiki_draft_steps USING btree (draft, id);

CREATE INDEX wiki_files_draft ON wiki_files USING btree (created_at) WHERE (page_id IS NULL);

CREATE INDEX wiki_files_page ON wiki_files USING btree (page_id);

CREATE INDEX wiki_files_versions ON wiki_files USING btree (version_of);

CREATE INDEX wiki_pages_doc ON wiki_pages USING gin (doc) WHERE (deleted_at IS NULL);

CREATE INDEX wiki_pages_private ON wiki_pages USING btree (private_to) WHERE (private_to IS NOT NULL);

CREATE UNIQUE INDEX work_item_single_parent ON item_relations USING btree (source_id) WHERE (kind = 'parent'::text);

CREATE INDEX work_items_board ON work_items USING btree (project_id, closed_at, state_id) WHERE (archived_at IS NULL);

CREATE INDEX work_items_closed_page ON work_items USING btree (state_id, closed_at DESC, number DESC) WHERE ((archived_at IS NULL) AND (closed_at IS NOT NULL));

CREATE INDEX work_items_rank ON work_items USING btree (project_id, rank);

CREATE INDEX work_items_words ON work_items USING gin (to_tsvector('english'::regconfig, ((title || ' '::text) || description)));

CREATE TRIGGER ai_chat_files_discard AFTER DELETE ON ai_chat_files FOR EACH ROW EXECUTE FUNCTION ai_chat_files_discard();

CREATE TRIGGER announce_delete AFTER DELETE ON comment_reactions REFERENCING OLD TABLE AS changed FOR EACH STATEMENT EXECUTE FUNCTION reactions_changed();

CREATE TRIGGER announce_delete AFTER DELETE ON cycles REFERENCING OLD TABLE AS changed FOR EACH STATEMENT EXECUTE FUNCTION projects_changed();

CREATE TRIGGER announce_delete AFTER DELETE ON item_activities REFERENCING OLD TABLE AS changed FOR EACH STATEMENT EXECUTE FUNCTION items_changed();

CREATE TRIGGER announce_delete AFTER DELETE ON item_assignees REFERENCING OLD TABLE AS changed FOR EACH STATEMENT EXECUTE FUNCTION items_changed();

CREATE TRIGGER announce_delete AFTER DELETE ON item_attachments REFERENCING OLD TABLE AS changed FOR EACH STATEMENT EXECUTE FUNCTION items_changed();

CREATE TRIGGER announce_delete AFTER DELETE ON item_code_links REFERENCING OLD TABLE AS changed FOR EACH STATEMENT EXECUTE FUNCTION items_changed();

CREATE TRIGGER announce_delete AFTER DELETE ON item_labels REFERENCING OLD TABLE AS changed FOR EACH STATEMENT EXECUTE FUNCTION items_changed();

CREATE TRIGGER announce_delete AFTER DELETE ON item_links REFERENCING OLD TABLE AS changed FOR EACH STATEMENT EXECUTE FUNCTION items_changed();

CREATE TRIGGER announce_delete AFTER DELETE ON item_merge_rules REFERENCING OLD TABLE AS changed FOR EACH STATEMENT EXECUTE FUNCTION items_changed();

CREATE TRIGGER announce_delete AFTER DELETE ON item_relations REFERENCING OLD TABLE AS changed FOR EACH STATEMENT EXECUTE FUNCTION projects_changed();

CREATE TRIGGER announce_delete AFTER DELETE ON labels REFERENCING OLD TABLE AS changed FOR EACH STATEMENT EXECUTE FUNCTION projects_changed();

CREATE TRIGGER announce_delete AFTER DELETE ON modules REFERENCING OLD TABLE AS changed FOR EACH STATEMENT EXECUTE FUNCTION projects_changed();

CREATE TRIGGER announce_delete AFTER DELETE ON project_fields REFERENCING OLD TABLE AS changed FOR EACH STATEMENT EXECUTE FUNCTION projects_changed();

CREATE TRIGGER announce_delete AFTER DELETE ON project_members REFERENCING OLD TABLE AS changed FOR EACH STATEMENT EXECUTE FUNCTION projects_changed();

CREATE TRIGGER announce_delete AFTER DELETE ON project_states REFERENCING OLD TABLE AS changed FOR EACH STATEMENT EXECUTE FUNCTION projects_changed();

CREATE TRIGGER announce_delete AFTER DELETE ON work_items REFERENCING OLD TABLE AS changed FOR EACH STATEMENT EXECUTE FUNCTION projects_changed();

CREATE TRIGGER announce_insert AFTER INSERT ON ai_replies REFERENCING NEW TABLE AS changed FOR EACH STATEMENT EXECUTE FUNCTION items_changed();

CREATE TRIGGER announce_insert AFTER INSERT ON comment_reactions REFERENCING NEW TABLE AS changed FOR EACH STATEMENT EXECUTE FUNCTION reactions_changed();

CREATE TRIGGER announce_insert AFTER INSERT ON cycles REFERENCING NEW TABLE AS changed FOR EACH STATEMENT EXECUTE FUNCTION projects_changed();

CREATE TRIGGER announce_insert AFTER INSERT ON item_activities REFERENCING NEW TABLE AS changed FOR EACH STATEMENT EXECUTE FUNCTION items_changed();

CREATE TRIGGER announce_insert AFTER INSERT ON item_assignees REFERENCING NEW TABLE AS changed FOR EACH STATEMENT EXECUTE FUNCTION items_changed();

CREATE TRIGGER announce_insert AFTER INSERT ON item_attachments REFERENCING NEW TABLE AS changed FOR EACH STATEMENT EXECUTE FUNCTION items_changed();

CREATE TRIGGER announce_insert AFTER INSERT ON item_code_links REFERENCING NEW TABLE AS changed FOR EACH STATEMENT EXECUTE FUNCTION items_changed();

CREATE TRIGGER announce_insert AFTER INSERT ON item_labels REFERENCING NEW TABLE AS changed FOR EACH STATEMENT EXECUTE FUNCTION items_changed();

CREATE TRIGGER announce_insert AFTER INSERT ON item_links REFERENCING NEW TABLE AS changed FOR EACH STATEMENT EXECUTE FUNCTION items_changed();

CREATE TRIGGER announce_insert AFTER INSERT ON item_merge_rules REFERENCING NEW TABLE AS changed FOR EACH STATEMENT EXECUTE FUNCTION items_changed();

CREATE TRIGGER announce_insert AFTER INSERT ON item_relations REFERENCING NEW TABLE AS changed FOR EACH STATEMENT EXECUTE FUNCTION projects_changed();

CREATE TRIGGER announce_insert AFTER INSERT ON labels REFERENCING NEW TABLE AS changed FOR EACH STATEMENT EXECUTE FUNCTION projects_changed();

CREATE TRIGGER announce_insert AFTER INSERT ON modules REFERENCING NEW TABLE AS changed FOR EACH STATEMENT EXECUTE FUNCTION projects_changed();

CREATE TRIGGER announce_insert AFTER INSERT ON project_fields REFERENCING NEW TABLE AS changed FOR EACH STATEMENT EXECUTE FUNCTION projects_changed();

CREATE TRIGGER announce_insert AFTER INSERT ON project_members REFERENCING NEW TABLE AS changed FOR EACH STATEMENT EXECUTE FUNCTION projects_changed();

CREATE TRIGGER announce_insert AFTER INSERT ON project_states REFERENCING NEW TABLE AS changed FOR EACH STATEMENT EXECUTE FUNCTION projects_changed();

CREATE TRIGGER announce_insert AFTER INSERT ON work_items REFERENCING NEW TABLE AS changed FOR EACH STATEMENT EXECUTE FUNCTION projects_changed();

CREATE TRIGGER announce_update AFTER UPDATE ON ai_replies REFERENCING NEW TABLE AS changed FOR EACH STATEMENT EXECUTE FUNCTION items_changed();

CREATE TRIGGER announce_update AFTER UPDATE ON cycles REFERENCING NEW TABLE AS changed FOR EACH STATEMENT EXECUTE FUNCTION projects_changed();

CREATE TRIGGER announce_update AFTER UPDATE ON item_activities REFERENCING NEW TABLE AS changed FOR EACH STATEMENT EXECUTE FUNCTION items_changed();

CREATE TRIGGER announce_update AFTER UPDATE ON item_assignees REFERENCING NEW TABLE AS changed FOR EACH STATEMENT EXECUTE FUNCTION items_changed();

CREATE TRIGGER announce_update AFTER UPDATE ON item_attachments REFERENCING NEW TABLE AS changed FOR EACH STATEMENT EXECUTE FUNCTION items_changed();

CREATE TRIGGER announce_update AFTER UPDATE ON item_code_links REFERENCING NEW TABLE AS changed FOR EACH STATEMENT EXECUTE FUNCTION items_changed();

CREATE TRIGGER announce_update AFTER UPDATE ON item_labels REFERENCING NEW TABLE AS changed FOR EACH STATEMENT EXECUTE FUNCTION items_changed();

CREATE TRIGGER announce_update AFTER UPDATE ON item_links REFERENCING NEW TABLE AS changed FOR EACH STATEMENT EXECUTE FUNCTION items_changed();

CREATE TRIGGER announce_update AFTER UPDATE ON item_merge_rules REFERENCING NEW TABLE AS changed FOR EACH STATEMENT EXECUTE FUNCTION items_changed();

CREATE TRIGGER announce_update AFTER UPDATE ON item_relations REFERENCING NEW TABLE AS changed FOR EACH STATEMENT EXECUTE FUNCTION projects_changed();

CREATE TRIGGER announce_update AFTER UPDATE ON labels REFERENCING NEW TABLE AS changed FOR EACH STATEMENT EXECUTE FUNCTION projects_changed();

CREATE TRIGGER announce_update AFTER UPDATE ON modules REFERENCING NEW TABLE AS changed FOR EACH STATEMENT EXECUTE FUNCTION projects_changed();

CREATE TRIGGER announce_update AFTER UPDATE ON project_fields REFERENCING NEW TABLE AS changed FOR EACH STATEMENT EXECUTE FUNCTION projects_changed();

CREATE TRIGGER announce_update AFTER UPDATE ON project_members REFERENCING NEW TABLE AS changed FOR EACH STATEMENT EXECUTE FUNCTION projects_changed();

CREATE TRIGGER announce_update AFTER UPDATE ON project_states REFERENCING NEW TABLE AS changed FOR EACH STATEMENT EXECUTE FUNCTION projects_changed();

CREATE TRIGGER announce_update AFTER UPDATE ON work_items REFERENCING NEW TABLE AS changed FOR EACH STATEMENT EXECUTE FUNCTION projects_changed();

CREATE TRIGGER assign_people_only BEFORE INSERT ON item_assignees FOR EACH ROW EXECUTE FUNCTION people_only();

CREATE TRIGGER blocker_changed AFTER INSERT ON item_activities FOR EACH ROW WHEN ((new.field = ANY (ARRAY['state'::text, 'archive'::text]))) EXECUTE FUNCTION blocker_changed();

CREATE TRIGGER count_decision AFTER UPDATE OF status ON ai_suggestions FOR EACH ROW WHEN ((old.status IS DISTINCT FROM new.status)) EXECUTE FUNCTION count_suggestion();

CREATE TRIGGER count_suggestion AFTER INSERT ON ai_suggestions FOR EACH ROW EXECUTE FUNCTION count_suggestion();

CREATE TRIGGER default_state_aliases BEFORE INSERT ON project_states FOR EACH ROW EXECUTE FUNCTION seed_state_aliases();

CREATE TRIGGER fan_out_inbox AFTER INSERT ON inbox_entries FOR EACH ROW EXECUTE FUNCTION fan_out_inbox();

CREATE TRIGGER find_mentions BEFORE INSERT OR UPDATE OF new_value ON item_activities FOR EACH ROW EXECUTE FUNCTION find_mentions();

CREATE TRIGGER forget_code_host AFTER DELETE ON code_hosts FOR EACH ROW EXECUTE FUNCTION forget_code_host();

CREATE TRIGGER inbox_people_only BEFORE INSERT ON inbox_entries FOR EACH ROW EXECUTE FUNCTION people_only();

CREATE TRIGGER inbox_shown BEFORE INSERT ON inbox_entries FOR EACH ROW EXECUTE FUNCTION inbox_shown();

CREATE TRIGGER item_closed_at BEFORE INSERT OR UPDATE OF state_id, completed_at ON work_items FOR EACH ROW EXECUTE FUNCTION item_closed_at();

CREATE TRIGGER keep_app_host AFTER INSERT OR UPDATE OF address ON code_host_sites FOR EACH ROW EXECUTE FUNCTION keep_app_host();

CREATE TRIGGER keep_known_time_zone BEFORE INSERT OR UPDATE OF time_zone ON people FOR EACH ROW EXECUTE FUNCTION keep_known_time_zone();

CREATE TRIGGER keep_wiki_files AFTER INSERT OR UPDATE OF body ON wiki_pages FOR EACH ROW WHEN ((strpos(new.body, '](file:'::text) > 0)) EXECUTE FUNCTION keep_wiki_files();

CREATE TRIGGER keep_wiki_version AFTER INSERT OR UPDATE OF revision, private_to ON wiki_pages FOR EACH ROW EXECUTE FUNCTION keep_wiki_version();

CREATE TRIGGER keys_changed AFTER INSERT OR DELETE OR UPDATE OF secret_hash, expires_at, person_id ON account_keys FOR EACH STATEMENT EXECUTE FUNCTION keys_changed();

CREATE TRIGGER keys_changed AFTER INSERT OR DELETE OR UPDATE ON members FOR EACH STATEMENT EXECUTE FUNCTION keys_changed();

CREATE TRIGGER keys_changed AFTER UPDATE OF active, deleted_at, name ON people FOR EACH STATEMENT EXECUTE FUNCTION keys_changed();

CREATE TRIGGER keys_changed AFTER INSERT OR DELETE OR UPDATE ON role_permissions FOR EACH STATEMENT EXECUTE FUNCTION keys_changed();

CREATE TRIGGER mark_alerted AFTER UPDATE OF attempts ON notification_deliveries FOR EACH ROW WHEN (((old.attempts = 0) AND (new.attempts > 0))) EXECUTE FUNCTION mark_alerted();

CREATE TRIGGER member_role_kind BEFORE INSERT OR UPDATE ON members FOR EACH ROW EXECUTE FUNCTION member_role_kind();

CREATE TRIGGER notify_edited_mention AFTER UPDATE OF mentions ON item_activities FOR EACH ROW WHEN ((old.mentions IS DISTINCT FROM new.mentions)) EXECUTE FUNCTION notify_edited_mention();

CREATE TRIGGER notify_item AFTER INSERT ON item_activities FOR EACH ROW WHEN (((new.field <> ALL (ARRAY['reminder'::text, 'code'::text, 'comment deleted'::text, 'comment edited'::text])) AND (new.via <> ALL (ARRAY['import'::text, 'restore'::text])))) EXECUTE FUNCTION notify_item();

CREATE TRIGGER number_wiki_file BEFORE INSERT OR UPDATE OF page_id ON wiki_files FOR EACH ROW EXECUTE FUNCTION number_wiki_file();

CREATE TRIGGER queue_webhooks AFTER INSERT ON item_activities FOR EACH ROW WHEN (((new.field <> ALL (ARRAY['reminder'::text, 'code'::text, 'comment deleted'::text, 'comment edited'::text])) AND (new.via <> ALL (ARRAY['import'::text, 'restore'::text])))) EXECUTE FUNCTION queue_webhooks();

CREATE TRIGGER rank_item BEFORE INSERT ON work_items FOR EACH ROW EXECUTE FUNCTION rank_item();

CREATE TRIGGER relation_scope BEFORE INSERT OR UPDATE ON item_relations FOR EACH ROW EXECUTE FUNCTION relation_scope();

CREATE TRIGGER retire_app_host_bot AFTER DELETE ON code_host_sites FOR EACH ROW EXECUTE FUNCTION retire_app_host_bot();

CREATE TRIGGER saved_view_slug BEFORE INSERT OR UPDATE ON saved_views FOR EACH ROW EXECUTE FUNCTION saved_view_slug();

CREATE TRIGGER schedule_delivery BEFORE INSERT ON notification_deliveries FOR EACH ROW EXECUTE FUNCTION schedule_delivery();

CREATE TRIGGER seed_project_view AFTER INSERT ON project_states REFERENCING NEW TABLE AS added FOR EACH STATEMENT EXECUTE FUNCTION seed_project_views();

CREATE TRIGGER touch_item AFTER INSERT ON item_activities FOR EACH ROW WHEN ((new.field <> ALL (ARRAY['reminder'::text, 'code'::text, 'comment edited'::text]))) EXECUTE FUNCTION touch_item();

CREATE TRIGGER work_item_parent_changed BEFORE INSERT OR UPDATE ON item_relations FOR EACH ROW WHEN ((new.kind = 'parent'::text)) EXECUTE FUNCTION check_relation_parent();

ALTER TABLE ONLY account_keys
    ADD CONSTRAINT account_keys_person_id_fkey FOREIGN KEY (person_id) REFERENCES people(id) ON DELETE CASCADE;

ALTER TABLE ONLY ai_chat_files
    ADD CONSTRAINT ai_chat_files_chat_id_fkey FOREIGN KEY (chat_id) REFERENCES ai_chats(id) ON DELETE CASCADE;

ALTER TABLE ONLY ai_chat_projects
    ADD CONSTRAINT ai_chat_projects_chat_id_fkey FOREIGN KEY (chat_id) REFERENCES ai_chats(id) ON DELETE CASCADE;

ALTER TABLE ONLY ai_chats
    ADD CONSTRAINT ai_chats_item_id_fkey FOREIGN KEY (item_id) REFERENCES work_items(id) ON DELETE SET NULL;

ALTER TABLE ONLY ai_chats
    ADD CONSTRAINT ai_chats_page_id_fkey FOREIGN KEY (page_id) REFERENCES wiki_pages(id) ON DELETE SET NULL;

ALTER TABLE ONLY ai_chats
    ADD CONSTRAINT ai_chats_person_id_fkey FOREIGN KEY (person_id) REFERENCES people(id) ON DELETE CASCADE;

ALTER TABLE ONLY ai_messages
    ADD CONSTRAINT ai_messages_chat_id_fkey FOREIGN KEY (chat_id) REFERENCES ai_chats(id) ON DELETE CASCADE;

ALTER TABLE ONLY ai_project_settings
    ADD CONSTRAINT ai_project_settings_project_id_fkey FOREIGN KEY (project_id) REFERENCES projects(id) ON DELETE CASCADE;

ALTER TABLE ONLY ai_ratings
    ADD CONSTRAINT ai_ratings_message_id_fkey FOREIGN KEY (message_id) REFERENCES ai_messages(id) ON DELETE SET NULL;

ALTER TABLE ONLY ai_replies
    ADD CONSTRAINT ai_replies_answer_id_fkey FOREIGN KEY (answer_id) REFERENCES item_comments(id) ON DELETE SET NULL;

ALTER TABLE ONLY ai_replies
    ADD CONSTRAINT ai_replies_chat_id_fkey FOREIGN KEY (chat_id) REFERENCES ai_chats(id) ON DELETE SET NULL;

ALTER TABLE ONLY ai_replies
    ADD CONSTRAINT ai_replies_item_id_fkey FOREIGN KEY (item_id) REFERENCES work_items(id) ON DELETE CASCADE;

ALTER TABLE ONLY ai_replies
    ADD CONSTRAINT ai_replies_person_id_fkey FOREIGN KEY (person_id) REFERENCES people(id) ON DELETE CASCADE;

ALTER TABLE ONLY ai_replies
    ADD CONSTRAINT ai_replies_question_id_fkey FOREIGN KEY (question_id) REFERENCES item_comments(id) ON DELETE CASCADE;

ALTER TABLE ONLY ai_suggestions
    ADD CONSTRAINT ai_suggestions_chat_id_fkey FOREIGN KEY (chat_id) REFERENCES ai_chats(id) ON DELETE CASCADE;

ALTER TABLE ONLY ai_suggestions
    ADD CONSTRAINT ai_suggestions_item_id_fkey FOREIGN KEY (item_id) REFERENCES work_items(id) ON DELETE CASCADE;

ALTER TABLE ONLY ai_suggestions
    ADD CONSTRAINT ai_suggestions_project_id_fkey FOREIGN KEY (project_id) REFERENCES projects(id) ON DELETE CASCADE;

ALTER TABLE ONLY ai_summaries
    ADD CONSTRAINT ai_summaries_item_id_fkey FOREIGN KEY (item_id) REFERENCES work_items(id) ON DELETE CASCADE;

ALTER TABLE ONLY ai_usage
    ADD CONSTRAINT ai_usage_person_id_fkey FOREIGN KEY (person_id) REFERENCES people(id) ON DELETE CASCADE;

ALTER TABLE ONLY ai_usage
    ADD CONSTRAINT ai_usage_project_id_fkey FOREIGN KEY (project_id) REFERENCES projects(id) ON DELETE SET NULL;

ALTER TABLE ONLY browser_notification_windows
    ADD CONSTRAINT browser_notification_windows_person_id_fkey FOREIGN KEY (person_id) REFERENCES members(person_id) ON DELETE CASCADE;

ALTER TABLE ONLY calendar_links
    ADD CONSTRAINT calendar_links_person_id_fkey FOREIGN KEY (person_id) REFERENCES people(id) ON DELETE CASCADE;

ALTER TABLE ONLY notification_deliveries
    ADD CONSTRAINT chat_notifications_person_id_activity_id_fkey FOREIGN KEY (person_id, activity_id) REFERENCES inbox_entries(recipient, activity_id) ON DELETE CASCADE;

ALTER TABLE ONLY code_host_accounts
    ADD CONSTRAINT code_host_accounts_host_id_fkey FOREIGN KEY (host_id) REFERENCES code_hosts(id) ON DELETE CASCADE;

ALTER TABLE ONLY code_host_accounts
    ADD CONSTRAINT code_host_accounts_person_id_fkey FOREIGN KEY (person_id) REFERENCES people(id) ON DELETE CASCADE;

ALTER TABLE ONLY code_host_bots
    ADD CONSTRAINT code_host_bots_person_id_fkey FOREIGN KEY (person_id) REFERENCES people(id);

ALTER TABLE ONLY code_host_deliveries
    ADD CONSTRAINT code_host_deliveries_host_id_fkey FOREIGN KEY (host_id) REFERENCES code_hosts(id) ON DELETE CASCADE;

ALTER TABLE ONLY code_host_people
    ADD CONSTRAINT code_host_people_person_id_fkey FOREIGN KEY (person_id) REFERENCES people(id) ON DELETE CASCADE;

ALTER TABLE ONLY code_host_people
    ADD CONSTRAINT code_host_people_site_fkey FOREIGN KEY (site) REFERENCES code_host_sites(kind) ON DELETE CASCADE;

ALTER TABLE ONLY code_host_repositories
    ADD CONSTRAINT code_host_repositories_host_id_fkey FOREIGN KEY (host_id) REFERENCES code_hosts(id) ON DELETE CASCADE;

ALTER TABLE ONLY comment_reactions
    ADD CONSTRAINT comment_reactions_comment_id_fkey FOREIGN KEY (comment_id) REFERENCES item_comments(id) ON DELETE CASCADE;

ALTER TABLE ONLY comment_reactions
    ADD CONSTRAINT comment_reactions_person_id_fkey FOREIGN KEY (person_id) REFERENCES people(id) ON DELETE CASCADE;

ALTER TABLE ONLY cycles
    ADD CONSTRAINT cycles_project_id_fkey FOREIGN KEY (project_id) REFERENCES projects(id) ON DELETE CASCADE;

ALTER TABLE ONLY imported_comments
    ADD CONSTRAINT imported_comments_comment_id_fkey FOREIGN KEY (comment_id) REFERENCES item_comments(id) ON DELETE CASCADE;

ALTER TABLE ONLY imported_comments
    ADD CONSTRAINT imported_comments_item_id_fkey FOREIGN KEY (item_id) REFERENCES work_items(id) ON DELETE CASCADE;

ALTER TABLE ONLY imported_items
    ADD CONSTRAINT imported_items_import_id_fkey FOREIGN KEY (import_id) REFERENCES item_imports(id) ON DELETE SET NULL;

ALTER TABLE ONLY imported_items
    ADD CONSTRAINT imported_items_project_id_item_id_fkey FOREIGN KEY (project_id, item_id) REFERENCES work_items(project_id, id) ON DELETE CASCADE;

ALTER TABLE ONLY inbox_entries
    ADD CONSTRAINT inbox_entries_activity_id_fkey FOREIGN KEY (activity_id) REFERENCES item_activities(id) ON DELETE CASCADE;

ALTER TABLE ONLY inbox_entries
    ADD CONSTRAINT inbox_entries_first_activity_id_fkey FOREIGN KEY (first_activity_id) REFERENCES item_activities(id) ON DELETE SET NULL;

ALTER TABLE ONLY inbox_entries
    ADD CONSTRAINT inbox_entries_reacted_by_fkey FOREIGN KEY (reacted_by) REFERENCES people(id) ON DELETE CASCADE;

ALTER TABLE ONLY inbox_entries
    ADD CONSTRAINT inbox_entries_recipient_fkey FOREIGN KEY (recipient) REFERENCES people(id);

ALTER TABLE ONLY inbox_queue
    ADD CONSTRAINT inbox_queue_activity_id_fkey FOREIGN KEY (activity_id) REFERENCES item_activities(id) ON DELETE CASCADE;

ALTER TABLE ONLY inbox_queue
    ADD CONSTRAINT inbox_queue_first_activity_id_fkey FOREIGN KEY (first_activity_id) REFERENCES item_activities(id) ON DELETE SET NULL;

ALTER TABLE ONLY inbox_queue
    ADD CONSTRAINT inbox_queue_recipient_fkey FOREIGN KEY (recipient) REFERENCES people(id) ON DELETE CASCADE;

ALTER TABLE ONLY instance_history
    ADD CONSTRAINT instance_history_actor_id_fkey FOREIGN KEY (actor_id) REFERENCES people(id);

ALTER TABLE ONLY instance_history
    ADD CONSTRAINT instance_history_subject_id_fkey FOREIGN KEY (subject_id) REFERENCES people(id);

ALTER TABLE ONLY item_activities
    ADD CONSTRAINT item_activities_actor_fkey FOREIGN KEY (actor) REFERENCES people(id);

ALTER TABLE ONLY item_activities
    ADD CONSTRAINT item_activities_code_object_id_fkey FOREIGN KEY (code_object_id) REFERENCES code_host_objects(id) ON DELETE SET NULL;

ALTER TABLE ONLY item_activities
    ADD CONSTRAINT item_activities_comment_id_fkey FOREIGN KEY (comment_id) REFERENCES item_comments(id) ON DELETE CASCADE;

ALTER TABLE ONLY item_activities
    ADD CONSTRAINT item_activities_item_id_fkey FOREIGN KEY (item_id) REFERENCES work_items(id) ON DELETE CASCADE;

ALTER TABLE ONLY item_activities
    ADD CONSTRAINT item_activities_on_behalf_of_fkey FOREIGN KEY (on_behalf_of) REFERENCES people(id) ON DELETE SET NULL;

ALTER TABLE ONLY item_assignees
    ADD CONSTRAINT item_assignees_item_id_fkey FOREIGN KEY (item_id) REFERENCES work_items(id) ON DELETE CASCADE;

ALTER TABLE ONLY item_assignees
    ADD CONSTRAINT item_assignees_person_id_fkey FOREIGN KEY (person_id) REFERENCES people(id) ON DELETE CASCADE;

ALTER TABLE ONLY item_attachments
    ADD CONSTRAINT item_attachments_comment_id_fkey FOREIGN KEY (comment_id) REFERENCES item_comments(id) ON DELETE SET NULL;

ALTER TABLE ONLY item_attachments
    ADD CONSTRAINT item_attachments_deleted_by_fkey FOREIGN KEY (deleted_by) REFERENCES people(id) ON DELETE SET NULL;

ALTER TABLE ONLY item_attachments
    ADD CONSTRAINT item_attachments_item_id_fkey FOREIGN KEY (item_id) REFERENCES work_items(id) ON DELETE CASCADE;

ALTER TABLE ONLY item_attachments
    ADD CONSTRAINT item_attachments_uploaded_by_fkey FOREIGN KEY (uploaded_by) REFERENCES people(id);

ALTER TABLE ONLY item_code_links
    ADD CONSTRAINT item_code_links_changed_by_fkey1 FOREIGN KEY (changed_by) REFERENCES people(id) ON DELETE SET NULL;

ALTER TABLE ONLY item_code_links
    ADD CONSTRAINT item_code_links_item_id_fkey1 FOREIGN KEY (item_id) REFERENCES work_items(id) ON DELETE CASCADE;

ALTER TABLE ONLY item_code_links
    ADD CONSTRAINT item_code_links_object_id_fkey FOREIGN KEY (object_id) REFERENCES code_host_objects(id) ON DELETE CASCADE;

ALTER TABLE ONLY item_comments
    ADD CONSTRAINT item_comments_answers_fkey FOREIGN KEY (answers) REFERENCES item_comments(id) ON DELETE SET NULL;

ALTER TABLE ONLY item_comments
    ADD CONSTRAINT item_comments_author_fkey FOREIGN KEY (author) REFERENCES people(id);

ALTER TABLE ONLY item_comments
    ADD CONSTRAINT item_comments_deleted_by_fkey FOREIGN KEY (deleted_by) REFERENCES people(id) ON DELETE SET NULL;

ALTER TABLE ONLY item_comments
    ADD CONSTRAINT item_comments_item_id_fkey FOREIGN KEY (item_id) REFERENCES work_items(id) ON DELETE CASCADE;

ALTER TABLE ONLY item_comments
    ADD CONSTRAINT item_comments_on_behalf_of_fkey FOREIGN KEY (on_behalf_of) REFERENCES people(id) ON DELETE SET NULL;

ALTER TABLE ONLY item_comments
    ADD CONSTRAINT item_comments_reply_to_fkey FOREIGN KEY (reply_to) REFERENCES item_comments(id) ON DELETE CASCADE;

ALTER TABLE ONLY item_field_values
    ADD CONSTRAINT item_field_values_project_id_field_id_fkey FOREIGN KEY (project_id, field_id) REFERENCES project_fields(project_id, id) ON DELETE CASCADE;

ALTER TABLE ONLY item_field_values
    ADD CONSTRAINT item_field_values_project_id_item_id_fkey FOREIGN KEY (project_id, item_id) REFERENCES work_items(project_id, id) ON DELETE CASCADE;

ALTER TABLE ONLY item_former_keys
    ADD CONSTRAINT item_former_keys_item_id_fkey FOREIGN KEY (item_id) REFERENCES work_items(id) ON DELETE CASCADE;

ALTER TABLE ONLY item_former_keys
    ADD CONSTRAINT item_former_keys_project_id_fkey FOREIGN KEY (project_id) REFERENCES projects(id) ON DELETE CASCADE;

ALTER TABLE ONLY item_imports
    ADD CONSTRAINT item_imports_project_id_fkey FOREIGN KEY (project_id) REFERENCES projects(id) ON DELETE CASCADE;

ALTER TABLE ONLY item_imports
    ADD CONSTRAINT item_imports_started_by_fkey FOREIGN KEY (started_by) REFERENCES people(id);

ALTER TABLE ONLY item_labels
    ADD CONSTRAINT item_labels_project_id_item_id_fkey FOREIGN KEY (project_id, item_id) REFERENCES work_items(project_id, id) ON DELETE CASCADE;

ALTER TABLE ONLY item_labels
    ADD CONSTRAINT item_labels_project_id_label_id_fkey FOREIGN KEY (project_id, label_id) REFERENCES labels(project_id, id) ON DELETE CASCADE;

ALTER TABLE ONLY item_links
    ADD CONSTRAINT item_links_added_by_fkey FOREIGN KEY (added_by) REFERENCES people(id);

ALTER TABLE ONLY item_links
    ADD CONSTRAINT item_links_item_id_fkey FOREIGN KEY (item_id) REFERENCES work_items(id) ON DELETE CASCADE;

ALTER TABLE ONLY item_merge_rules
    ADD CONSTRAINT item_merge_rules_item_id_fkey FOREIGN KEY (item_id) REFERENCES work_items(id) ON DELETE CASCADE;

ALTER TABLE ONLY item_merge_rules
    ADD CONSTRAINT item_merge_rules_set_by_fkey FOREIGN KEY (set_by) REFERENCES people(id) ON DELETE CASCADE;

ALTER TABLE ONLY item_relations
    ADD CONSTRAINT item_relations_project_id_fkey FOREIGN KEY (project_id) REFERENCES projects(id) ON DELETE CASCADE;

ALTER TABLE ONLY item_relations
    ADD CONSTRAINT item_relations_project_id_source_id_fkey FOREIGN KEY (project_id, source_id) REFERENCES work_items(project_id, id) ON DELETE CASCADE;

ALTER TABLE ONLY item_relations
    ADD CONSTRAINT item_relations_target_project_id_fkey FOREIGN KEY (target_project_id) REFERENCES projects(id) ON DELETE CASCADE;

ALTER TABLE ONLY item_relations
    ADD CONSTRAINT item_relations_target_project_id_target_id_fkey FOREIGN KEY (target_project_id, target_id) REFERENCES work_items(project_id, id) ON DELETE CASCADE;

ALTER TABLE ONLY item_reminders
    ADD CONSTRAINT item_reminders_item_id_fkey FOREIGN KEY (item_id) REFERENCES work_items(id) ON DELETE CASCADE;

ALTER TABLE ONLY item_reminders
    ADD CONSTRAINT item_reminders_person_id_fkey FOREIGN KEY (person_id) REFERENCES people(id) ON DELETE CASCADE;

ALTER TABLE ONLY item_templates
    ADD CONSTRAINT item_templates_project_id_fkey FOREIGN KEY (project_id) REFERENCES projects(id) ON DELETE CASCADE;

ALTER TABLE ONLY item_text_version_files
    ADD CONSTRAINT item_text_version_files_file_id_fkey FOREIGN KEY (file_id) REFERENCES item_attachments(id);

ALTER TABLE ONLY item_text_version_files
    ADD CONSTRAINT item_text_version_files_version_id_fkey FOREIGN KEY (version_id) REFERENCES item_text_versions(id) ON DELETE CASCADE;

ALTER TABLE ONLY item_text_versions
    ADD CONSTRAINT item_text_versions_comment_id_fkey FOREIGN KEY (comment_id) REFERENCES item_comments(id) ON DELETE CASCADE;

ALTER TABLE ONLY item_text_versions
    ADD CONSTRAINT item_text_versions_edited_by_fkey FOREIGN KEY (edited_by) REFERENCES people(id);

ALTER TABLE ONLY item_text_versions
    ADD CONSTRAINT item_text_versions_item_id_fkey FOREIGN KEY (item_id) REFERENCES work_items(id) ON DELETE CASCADE;

ALTER TABLE ONLY item_watchers
    ADD CONSTRAINT item_watchers_item_id_fkey FOREIGN KEY (item_id) REFERENCES work_items(id) ON DELETE CASCADE;

ALTER TABLE ONLY item_watchers
    ADD CONSTRAINT item_watchers_person_id_fkey FOREIGN KEY (person_id) REFERENCES people(id) ON DELETE CASCADE;

ALTER TABLE ONLY labels
    ADD CONSTRAINT labels_project_id_fkey FOREIGN KEY (project_id) REFERENCES projects(id) ON DELETE CASCADE;

ALTER TABLE ONLY live_change_settings
    ADD CONSTRAINT live_change_settings_person_id_fkey FOREIGN KEY (person_id) REFERENCES members(person_id) ON DELETE CASCADE;

ALTER TABLE ONLY members
    ADD CONSTRAINT members_person_id_fkey FOREIGN KEY (person_id) REFERENCES people(id);

ALTER TABLE ONLY members
    ADD CONSTRAINT members_provider_id_fkey FOREIGN KEY (provider_id) REFERENCES sign_in_providers(id) ON DELETE SET NULL;

ALTER TABLE ONLY members
    ADD CONSTRAINT members_role FOREIGN KEY (role_kind, role) REFERENCES roles(kind, id);

ALTER TABLE ONLY modules
    ADD CONSTRAINT modules_project_id_fkey FOREIGN KEY (project_id) REFERENCES projects(id) ON DELETE CASCADE;

ALTER TABLE ONLY notification_accounts
    ADD CONSTRAINT notification_accounts_person_id_fkey FOREIGN KEY (person_id) REFERENCES people(id) ON DELETE CASCADE;

ALTER TABLE ONLY notification_deliveries
    ADD CONSTRAINT notification_deliveries_person_id_fkey FOREIGN KEY (person_id) REFERENCES members(person_id) ON DELETE CASCADE;

ALTER TABLE ONLY notification_deliveries
    ADD CONSTRAINT notification_deliveries_provider_fkey FOREIGN KEY (provider) REFERENCES notification_providers(provider);

ALTER TABLE ONLY notification_places
    ADD CONSTRAINT notification_places_person_id_fkey FOREIGN KEY (person_id) REFERENCES members(person_id) ON DELETE CASCADE;

ALTER TABLE ONLY notification_places
    ADD CONSTRAINT notification_places_provider_fkey FOREIGN KEY (provider) REFERENCES notification_providers(provider);

ALTER TABLE ONLY notification_preferences
    ADD CONSTRAINT notification_preferences_kind_fkey FOREIGN KEY (kind) REFERENCES notification_types(kind);

ALTER TABLE ONLY notification_preferences
    ADD CONSTRAINT notification_preferences_person_id_fkey FOREIGN KEY (person_id) REFERENCES members(person_id) ON DELETE CASCADE;

ALTER TABLE ONLY notification_preferences
    ADD CONSTRAINT notification_preferences_provider_fkey FOREIGN KEY (provider) REFERENCES notification_providers(provider);

ALTER TABLE ONLY notification_rules
    ADD CONSTRAINT notification_rules_place_id_fkey FOREIGN KEY (place_id) REFERENCES notification_places(id) ON DELETE CASCADE;

ALTER TABLE ONLY oauth_apps
    ADD CONSTRAINT oauth_apps_machine_id_fkey FOREIGN KEY (machine_id) REFERENCES people(id) ON DELETE CASCADE;

ALTER TABLE ONLY oauth_apps
    ADD CONSTRAINT oauth_apps_owner_fkey FOREIGN KEY (owner) REFERENCES people(id) ON DELETE CASCADE;

ALTER TABLE ONLY oauth_codes
    ADD CONSTRAINT oauth_codes_app_id_fkey FOREIGN KEY (app_id) REFERENCES oauth_apps(id) ON DELETE CASCADE;

ALTER TABLE ONLY oauth_codes
    ADD CONSTRAINT oauth_codes_grant_id_fkey FOREIGN KEY (grant_id) REFERENCES oauth_grants(id) ON DELETE CASCADE;

ALTER TABLE ONLY oauth_codes
    ADD CONSTRAINT oauth_codes_person_id_fkey FOREIGN KEY (person_id) REFERENCES people(id) ON DELETE CASCADE;

ALTER TABLE ONLY oauth_grants
    ADD CONSTRAINT oauth_grants_app_id_fkey FOREIGN KEY (app_id) REFERENCES oauth_apps(id) ON DELETE CASCADE;

ALTER TABLE ONLY oauth_grants
    ADD CONSTRAINT oauth_grants_person_id_fkey FOREIGN KEY (person_id) REFERENCES people(id) ON DELETE CASCADE;

ALTER TABLE ONLY oauth_grants
    ADD CONSTRAINT oauth_grants_provider_id_fkey FOREIGN KEY (provider_id) REFERENCES sign_in_providers(id) ON DELETE SET NULL;

ALTER TABLE ONLY oauth_secrets
    ADD CONSTRAINT oauth_secrets_app_id_fkey FOREIGN KEY (app_id) REFERENCES oauth_apps(id) ON DELETE CASCADE;

ALTER TABLE ONLY oauth_tokens
    ADD CONSTRAINT oauth_tokens_grant_id_fkey FOREIGN KEY (grant_id) REFERENCES oauth_grants(id) ON DELETE CASCADE;

ALTER TABLE ONLY oidc_identities
    ADD CONSTRAINT oidc_identities_person_id_fkey FOREIGN KEY (person_id) REFERENCES people(id) ON DELETE CASCADE;

ALTER TABLE ONLY passkeys
    ADD CONSTRAINT passkeys_person_id_fkey FOREIGN KEY (person_id) REFERENCES people(id) ON DELETE CASCADE;

ALTER TABLE ONLY password_links
    ADD CONSTRAINT password_links_person_id_fkey FOREIGN KEY (person_id) REFERENCES people(id) ON DELETE CASCADE;

ALTER TABLE ONLY pending_sign_in_links
    ADD CONSTRAINT pending_sign_in_links_person_id_fkey FOREIGN KEY (person_id) REFERENCES people(id) ON DELETE CASCADE;

ALTER TABLE ONLY pending_sign_in_links
    ADD CONSTRAINT pending_sign_in_links_provider_id_fkey FOREIGN KEY (provider_id) REFERENCES sign_in_providers(id) ON DELETE CASCADE;

ALTER TABLE ONLY pilot_connection_access
    ADD CONSTRAINT pilot_connection_access_connection_id_fkey FOREIGN KEY (connection_id) REFERENCES pilot_connections(id) ON DELETE CASCADE;

ALTER TABLE ONLY pilot_connection_access
    ADD CONSTRAINT pilot_connection_access_person_id_fkey FOREIGN KEY (person_id) REFERENCES people(id) ON DELETE CASCADE;

ALTER TABLE ONLY pilot_connection_access
    ADD CONSTRAINT pilot_connection_access_role_kind_role_fkey FOREIGN KEY (role_kind, role) REFERENCES roles(kind, id) ON DELETE CASCADE;

ALTER TABLE ONLY pilot_connection_accounts
    ADD CONSTRAINT pilot_connection_accounts_connection_id_fkey FOREIGN KEY (connection_id) REFERENCES pilot_connections(id) ON DELETE CASCADE;

ALTER TABLE ONLY pilot_connection_accounts
    ADD CONSTRAINT pilot_connection_accounts_person_id_fkey FOREIGN KEY (person_id) REFERENCES people(id) ON DELETE CASCADE;

ALTER TABLE ONLY pilot_connection_projects
    ADD CONSTRAINT pilot_connection_projects_connection_id_fkey FOREIGN KEY (connection_id) REFERENCES pilot_connections(id) ON DELETE CASCADE;

ALTER TABLE ONLY pilot_connection_projects
    ADD CONSTRAINT pilot_connection_projects_project_id_fkey FOREIGN KEY (project_id) REFERENCES projects(id) ON DELETE CASCADE;

ALTER TABLE ONLY pilot_connection_states
    ADD CONSTRAINT pilot_connection_states_connection_id_fkey FOREIGN KEY (connection_id) REFERENCES pilot_connections(id) ON DELETE CASCADE;

ALTER TABLE ONLY pilot_connection_states
    ADD CONSTRAINT pilot_connection_states_person_id_fkey FOREIGN KEY (person_id) REFERENCES people(id) ON DELETE CASCADE;

ALTER TABLE ONLY pilot_connection_tool_access
    ADD CONSTRAINT pilot_connection_tool_access_connection_id_fkey FOREIGN KEY (connection_id) REFERENCES pilot_connections(id) ON DELETE CASCADE;

ALTER TABLE ONLY pilot_connection_tool_access
    ADD CONSTRAINT pilot_connection_tool_access_role_kind_role_fkey FOREIGN KEY (role_kind, role) REFERENCES roles(kind, id) ON DELETE CASCADE;

ALTER TABLE ONLY pilot_tool_calls
    ADD CONSTRAINT pilot_tool_calls_connection_id_fkey FOREIGN KEY (connection_id) REFERENCES pilot_connections(id) ON DELETE SET NULL;

ALTER TABLE ONLY pilot_tool_calls
    ADD CONSTRAINT pilot_tool_calls_person_id_fkey FOREIGN KEY (person_id) REFERENCES people(id) ON DELETE SET NULL;

ALTER TABLE ONLY project_counters
    ADD CONSTRAINT project_counters_project_id_fkey FOREIGN KEY (project_id) REFERENCES projects(id) ON DELETE CASCADE;

ALTER TABLE ONLY project_field_options
    ADD CONSTRAINT project_field_options_field_id_fkey FOREIGN KEY (field_id) REFERENCES project_fields(id) ON DELETE CASCADE;

ALTER TABLE ONLY project_fields
    ADD CONSTRAINT project_fields_project_id_fkey FOREIGN KEY (project_id) REFERENCES projects(id) ON DELETE CASCADE;

ALTER TABLE ONLY project_members
    ADD CONSTRAINT project_members_person_id_fkey FOREIGN KEY (person_id) REFERENCES people(id);

ALTER TABLE ONLY project_members
    ADD CONSTRAINT project_members_project_id_fkey FOREIGN KEY (project_id) REFERENCES projects(id) ON DELETE CASCADE;

ALTER TABLE ONLY project_members
    ADD CONSTRAINT project_members_role FOREIGN KEY (role_kind, role) REFERENCES roles(kind, id);

ALTER TABLE ONLY project_repositories
    ADD CONSTRAINT project_repositories_added_by_fkey FOREIGN KEY (added_by) REFERENCES people(id) ON DELETE SET NULL;

ALTER TABLE ONLY project_repositories
    ADD CONSTRAINT project_repositories_hook_fkey FOREIGN KEY (host_id, repository_id) REFERENCES code_host_repositories(host_id, repository_id) ON DELETE CASCADE;

ALTER TABLE ONLY project_repositories
    ADD CONSTRAINT project_repositories_project_id_fkey FOREIGN KEY (project_id) REFERENCES projects(id) ON DELETE CASCADE;

ALTER TABLE ONLY project_states
    ADD CONSTRAINT project_states_project_id_fkey FOREIGN KEY (project_id) REFERENCES projects(id) ON DELETE CASCADE;

ALTER TABLE ONLY push_devices
    ADD CONSTRAINT push_devices_grant_id_fkey FOREIGN KEY (grant_id) REFERENCES oauth_grants(id) ON DELETE CASCADE;

ALTER TABLE ONLY push_devices
    ADD CONSTRAINT push_devices_person_id_fkey FOREIGN KEY (person_id) REFERENCES members(person_id) ON DELETE CASCADE;

ALTER TABLE ONLY quiet_hours
    ADD CONSTRAINT quiet_hours_person_id_fkey FOREIGN KEY (person_id) REFERENCES members(person_id) ON DELETE CASCADE;

ALTER TABLE ONLY retired_triage_states
    ADD CONSTRAINT retired_triage_states_project_id_fkey FOREIGN KEY (project_id) REFERENCES projects(id) ON DELETE CASCADE;

ALTER TABLE ONLY retired_workflow_states
    ADD CONSTRAINT retired_workflow_states_project_id_fkey FOREIGN KEY (project_id) REFERENCES projects(id) ON DELETE CASCADE;

ALTER TABLE ONLY role_permissions
    ADD CONSTRAINT role_permissions_kind_role_fkey FOREIGN KEY (kind, role) REFERENCES roles(kind, id) ON DELETE CASCADE;

ALTER TABLE ONLY saved_view_choices
    ADD CONSTRAINT saved_view_choices_person_id_fkey FOREIGN KEY (person_id) REFERENCES people(id) ON DELETE CASCADE;

ALTER TABLE ONLY saved_view_choices
    ADD CONSTRAINT saved_view_choices_project_id_fkey FOREIGN KEY (project_id) REFERENCES projects(id) ON DELETE CASCADE;

ALTER TABLE ONLY saved_view_choices
    ADD CONSTRAINT saved_view_choices_view_id_fkey FOREIGN KEY (view_id) REFERENCES saved_views(id) ON DELETE CASCADE;

ALTER TABLE ONLY saved_views
    ADD CONSTRAINT saved_views_owner_id_fkey FOREIGN KEY (owner_id) REFERENCES people(id);

ALTER TABLE ONLY saved_views
    ADD CONSTRAINT saved_views_project_id_fkey FOREIGN KEY (project_id) REFERENCES projects(id) ON DELETE CASCADE;

ALTER TABLE ONLY seen_changes
    ADD CONSTRAINT seen_changes_activity_id_fkey FOREIGN KEY (activity_id) REFERENCES item_activities(id) ON DELETE CASCADE;

ALTER TABLE ONLY seen_changes
    ADD CONSTRAINT seen_changes_person_id_fkey FOREIGN KEY (person_id) REFERENCES people(id) ON DELETE CASCADE;

ALTER TABLE ONLY sign_in_pauses
    ADD CONSTRAINT sign_in_pauses_person_id_fkey FOREIGN KEY (person_id) REFERENCES people(id) ON DELETE CASCADE;

ALTER TABLE ONLY sign_in_pauses
    ADD CONSTRAINT sign_in_pauses_provider_id_fkey FOREIGN KEY (provider_id) REFERENCES sign_in_providers(id) ON DELETE CASCADE;

ALTER TABLE ONLY sign_in_roles
    ADD CONSTRAINT sign_in_roles_provider_id_fkey FOREIGN KEY (provider_id) REFERENCES sign_in_providers(id) ON DELETE CASCADE;

ALTER TABLE ONLY sign_in_roles
    ADD CONSTRAINT sign_in_roles_role FOREIGN KEY (role_kind, role) REFERENCES roles(kind, id);

ALTER TABLE ONLY sign_in_steps
    ADD CONSTRAINT sign_in_steps_person_id_fkey FOREIGN KEY (person_id) REFERENCES people(id) ON DELETE CASCADE;

ALTER TABLE ONLY two_step_challenges
    ADD CONSTRAINT two_step_challenges_person_id_fkey FOREIGN KEY (person_id) REFERENCES people(id) ON DELETE CASCADE;

ALTER TABLE ONLY two_steps
    ADD CONSTRAINT two_steps_person_id_fkey FOREIGN KEY (person_id) REFERENCES people(id) ON DELETE CASCADE;

ALTER TABLE ONLY webhook_deliveries
    ADD CONSTRAINT webhook_deliveries_activity_id_fkey FOREIGN KEY (activity_id) REFERENCES item_activities(id) ON DELETE CASCADE;

ALTER TABLE ONLY webhook_deliveries
    ADD CONSTRAINT webhook_deliveries_webhook_id_fkey FOREIGN KEY (webhook_id) REFERENCES webhooks(id) ON DELETE CASCADE;

ALTER TABLE ONLY webhook_projects
    ADD CONSTRAINT webhook_projects_project_id_fkey FOREIGN KEY (project_id) REFERENCES projects(id) ON DELETE CASCADE;

ALTER TABLE ONLY webhook_projects
    ADD CONSTRAINT webhook_projects_webhook_id_fkey FOREIGN KEY (webhook_id) REFERENCES webhooks(id) ON DELETE CASCADE;

ALTER TABLE ONLY webhooks
    ADD CONSTRAINT webhooks_owner_fkey FOREIGN KEY (owner) REFERENCES people(id) ON DELETE CASCADE;

ALTER TABLE ONLY wiki_draft_people
    ADD CONSTRAINT wiki_draft_people_draft_fkey FOREIGN KEY (draft) REFERENCES wiki_drafts(id) ON DELETE CASCADE;

ALTER TABLE ONLY wiki_draft_people
    ADD CONSTRAINT wiki_draft_people_person_fkey FOREIGN KEY (person) REFERENCES people(id);

ALTER TABLE ONLY wiki_draft_steps
    ADD CONSTRAINT wiki_draft_steps_author_fkey FOREIGN KEY (author) REFERENCES people(id);

ALTER TABLE ONLY wiki_draft_steps
    ADD CONSTRAINT wiki_draft_steps_draft_fkey FOREIGN KEY (draft) REFERENCES wiki_drafts(id) ON DELETE CASCADE;

ALTER TABLE ONLY wiki_drafts
    ADD CONSTRAINT wiki_drafts_page_id_fkey FOREIGN KEY (page_id) REFERENCES wiki_pages(id) ON DELETE CASCADE;

ALTER TABLE ONLY wiki_files
    ADD CONSTRAINT wiki_files_page_id_fkey FOREIGN KEY (page_id) REFERENCES wiki_pages(id);

ALTER TABLE ONLY wiki_files
    ADD CONSTRAINT wiki_files_uploaded_by_fkey FOREIGN KEY (uploaded_by) REFERENCES people(id);

ALTER TABLE ONLY wiki_pages
    ADD CONSTRAINT wiki_pages_created_by_fkey FOREIGN KEY (created_by) REFERENCES people(id);

ALTER TABLE ONLY wiki_pages
    ADD CONSTRAINT wiki_pages_deleted_by_fkey FOREIGN KEY (deleted_by) REFERENCES people(id);

ALTER TABLE ONLY wiki_pages
    ADD CONSTRAINT wiki_pages_parent_id_fkey FOREIGN KEY (parent_id) REFERENCES wiki_pages(id);

ALTER TABLE ONLY wiki_pages
    ADD CONSTRAINT wiki_pages_private_to_fkey FOREIGN KEY (private_to) REFERENCES people(id);

ALTER TABLE ONLY wiki_pages
    ADD CONSTRAINT wiki_pages_updated_by_fkey FOREIGN KEY (updated_by) REFERENCES people(id);

ALTER TABLE ONLY wiki_versions
    ADD CONSTRAINT wiki_versions_edited_by_fkey FOREIGN KEY (edited_by) REFERENCES people(id);

ALTER TABLE ONLY wiki_versions
    ADD CONSTRAINT wiki_versions_page_id_fkey FOREIGN KEY (page_id) REFERENCES wiki_pages(id) ON DELETE CASCADE;

ALTER TABLE ONLY wiki_versions
    ADD CONSTRAINT wiki_versions_private_to_fkey FOREIGN KEY (private_to) REFERENCES people(id);

ALTER TABLE ONLY work_items
    ADD CONSTRAINT work_items_created_by_fkey FOREIGN KEY (created_by) REFERENCES people(id);

ALTER TABLE ONLY work_items
    ADD CONSTRAINT work_items_project_id_cycle_id_fkey FOREIGN KEY (project_id, cycle_id) REFERENCES cycles(project_id, id);

ALTER TABLE ONLY work_items
    ADD CONSTRAINT work_items_project_id_fkey FOREIGN KEY (project_id) REFERENCES projects(id) ON DELETE CASCADE;

ALTER TABLE ONLY work_items
    ADD CONSTRAINT work_items_project_id_module_id_fkey FOREIGN KEY (project_id, module_id) REFERENCES modules(project_id, id);

ALTER TABLE ONLY work_items
    ADD CONSTRAINT work_items_project_id_state_id_fkey FOREIGN KEY (project_id, state_id) REFERENCES project_states(project_id, id);

-- migrate: down
DROP VIEW chat_notifications;
DROP FUNCTION collect(item_activities, uuid, bigint, timestamp with time zone),
 continues(item_activities, item_activities),
 notification_event(item_activities, uuid),
 notification_place(uuid, text),
 notification_relations(item_activities, uuid),
 notification_wanted(item_activities, uuid),
 rule_minutes(uuid, text, item_activities),
 webhook_reads(webhooks, uuid);
DROP TABLE item_activities,
 notification_places,
 webhooks,
 account_keys,
 admin_notices,
 ai_chat_files,
 ai_chat_projects,
 ai_chats,
 ai_messages,
 ai_project_settings,
 ai_providers,
 ai_ratings,
 ai_replies,
 ai_settings,
 ai_suggestions,
 ai_summaries,
 ai_usage,
 background_work,
 backup_runs,
 backup_settings,
 backup_storages,
 browser_notification_windows,
 calendar_links,
 notification_deliveries,
 code_host_accounts,
 code_host_bots,
 code_host_deliveries,
 code_host_objects,
 code_host_people,
 code_host_repositories,
 code_host_sites,
 code_hosts,
 comment_reactions,
 cycles,
 delivery_settings,
 discarded_files,
 imported_comments,
 imported_items,
 inbox_entries,
 inbox_queue,
 instance_history,
 instance_settings,
 integration_errors,
 item_assignees,
 item_attachments,
 item_code_links,
 item_comments,
 item_field_values,
 item_former_keys,
 item_imports,
 item_labels,
 item_links,
 item_merge_rules,
 item_relations,
 item_reminders,
 item_templates,
 item_text_version_files,
 item_text_versions,
 item_watchers,
 labels,
 live_change_settings,
 members,
 missing_backup_files,
 missing_files,
 modules,
 notification_accounts,
 notification_preferences,
 notification_providers,
 notification_rules,
 notification_types,
 oauth_apps,
 oauth_codes,
 oauth_grants,
 oauth_secrets,
 oauth_tokens,
 oidc_identities,
 passkeys,
 password_links,
 pending_sign_in_links,
 people,
 pilot_connection_access,
 pilot_connection_accounts,
 pilot_connection_projects,
 pilot_connection_states,
 pilot_connection_tool_access,
 pilot_connections,
 pilot_counts,
 pilot_tool_calls,
 pilot_unclear_questions,
 project_counters,
 project_field_options,
 project_fields,
 project_members,
 project_repositories,
 project_states,
 projects,
 push_devices,
 quiet_hours,
 retired_triage_states,
 retired_workflow_states,
 role_permissions,
 roles,
 saved_view_choices,
 saved_views,
 seen_changes,
 sign_in_attempts,
 sign_in_pauses,
 sign_in_providers,
 sign_in_roles,
 sign_in_steps,
 two_step_challenges,
 two_steps,
 unread_starts,
 webhook_deliveries,
 webhook_projects,
 wiki_draft_people,
 wiki_draft_steps,
 wiki_drafts,
 wiki_files,
 wiki_pages,
 wiki_versions,
 work_items,
 workflow_label_defaults,
 workspace_logos;
DROP FUNCTION ai_chat_files_discard(),
 ai_on(uuid),
 announce_project(uuid),
 assignee_names(uuid),
 blocker_changed(),
 can(uuid, text),
 change_text(text, text),
 check_relation_parent(),
 connection_can(uuid, uuid),
 connection_tool_can(uuid, text, uuid),
 count_suggestion(),
 default_state_aliases(text),
 fan_out_inbox(),
 field_words(uuid, text, text[]),
 fill_inbox(bigint),
 find_mentions(),
 forget_code_host(),
 host_bot(text),
 host_on(text),
 inbox_shown(),
 inbox_wants(uuid, uuid, text),
 is_blocked(uuid),
 item_by_key(text, bigint),
 item_changed(),
 item_closed_at(),
 item_followers(uuid),
 items_changed(),
 keep_app_host(),
 keep_known_time_zone(),
 keep_wiki_files(),
 keep_wiki_version(),
 keys_changed(),
 known_time_zone(text),
 mark_alerted(),
 member_role_kind(),
 mentioned(text),
 moved_state(uuid, uuid),
 must_link(uuid, uuid),
 names_one_file(text),
 next_bundle(uuid, integer),
 note_blocked(uuid, uuid),
 note_merge_held(uuid, uuid, uuid),
 notification_kind(text, text, uuid[], uuid),
 notify_edited_mention(),
 notify_item(),
 number_wiki_file(),
 people_only(),
 pilot(),
 plain_mentions(text),
 project_allows(uuid, uuid, text),
 project_can(uuid, uuid, text),
 project_changed(),
 projects_changed(),
 queue_webhooks(),
 quiet_until(uuid, text, timestamp with time zone),
 rank_item(),
 reactions_changed(),
 relation_scope(),
 retire_app_host_bot(),
 retire_host_bot(text),
 saved_view_slug(),
 schedule_delivery(),
 seed_labels(uuid),
 seed_project_view(uuid),
 seed_project_views(),
 seed_state_aliases(),
 send_reminders(),
 standalone_file(uuid, uuid, bigint),
 text_files(text),
 text_mentions(uuid, uuid, text, text, uuid[]),
 time_zone(uuid),
 time_zones(),
 today(uuid),
 touch_item();
