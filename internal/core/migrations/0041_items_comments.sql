-- description: Comments in their own table, with the ids of their rows in item_activity
-- migrate: up
-- A comment keeps the id of its 'comment' row in item_activity, and a new one takes its id from the same sequence, so
-- #comment-N links, inbox entries and chat copies keep pointing at it. A deleted comment stays as a row; its log row goes.
CREATE TABLE item_comments (
    id bigint PRIMARY KEY,
    item_id uuid NOT NULL REFERENCES work_items(id) ON DELETE CASCADE,
    author uuid NOT NULL REFERENCES people(id),
    body text NOT NULL,
    reply_to bigint,
    answers bigint,
    via text DEFAULT '' NOT NULL,
    mentions uuid[] DEFAULT '{}'::uuid[] NOT NULL,
    on_behalf_of uuid REFERENCES people(id) ON DELETE SET NULL,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    edited_at timestamp with time zone,
    deleted_at timestamp with time zone,
    deleted_by uuid REFERENCES people(id) ON DELETE SET NULL,
    CHECK ((answers IS NULL) OR (reply_to IS NOT NULL))
);

INSERT INTO item_comments(id,item_id,author,body,reply_to,answers,via,mentions,on_behalf_of,created_at,edited_at)
SELECT id,item_id,actor,new_value,reply_to,answers,via,mentions,on_behalf_of,at,edited_at FROM item_activity WHERE field='comment';
-- A reply to a comment removed before now stands on its own.
UPDATE item_comments c SET reply_to=NULL,answers=NULL WHERE reply_to IS NOT NULL AND NOT EXISTS(SELECT 1 FROM item_comments x WHERE x.id=c.reply_to);
UPDATE item_comments c SET answers=NULL WHERE answers IS NOT NULL AND NOT EXISTS(SELECT 1 FROM item_comments x WHERE x.id=c.answers);

ALTER TABLE item_comments ADD FOREIGN KEY (reply_to) REFERENCES item_comments(id) ON DELETE CASCADE,
 ADD FOREIGN KEY (answers) REFERENCES item_comments(id) ON DELETE SET NULL;
CREATE INDEX item_comments_item ON item_comments (item_id) WHERE deleted_at IS NULL;
CREATE INDEX item_comments_replies ON item_comments (reply_to) WHERE reply_to IS NOT NULL;
CREATE INDEX item_comments_words ON item_comments USING gin (to_tsvector('english'::regconfig, body)) WHERE deleted_at IS NULL;
DROP INDEX item_comment_words;

ALTER TABLE item_activity ADD COLUMN comment_id bigint;
UPDATE item_activity SET comment_id=id WHERE field='comment';
ALTER TABLE item_activity ADD FOREIGN KEY (comment_id) REFERENCES item_comments(id) ON DELETE CASCADE,
 ADD CONSTRAINT item_activity_comment_row CHECK ((field<>'comment') OR (comment_id IS NOT NULL));
CREATE INDEX item_activity_comment ON item_activity (comment_id) WHERE comment_id IS NOT NULL;

ALTER TABLE item_attachments DROP CONSTRAINT item_attachments_comment_id_fkey,
 ADD FOREIGN KEY (comment_id) REFERENCES item_comments(id) ON DELETE SET NULL;
ALTER TABLE comment_reactions DROP CONSTRAINT comment_reactions_comment_id_fkey,
 ADD FOREIGN KEY (comment_id) REFERENCES item_comments(id) ON DELETE CASCADE;
ALTER TABLE ai_replies DROP CONSTRAINT ai_replies_question_id_fkey, DROP CONSTRAINT ai_replies_answer_id_fkey,
 ADD FOREIGN KEY (question_id) REFERENCES item_comments(id) ON DELETE CASCADE,
 ADD FOREIGN KEY (answer_id) REFERENCES item_comments(id) ON DELETE SET NULL;
ALTER TABLE imported_comments RENAME COLUMN activity_id TO comment_id;
ALTER TABLE imported_comments DROP CONSTRAINT imported_comments_activity_id_fkey,
 ADD FOREIGN KEY (comment_id) REFERENCES item_comments(id) ON DELETE CASCADE;

CREATE OR REPLACE FUNCTION reactions_changed() RETURNS trigger
    LANGUAGE plpgsql
    AS $$
BEGIN
 PERFORM announce_project(x.project_id) FROM (
  SELECT DISTINCT w.project_id FROM changed c JOIN item_comments a ON a.id=c.comment_id JOIN work_items w ON w.id=a.item_id
 ) x;
 RETURN NULL;
END $$;
-- migrate: down
-- A comment deleted since has no log row to point at, so what points at it goes with it.
UPDATE item_activity a SET reply_to=c.reply_to,answers=c.answers,edited_at=c.edited_at FROM item_comments c WHERE a.comment_id=c.id AND a.field='comment';
UPDATE item_attachments x SET comment_id=NULL WHERE comment_id IS NOT NULL AND NOT EXISTS(SELECT 1 FROM item_activity a WHERE a.id=x.comment_id);
DELETE FROM comment_reactions x WHERE NOT EXISTS(SELECT 1 FROM item_activity a WHERE a.id=x.comment_id);
DELETE FROM ai_replies x WHERE NOT EXISTS(SELECT 1 FROM item_activity a WHERE a.id=x.question_id);
UPDATE ai_replies x SET answer_id=NULL WHERE answer_id IS NOT NULL AND NOT EXISTS(SELECT 1 FROM item_activity a WHERE a.id=x.answer_id);
DELETE FROM imported_comments x WHERE NOT EXISTS(SELECT 1 FROM item_activity a WHERE a.id=x.comment_id);

ALTER TABLE imported_comments DROP CONSTRAINT imported_comments_comment_id_fkey;
ALTER TABLE imported_comments RENAME COLUMN comment_id TO activity_id;
ALTER TABLE imported_comments ADD CONSTRAINT imported_comments_activity_id_fkey FOREIGN KEY (activity_id) REFERENCES item_activity(id) ON DELETE CASCADE;
ALTER TABLE ai_replies DROP CONSTRAINT ai_replies_question_id_fkey, DROP CONSTRAINT ai_replies_answer_id_fkey,
 ADD FOREIGN KEY (question_id) REFERENCES item_activity(id) ON DELETE CASCADE,
 ADD FOREIGN KEY (answer_id) REFERENCES item_activity(id) ON DELETE SET NULL;
ALTER TABLE comment_reactions DROP CONSTRAINT comment_reactions_comment_id_fkey,
 ADD FOREIGN KEY (comment_id) REFERENCES item_activity(id) ON DELETE CASCADE;
ALTER TABLE item_attachments DROP CONSTRAINT item_attachments_comment_id_fkey,
 ADD FOREIGN KEY (comment_id) REFERENCES item_activity(id) ON DELETE SET NULL;

CREATE OR REPLACE FUNCTION reactions_changed() RETURNS trigger
    LANGUAGE plpgsql
    AS $$
BEGIN
 PERFORM announce_project(x.project_id) FROM (
  SELECT DISTINCT w.project_id FROM changed c JOIN item_activity a ON a.id=c.comment_id JOIN work_items w ON w.id=a.item_id
 ) x;
 RETURN NULL;
END $$;

ALTER TABLE item_activity DROP COLUMN comment_id;
CREATE INDEX item_comment_words ON item_activity USING gin (to_tsvector('english'::regconfig, new_value)) WHERE (field = 'comment'::text);
DROP TABLE item_comments;
