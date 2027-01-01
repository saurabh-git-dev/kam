-- description: Discussions: the files of messages, and whether a channel keeps them
-- migrate: up
-- Whether the files of new messages are stored too.
ALTER TABLE discussion_channels ADD COLUMN keep_files boolean DEFAULT true NOT NULL;

-- A file of a message in a discussion channel. The row is made with the message; the stored file comes later, when
-- the provider has fetched it, or never, and then skipped says why.
CREATE TABLE discussion_message_files (
    id bigint GENERATED ALWAYS AS IDENTITY,
    message_id bigint NOT NULL,
    key text NOT NULL,
    position integer DEFAULT 0 NOT NULL,
    name text NOT NULL,
    size_bytes bigint DEFAULT 0 NOT NULL,
    media_type text DEFAULT ''::text NOT NULL,
    file_id uuid,
    skipped text DEFAULT ''::text NOT NULL,
    attempts integer DEFAULT 0 NOT NULL,
    due_at timestamp with time zone DEFAULT now(),
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    CONSTRAINT discussion_message_files_pkey PRIMARY KEY (id),
    CONSTRAINT discussion_message_files_message_id_key_key UNIQUE (message_id, key),
    CONSTRAINT discussion_message_files_name_check CHECK ((length(name) >= 1) AND (length(name) <= 200)),
    CONSTRAINT discussion_message_files_size_bytes_check CHECK (size_bytes >= 0),
    CONSTRAINT discussion_message_files_message_id_fkey FOREIGN KEY (message_id) REFERENCES discussion_messages(id) ON DELETE CASCADE,
    CONSTRAINT discussion_message_files_file_id_fkey FOREIGN KEY (file_id) REFERENCES files(id)
);
-- The fetch round claims the next file that waits.
CREATE INDEX discussion_message_files_due ON discussion_message_files (due_at, id) WHERE (due_at IS NOT NULL);
-- Whether a stored file is still of a message.
CREATE INDEX discussion_message_files_file ON discussion_message_files (file_id) WHERE (file_id IS NOT NULL);

-- migrate: down
DROP TABLE discussion_message_files;
ALTER TABLE discussion_channels DROP COLUMN keep_files;
