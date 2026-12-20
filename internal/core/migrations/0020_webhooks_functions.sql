-- description: The functions and triggers of webhooks and their deliveries
-- migrate: up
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

CREATE FUNCTION webhook_reads(hook webhooks, project uuid) RETURNS boolean
    LANGUAGE sql STABLE
    AS $$
 SELECT EXISTS(SELECT 1 FROM people p WHERE p.id=hook.owner AND p.active) AND project_can(project,hook.owner,'project.read')
  AND EXISTS(SELECT 1 FROM projects p WHERE p.id=project)
  AND (hook.all_projects OR EXISTS(SELECT 1 FROM webhook_projects w WHERE w.webhook_id=hook.id AND w.project_id=project))
$$;

CREATE TRIGGER queue_webhooks AFTER INSERT ON item_activities FOR EACH ROW WHEN (((new.field <> ALL (ARRAY['reminder'::text, 'code'::text, 'comment deleted'::text, 'comment edited'::text])) AND (new.via <> ALL (ARRAY['import'::text, 'restore'::text])))) EXECUTE FUNCTION queue_webhooks();

-- migrate: down
DROP TRIGGER queue_webhooks ON item_activities;
DROP FUNCTION webhook_reads(webhooks, uuid);
DROP FUNCTION queue_webhooks();
