-- description: Slack's linked threads and their waiting posts move to core, which posts an item's changes through Slack
-- needs: core/0052_externalconversations_functions
-- migrate: up
INSERT INTO external_conversation_objects(provider,channel,thread)
SELECT DISTINCT 'slack',channel_id,thread_ts FROM slack_item_threads;
INSERT INTO item_external_conversation_links(item_id,object_id,linked_by,linked_at,updates_by)
SELECT t.item_id,o.id,t.linked_by,t.linked_at,t.updates_by FROM slack_item_threads t
JOIN external_conversation_objects o ON o.provider='slack' AND o.channel=t.channel_id AND o.thread=t.thread_ts AND o.message='';
INSERT INTO external_conversation_posts(item_id,object_id,activity_id,shared_by,due_at,attempts,sent_at)
SELECT t.item_id,o.id,x.activity_id,x.shared_by,x.due_at,x.attempts,x.sent_at
FROM slack_thread_posts x JOIN slack_item_threads t ON t.id=x.thread_id
JOIN external_conversation_objects o ON o.provider='slack' AND o.channel=t.channel_id AND o.thread=t.thread_ts AND o.message='';

DROP TRIGGER slack_announce_delete ON slack_item_threads;
DROP TRIGGER slack_announce_insert ON slack_item_threads;
DROP TRIGGER slack_announce_update ON slack_item_threads;
DROP TRIGGER slack_queue_thread_post ON item_activities;
DROP FUNCTION slack_queue_thread_post();
DROP TABLE slack_thread_posts,
 slack_item_threads;

-- migrate: down
CREATE TABLE slack_item_threads (
    one boolean DEFAULT true NOT NULL,
    team_id text NOT NULL,
    channel_id text NOT NULL,
    thread_ts text NOT NULL,
    item_id uuid NOT NULL,
    linked_by uuid,
    linked_at timestamp with time zone DEFAULT now() NOT NULL,
    id uuid DEFAULT gen_random_uuid() NOT NULL,
    updates_by uuid,
    CONSTRAINT slack_item_threads_one_check CHECK (one),
    CONSTRAINT slack_item_threads_id_key UNIQUE (id),
    CONSTRAINT slack_item_threads_pkey PRIMARY KEY (team_id, channel_id, thread_ts, item_id),
    CONSTRAINT slack_item_threads_item_id_fkey FOREIGN KEY (item_id) REFERENCES work_items(id) ON DELETE CASCADE,
    CONSTRAINT slack_item_threads_linked_by_fkey FOREIGN KEY (linked_by) REFERENCES people(id) ON DELETE SET NULL,
    CONSTRAINT slack_item_threads_one_fkey FOREIGN KEY (one) REFERENCES slack_workspace_connections(one) ON DELETE CASCADE,
    CONSTRAINT slack_item_threads_updates_by_fkey FOREIGN KEY (updates_by) REFERENCES people(id) ON DELETE SET NULL
);
CREATE INDEX slack_item_threads_item ON slack_item_threads (item_id);

CREATE TABLE slack_thread_posts (
    thread_id uuid NOT NULL,
    activity_id bigint NOT NULL,
    shared_by uuid,
    due_at timestamp with time zone DEFAULT (now() + '00:00:20'::interval) NOT NULL,
    attempts integer DEFAULT 0 NOT NULL,
    sent_at timestamp with time zone,
    CONSTRAINT slack_thread_posts_pkey PRIMARY KEY (thread_id, activity_id),
    CONSTRAINT slack_thread_posts_activity_id_fkey FOREIGN KEY (activity_id) REFERENCES item_activities(id) ON DELETE CASCADE,
    CONSTRAINT slack_thread_posts_shared_by_fkey FOREIGN KEY (shared_by) REFERENCES people(id) ON DELETE CASCADE,
    CONSTRAINT slack_thread_posts_thread_id_fkey FOREIGN KEY (thread_id) REFERENCES slack_item_threads(id) ON DELETE CASCADE
);
CREATE INDEX slack_thread_posts_due ON slack_thread_posts (due_at) WHERE (sent_at IS NULL);

-- A thread belongs to the connected workspace; without one there is none to keep.
INSERT INTO slack_item_threads(team_id,channel_id,thread_ts,item_id,linked_by,linked_at,updates_by)
SELECT c.team_id,o.channel,o.thread,l.item_id,l.linked_by,l.linked_at,l.updates_by
FROM item_external_conversation_links l JOIN external_conversation_objects o ON o.id=l.object_id AND o.provider='slack' AND o.message=''
CROSS JOIN slack_workspace_connections c;
INSERT INTO slack_thread_posts(thread_id,activity_id,shared_by,due_at,attempts,sent_at)
SELECT t.id,x.activity_id,x.shared_by,x.due_at,x.attempts,x.sent_at
FROM external_conversation_posts x JOIN external_conversation_objects o ON o.id=x.object_id AND o.provider='slack'
JOIN slack_item_threads t ON t.item_id=x.item_id AND t.channel_id=o.channel AND t.thread_ts=o.thread;
DELETE FROM external_conversation_objects WHERE provider='slack';

CREATE FUNCTION slack_queue_thread_post() RETURNS trigger
    LANGUAGE plpgsql
    AS $$
BEGIN
 INSERT INTO slack_thread_posts(thread_id,activity_id)
 SELECT t.id,NEW.id FROM slack_item_threads t
 WHERE t.item_id=NEW.item_id AND t.updates_by IS NOT NULL AND NEW.field IN ('state','assignee');
 RETURN NEW;
END $$;

CREATE TRIGGER slack_announce_delete AFTER DELETE ON slack_item_threads REFERENCING OLD TABLE AS changed FOR EACH STATEMENT EXECUTE FUNCTION items_changed();

CREATE TRIGGER slack_announce_insert AFTER INSERT ON slack_item_threads REFERENCING NEW TABLE AS changed FOR EACH STATEMENT EXECUTE FUNCTION items_changed();

CREATE TRIGGER slack_announce_update AFTER UPDATE ON slack_item_threads REFERENCING NEW TABLE AS changed FOR EACH STATEMENT EXECUTE FUNCTION items_changed();

CREATE TRIGGER slack_queue_thread_post AFTER INSERT ON item_activities FOR EACH ROW WHEN ((new.via <> 'import'::text)) EXECUTE FUNCTION slack_queue_thread_post();
