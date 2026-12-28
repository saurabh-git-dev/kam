-- description: Pilot remembers what a person asks it to, and the switches and limit for it
-- migrate: up
CREATE TABLE pilot_memories (
    id uuid DEFAULT gen_random_uuid() NOT NULL,
    person_id uuid NOT NULL,
    text text NOT NULL,
    projects uuid[] DEFAULT '{}'::uuid[] NOT NULL,
    item_id uuid,
    surface text DEFAULT ''::text NOT NULL,
    source jsonb,
    session_id uuid,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    used_at timestamp with time zone DEFAULT now() NOT NULL,
    CONSTRAINT pilot_memories_text_check CHECK ((length(text) >= 1) AND (length(text) <= 500)),
    CONSTRAINT pilot_memories_source_check CHECK ((source IS NULL) OR (jsonb_typeof(source) = 'object')),
    CONSTRAINT pilot_memories_pkey PRIMARY KEY (id),
    CONSTRAINT pilot_memories_person_id_fkey FOREIGN KEY (person_id) REFERENCES people(id) ON DELETE CASCADE,
    CONSTRAINT pilot_memories_item_id_fkey FOREIGN KEY (item_id) REFERENCES work_items(id) ON DELETE SET NULL,
    CONSTRAINT pilot_memories_session_id_fkey FOREIGN KEY (session_id) REFERENCES pilot_sessions(id) ON DELETE SET NULL
);
-- A person's memories, most recently used first: the short list for each answer, the Memory page and the limit.
CREATE INDEX pilot_memories_person ON pilot_memories (person_id, used_at DESC);
-- What Pilot remembers about one item.
CREATE INDEX pilot_memories_item ON pilot_memories (item_id) WHERE item_id IS NOT NULL;
-- The search tool, by words.
CREATE INDEX pilot_memories_words ON pilot_memories USING gin (to_tsvector('english'::regconfig, text));
ALTER TABLE people ADD COLUMN pilot_memory boolean DEFAULT true NOT NULL;
ALTER TABLE pilot_settings ADD COLUMN memory boolean DEFAULT true NOT NULL,
 ADD COLUMN memory_limit integer DEFAULT 200 NOT NULL,
 ADD CONSTRAINT pilot_settings_memory_limit_check CHECK (((memory_limit >= 1) AND (memory_limit <= 2000)));
-- Admins and members have their memories; viewers and custom roles get them when an admin ticks them.
INSERT INTO role_permissions (kind, role, permission) VALUES ('instance', 'admin', 'memories.read'), ('instance', 'admin', 'memories.write'),
    ('instance', 'member', 'memories.read'), ('instance', 'member', 'memories.write') ON CONFLICT DO NOTHING;
-- migrate: down
DELETE FROM role_permissions WHERE kind = 'instance' AND permission IN ('memories.read', 'memories.write');
ALTER TABLE pilot_settings DROP COLUMN memory_limit, DROP COLUMN memory;
ALTER TABLE people DROP COLUMN pilot_memory;
DROP TABLE pilot_memories;
