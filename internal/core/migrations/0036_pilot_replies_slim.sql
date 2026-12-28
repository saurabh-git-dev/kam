-- description: An answer in a comment is a slim link from the question to its request and its public comment
-- migrate: up
ALTER TABLE pilot_replies ADD COLUMN request_id bigint,
 ADD CONSTRAINT pilot_replies_request_id_key UNIQUE (request_id),
 ADD CONSTRAINT pilot_replies_request_id_fkey FOREIGN KEY (request_id) REFERENCES pilot_requests(id) ON DELETE SET NULL;
-- Each answer is the first request of its session from when the question was asked.
UPDATE pilot_replies r SET request_id=(SELECT q.id FROM pilot_requests q WHERE q.session_id=r.session_id AND q.created_at>=r.created_at-interval '5 seconds'
 ORDER BY q.created_at,q.id LIMIT 1) WHERE r.session_id IS NOT NULL;
UPDATE pilot_replies r SET request_id=NULL WHERE request_id IS NOT NULL
 AND EXISTS(SELECT 1 FROM pilot_replies o WHERE o.request_id=r.request_id AND o.question_id<r.question_id);
-- In a comment's session, what Pilot reads and writes for the comment is public, and the rest of an answer is only
-- for the person who asked; every other session is private to its person.
ALTER TABLE pilot_messages ADD COLUMN audience text DEFAULT 'private'::text NOT NULL;
UPDATE pilot_messages m SET audience='public' FROM pilot_sessions c WHERE c.id=m.session_id AND c.surface='comment';
-- Why an answer failed, and a private answer, now live with the request and its messages.
UPDATE pilot_requests q SET failure=r.message FROM pilot_replies r WHERE r.request_id=q.id AND r.status='failed' AND q.failure='';
UPDATE pilot_messages m SET text=r.private_answer,audience='private' FROM pilot_replies r
 WHERE r.private_answer IS NOT NULL AND m.id=(SELECT max(x.id) FROM pilot_messages x WHERE x.request_id=r.request_id AND x.role='assistant');
-- Whether an answer runs is its request's; the item's page hears of it through the comments.
DROP TRIGGER announce_insert ON pilot_replies;
DROP TRIGGER announce_update ON pilot_replies;
DROP INDEX pilot_replies_session;
DROP INDEX pilot_replies_item;
ALTER TABLE pilot_replies DROP COLUMN session_id, DROP COLUMN item_id, DROP COLUMN person_id, DROP COLUMN status, DROP COLUMN message,
 DROP COLUMN private_answer, DROP COLUMN created_at;
-- migrate: down
ALTER TABLE pilot_messages DROP COLUMN audience;
ALTER TABLE pilot_replies ADD COLUMN item_id uuid, ADD COLUMN person_id uuid, ADD COLUMN session_id uuid, ADD COLUMN status text DEFAULT 'running'::text NOT NULL,
 ADD COLUMN message text DEFAULT ''::text NOT NULL, ADD COLUMN created_at timestamp with time zone DEFAULT now() NOT NULL, ADD COLUMN private_answer text;
UPDATE pilot_replies r SET item_id=c.item_id,person_id=c.author,created_at=c.created_at FROM item_comments c WHERE c.id=r.question_id;
UPDATE pilot_replies r SET session_id=q.session_id,message=q.failure,
 status=CASE WHEN r.answer_id IS NOT NULL OR q.status='done' THEN 'done' WHEN q.status='running' THEN 'running' ELSE 'failed' END
 FROM pilot_requests q WHERE q.id=r.request_id;
UPDATE pilot_replies r SET private_answer=nullif(m.text,'') FROM pilot_messages m
 WHERE r.answer_id IS NULL AND m.id=(SELECT max(x.id) FROM pilot_messages x WHERE x.request_id=r.request_id AND x.role='assistant');
UPDATE pilot_replies SET status='failed' WHERE request_id IS NULL AND answer_id IS NULL;
ALTER TABLE pilot_replies DROP COLUMN request_id, ALTER COLUMN item_id SET NOT NULL, ALTER COLUMN person_id SET NOT NULL,
 ADD CONSTRAINT pilot_replies_status_check CHECK ((status = ANY (ARRAY['running'::text, 'done'::text, 'failed'::text]))),
 ADD CONSTRAINT pilot_replies_session_id_fkey FOREIGN KEY (session_id) REFERENCES pilot_sessions(id) ON DELETE SET NULL,
 ADD CONSTRAINT pilot_replies_item_id_fkey FOREIGN KEY (item_id) REFERENCES work_items(id) ON DELETE CASCADE,
 ADD CONSTRAINT pilot_replies_person_id_fkey FOREIGN KEY (person_id) REFERENCES people(id) ON DELETE CASCADE;
CREATE INDEX pilot_replies_session ON pilot_replies (session_id);
CREATE INDEX pilot_replies_item ON pilot_replies (item_id);
CREATE TRIGGER announce_insert AFTER INSERT ON pilot_replies REFERENCING NEW TABLE AS changed FOR EACH STATEMENT EXECUTE FUNCTION items_changed();
CREATE TRIGGER announce_update AFTER UPDATE ON pilot_replies REFERENCING NEW TABLE AS changed FOR EACH STATEMENT EXECUTE FUNCTION items_changed();
