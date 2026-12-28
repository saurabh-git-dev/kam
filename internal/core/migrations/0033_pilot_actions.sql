-- description: Pilot's suggestions become actions, which a plan carries out in order
-- migrate: up
ALTER TABLE pilot_suggestions RENAME TO pilot_actions;
ALTER TABLE pilot_actions RENAME CONSTRAINT pilot_suggestions_pkey TO pilot_actions_pkey;
ALTER TABLE pilot_actions RENAME CONSTRAINT pilot_suggestions_session_id_fkey TO pilot_actions_session_id_fkey;
ALTER TABLE pilot_actions RENAME CONSTRAINT pilot_suggestions_item_id_fkey TO pilot_actions_item_id_fkey;
ALTER TABLE pilot_actions RENAME CONSTRAINT pilot_suggestions_project_id_fkey TO pilot_actions_project_id_fkey;
ALTER INDEX pilot_suggestions_session RENAME TO pilot_actions_session;
ALTER INDEX pilot_suggestions_item RENAME TO pilot_actions_item;
ALTER INDEX pilot_suggestions_project RENAME TO pilot_actions_project;
-- Kinds and statuses are the app's: create_item, update_item, comment, link, reminder, memory, sub_session; open,
-- waiting, applied, dismissed, cancelled, failed, undone.
ALTER TABLE pilot_actions DROP CONSTRAINT pilot_suggestions_check, DROP CONSTRAINT pilot_suggestions_status_check;
ALTER TABLE pilot_actions RENAME COLUMN fields TO input;
ALTER TABLE pilot_actions ADD COLUMN kind text DEFAULT 'update_item'::text NOT NULL,
 ADD COLUMN request_id bigint,
 -- The actions of the same plan this one waits for.
 ADD COLUMN needs uuid[] DEFAULT '{}'::uuid[] NOT NULL,
 ADD COLUMN needs_approval boolean DEFAULT true NOT NULL,
 -- Why kam asks, such as a similar open item.
 ADD COLUMN reason text DEFAULT ''::text NOT NULL,
 ADD COLUMN result jsonb,
 ADD COLUMN failure text DEFAULT ''::text NOT NULL,
 ADD COLUMN expires_at timestamp with time zone,
 ADD CONSTRAINT pilot_actions_request_id_fkey FOREIGN KEY (request_id) REFERENCES pilot_requests(id) ON DELETE SET NULL;
UPDATE pilot_actions SET kind='create_item' WHERE is_new;
UPDATE pilot_actions SET expires_at=created_at+CASE WHEN kind='create_item' THEN interval '6 hours' ELSE interval '24 hours' END;
ALTER TABLE pilot_actions DROP COLUMN is_new, ALTER COLUMN expires_at SET NOT NULL, ALTER COLUMN project_id DROP NOT NULL;
CREATE INDEX pilot_actions_request ON pilot_actions (request_id) WHERE request_id IS NOT NULL;

UPDATE schema_history SET down=regexp_replace(down,'\mpilot_suggestions\M','pilot_actions','g');
UPDATE schema_detached SET on_table='pilot_actions' WHERE on_table='pilot_suggestions';
UPDATE schema_detached SET definition=regexp_replace(definition,'\mpilot_suggestions\M','pilot_actions','g');
-- migrate: down
UPDATE schema_history SET down=regexp_replace(down,'\mpilot_actions\M','pilot_suggestions','g');
UPDATE schema_detached SET on_table='pilot_suggestions' WHERE on_table='pilot_actions';
UPDATE schema_detached SET definition=regexp_replace(definition,'\mpilot_actions\M','pilot_suggestions','g');
-- Suggestions knew only changes to items: other actions go, and states they did not have become dismissed.
DELETE FROM pilot_actions WHERE kind NOT IN ('create_item','update_item') OR project_id IS NULL OR kind='update_item' AND item_id IS NULL;
UPDATE pilot_actions SET status='dismissed' WHERE status NOT IN ('open','applied','dismissed','undone');
DROP INDEX pilot_actions_request;
ALTER TABLE pilot_actions ADD COLUMN is_new boolean;
UPDATE pilot_actions SET is_new=(kind='create_item');
ALTER TABLE pilot_actions DROP CONSTRAINT pilot_actions_request_id_fkey, DROP COLUMN expires_at, DROP COLUMN failure, DROP COLUMN result,
 DROP COLUMN reason, DROP COLUMN needs_approval, DROP COLUMN needs, DROP COLUMN request_id, DROP COLUMN kind,
 ALTER COLUMN is_new SET NOT NULL, ALTER COLUMN project_id SET NOT NULL;
ALTER TABLE pilot_actions RENAME COLUMN input TO fields;
ALTER TABLE pilot_actions ADD CONSTRAINT pilot_suggestions_check CHECK ((is_new OR (item_id IS NOT NULL))),
 ADD CONSTRAINT pilot_suggestions_status_check CHECK ((status = ANY (ARRAY['open'::text, 'applied'::text, 'dismissed'::text, 'undone'::text])));
ALTER INDEX pilot_actions_project RENAME TO pilot_suggestions_project;
ALTER INDEX pilot_actions_item RENAME TO pilot_suggestions_item;
ALTER INDEX pilot_actions_session RENAME TO pilot_suggestions_session;
ALTER TABLE pilot_actions RENAME CONSTRAINT pilot_actions_project_id_fkey TO pilot_suggestions_project_id_fkey;
ALTER TABLE pilot_actions RENAME CONSTRAINT pilot_actions_item_id_fkey TO pilot_suggestions_item_id_fkey;
ALTER TABLE pilot_actions RENAME CONSTRAINT pilot_actions_session_id_fkey TO pilot_suggestions_session_id_fkey;
ALTER TABLE pilot_actions RENAME CONSTRAINT pilot_actions_pkey TO pilot_suggestions_pkey;
ALTER TABLE pilot_actions RENAME TO pilot_suggestions;
