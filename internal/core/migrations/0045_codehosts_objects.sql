-- description: One store of what code hosts have, one table of the links from items to it, and the history in item_activity
-- migrate: up
-- What a host has that an item can link to: an issue or pull request (ref is its number), a branch (its name) or a
-- commit (its hash). host is the code_hosts id as text, as everywhere else.
CREATE TABLE code_host_objects (
    id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    host text NOT NULL,
    repository_id bigint NOT NULL,
    kind text NOT NULL,
    ref text NOT NULL,
    number bigint GENERATED ALWAYS AS (CASE WHEN kind IN ('issue', 'pull_request') THEN ref::bigint END) STORED,
    title text NOT NULL DEFAULT '',
    state text NOT NULL DEFAULT '',
    source_updated_at timestamp with time zone,
    CHECK (repository_id > 0),
    UNIQUE (host, repository_id, kind, ref)
);
-- An issue and a pull request share their numbers.
CREATE UNIQUE INDEX code_host_objects_number ON code_host_objects (host, repository_id, number) WHERE number IS NOT NULL;

INSERT INTO code_host_objects(host,repository_id,kind,ref,title,state,source_updated_at)
SELECT host,repository_id,kind,number::text,title,state,source_updated_at FROM code_host_items;
INSERT INTO code_host_objects(host,repository_id,kind,ref,title)
SELECT DISTINCT ON (host_id,repository_id,kind,ref) host_id::text,repository_id,kind,ref,title FROM item_code_refs
ORDER BY host_id,repository_id,kind,ref,at DESC;

ALTER TABLE item_code_links RENAME TO item_code_links_before;
DROP TRIGGER code_link_change ON item_code_links_before;
DROP FUNCTION record_code_link_change;

CREATE TABLE item_code_links (
    item_id uuid NOT NULL REFERENCES work_items(id) ON DELETE CASCADE,
    object_id bigint NOT NULL REFERENCES code_host_objects(id) ON DELETE CASCADE,
    source text NOT NULL,
    dismissed boolean DEFAULT false NOT NULL,
    changed_by uuid REFERENCES people(id) ON DELETE SET NULL,
    at timestamp with time zone DEFAULT now() NOT NULL,
    PRIMARY KEY (item_id, object_id)
);
CREATE INDEX item_code_links_object ON item_code_links (object_id);

INSERT INTO item_code_links(item_id,object_id,source,dismissed,changed_by,at)
SELECT l.item_id,o.id,l.source,l.dismissed,l.changed_by,
 coalesce((SELECT min(a.at) FROM item_code_activity a WHERE a.item_id=l.item_id AND a.host=l.host
  AND a.repository_id=l.repository_id AND a.number=l.number),now())
FROM item_code_links_before l JOIN code_host_objects o ON o.host=l.host AND o.repository_id=l.repository_id AND o.number=l.number;
INSERT INTO item_code_links(item_id,object_id,source,dismissed,at)
SELECT r.item_id,o.id,'mention',r.dismissed,r.at
FROM item_code_refs r JOIN code_host_objects o ON o.host=r.host_id::text AND o.repository_id=r.repository_id AND o.kind=r.kind AND o.ref=r.ref;

-- The history of links is the item's history. What the host did by itself is done by its bot; a row whose person or bot
-- is gone is dropped.
ALTER TABLE item_activity ADD COLUMN code_object_id bigint REFERENCES code_host_objects(id) ON DELETE SET NULL,
 DROP CONSTRAINT item_activity_via_check,
 ADD CONSTRAINT item_activity_via_check CHECK ((via IN ('', 'slack', 'pilot', 'merge', 'import', 'mention')) OR (via ~~ 'app:_%'));
CREATE INDEX item_activity_code_object ON item_activity (code_object_id) WHERE code_object_id IS NOT NULL;

ALTER TABLE item_activity DISABLE TRIGGER USER;
INSERT INTO item_activity(item_id,actor,field,new_value,via,at,code_object_id)
SELECT a.item_id,CASE WHEN a.automatic THEN b.person_id ELSE a.actor END,'code',
 CASE WHEN a.completed THEN 'completed' WHEN a.linked THEN 'linked' ELSE 'unlinked' END,
 CASE WHEN a.automatic AND NOT a.completed THEN 'mention' ELSE '' END,a.at,o.id
FROM item_code_activity a JOIN code_host_objects o ON o.host=a.host AND o.repository_id=a.repository_id AND o.number=a.number
LEFT JOIN code_host_bots b ON b.host=a.host AND b.retired_at IS NULL
WHERE CASE WHEN a.automatic THEN b.person_id ELSE a.actor END IS NOT NULL;
ALTER TABLE item_activity ENABLE TRIGGER USER;

DROP TABLE item_code_links_before, item_code_activity, item_code_refs, code_host_items;

CREATE OR REPLACE TRIGGER announce_delete AFTER DELETE ON item_code_links REFERENCING OLD TABLE AS changed FOR EACH STATEMENT EXECUTE FUNCTION items_changed();
CREATE OR REPLACE TRIGGER announce_insert AFTER INSERT ON item_code_links REFERENCING NEW TABLE AS changed FOR EACH STATEMENT EXECUTE FUNCTION items_changed();
CREATE OR REPLACE TRIGGER announce_update AFTER UPDATE ON item_code_links REFERENCING NEW TABLE AS changed FOR EACH STATEMENT EXECUTE FUNCTION items_changed();

-- A link to code neither notifies, nor calls webhooks, nor counts as a change of the item.
CREATE OR REPLACE TRIGGER notify_item AFTER INSERT ON item_activity FOR EACH ROW
 WHEN (new.field NOT IN ('reminder', 'code') AND new.via <> 'import') EXECUTE FUNCTION notify_item();
CREATE OR REPLACE TRIGGER queue_webhooks AFTER INSERT ON item_activity FOR EACH ROW
 WHEN (new.field NOT IN ('reminder', 'code') AND new.via <> 'import') EXECUTE FUNCTION queue_webhooks();
CREATE OR REPLACE TRIGGER touch_item AFTER INSERT ON item_activity FOR EACH ROW
 WHEN (new.field NOT IN ('reminder', 'code')) EXECUTE FUNCTION touch_item();

CREATE OR REPLACE FUNCTION forget_code_host() RETURNS trigger
    LANGUAGE plpgsql
    AS $$
BEGIN
 DELETE FROM code_host_objects WHERE host=OLD.id::text;
 PERFORM retire_host_bot(OLD.id::text);
 RETURN NULL;
END;
$$;

-- Which mentions link by themselves, off until a project manager turns them on. Linking by hand always works.
ALTER TABLE project_repositories ADD COLUMN link_pull_requests boolean NOT NULL DEFAULT false,
 ADD COLUMN link_issues boolean NOT NULL DEFAULT false,
 ADD COLUMN link_branches boolean NOT NULL DEFAULT false,
 ADD COLUMN link_commits boolean NOT NULL DEFAULT false;

-- migrate: down
ALTER TABLE project_repositories DROP COLUMN link_pull_requests, DROP COLUMN link_issues, DROP COLUMN link_branches,
 DROP COLUMN link_commits;

CREATE TABLE code_host_items (
    repository_id bigint NOT NULL,
    number bigint NOT NULL,
    kind text NOT NULL,
    title text NOT NULL,
    state text NOT NULL,
    source_updated_at timestamp with time zone NOT NULL,
    host text NOT NULL,
    CHECK (kind IN ('issue', 'pull_request')),
    CONSTRAINT code_host_items_number_check CHECK ((number > 0) OR ((number < 0) AND (kind = 'pull_request') AND (host ~ '^[0-9a-f]{8}-[0-9a-f]{4}-'))),
    CHECK (repository_id > 0),
    CHECK (state IN ('open', 'draft', 'closed', 'merged')),
    PRIMARY KEY (host, repository_id, number)
);
INSERT INTO code_host_items(host,repository_id,number,kind,title,state,source_updated_at)
SELECT host,repository_id,number,kind,title,state,coalesce(source_updated_at,now()) FROM code_host_objects WHERE number IS NOT NULL;

CREATE TABLE item_code_refs (
    item_id uuid NOT NULL REFERENCES work_items(id) ON DELETE CASCADE,
    host_id uuid NOT NULL REFERENCES code_hosts(id) ON DELETE CASCADE,
    repository_id bigint NOT NULL,
    kind text NOT NULL,
    ref text NOT NULL,
    title text NOT NULL,
    at timestamp with time zone DEFAULT now() NOT NULL,
    dismissed boolean DEFAULT false NOT NULL,
    CHECK (kind IN ('branch', 'commit')),
    PRIMARY KEY (item_id, host_id, repository_id, kind, ref)
);
CREATE INDEX item_code_refs_ref ON item_code_refs (host_id, repository_id, kind, ref);
INSERT INTO item_code_refs(item_id,host_id,repository_id,kind,ref,title,at,dismissed)
SELECT l.item_id,o.host::uuid,o.repository_id,o.kind,o.ref,o.title,l.at,l.dismissed
FROM item_code_links l JOIN code_host_objects o ON o.id=l.object_id WHERE o.number IS NULL;

CREATE TABLE item_code_activity (
    id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    item_id uuid NOT NULL REFERENCES work_items(id) ON DELETE CASCADE,
    repository_id bigint NOT NULL,
    number bigint NOT NULL,
    actor uuid REFERENCES people(id) ON DELETE SET NULL,
    automatic boolean NOT NULL,
    linked boolean NOT NULL,
    at timestamp with time zone DEFAULT clock_timestamp() NOT NULL,
    host text NOT NULL,
    completed boolean DEFAULT false NOT NULL,
    FOREIGN KEY (host, repository_id, number) REFERENCES code_host_items(host, repository_id, number) ON DELETE CASCADE ON UPDATE CASCADE
);
CREATE INDEX item_code_activity_item ON item_code_activity (item_id, at DESC);
CREATE INDEX item_code_activity_subject ON item_code_activity (repository_id, number);
INSERT INTO item_code_activity(item_id,repository_id,number,actor,automatic,linked,at,host,completed)
SELECT a.item_id,o.repository_id,o.number,CASE WHEN a.via='mention' OR a.new_value='completed' THEN NULL ELSE a.actor END,
 a.via='mention' OR a.new_value='completed',a.new_value<>'unlinked',a.at,o.host,a.new_value='completed'
FROM item_activity a JOIN code_host_objects o ON o.id=a.code_object_id WHERE a.field='code' AND o.number IS NOT NULL;

ALTER TABLE item_code_links RENAME TO item_code_links_after;
CREATE TABLE item_code_links (
    item_id uuid NOT NULL REFERENCES work_items(id) ON DELETE CASCADE,
    repository_id bigint NOT NULL,
    number bigint NOT NULL,
    source text NOT NULL,
    dismissed boolean DEFAULT false NOT NULL,
    changed_by uuid REFERENCES people(id) ON DELETE SET NULL,
    host text NOT NULL,
    CHECK (source IN ('mention', 'manual')),
    PRIMARY KEY (item_id, host, repository_id, number),
    FOREIGN KEY (host, repository_id, number) REFERENCES code_host_items(host, repository_id, number) ON DELETE CASCADE ON UPDATE CASCADE
);
CREATE INDEX item_code_links_subject ON item_code_links (repository_id, number);
INSERT INTO item_code_links(item_id,repository_id,number,source,dismissed,changed_by,host)
SELECT l.item_id,o.repository_id,o.number,l.source,l.dismissed,l.changed_by,o.host
FROM item_code_links_after l JOIN code_host_objects o ON o.id=l.object_id WHERE o.number IS NOT NULL;

ALTER TABLE item_activity DISABLE TRIGGER USER;
DELETE FROM item_activity WHERE field='code';
ALTER TABLE item_activity ENABLE TRIGGER USER;
DROP INDEX item_activity_code_object;
ALTER TABLE item_activity DROP COLUMN code_object_id, DROP CONSTRAINT item_activity_via_check,
 ADD CONSTRAINT item_activity_via_check CHECK ((via IN ('', 'slack', 'pilot', 'merge', 'import')) OR (via ~~ 'app:_%'));
DROP TABLE item_code_links_after, code_host_objects;

CREATE OR REPLACE FUNCTION record_code_link_change() RETURNS trigger
    LANGUAGE plpgsql
    AS $$
BEGIN
 IF TG_OP='INSERT' OR OLD.dismissed IS DISTINCT FROM NEW.dismissed THEN
  INSERT INTO item_code_activity(item_id,host,repository_id,number,actor,automatic,linked)
  VALUES(NEW.item_id,NEW.host,NEW.repository_id,NEW.number,NEW.changed_by,NEW.changed_by IS NULL,NOT NEW.dismissed);
 END IF;
 RETURN NEW;
END;
$$;
CREATE OR REPLACE TRIGGER code_link_change AFTER INSERT OR UPDATE OF dismissed ON item_code_links FOR EACH ROW EXECUTE FUNCTION record_code_link_change();

CREATE OR REPLACE TRIGGER announce_delete AFTER DELETE ON item_code_refs REFERENCING OLD TABLE AS changed FOR EACH STATEMENT EXECUTE FUNCTION items_changed();
CREATE OR REPLACE TRIGGER announce_delete AFTER DELETE ON item_code_activity REFERENCING OLD TABLE AS changed FOR EACH STATEMENT EXECUTE FUNCTION items_changed();
CREATE OR REPLACE TRIGGER announce_delete AFTER DELETE ON item_code_links REFERENCING OLD TABLE AS changed FOR EACH STATEMENT EXECUTE FUNCTION items_changed();
CREATE OR REPLACE TRIGGER announce_insert AFTER INSERT ON item_code_refs REFERENCING NEW TABLE AS changed FOR EACH STATEMENT EXECUTE FUNCTION items_changed();
CREATE OR REPLACE TRIGGER announce_insert AFTER INSERT ON item_code_activity REFERENCING NEW TABLE AS changed FOR EACH STATEMENT EXECUTE FUNCTION items_changed();
CREATE OR REPLACE TRIGGER announce_insert AFTER INSERT ON item_code_links REFERENCING NEW TABLE AS changed FOR EACH STATEMENT EXECUTE FUNCTION items_changed();
CREATE OR REPLACE TRIGGER announce_update AFTER UPDATE ON item_code_refs REFERENCING NEW TABLE AS changed FOR EACH STATEMENT EXECUTE FUNCTION items_changed();
CREATE OR REPLACE TRIGGER announce_update AFTER UPDATE ON item_code_activity REFERENCING NEW TABLE AS changed FOR EACH STATEMENT EXECUTE FUNCTION items_changed();
CREATE OR REPLACE TRIGGER announce_update AFTER UPDATE ON item_code_links REFERENCING NEW TABLE AS changed FOR EACH STATEMENT EXECUTE FUNCTION items_changed();

CREATE OR REPLACE TRIGGER notify_item AFTER INSERT ON item_activity FOR EACH ROW
 WHEN (new.field <> 'reminder' AND new.via <> 'import') EXECUTE FUNCTION notify_item();
CREATE OR REPLACE TRIGGER queue_webhooks AFTER INSERT ON item_activity FOR EACH ROW
 WHEN (new.field <> 'reminder' AND new.via <> 'import') EXECUTE FUNCTION queue_webhooks();
CREATE OR REPLACE TRIGGER touch_item AFTER INSERT ON item_activity FOR EACH ROW
 WHEN (new.field <> 'reminder') EXECUTE FUNCTION touch_item();

CREATE OR REPLACE FUNCTION forget_code_host() RETURNS trigger
    LANGUAGE plpgsql
    AS $$
BEGIN
 DELETE FROM code_host_items WHERE host=OLD.id::text;
 PERFORM retire_host_bot(OLD.id::text);
 RETURN NULL;
END;
$$;
