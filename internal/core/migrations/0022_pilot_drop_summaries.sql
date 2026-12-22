-- description: Item summaries are each person's own chats now, so the shared table goes
-- migrate: up
DROP TABLE pilot_summaries;
-- migrate: down
CREATE TABLE pilot_summaries (
    item_id uuid NOT NULL,
    body text NOT NULL,
    source_hash bytea NOT NULL,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    CONSTRAINT pilot_summaries_pkey PRIMARY KEY (item_id),
    CONSTRAINT pilot_summaries_item_id_fkey FOREIGN KEY (item_id) REFERENCES work_items(id) ON DELETE CASCADE
);
