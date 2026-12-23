-- description: A chat remembers when its person last opened it, so the list can mark a new answer
-- migrate: up
-- Chats from before count as seen.
ALTER TABLE pilot_chats ADD COLUMN seen_at timestamp with time zone DEFAULT now() NOT NULL;
-- migrate: down
ALTER TABLE pilot_chats DROP COLUMN seen_at;
