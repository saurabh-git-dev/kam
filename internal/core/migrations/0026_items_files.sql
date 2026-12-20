-- description: One files table for every stored file; items, wiki pages and Pilot's chats link to it
-- migrate: up
-- ATL-299: a file is stored once, as a row of files with the id of its stored object, and every place that shows it
-- has a link to it. Each existing file keeps its id, so the texts that name it and its stored bytes stay as they are.
-- A file with no link is its uploader's draft; a job deletes one that no save linked within a day, and the bytes of
-- one whose last link went.
CREATE TABLE files (
    id uuid NOT NULL,
    file_name text NOT NULL,
    size_bytes bigint NOT NULL,
    media_type text DEFAULT ''::text NOT NULL,
    sha256 text DEFAULT ''::text NOT NULL,
    modified_ms bigint,
    uploaded_by uuid NOT NULL,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    CONSTRAINT files_file_name_check CHECK (((length(file_name) >= 1) AND (length(file_name) <= 200))),
    CONSTRAINT files_size_bytes_check CHECK ((size_bytes >= 0)),
    CONSTRAINT files_pkey PRIMARY KEY (id),
    CONSTRAINT files_uploaded_by_fkey FOREIGN KEY (uploaded_by) REFERENCES people(id)
);
CREATE INDEX files_created ON files (created_at);

INSERT INTO files(id,file_name,size_bytes,media_type,sha256,modified_ms,uploaded_by,created_at)
SELECT id,file_name,size_bytes,media_type,sha256,modified_ms,uploaded_by,created_at FROM item_attachments
UNION ALL SELECT id,file_name,size_bytes,media_type,sha256,modified_ms,uploaded_by,created_at FROM wiki_files
UNION ALL SELECT f.id,f.file_name,f.size_bytes,f.media_type,f.sha256,NULL,c.person_id,f.created_at FROM ai_chat_files f JOIN ai_chats c ON c.id=f.chat_id
UNION ALL SELECT id,file_name,size_bytes,media_type,sha256,modified_ms,uploaded_by,created_at FROM file_drafts
ON CONFLICT DO NOTHING;
DROP TABLE file_drafts;

-- The places keep only what is theirs: who linked the file there and when, and the place's own marks.
ALTER TABLE item_text_version_files DROP CONSTRAINT item_text_version_files_file_id_fkey;
ALTER TABLE item_text_version_files ADD CONSTRAINT item_text_version_files_file_id_fkey FOREIGN KEY (file_id) REFERENCES files(id);
ALTER TABLE item_attachments DROP CONSTRAINT item_attachments_pkey, DROP COLUMN file_name, DROP COLUMN size_bytes,
 DROP COLUMN media_type, DROP COLUMN sha256, DROP COLUMN modified_ms;
ALTER TABLE item_attachments ADD CONSTRAINT item_attachments_pkey PRIMARY KEY (item_id, id),
 ADD CONSTRAINT item_attachments_id_fkey FOREIGN KEY (id) REFERENCES files(id);
CREATE INDEX item_attachments_file ON item_attachments (id);
ALTER TABLE wiki_files DROP CONSTRAINT wiki_files_pkey, DROP COLUMN file_name, DROP COLUMN size_bytes,
 DROP COLUMN media_type, DROP COLUMN sha256, DROP COLUMN modified_ms;
ALTER TABLE wiki_files ADD CONSTRAINT wiki_files_link UNIQUE NULLS NOT DISTINCT (id, page_id),
 ADD CONSTRAINT wiki_files_id_fkey FOREIGN KEY (id) REFERENCES files(id);
DROP TRIGGER ai_chat_files_discard ON ai_chat_files;
DROP FUNCTION ai_chat_files_discard();
ALTER TABLE ai_chat_files DROP CONSTRAINT ai_chat_files_pkey, DROP COLUMN file_name, DROP COLUMN size_bytes,
 DROP COLUMN media_type, DROP COLUMN sha256;
ALTER TABLE ai_chat_files ADD CONSTRAINT ai_chat_files_pkey PRIMARY KEY (chat_id, id),
 ADD CONSTRAINT ai_chat_files_id_fkey FOREIGN KEY (id) REFERENCES files(id);
CREATE INDEX ai_chat_files_file ON ai_chat_files (id);

-- Whether anything holds a file: a place, or a saved version of a text.
CREATE FUNCTION file_linked(file uuid) RETURNS boolean
    LANGUAGE sql STABLE
    AS $$
 SELECT EXISTS(SELECT 1 FROM item_attachments WHERE id=file) OR EXISTS(SELECT 1 FROM wiki_files WHERE id=file)
  OR EXISTS(SELECT 1 FROM ai_chat_files WHERE id=file) OR EXISTS(SELECT 1 FROM item_text_version_files WHERE file_id=file)
$$;

-- Whether a person may use a file in what they write: their own file linked nowhere yet, or a file of a place they
-- can open.
CREATE FUNCTION file_usable(person uuid, file uuid) RETURNS boolean
    LANGUAGE sql STABLE
    AS $$
 SELECT EXISTS(SELECT 1 FROM files f WHERE f.id=file AND f.uploaded_by=person AND NOT file_linked(f.id))
  OR EXISTS(SELECT 1 FROM item_attachments a JOIN work_items w ON w.id=a.item_id
   WHERE a.id=file AND a.deleted_at IS NULL AND (NOT a.draft OR a.uploaded_by=person) AND project_can(w.project_id,person,'project.read'))
  OR EXISTS(SELECT 1 FROM wiki_files x WHERE x.id=file AND (x.page_id IS NULL AND x.uploaded_by=person
   OR can(person,'wiki.read') AND EXISTS(SELECT 1 FROM wiki_pages w WHERE w.id=x.page_id AND w.deleted_at IS NULL AND (w.private_to IS NULL OR w.private_to=person))))
  OR EXISTS(SELECT 1 FROM ai_chat_files x JOIN ai_chats c ON c.id=x.chat_id WHERE x.id=file AND c.person_id=person)
$$;

-- A saved page links the files its text shows that its writer may use; their own page drafts move to it.
CREATE OR REPLACE FUNCTION keep_wiki_files() RETURNS trigger
    LANGUAGE plpgsql
    AS $$
BEGIN
 UPDATE wiki_files x SET page_id=NEW.id
 WHERE x.page_id IS NULL AND x.uploaded_by=NEW.updated_by AND x.id=ANY(text_files(NEW.body))
  AND NOT EXISTS(SELECT 1 FROM wiki_files o WHERE o.id=x.id AND o.page_id=NEW.id);
 INSERT INTO wiki_files(id,page_id,uploaded_by,version_of)
 SELECT t.id,NEW.id,NEW.updated_by,t.id FROM unnest(text_files(NEW.body)) t(id)
 WHERE file_usable(NEW.updated_by,t.id) AND NOT EXISTS(SELECT 1 FROM wiki_files o WHERE o.id=t.id AND o.page_id=NEW.id);
 RETURN NULL;
END $$;

CREATE OR REPLACE FUNCTION number_wiki_file() RETURNS trigger
    LANGUAGE plpgsql
    AS $$
DECLARE other uuid;
DECLARE name text := (SELECT file_name FROM files WHERE id=NEW.id);
BEGIN
 NEW.version_of := coalesce(NEW.version_of, NEW.id);
 IF NEW.version_of = NEW.id AND NEW.page_id IS NOT NULL AND names_one_file(name) THEN
  SELECT f.version_of INTO other FROM wiki_files f JOIN files n ON n.id=f.id
  WHERE f.page_id = NEW.page_id AND f.id <> NEW.id AND lower(n.file_name) = lower(name) ORDER BY f.created_at DESC, f.version DESC LIMIT 1;
  NEW.version_of := coalesce(other, NEW.id);
 END IF;
 IF NEW.version_of <> NEW.id AND (TG_OP = 'INSERT' OR other IS NOT NULL) THEN
  NEW.version := 1 + coalesce((SELECT max(f.version) FROM wiki_files f WHERE f.version_of = NEW.version_of AND f.id <> NEW.id), 0);
 END IF;
 RETURN NEW;
END $$;

-- migrate: down
CREATE OR REPLACE FUNCTION number_wiki_file() RETURNS trigger
    LANGUAGE plpgsql
    AS $$
DECLARE other uuid;
BEGIN
 NEW.version_of := coalesce(NEW.version_of, NEW.id);
 IF NEW.version_of = NEW.id AND NEW.page_id IS NOT NULL AND names_one_file(NEW.file_name) THEN
  SELECT f.version_of INTO other FROM wiki_files f
  WHERE f.page_id = NEW.page_id AND f.id <> NEW.id AND lower(f.file_name) = lower(NEW.file_name) ORDER BY f.created_at DESC, f.version DESC LIMIT 1;
  NEW.version_of := coalesce(other, NEW.id);
 END IF;
 IF NEW.version_of <> NEW.id AND (TG_OP = 'INSERT' OR other IS NOT NULL) THEN
  NEW.version := 1 + coalesce((SELECT max(f.version) FROM wiki_files f WHERE f.version_of = NEW.version_of AND f.id <> NEW.id), 0);
 END IF;
 RETURN NEW;
END $$;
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
DROP FUNCTION file_usable(uuid, uuid), file_linked(uuid);

-- One place a file again: a file linked to several keeps its first link. The tables are made again as they were, so
-- their columns come back in their places.
DELETE FROM item_attachments a USING item_attachments b WHERE a.id=b.id AND (a.created_at,a.item_id::text)>(b.created_at,b.item_id::text);
DELETE FROM wiki_files a USING wiki_files b WHERE a.id=b.id AND (a.created_at,coalesce(a.page_id::text,''))>(b.created_at,coalesce(b.page_id::text,''));
DELETE FROM ai_chat_files a USING ai_chat_files b WHERE a.id=b.id AND (a.created_at,a.chat_id::text)>(b.created_at,b.chat_id::text);
DELETE FROM wiki_files w USING item_attachments a WHERE w.id=a.id;
DELETE FROM ai_chat_files c WHERE c.id IN (SELECT id FROM item_attachments UNION ALL SELECT id FROM wiki_files);
CREATE TEMP TABLE item_attachments_were ON COMMIT DROP AS
 SELECT a.id,a.item_id,f.file_name,f.size_bytes,a.uploaded_by,a.created_at,f.media_type,f.sha256,f.modified_ms,a.comment_id,a.draft,a.deleted_at,a.deleted_by
 FROM item_attachments a JOIN files f ON f.id=a.id;
CREATE TEMP TABLE wiki_files_were ON COMMIT DROP AS
 SELECT w.id,w.page_id,f.file_name,f.size_bytes,w.uploaded_by,w.created_at,f.media_type,f.sha256,f.modified_ms,w.version_of,w.version
 FROM wiki_files w JOIN files f ON f.id=w.id;
CREATE TEMP TABLE ai_chat_files_were ON COMMIT DROP AS
 SELECT c.id,c.chat_id,f.file_name,f.size_bytes,f.media_type,f.sha256,c.created_at FROM ai_chat_files c JOIN files f ON f.id=c.id;
CREATE TEMP TABLE item_text_version_files_were ON COMMIT DROP AS
 SELECT v.* FROM item_text_version_files v WHERE EXISTS(SELECT 1 FROM item_attachments a WHERE a.id=v.file_id);
DELETE FROM item_text_version_files;
ALTER TABLE item_text_version_files DROP CONSTRAINT item_text_version_files_file_id_fkey;
DROP TABLE item_attachments, wiki_files, ai_chat_files;

CREATE TABLE item_attachments (
    id uuid NOT NULL,
    item_id uuid NOT NULL,
    file_name text NOT NULL,
    size_bytes bigint NOT NULL,
    uploaded_by uuid NOT NULL,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    media_type text DEFAULT ''::text NOT NULL,
    sha256 text DEFAULT ''::text NOT NULL,
    modified_ms bigint,
    comment_id bigint,
    draft boolean DEFAULT false NOT NULL,
    deleted_at timestamp with time zone,
    deleted_by uuid,
    CONSTRAINT item_attachments_file_name_check CHECK (((length(file_name) >= 1) AND (length(file_name) <= 200))),
    CONSTRAINT item_attachments_size_bytes_check CHECK ((size_bytes >= 0)),
    CONSTRAINT item_attachments_pkey PRIMARY KEY (id),
    CONSTRAINT item_attachments_comment_id_fkey FOREIGN KEY (comment_id) REFERENCES item_comments(id) ON DELETE SET NULL,
    CONSTRAINT item_attachments_deleted_by_fkey FOREIGN KEY (deleted_by) REFERENCES people(id) ON DELETE SET NULL,
    CONSTRAINT item_attachments_item_id_fkey FOREIGN KEY (item_id) REFERENCES work_items(id) ON DELETE CASCADE,
    CONSTRAINT item_attachments_uploaded_by_fkey FOREIGN KEY (uploaded_by) REFERENCES people(id)
);
CREATE INDEX item_attachments_comment ON item_attachments (comment_id) WHERE (comment_id IS NOT NULL);
CREATE INDEX item_attachments_draft ON item_attachments (created_at) WHERE draft;
CREATE INDEX item_attachments_item ON item_attachments (item_id);
INSERT INTO item_attachments SELECT * FROM item_attachments_were;
CREATE TRIGGER announce_delete AFTER DELETE ON item_attachments REFERENCING OLD TABLE AS changed FOR EACH STATEMENT EXECUTE FUNCTION items_changed();
CREATE TRIGGER announce_insert AFTER INSERT ON item_attachments REFERENCING NEW TABLE AS changed FOR EACH STATEMENT EXECUTE FUNCTION items_changed();
CREATE TRIGGER announce_update AFTER UPDATE ON item_attachments REFERENCING NEW TABLE AS changed FOR EACH STATEMENT EXECUTE FUNCTION items_changed();
INSERT INTO item_text_version_files SELECT * FROM item_text_version_files_were;
ALTER TABLE item_text_version_files ADD CONSTRAINT item_text_version_files_file_id_fkey FOREIGN KEY (file_id) REFERENCES item_attachments(id);

CREATE TABLE wiki_files (
    id uuid NOT NULL,
    page_id uuid,
    file_name text NOT NULL,
    size_bytes bigint NOT NULL,
    uploaded_by uuid NOT NULL,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    media_type text NOT NULL,
    sha256 text NOT NULL,
    modified_ms bigint,
    version_of uuid NOT NULL,
    version integer DEFAULT 1 NOT NULL,
    CONSTRAINT wiki_files_file_name_check CHECK (((length(file_name) >= 1) AND (length(file_name) <= 200))),
    CONSTRAINT wiki_files_size_bytes_check CHECK ((size_bytes >= 0)),
    CONSTRAINT wiki_files_version_check CHECK ((version > 0)),
    CONSTRAINT wiki_files_pkey PRIMARY KEY (id),
    CONSTRAINT wiki_files_page_id_fkey FOREIGN KEY (page_id) REFERENCES wiki_pages(id),
    CONSTRAINT wiki_files_uploaded_by_fkey FOREIGN KEY (uploaded_by) REFERENCES people(id)
);
CREATE INDEX wiki_files_draft ON wiki_files (created_at) WHERE (page_id IS NULL);
CREATE INDEX wiki_files_page ON wiki_files (page_id);
CREATE INDEX wiki_files_versions ON wiki_files (version_of);
INSERT INTO wiki_files SELECT * FROM wiki_files_were;
CREATE TRIGGER number_wiki_file BEFORE INSERT OR UPDATE OF page_id ON wiki_files FOR EACH ROW EXECUTE FUNCTION number_wiki_file();

CREATE TABLE ai_chat_files (
    id uuid NOT NULL,
    chat_id uuid NOT NULL,
    file_name text NOT NULL,
    size_bytes bigint NOT NULL,
    media_type text DEFAULT ''::text NOT NULL,
    sha256 text DEFAULT ''::text NOT NULL,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    CONSTRAINT ai_chat_files_pkey PRIMARY KEY (id),
    CONSTRAINT ai_chat_files_chat_id_fkey FOREIGN KEY (chat_id) REFERENCES ai_chats(id) ON DELETE CASCADE
);
CREATE INDEX ai_chat_files_chat ON ai_chat_files (chat_id);
INSERT INTO ai_chat_files SELECT * FROM ai_chat_files_were;
CREATE FUNCTION ai_chat_files_discard() RETURNS trigger
    LANGUAGE plpgsql
    AS $$
BEGIN
    INSERT INTO discarded_files(id) VALUES (OLD.id) ON CONFLICT DO NOTHING;
    RETURN OLD;
END
$$;
CREATE TRIGGER ai_chat_files_discard AFTER DELETE ON ai_chat_files FOR EACH ROW EXECUTE FUNCTION ai_chat_files_discard();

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
INSERT INTO file_drafts(id,uploaded_by,file_name,size_bytes,media_type,sha256,modified_ms,created_at)
SELECT f.id,f.uploaded_by,f.file_name,f.size_bytes,f.media_type,f.sha256,f.modified_ms,f.created_at FROM files f
WHERE NOT EXISTS(SELECT 1 FROM item_attachments WHERE id=f.id) AND NOT EXISTS(SELECT 1 FROM wiki_files WHERE id=f.id) AND NOT EXISTS(SELECT 1 FROM ai_chat_files WHERE id=f.id);
DROP TABLE files;
