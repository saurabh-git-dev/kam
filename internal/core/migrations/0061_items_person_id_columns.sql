-- description: Columns that point at a person end in _id: actor_id, author_id, owner_id, recipient_id and person_id
-- migrate: up
ALTER TABLE item_activities RENAME COLUMN actor TO actor_id;
ALTER TABLE item_activities RENAME CONSTRAINT item_activities_actor_fkey TO item_activities_actor_id_fkey;
ALTER TABLE item_comments RENAME COLUMN author TO author_id;
ALTER TABLE item_comments RENAME CONSTRAINT item_comments_author_fkey TO item_comments_author_id_fkey;
ALTER TABLE oauth_apps RENAME COLUMN owner TO owner_id;
ALTER TABLE oauth_apps RENAME CONSTRAINT oauth_apps_owner_fkey TO oauth_apps_owner_id_fkey;
ALTER TABLE webhooks RENAME COLUMN owner TO owner_id;
ALTER TABLE webhooks RENAME CONSTRAINT webhooks_owner_fkey TO webhooks_owner_id_fkey;
ALTER TABLE inbox_entries RENAME COLUMN recipient TO recipient_id;
ALTER TABLE inbox_entries RENAME CONSTRAINT inbox_entries_recipient_fkey TO inbox_entries_recipient_id_fkey;
ALTER TABLE inbox_queue RENAME COLUMN recipient TO recipient_id;
ALTER TABLE inbox_queue RENAME CONSTRAINT inbox_queue_recipient_fkey TO inbox_queue_recipient_id_fkey;
ALTER TABLE wiki_draft_people RENAME COLUMN person TO person_id;
ALTER TABLE wiki_draft_people RENAME CONSTRAINT wiki_draft_people_person_fkey TO wiki_draft_people_person_id_fkey;
ALTER INDEX oauth_apps_owner RENAME TO oauth_apps_owner_id;

CREATE OR REPLACE FUNCTION blocker_changed() RETURNS trigger
    LANGUAGE plpgsql
    AS $$
BEGIN
 PERFORM note_blocked(r.target_id,NEW.actor_id) FROM (SELECT target_id FROM item_relations WHERE source_id=NEW.item_id AND kind='blocks' ORDER BY target_id) r;
 RETURN NULL;
END $$;
CREATE OR REPLACE FUNCTION find_mentions() RETURNS trigger
    LANGUAGE plpgsql
    AS $$
BEGIN
 IF NEW.field IN ('comment','comment edited') THEN RETURN NEW; END IF;
 IF NEW.field<>'description' THEN
  NEW.mentions := '{}';
  RETURN NEW;
 END IF;
 NEW.mentions := text_mentions(NEW.item_id,NEW.actor_id,NEW.new_value,
  CASE WHEN TG_OP='UPDATE' THEN OLD.new_value ELSE coalesce(NEW.old_value,'') END,
  CASE WHEN TG_OP='UPDATE' THEN OLD.mentions ELSE '{}' END);
 RETURN NEW;
END
$$;
CREATE OR REPLACE FUNCTION note_blocked(item uuid, who uuid) RETURNS void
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
  INSERT INTO item_activities(item_id,actor_id,field,old_value,new_value)
   VALUES(item,who,'blocked',CASE WHEN is_now THEN 'unblocked' ELSE 'blocked' END,CASE WHEN is_now THEN 'blocked' ELSE 'unblocked' END);
 END IF;
END $$;
CREATE OR REPLACE FUNCTION webhook_reads(hook webhooks, project uuid) RETURNS boolean
    LANGUAGE sql STABLE
    AS $$
 SELECT EXISTS(SELECT 1 FROM people p WHERE p.id=hook.owner_id AND p.active) AND project_can(project,hook.owner_id,'project.read')
  AND EXISTS(SELECT 1 FROM projects p WHERE p.id=project)
  AND (hook.all_projects OR EXISTS(SELECT 1 FROM webhook_projects w WHERE w.webhook_id=hook.id AND w.project_id=project))
$$;
-- migrate: down
CREATE OR REPLACE FUNCTION blocker_changed() RETURNS trigger
    LANGUAGE plpgsql
    AS $$
BEGIN
 PERFORM note_blocked(r.target_id,NEW.actor) FROM (SELECT target_id FROM item_relations WHERE source_id=NEW.item_id AND kind='blocks' ORDER BY target_id) r;
 RETURN NULL;
END $$;
CREATE OR REPLACE FUNCTION find_mentions() RETURNS trigger
    LANGUAGE plpgsql
    AS $$
BEGIN
 IF NEW.field IN ('comment','comment edited') THEN RETURN NEW; END IF;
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
CREATE OR REPLACE FUNCTION note_blocked(item uuid, who uuid) RETURNS void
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
CREATE OR REPLACE FUNCTION webhook_reads(hook webhooks, project uuid) RETURNS boolean
    LANGUAGE sql STABLE
    AS $$
 SELECT EXISTS(SELECT 1 FROM people p WHERE p.id=hook.owner AND p.active) AND project_can(project,hook.owner,'project.read')
  AND EXISTS(SELECT 1 FROM projects p WHERE p.id=project)
  AND (hook.all_projects OR EXISTS(SELECT 1 FROM webhook_projects w WHERE w.webhook_id=hook.id AND w.project_id=project))
$$;

ALTER INDEX oauth_apps_owner_id RENAME TO oauth_apps_owner;
ALTER TABLE wiki_draft_people RENAME CONSTRAINT wiki_draft_people_person_id_fkey TO wiki_draft_people_person_fkey;
ALTER TABLE wiki_draft_people RENAME COLUMN person_id TO person;
ALTER TABLE inbox_queue RENAME CONSTRAINT inbox_queue_recipient_id_fkey TO inbox_queue_recipient_fkey;
ALTER TABLE inbox_queue RENAME COLUMN recipient_id TO recipient;
ALTER TABLE inbox_entries RENAME CONSTRAINT inbox_entries_recipient_id_fkey TO inbox_entries_recipient_fkey;
ALTER TABLE inbox_entries RENAME COLUMN recipient_id TO recipient;
ALTER TABLE webhooks RENAME CONSTRAINT webhooks_owner_id_fkey TO webhooks_owner_fkey;
ALTER TABLE webhooks RENAME COLUMN owner_id TO owner;
ALTER TABLE oauth_apps RENAME CONSTRAINT oauth_apps_owner_id_fkey TO oauth_apps_owner_fkey;
ALTER TABLE oauth_apps RENAME COLUMN owner_id TO owner;
ALTER TABLE item_comments RENAME CONSTRAINT item_comments_author_id_fkey TO item_comments_author_fkey;
ALTER TABLE item_comments RENAME COLUMN author_id TO author;
ALTER TABLE item_activities RENAME CONSTRAINT item_activities_actor_id_fkey TO item_activities_actor_fkey;
ALTER TABLE item_activities RENAME COLUMN actor_id TO actor;
