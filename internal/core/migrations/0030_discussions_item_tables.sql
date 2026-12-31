-- description: Discussions: the links and subscriptions of work items, and the posts that wait for them
-- migrate: up
-- A work item linked to a channel (empty thread_key), to a thread of it (empty message_key), or to one message.
-- synced: the thread's messages are stored.
CREATE TABLE item_discussion_links (
    id bigint GENERATED ALWAYS AS IDENTITY,
    item_id uuid NOT NULL,
    channel_id uuid NOT NULL,
    thread_key text DEFAULT ''::text NOT NULL,
    message_key text DEFAULT ''::text NOT NULL,
    synced boolean DEFAULT false NOT NULL,
    linked_by uuid,
    linked_at timestamp with time zone DEFAULT now() NOT NULL,
    CONSTRAINT item_discussion_links_pkey PRIMARY KEY (id),
    CONSTRAINT item_discussion_links_place_key UNIQUE (item_id, channel_id, thread_key, message_key),
    CONSTRAINT item_discussion_links_item_id_fkey FOREIGN KEY (item_id) REFERENCES work_items(id) ON DELETE CASCADE,
    CONSTRAINT item_discussion_links_channel_id_fkey FOREIGN KEY (channel_id) REFERENCES discussion_channels(id) ON DELETE CASCADE,
    CONSTRAINT item_discussion_links_linked_by_fkey FOREIGN KEY (linked_by) REFERENCES people(id) ON DELETE SET NULL
);
-- The items linked to a channel, and whether a thread of it is synced.
CREATE INDEX item_discussion_links_channel ON item_discussion_links (channel_id, thread_key);

-- A work item whose changes are posted in a channel (empty thread_key), or in one thread of it, as subscribed_by.
-- comments: new comments are posted as replies. card_key is the item's card in the channel, which later changes go
-- under. stopped_at: the provider can no longer post there.
CREATE TABLE item_subscriptions (
    id bigint GENERATED ALWAYS AS IDENTITY,
    item_id uuid NOT NULL,
    channel_id uuid NOT NULL,
    thread_key text DEFAULT ''::text NOT NULL,
    comments boolean DEFAULT true NOT NULL,
    subscribed_by uuid NOT NULL,
    card_key text,
    stopped_at timestamp with time zone,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    CONSTRAINT item_subscriptions_pkey PRIMARY KEY (id),
    CONSTRAINT item_subscriptions_place_key UNIQUE (item_id, channel_id, thread_key),
    CONSTRAINT item_subscriptions_item_id_fkey FOREIGN KEY (item_id) REFERENCES work_items(id) ON DELETE CASCADE,
    CONSTRAINT item_subscriptions_channel_id_fkey FOREIGN KEY (channel_id) REFERENCES discussion_channels(id) ON DELETE CASCADE,
    CONSTRAINT item_subscriptions_subscribed_by_fkey FOREIGN KEY (subscribed_by) REFERENCES people(id) ON DELETE CASCADE
);
-- The subscriptions of a channel.
CREATE INDEX item_subscriptions_channel ON item_subscriptions (channel_id);

-- A change of an item that waits to be posted: for a subscription, or a comment someone shared by hand, which has
-- no subscription_id.
CREATE TABLE discussion_posts (
    id bigint GENERATED ALWAYS AS IDENTITY,
    item_id uuid NOT NULL,
    channel_id uuid NOT NULL,
    thread_key text DEFAULT ''::text NOT NULL,
    activity_id bigint NOT NULL,
    subscription_id bigint,
    shared_by uuid,
    due_at timestamp with time zone DEFAULT (now() + '00:00:20'::interval) NOT NULL,
    attempts integer DEFAULT 0 NOT NULL,
    sent_at timestamp with time zone,
    CONSTRAINT discussion_posts_pkey PRIMARY KEY (id),
    CONSTRAINT discussion_posts_place_key UNIQUE (item_id, channel_id, thread_key, activity_id),
    CONSTRAINT discussion_posts_item_id_fkey FOREIGN KEY (item_id) REFERENCES work_items(id) ON DELETE CASCADE,
    CONSTRAINT discussion_posts_channel_id_fkey FOREIGN KEY (channel_id) REFERENCES discussion_channels(id) ON DELETE CASCADE,
    CONSTRAINT discussion_posts_activity_id_fkey FOREIGN KEY (activity_id) REFERENCES item_activities(id) ON DELETE CASCADE,
    CONSTRAINT discussion_posts_subscription_id_fkey FOREIGN KEY (subscription_id) REFERENCES item_subscriptions(id) ON DELETE CASCADE,
    CONSTRAINT discussion_posts_shared_by_fkey FOREIGN KEY (shared_by) REFERENCES people(id) ON DELETE CASCADE
);
CREATE INDEX discussion_posts_due ON discussion_posts (due_at) WHERE (sent_at IS NULL);

-- migrate: down
DROP TABLE discussion_posts,
 item_subscriptions,
 item_discussion_links;
