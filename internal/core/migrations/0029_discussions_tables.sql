-- description: Discussions: the channels kam knows of, their people, members and messages
-- migrate: up
-- A channel kam knows of: a provider's (external) or kam's own (default, reserved).
CREATE TABLE discussion_channels (
    id uuid DEFAULT gen_random_uuid() NOT NULL,
    kind text NOT NULL,
    -- The provider's kind; empty for default.
    source text DEFAULT ''::text NOT NULL,
    -- The provider's workspace the channel is in, such as a Slack team.
    workspace text DEFAULT ''::text NOT NULL,
    -- The provider's channel.
    key text DEFAULT ''::text NOT NULL,
    name text DEFAULT ''::text NOT NULL,
    -- off, channel or thread.
    sync text DEFAULT 'off'::text NOT NULL,
    keep_days integer,
    import_days integer DEFAULT 0 NOT NULL,
    import_cursor text,
    import_due_at timestamp with time zone,
    -- When the provider last confirmed the member list.
    members_synced_at timestamp with time zone,
    -- The provider no longer receives or posts there.
    unreachable_at timestamp with time zone,
    -- Its provider was removed or replaced: read-only from then on.
    archived_at timestamp with time zone,
    created_by uuid,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    CONSTRAINT discussion_channels_pkey PRIMARY KEY (id),
    CONSTRAINT discussion_channels_keep_days_check CHECK ((keep_days IS NULL) OR (keep_days >= 1)),
    CONSTRAINT discussion_channels_import_days_check CHECK (import_days >= 0),
    CONSTRAINT discussion_channels_created_by_fkey FOREIGN KEY (created_by) REFERENCES people(id) ON DELETE SET NULL
);
-- One row for a channel of a workspace of a provider, archived or not.
CREATE UNIQUE INDEX discussion_channels_place ON discussion_channels (source, workspace, key) WHERE (source <> ''::text);
-- The import round claims the next channel that waits.
CREATE INDEX discussion_channels_import ON discussion_channels (import_due_at) WHERE (import_due_at IS NOT NULL);

-- An author or member as a provider knows them. person_id is the kam person, when their account is linked.
CREATE TABLE discussion_people (
    id uuid DEFAULT gen_random_uuid() NOT NULL,
    source text DEFAULT ''::text NOT NULL,
    -- The provider's workspace the person is in.
    workspace text DEFAULT ''::text NOT NULL,
    key text NOT NULL,
    -- person, app, or self for kam's own app.
    kind text DEFAULT 'person'::text NOT NULL,
    -- As the provider names them.
    name text NOT NULL,
    -- Their kam name, kept when the link is removed.
    person_name text,
    person_id uuid,
    CONSTRAINT discussion_people_pkey PRIMARY KEY (id),
    CONSTRAINT discussion_people_source_workspace_key_key UNIQUE (source, workspace, key),
    CONSTRAINT discussion_people_person_id_fkey FOREIGN KEY (person_id) REFERENCES people(id) ON DELETE SET NULL
);
-- Which channels a kam person may read.
CREATE INDEX discussion_people_person ON discussion_people (person_id) WHERE (person_id IS NOT NULL);

-- Who may read a channel: a member the provider reported (discussion_person_id), or a kam person added in kam
-- (person_id, by added_by).
CREATE TABLE discussion_members (
    id bigint GENERATED ALWAYS AS IDENTITY,
    channel_id uuid NOT NULL,
    discussion_person_id uuid,
    person_id uuid,
    added_by uuid,
    added_at timestamp with time zone DEFAULT now() NOT NULL,
    CONSTRAINT discussion_members_pkey PRIMARY KEY (id),
    CONSTRAINT discussion_members_one_check CHECK ((discussion_person_id IS NULL) <> (person_id IS NULL)),
    CONSTRAINT discussion_members_channel_id_fkey FOREIGN KEY (channel_id) REFERENCES discussion_channels(id) ON DELETE CASCADE,
    CONSTRAINT discussion_members_discussion_person_id_fkey FOREIGN KEY (discussion_person_id) REFERENCES discussion_people(id) ON DELETE CASCADE,
    CONSTRAINT discussion_members_person_id_fkey FOREIGN KEY (person_id) REFERENCES people(id) ON DELETE CASCADE,
    CONSTRAINT discussion_members_added_by_fkey FOREIGN KEY (added_by) REFERENCES people(id) ON DELETE SET NULL
);
-- One row for a provider member, and one for a kam person, in a channel.
CREATE UNIQUE INDEX discussion_members_provider ON discussion_members (channel_id, discussion_person_id) WHERE (discussion_person_id IS NOT NULL);
CREATE UNIQUE INDEX discussion_members_added ON discussion_members (channel_id, person_id) WHERE (person_id IS NOT NULL);
-- The channels of one person.
CREATE INDEX discussion_members_of_provider ON discussion_members (discussion_person_id) WHERE (discussion_person_id IS NOT NULL);
CREATE INDEX discussion_members_of_person ON discussion_members (person_id) WHERE (person_id IS NOT NULL);

-- A message of a channel. key is the provider's, empty in a default channel. thread_key is the key of the message
-- that started its thread, its own key for that one. item_id is set on an entry kam posted for a subscription.
CREATE TABLE discussion_messages (
    id bigint GENERATED ALWAYS AS IDENTITY,
    channel_id uuid NOT NULL,
    key text,
    thread_key text,
    author_id uuid,
    item_id uuid,
    text text NOT NULL,
    sent_at timestamp with time zone NOT NULL,
    edited_at timestamp with time zone,
    CONSTRAINT discussion_messages_pkey PRIMARY KEY (id),
    CONSTRAINT discussion_messages_channel_id_key_key UNIQUE (channel_id, key),
    CONSTRAINT discussion_messages_channel_id_fkey FOREIGN KEY (channel_id) REFERENCES discussion_channels(id) ON DELETE CASCADE,
    CONSTRAINT discussion_messages_author_id_fkey FOREIGN KEY (author_id) REFERENCES discussion_people(id) ON DELETE SET NULL,
    CONSTRAINT discussion_messages_item_id_fkey FOREIGN KEY (item_id) REFERENCES work_items(id) ON DELETE SET NULL
);
-- A channel's messages by time: the page, reading a period, and removal by age.
CREATE INDEX discussion_messages_time ON discussion_messages (channel_id, sent_at DESC);
-- One thread in order.
CREATE INDEX discussion_messages_thread ON discussion_messages (channel_id, thread_key, sent_at);
-- Search by words.
CREATE INDEX discussion_messages_words ON discussion_messages USING gin (to_tsvector('english'::regconfig, text));

-- migrate: down
DROP TABLE discussion_messages,
 discussion_members,
 discussion_people,
 discussion_channels;
