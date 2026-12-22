-- description: Webhooks take each change from the notification job, which reads the queue, instead of a trigger
-- migrate: up
DROP TRIGGER queue_webhooks ON item_activities;
DROP FUNCTION queue_webhooks();

-- migrate: down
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

CREATE TRIGGER queue_webhooks AFTER INSERT ON item_activities FOR EACH ROW WHEN (((new.field <> ALL (ARRAY['reminder'::text, 'code'::text, 'comment deleted'::text, 'comment edited'::text])) AND (new.via <> ALL (ARRAY['import'::text, 'restore'::text])))) EXECUTE FUNCTION queue_webhooks();
