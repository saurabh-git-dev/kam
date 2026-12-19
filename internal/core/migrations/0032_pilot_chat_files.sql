-- description: Files that a person adds to their own Pilot chat; storage forgets them with the chat
-- migrate: up
CREATE TABLE ai_chat_files (
    id uuid PRIMARY KEY,
    chat_id uuid NOT NULL REFERENCES ai_chats(id) ON DELETE CASCADE,
    file_name text NOT NULL,
    size_bytes bigint NOT NULL,
    media_type text DEFAULT '' NOT NULL,
    sha256 text DEFAULT '' NOT NULL,
    created_at timestamp with time zone DEFAULT now() NOT NULL
);
CREATE INDEX ai_chat_files_chat ON ai_chat_files(chat_id);

-- A deleted chat, or a deleted person, takes their files along; the stored bytes wait for the cleanup.
CREATE FUNCTION ai_chat_files_discard() RETURNS trigger LANGUAGE plpgsql AS $$
BEGIN
    INSERT INTO discarded_files(id) VALUES (OLD.id) ON CONFLICT DO NOTHING;
    RETURN OLD;
END
$$;
CREATE TRIGGER ai_chat_files_discard AFTER DELETE ON ai_chat_files FOR EACH ROW EXECUTE FUNCTION ai_chat_files_discard();
-- migrate: down
INSERT INTO discarded_files(id) SELECT id FROM ai_chat_files ON CONFLICT DO NOTHING;
DROP TABLE ai_chat_files;
DROP FUNCTION ai_chat_files_discard();
