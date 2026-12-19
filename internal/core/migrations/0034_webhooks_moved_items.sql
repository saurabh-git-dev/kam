-- description: A work item that moves to another project is announced to the webhooks of the project it left too
-- migrate: up
CREATE OR REPLACE FUNCTION queue_webhooks() RETURNS trigger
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
-- migrate: down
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
