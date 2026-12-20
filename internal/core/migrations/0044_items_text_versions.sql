-- description: Versions of an item's description and comments, each with the files it shows
-- migrate: up
-- A NULL comment_id is the description. The server writes a version on every save.
CREATE TABLE item_text_versions (
    id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    item_id uuid NOT NULL REFERENCES work_items(id) ON DELETE CASCADE,
    comment_id bigint REFERENCES item_comments(id) ON DELETE CASCADE,
    version integer NOT NULL,
    body text NOT NULL,
    edited_by uuid NOT NULL REFERENCES people(id),
    edited_at timestamp with time zone DEFAULT now() NOT NULL,
    CHECK (version >= 1)
);
CREATE UNIQUE INDEX item_text_versions_text ON item_text_versions (item_id, comment_id, version) NULLS NOT DISTINCT;
CREATE INDEX item_text_versions_comment ON item_text_versions (comment_id) WHERE comment_id IS NOT NULL;

-- A file shown by a version can't be deleted for good while the version is there. Placement is inline, in the text, or
-- attached, a comment's own file.
CREATE TABLE item_text_version_files (
    version_id bigint NOT NULL REFERENCES item_text_versions(id) ON DELETE CASCADE,
    file_id uuid NOT NULL REFERENCES item_attachments(id),
    placement text NOT NULL,
    PRIMARY KEY (version_id, file_id)
);
CREATE INDEX item_text_version_files_file ON item_text_version_files (file_id);

-- A comment starts at version 1, its text now: its earlier texts were not kept.
INSERT INTO item_text_versions(item_id,comment_id,version,body,edited_by,edited_at)
SELECT item_id,id,1,body,author,coalesce(edited_at,created_at) FROM item_comments;

-- A description's history becomes its versions when each change starts from the text the one before left, and the last
-- leaves the text there is now. Otherwise it starts at version 1, its text now.
WITH changes AS (
 SELECT a.item_id,a.actor,a.at,a.old_value,a.new_value,
  row_number() OVER (PARTITION BY a.item_id ORDER BY a.at,a.id) AS n,
  lag(a.new_value) OVER (PARTITION BY a.item_id ORDER BY a.at,a.id) AS before
 FROM item_activity a WHERE a.field='description'
), clean AS (
 SELECT c.item_id FROM changes c JOIN work_items w ON w.id=c.item_id GROUP BY c.item_id,w.description
 HAVING bool_and(coalesce(c.old_value,'')=coalesce(c.before,'')) AND (array_agg(c.new_value ORDER BY c.n DESC))[1]=w.description
)
INSERT INTO item_text_versions(item_id,version,body,edited_by,edited_at)
SELECT c.item_id,c.n,c.new_value,c.actor,c.at FROM changes c JOIN clean USING(item_id);

INSERT INTO item_text_versions(item_id,version,body,edited_by,edited_at)
SELECT w.id,1,w.description,
 coalesce((SELECT a.actor FROM item_activity a WHERE a.item_id=w.id AND a.field='description' ORDER BY a.at DESC,a.id DESC LIMIT 1),w.created_by),
 coalesce((SELECT max(a.at) FROM item_activity a WHERE a.item_id=w.id AND a.field='description'),w.created_at)
FROM work_items w
WHERE w.description<>'' AND NOT EXISTS(SELECT 1 FROM item_text_versions v WHERE v.item_id=w.id AND v.comment_id IS NULL);

INSERT INTO item_text_version_files(version_id,file_id,placement)
SELECT v.id,a.id,CASE WHEN a.id=ANY(text_files(v.body)) THEN 'inline' ELSE 'attached' END
FROM item_text_versions v JOIN item_attachments a ON a.item_id=v.item_id AND NOT a.draft
 AND (a.id=ANY(text_files(v.body)) OR (v.comment_id IS NOT NULL AND a.comment_id=v.comment_id AND a.deleted_at IS NULL));
-- migrate: down
DROP TABLE item_text_version_files;
DROP TABLE item_text_versions;
