-- description: What Pilot read of a person's other session is kept in the session that asked, as a reference message
-- migrate: up
ALTER TABLE pilot_messages DROP CONSTRAINT pilot_messages_role_check,
 ADD CONSTRAINT pilot_messages_role_check CHECK ((role = ANY (ARRAY['user'::text, 'assistant'::text, 'summary'::text, 'reference'::text]))),
 ADD COLUMN refers_session_id uuid,
 ADD COLUMN refers_until_id bigint,
 ADD CONSTRAINT pilot_messages_refers_session_id_fkey FOREIGN KEY (refers_session_id) REFERENCES pilot_sessions(id) ON DELETE SET NULL;
-- migrate: down
DELETE FROM pilot_messages WHERE role='reference';
ALTER TABLE pilot_messages DROP COLUMN refers_until_id, DROP COLUMN refers_session_id,
 DROP CONSTRAINT pilot_messages_role_check,
 ADD CONSTRAINT pilot_messages_role_check CHECK ((role = ANY (ARRAY['user'::text, 'assistant'::text, 'summary'::text])));
