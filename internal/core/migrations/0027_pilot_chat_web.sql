-- description: The web as a choice of each chat
-- migrate: up
-- Whether the chat may read the web, where the workspace allows it. Off until the person turns it on.
ALTER TABLE pilot_chats ADD COLUMN web boolean NOT NULL DEFAULT false;

-- migrate: down
ALTER TABLE pilot_chats DROP COLUMN web;
