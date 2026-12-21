-- description: The functions and triggers of work items, their activity, links, files and reminders
-- migrate: up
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

CREATE FUNCTION continues(a item_activities, b item_activities) RETURNS boolean
    LANGUAGE sql IMMUTABLE
    AS $$
 SELECT a.item_id=b.item_id AND a.field=b.field AND a.id<b.id AND CASE
  WHEN a.field IN ('priority','state','title','description','cycle','module','start date','due date','archive','snooze','blocked') OR a.field LIKE 'field:%' THEN true
  WHEN a.field IN ('assignee','also assigned','label') THEN
   coalesce(nullif(a.new_value,''),a.old_value)=coalesce(nullif(b.new_value,''),b.old_value) OR a.new_value<>'' AND a.new_value=b.old_value
  ELSE false END
$$;

CREATE FUNCTION field_words(field uuid, kind text, value text[]) RETURNS text
    LANGUAGE sql STABLE
    AS $$
 SELECT CASE WHEN value IS NULL THEN ''
  WHEN kind IN ('choice','choices') THEN coalesce((SELECT string_agg(o.name,', ' ORDER BY o.position,o.name) FROM project_field_options o WHERE o.field_id=field AND o.id::text=ANY(value)),'')
  WHEN kind='person' THEN coalesce((SELECT p.name FROM people p WHERE p.id::text=value[1]),'')
  WHEN kind='checkbox' THEN 'Yes'
  ELSE value[1] END
$$;

-- Whether anything holds a file: a place, or a saved version of a text.
CREATE FUNCTION file_linked(file uuid) RETURNS boolean
    LANGUAGE sql STABLE
    AS $$
 SELECT EXISTS(SELECT 1 FROM item_attachments WHERE id=file) OR EXISTS(SELECT 1 FROM wiki_files WHERE id=file)
  OR EXISTS(SELECT 1 FROM ai_chat_files WHERE id=file) OR EXISTS(SELECT 1 FROM item_text_version_files WHERE file_id=file)
$$;

-- Whether a person may use a file in what they write: their own file linked nowhere yet, or a file of a place they
-- can open.
CREATE FUNCTION file_usable(person uuid, file uuid) RETURNS boolean
    LANGUAGE sql STABLE
    AS $$
 SELECT EXISTS(SELECT 1 FROM files f WHERE f.id=file AND f.uploaded_by=person AND NOT file_linked(f.id))
  OR EXISTS(SELECT 1 FROM item_attachments a JOIN work_items w ON w.id=a.item_id
   WHERE a.id=file AND a.deleted_at IS NULL AND (NOT a.draft OR a.uploaded_by=person) AND project_can(w.project_id,person,'project.read'))
  OR EXISTS(SELECT 1 FROM wiki_files x WHERE x.id=file AND (x.page_id IS NULL AND x.uploaded_by=person
   OR can(person,'wiki.read') AND EXISTS(SELECT 1 FROM wiki_pages w WHERE w.id=x.page_id AND w.deleted_at IS NULL AND (w.private_to IS NULL OR w.private_to=person))))
  OR EXISTS(SELECT 1 FROM ai_chat_files x JOIN ai_chats c ON c.id=x.chat_id WHERE x.id=file AND c.person_id=person)
$$;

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

CREATE FUNCTION names_one_file(file_name text) RETURNS boolean
    LANGUAGE sql IMMUTABLE
    AS $_$ SELECT lower(file_name) !~ '^(image\.(png|jpe?g|gif|webp)|drawing\.excalidraw\.png)$' $_$;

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

CREATE FUNCTION plain_mentions(body text) RETURNS text
    LANGUAGE sql IMMUTABLE
    AS $$
 SELECT regexp_replace(regexp_replace(body,'\[([@#][^]\n]+)\]\((?:person|item):[0-9a-f-]{36}\)','\1','g'),
  '!\[([^]\n]*)\]\(file:[0-9a-f-]{36}\)','\1','g')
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

CREATE FUNCTION touch_item() RETURNS trigger
    LANGUAGE plpgsql
    AS $$
BEGIN
 UPDATE work_items SET updated_at=now() WHERE id=NEW.item_id AND updated_at<now();
 RETURN NEW;
END $$;

CREATE TRIGGER announce_delete AFTER DELETE ON comment_reactions REFERENCING OLD TABLE AS changed FOR EACH STATEMENT EXECUTE FUNCTION reactions_changed();

CREATE TRIGGER announce_delete AFTER DELETE ON item_activities REFERENCING OLD TABLE AS changed FOR EACH STATEMENT EXECUTE FUNCTION items_changed();

CREATE TRIGGER announce_delete AFTER DELETE ON item_assignees REFERENCING OLD TABLE AS changed FOR EACH STATEMENT EXECUTE FUNCTION items_changed();

CREATE TRIGGER announce_delete AFTER DELETE ON item_attachments REFERENCING OLD TABLE AS changed FOR EACH STATEMENT EXECUTE FUNCTION items_changed();

CREATE TRIGGER announce_delete AFTER DELETE ON item_code_links REFERENCING OLD TABLE AS changed FOR EACH STATEMENT EXECUTE FUNCTION items_changed();

CREATE TRIGGER announce_delete AFTER DELETE ON item_labels REFERENCING OLD TABLE AS changed FOR EACH STATEMENT EXECUTE FUNCTION items_changed();

CREATE TRIGGER announce_delete AFTER DELETE ON item_links REFERENCING OLD TABLE AS changed FOR EACH STATEMENT EXECUTE FUNCTION items_changed();

CREATE TRIGGER announce_delete AFTER DELETE ON item_merge_rules REFERENCING OLD TABLE AS changed FOR EACH STATEMENT EXECUTE FUNCTION items_changed();

CREATE TRIGGER announce_insert AFTER INSERT ON ai_replies REFERENCING NEW TABLE AS changed FOR EACH STATEMENT EXECUTE FUNCTION items_changed();

CREATE TRIGGER announce_insert AFTER INSERT ON comment_reactions REFERENCING NEW TABLE AS changed FOR EACH STATEMENT EXECUTE FUNCTION reactions_changed();

CREATE TRIGGER announce_insert AFTER INSERT ON item_activities REFERENCING NEW TABLE AS changed FOR EACH STATEMENT EXECUTE FUNCTION items_changed();

CREATE TRIGGER announce_insert AFTER INSERT ON item_assignees REFERENCING NEW TABLE AS changed FOR EACH STATEMENT EXECUTE FUNCTION items_changed();

CREATE TRIGGER announce_insert AFTER INSERT ON item_attachments REFERENCING NEW TABLE AS changed FOR EACH STATEMENT EXECUTE FUNCTION items_changed();

CREATE TRIGGER announce_insert AFTER INSERT ON item_code_links REFERENCING NEW TABLE AS changed FOR EACH STATEMENT EXECUTE FUNCTION items_changed();

CREATE TRIGGER announce_insert AFTER INSERT ON item_labels REFERENCING NEW TABLE AS changed FOR EACH STATEMENT EXECUTE FUNCTION items_changed();

CREATE TRIGGER announce_insert AFTER INSERT ON item_links REFERENCING NEW TABLE AS changed FOR EACH STATEMENT EXECUTE FUNCTION items_changed();

CREATE TRIGGER announce_insert AFTER INSERT ON item_merge_rules REFERENCING NEW TABLE AS changed FOR EACH STATEMENT EXECUTE FUNCTION items_changed();

CREATE TRIGGER announce_update AFTER UPDATE ON ai_replies REFERENCING NEW TABLE AS changed FOR EACH STATEMENT EXECUTE FUNCTION items_changed();

CREATE TRIGGER announce_update AFTER UPDATE ON item_activities REFERENCING NEW TABLE AS changed FOR EACH STATEMENT EXECUTE FUNCTION items_changed();

CREATE TRIGGER announce_update AFTER UPDATE ON item_assignees REFERENCING NEW TABLE AS changed FOR EACH STATEMENT EXECUTE FUNCTION items_changed();

CREATE TRIGGER announce_update AFTER UPDATE ON item_attachments REFERENCING NEW TABLE AS changed FOR EACH STATEMENT EXECUTE FUNCTION items_changed();

CREATE TRIGGER announce_update AFTER UPDATE ON item_code_links REFERENCING NEW TABLE AS changed FOR EACH STATEMENT EXECUTE FUNCTION items_changed();

CREATE TRIGGER announce_update AFTER UPDATE ON item_labels REFERENCING NEW TABLE AS changed FOR EACH STATEMENT EXECUTE FUNCTION items_changed();

CREATE TRIGGER announce_update AFTER UPDATE ON item_links REFERENCING NEW TABLE AS changed FOR EACH STATEMENT EXECUTE FUNCTION items_changed();

CREATE TRIGGER announce_update AFTER UPDATE ON item_merge_rules REFERENCING NEW TABLE AS changed FOR EACH STATEMENT EXECUTE FUNCTION items_changed();

CREATE TRIGGER blocker_changed AFTER INSERT ON item_activities FOR EACH ROW WHEN ((new.field = ANY (ARRAY['state'::text, 'archive'::text]))) EXECUTE FUNCTION blocker_changed();

CREATE TRIGGER find_mentions BEFORE INSERT OR UPDATE OF new_value ON item_activities FOR EACH ROW EXECUTE FUNCTION find_mentions();

CREATE TRIGGER item_closed_at BEFORE INSERT OR UPDATE OF state_id, completed_at ON work_items FOR EACH ROW EXECUTE FUNCTION item_closed_at();

CREATE TRIGGER rank_item BEFORE INSERT ON work_items FOR EACH ROW EXECUTE FUNCTION rank_item();

CREATE TRIGGER relation_scope BEFORE INSERT OR UPDATE ON item_relations FOR EACH ROW EXECUTE FUNCTION relation_scope();

CREATE TRIGGER saved_view_slug BEFORE INSERT OR UPDATE ON saved_views FOR EACH ROW EXECUTE FUNCTION saved_view_slug();

CREATE TRIGGER seed_project_view AFTER INSERT ON project_states REFERENCING NEW TABLE AS added FOR EACH STATEMENT EXECUTE FUNCTION seed_project_views();

CREATE TRIGGER touch_item AFTER INSERT ON item_activities FOR EACH ROW WHEN ((new.field <> ALL (ARRAY['reminder'::text, 'code'::text, 'comment edited'::text]))) EXECUTE FUNCTION touch_item();

CREATE TRIGGER work_item_parent_changed BEFORE INSERT OR UPDATE ON item_relations FOR EACH ROW WHEN ((new.kind = 'parent'::text)) EXECUTE FUNCTION check_relation_parent();

-- migrate: down
DROP TRIGGER announce_delete ON comment_reactions;
DROP TRIGGER announce_delete ON item_activities;
DROP TRIGGER announce_delete ON item_assignees;
DROP TRIGGER announce_delete ON item_attachments;
DROP TRIGGER announce_delete ON item_code_links;
DROP TRIGGER announce_delete ON item_labels;
DROP TRIGGER announce_delete ON item_links;
DROP TRIGGER announce_delete ON item_merge_rules;
DROP TRIGGER announce_insert ON ai_replies;
DROP TRIGGER announce_insert ON comment_reactions;
DROP TRIGGER announce_insert ON item_activities;
DROP TRIGGER announce_insert ON item_assignees;
DROP TRIGGER announce_insert ON item_attachments;
DROP TRIGGER announce_insert ON item_code_links;
DROP TRIGGER announce_insert ON item_labels;
DROP TRIGGER announce_insert ON item_links;
DROP TRIGGER announce_insert ON item_merge_rules;
DROP TRIGGER announce_update ON ai_replies;
DROP TRIGGER announce_update ON item_activities;
DROP TRIGGER announce_update ON item_assignees;
DROP TRIGGER announce_update ON item_attachments;
DROP TRIGGER announce_update ON item_code_links;
DROP TRIGGER announce_update ON item_labels;
DROP TRIGGER announce_update ON item_links;
DROP TRIGGER announce_update ON item_merge_rules;
DROP TRIGGER blocker_changed ON item_activities;
DROP TRIGGER find_mentions ON item_activities;
DROP TRIGGER item_closed_at ON work_items;
DROP TRIGGER rank_item ON work_items;
DROP TRIGGER relation_scope ON item_relations;
DROP TRIGGER saved_view_slug ON saved_views;
DROP TRIGGER seed_project_view ON project_states;
DROP TRIGGER touch_item ON item_activities;
DROP TRIGGER work_item_parent_changed ON item_relations;
DROP FUNCTION collect(item_activities, uuid, bigint, timestamp with time zone),
 continues(item_activities, item_activities);
DROP FUNCTION assignee_names(uuid),
 blocker_changed(),
 change_text(text, text),
 check_relation_parent(),
 field_words(uuid, text, text[]),
 file_usable(uuid, uuid),
 file_linked(uuid),
 find_mentions(),
 is_blocked(uuid),
 item_by_key(text, bigint),
 item_changed(),
 item_closed_at(),
 item_followers(uuid),
 items_changed(),
 mentioned(text),
 moved_state(uuid, uuid),
 names_one_file(text),
 note_blocked(uuid, uuid),
 note_merge_held(uuid, uuid, uuid),
 plain_mentions(text),
 rank_item(),
 reactions_changed(),
 relation_scope(),
 saved_view_slug(),
 seed_project_view(uuid),
 seed_project_views(),
 send_reminders(),
 standalone_file(uuid, uuid, bigint),
 text_files(text),
 text_mentions(uuid, uuid, text, text, uuid[]),
 touch_item();
