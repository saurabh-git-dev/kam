-- description: Emoji reactions on item comments, one per person and emoji, announced to open pages
-- migrate: up
-- A reaction is not activity: it wakes no watcher. Via is where it was made, '' in kam or the chat service it came
-- from, so a reaction that came from a service is not sent back to it.
CREATE TABLE comment_reactions (
    comment_id bigint NOT NULL REFERENCES item_activity(id) ON DELETE CASCADE,
    person_id uuid NOT NULL REFERENCES people(id) ON DELETE CASCADE,
    emoji text NOT NULL,
    via text DEFAULT '' NOT NULL,
    at timestamp with time zone DEFAULT now() NOT NULL,
    PRIMARY KEY (comment_id, person_id, emoji)
);

CREATE OR REPLACE FUNCTION reactions_changed() RETURNS trigger
    LANGUAGE plpgsql
    AS $$
BEGIN
 PERFORM announce_project(x.project_id) FROM (
  SELECT DISTINCT w.project_id FROM changed c JOIN item_activity a ON a.id=c.comment_id JOIN work_items w ON w.id=a.item_id
 ) x;
 RETURN NULL;
END $$;

CREATE TRIGGER announce_insert AFTER INSERT ON comment_reactions REFERENCING NEW TABLE AS changed FOR EACH STATEMENT EXECUTE FUNCTION reactions_changed();
CREATE TRIGGER announce_delete AFTER DELETE ON comment_reactions REFERENCING OLD TABLE AS changed FOR EACH STATEMENT EXECUTE FUNCTION reactions_changed();
-- migrate: down
DROP TABLE IF EXISTS comment_reactions;
DROP FUNCTION IF EXISTS reactions_changed;
