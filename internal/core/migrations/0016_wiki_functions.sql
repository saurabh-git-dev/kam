-- description: The functions and triggers of wiki pages, drafts, files and versions
-- migrate: up
CREATE OR REPLACE FUNCTION keep_wiki_files() RETURNS trigger
    LANGUAGE plpgsql
    AS $$
BEGIN
 UPDATE wiki_files SET page_id=NEW.id
 WHERE page_id IS NULL AND uploaded_by=NEW.updated_by AND id=ANY(text_files(NEW.body));
 RETURN NULL;
END $$;

CREATE OR REPLACE TRIGGER keep_wiki_files AFTER INSERT OR UPDATE OF body ON wiki_pages FOR EACH ROW WHEN ((strpos(new.body, '](file:'::text) > 0)) EXECUTE FUNCTION keep_wiki_files();

CREATE OR REPLACE FUNCTION keep_wiki_version() RETURNS trigger
    LANGUAGE plpgsql
    AS $$
BEGIN
 INSERT INTO wiki_versions(page_id,revision,title,body,edited_by,edited_at,private_to)
 VALUES(NEW.id,NEW.revision,NEW.title,NEW.body,NEW.updated_by,NEW.updated_at,NEW.private_to)
 ON CONFLICT(page_id,revision) DO UPDATE SET private_to=CASE WHEN excluded.private_to IS NULL THEN NULL ELSE wiki_versions.private_to END;
 RETURN NULL;
END $$;

CREATE OR REPLACE TRIGGER keep_wiki_version AFTER INSERT OR UPDATE OF revision, private_to ON wiki_pages FOR EACH ROW EXECUTE FUNCTION keep_wiki_version();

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

CREATE OR REPLACE TRIGGER number_wiki_file BEFORE INSERT OR UPDATE OF page_id ON wiki_files FOR EACH ROW EXECUTE FUNCTION number_wiki_file();

-- migrate: down
DROP TRIGGER IF EXISTS keep_wiki_files ON wiki_pages;
DROP TRIGGER IF EXISTS keep_wiki_version ON wiki_pages;
DROP TRIGGER IF EXISTS number_wiki_file ON wiki_files;
DROP FUNCTION IF EXISTS keep_wiki_files;
DROP FUNCTION IF EXISTS keep_wiki_version;
DROP FUNCTION IF EXISTS number_wiki_file;
