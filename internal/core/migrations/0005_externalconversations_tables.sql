-- description: The conversations of chat services linked to work items, and the posts that wait for them
-- migrate: up
-- External conversations: conversations of chat services linked to work items, and the changes that wait for them.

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

-- migrate: down
DROP TABLE external_conversation_posts,
 item_external_conversation_links,
 external_conversation_objects;
