-- description: A session of Pilot keeps working notes as messages of their own role; roles are checked by the app
-- migrate: up
ALTER TABLE pilot_messages DROP CONSTRAINT pilot_messages_role_check;
-- migrate: down
DELETE FROM pilot_messages WHERE role NOT IN ('user', 'assistant', 'summary', 'reference');
ALTER TABLE pilot_messages ADD CONSTRAINT pilot_messages_role_check CHECK ((role = ANY (ARRAY['user'::text, 'assistant'::text, 'summary'::text, 'reference'::text])));
