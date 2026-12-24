-- description: A chat keeps its model, effort and how much of the model's window it fills; a summary can stand for older messages
-- migrate: up
-- The model goes when it is removed from the registry; the person then picks another. Context is the prompt size of
-- the chat's last call, as the provider counted it, or an estimate from the text before any answer.
ALTER TABLE pilot_chats ADD COLUMN model_id uuid,
 ADD COLUMN effort text DEFAULT ''::text NOT NULL,
 ADD COLUMN context_tokens integer,
 ADD COLUMN context_estimated boolean DEFAULT true NOT NULL,
 ADD CONSTRAINT pilot_chats_model_id_fkey FOREIGN KEY (model_id) REFERENCES ai_models(id) ON DELETE SET NULL;
-- A summary message stands for the messages up to covers_id: models read it in their place, people still see them.
ALTER TABLE pilot_messages ADD COLUMN covers_id bigint,
 DROP CONSTRAINT pilot_messages_role_check,
 ADD CONSTRAINT pilot_messages_role_check CHECK ((role = ANY (ARRAY['user'::text, 'assistant'::text, 'summary'::text])));

-- migrate: down
DELETE FROM pilot_messages WHERE role='summary';
ALTER TABLE pilot_messages DROP CONSTRAINT pilot_messages_role_check,
 ADD CONSTRAINT pilot_messages_role_check CHECK ((role = ANY (ARRAY['user'::text, 'assistant'::text]))),
 DROP COLUMN covers_id;
ALTER TABLE pilot_chats DROP COLUMN context_estimated, DROP COLUMN context_tokens, DROP COLUMN effort, DROP COLUMN model_id;
