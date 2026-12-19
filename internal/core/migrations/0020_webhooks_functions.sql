-- description: The functions and triggers of webhooks and their deliveries
-- migrate: up
CREATE OR REPLACE FUNCTION queue_webhooks() RETURNS trigger
    LANGUAGE plpgsql
    AS $$
DECLARE what text := CASE NEW.field WHEN 'created' THEN 'item.created' WHEN 'comment' THEN 'comment.created' ELSE 'item.changed' END;
BEGIN
 IF NOT EXISTS(SELECT 1 FROM webhooks WHERE enabled) THEN RETURN NULL; END IF;
 INSERT INTO webhook_deliveries(webhook_id,activity_id,event)
 SELECT h.id,NEW.id,what FROM webhooks h JOIN work_items w ON w.id=NEW.item_id
 WHERE h.enabled AND what=ANY(h.events) AND webhook_reads(h,w.project_id);
 RETURN NULL;
END $$;

CREATE OR REPLACE TRIGGER queue_webhooks AFTER INSERT ON item_activity FOR EACH ROW WHEN (((new.field <> 'reminder'::text) AND (new.via <> 'import'::text))) EXECUTE FUNCTION queue_webhooks();

CREATE OR REPLACE FUNCTION webhook_reads(hook public.webhooks, project uuid) RETURNS boolean
    LANGUAGE sql STABLE
    AS $$
 SELECT EXISTS(SELECT 1 FROM people p WHERE p.id=hook.owner AND p.active) AND project_can(project,hook.owner,'project.read')
  AND EXISTS(SELECT 1 FROM projects p WHERE p.id=project)
  AND (hook.all_projects OR EXISTS(SELECT 1 FROM webhook_projects w WHERE w.webhook_id=hook.id AND w.project_id=project))
$$;

-- migrate: down
DROP TRIGGER IF EXISTS queue_webhooks ON item_activity;
DROP FUNCTION IF EXISTS queue_webhooks;
DROP FUNCTION IF EXISTS webhook_reads;
