-- description: A file pasted into text waits as its uploader's draft, linked to nothing until a save takes it
-- migrate: up
-- ATL-296: a draft belonged to the item open when it was pasted, so text saved elsewhere showed it to nobody but its
-- uploader. Now it belongs to no item, page or comment; the save of a text that shows it takes it there, with its id.
CREATE TABLE file_drafts (
    id uuid NOT NULL,
    uploaded_by uuid NOT NULL,
    file_name text NOT NULL,
    size_bytes bigint NOT NULL,
    media_type text DEFAULT ''::text NOT NULL,
    sha256 text DEFAULT ''::text NOT NULL,
    modified_ms bigint,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    CONSTRAINT file_drafts_file_name_check CHECK (((length(file_name) >= 1) AND (length(file_name) <= 200))),
    CONSTRAINT file_drafts_size_bytes_check CHECK ((size_bytes >= 0)),
    CONSTRAINT file_drafts_pkey PRIMARY KEY (id),
    CONSTRAINT file_drafts_uploaded_by_fkey FOREIGN KEY (uploaded_by) REFERENCES people(id)
);
CREATE INDEX file_drafts_created ON file_drafts (created_at);

CREATE OR REPLACE FUNCTION keep_wiki_files() RETURNS trigger
    LANGUAGE plpgsql
    AS $$
BEGIN
 UPDATE wiki_files SET page_id=NEW.id
 WHERE page_id IS NULL AND uploaded_by=NEW.updated_by AND id=ANY(text_files(NEW.body));
 WITH taken AS (
  DELETE FROM file_drafts d WHERE d.uploaded_by=NEW.updated_by AND d.id=ANY(text_files(NEW.body)) RETURNING d.*
 )
 INSERT INTO wiki_files(id,page_id,file_name,size_bytes,uploaded_by,created_at,media_type,sha256,modified_ms,version_of)
 SELECT id,NEW.id,file_name,size_bytes,uploaded_by,created_at,media_type,sha256,modified_ms,id FROM taken;
 RETURN NULL;
END $$;

-- migrate: down
CREATE OR REPLACE FUNCTION keep_wiki_files() RETURNS trigger
    LANGUAGE plpgsql
    AS $$
BEGIN
 UPDATE wiki_files SET page_id=NEW.id
 WHERE page_id IS NULL AND uploaded_by=NEW.updated_by AND id=ANY(text_files(NEW.body));
 RETURN NULL;
END $$;
INSERT INTO discarded_files(id) SELECT id FROM file_drafts ON CONFLICT DO NOTHING;
DROP TABLE file_drafts;
