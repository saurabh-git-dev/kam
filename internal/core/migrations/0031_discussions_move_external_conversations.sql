-- description: Moves the linked conversations into the discussion tables and drops their own
-- migrate: up
-- Each channel of a provider becomes one row, with nothing read from the provider. Its workspace is not known yet.
INSERT INTO discussion_channels(kind,source,key)
SELECT DISTINCT 'external',o.provider,o.channel FROM external_conversation_objects o;

INSERT INTO item_discussion_links(item_id,channel_id,thread_key,message_key,linked_by,linked_at)
SELECT l.item_id,c.id,o.thread,o.message,l.linked_by,l.linked_at
FROM item_external_conversation_links l JOIN external_conversation_objects o ON o.id=l.object_id
JOIN discussion_channels c ON c.source=o.provider AND c.key=o.channel;

-- A link with updates on is a subscription to its thread, without comments, as it was.
INSERT INTO item_subscriptions(item_id,channel_id,thread_key,comments,subscribed_by)
SELECT DISTINCT ON (l.item_id,c.id,o.thread) l.item_id,c.id,o.thread,false,l.updates_by
FROM item_external_conversation_links l JOIN external_conversation_objects o ON o.id=l.object_id
JOIN discussion_channels c ON c.source=o.provider AND c.key=o.channel
WHERE l.updates_by IS NOT NULL
ORDER BY l.item_id,c.id,o.thread,l.linked_at;

-- A change that waits with updates off was never going to be posted, so it is left behind.
INSERT INTO discussion_posts(item_id,channel_id,thread_key,activity_id,subscription_id,shared_by,due_at,attempts,sent_at)
SELECT x.item_id,c.id,o.thread,x.activity_id,CASE WHEN x.shared_by IS NULL THEN s.id END,x.shared_by,x.due_at,x.attempts,x.sent_at
FROM external_conversation_posts x JOIN external_conversation_objects o ON o.id=x.object_id
JOIN discussion_channels c ON c.source=o.provider AND c.key=o.channel
LEFT JOIN item_subscriptions s ON s.item_id=x.item_id AND s.channel_id=c.id AND s.thread_key=o.thread
WHERE x.shared_by IS NOT NULL OR s.id IS NOT NULL
ON CONFLICT DO NOTHING;

DROP TRIGGER queue_external_conversation_post ON item_activities;
DROP FUNCTION queue_external_conversation_post();
DROP TABLE external_conversation_posts,
 item_external_conversation_links,
 external_conversation_objects;

-- migrate: down
DO $$
BEGIN
 IF EXISTS(SELECT 1 FROM discussion_messages) THEN
  RAISE EXCEPTION 'messages of discussions are stored, and going back would remove them: remove them first';
 END IF;
END $$;

CREATE TABLE external_conversation_objects (
    id bigint GENERATED ALWAYS AS IDENTITY NOT NULL,
    provider text NOT NULL,
    channel text NOT NULL,
    thread text NOT NULL,
    message text DEFAULT ''::text NOT NULL,
    CONSTRAINT external_conversation_objects_pkey PRIMARY KEY (id),
    CONSTRAINT external_conversation_objects_place_key UNIQUE (provider, channel, thread, message)
);

CREATE TABLE item_external_conversation_links (
    item_id uuid NOT NULL,
    object_id bigint NOT NULL,
    linked_by uuid,
    linked_at timestamp with time zone DEFAULT now() NOT NULL,
    updates_by uuid,
    CONSTRAINT item_external_conversation_links_pkey PRIMARY KEY (item_id, object_id),
    CONSTRAINT item_external_conversation_links_item_id_fkey FOREIGN KEY (item_id) REFERENCES work_items(id) ON DELETE CASCADE,
    CONSTRAINT item_external_conversation_links_linked_by_fkey FOREIGN KEY (linked_by) REFERENCES people(id) ON DELETE SET NULL,
    CONSTRAINT item_external_conversation_links_object_id_fkey FOREIGN KEY (object_id) REFERENCES external_conversation_objects(id) ON DELETE CASCADE,
    CONSTRAINT item_external_conversation_links_updates_by_fkey FOREIGN KEY (updates_by) REFERENCES people(id) ON DELETE SET NULL
);
CREATE INDEX item_external_conversation_links_object ON item_external_conversation_links (object_id);

CREATE TABLE external_conversation_posts (
    item_id uuid NOT NULL,
    object_id bigint NOT NULL,
    activity_id bigint NOT NULL,
    shared_by uuid,
    due_at timestamp with time zone DEFAULT (now() + '00:00:20'::interval) NOT NULL,
    attempts integer DEFAULT 0 NOT NULL,
    sent_at timestamp with time zone,
    CONSTRAINT external_conversation_posts_pkey PRIMARY KEY (item_id, object_id, activity_id),
    CONSTRAINT external_conversation_posts_activity_id_fkey FOREIGN KEY (activity_id) REFERENCES item_activities(id) ON DELETE CASCADE,
    CONSTRAINT external_conversation_posts_item_id_object_id_fkey FOREIGN KEY (item_id, object_id) REFERENCES item_external_conversation_links(item_id, object_id) ON DELETE CASCADE,
    CONSTRAINT external_conversation_posts_shared_by_fkey FOREIGN KEY (shared_by) REFERENCES people(id) ON DELETE CASCADE
);
CREATE INDEX external_conversation_posts_due ON external_conversation_posts (due_at) WHERE (sent_at IS NULL);

-- The links to a provider's channels go back, a thread subscription as the link's updates. A subscription to a
-- channel itself, and one that the provider stopped, had no place there.
INSERT INTO external_conversation_objects(provider,channel,thread,message)
SELECT DISTINCT c.source,c.key,l.thread_key,l.message_key
FROM item_discussion_links l JOIN discussion_channels c ON c.id=l.channel_id WHERE c.source<>'';

INSERT INTO item_external_conversation_links(item_id,object_id,linked_by,linked_at,updates_by)
SELECT DISTINCT ON (l.item_id,o.id) l.item_id,o.id,l.linked_by,l.linked_at,s.subscribed_by
FROM item_discussion_links l JOIN discussion_channels c ON c.id=l.channel_id
JOIN external_conversation_objects o ON o.provider=c.source AND o.channel=c.key AND o.thread=l.thread_key AND o.message=l.message_key
LEFT JOIN item_subscriptions s ON s.item_id=l.item_id AND s.channel_id=l.channel_id AND s.thread_key=l.thread_key AND s.stopped_at IS NULL
ORDER BY l.item_id,o.id,l.linked_at;

INSERT INTO external_conversation_posts(item_id,object_id,activity_id,shared_by,due_at,attempts,sent_at)
SELECT DISTINCT ON (x.id) x.item_id,o.id,x.activity_id,x.shared_by,x.due_at,x.attempts,x.sent_at
FROM discussion_posts x JOIN discussion_channels c ON c.id=x.channel_id
JOIN external_conversation_objects o ON o.provider=c.source AND o.channel=c.key AND o.thread=x.thread_key
JOIN item_external_conversation_links l ON l.item_id=x.item_id AND l.object_id=o.id
ORDER BY x.id,o.message
ON CONFLICT DO NOTHING;

CREATE TRIGGER announce_delete AFTER DELETE ON item_external_conversation_links REFERENCING OLD TABLE AS changed FOR EACH STATEMENT EXECUTE FUNCTION items_changed();
CREATE TRIGGER announce_insert AFTER INSERT ON item_external_conversation_links REFERENCING NEW TABLE AS changed FOR EACH STATEMENT EXECUTE FUNCTION items_changed();
CREATE TRIGGER announce_update AFTER UPDATE ON item_external_conversation_links REFERENCING NEW TABLE AS changed FOR EACH STATEMENT EXECUTE FUNCTION items_changed();

CREATE FUNCTION queue_external_conversation_post() RETURNS trigger
    LANGUAGE plpgsql
    AS $$
BEGIN
 INSERT INTO external_conversation_posts(item_id,object_id,activity_id)
 SELECT l.item_id,l.object_id,NEW.id FROM item_external_conversation_links l
 WHERE l.item_id=NEW.item_id AND l.updates_by IS NOT NULL AND NEW.field IN ('state','assignee');
 RETURN NEW;
END $$;

CREATE TRIGGER queue_external_conversation_post AFTER INSERT ON item_activities FOR EACH ROW WHEN ((new.via <> 'import'::text)) EXECUTE FUNCTION queue_external_conversation_post();
