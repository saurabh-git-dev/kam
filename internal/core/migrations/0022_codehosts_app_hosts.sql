-- description: A host reached through an app, such as GitHub, is a code host with its own row and address
-- migrate: up
-- A host reached through an app that its integration keeps, not through an admin's account: its way in is the app, so
-- its token and secret stay empty. code_host_sites keeps the app's installation and the host's address; the row here
-- follows it, and stays when the app goes, so what was linked to items stays too.
ALTER TABLE code_hosts ADD COLUMN app boolean NOT NULL DEFAULT false;
CREATE UNIQUE INDEX code_hosts_app_kind ON code_hosts (kind) WHERE app;
ALTER TABLE code_host_sites ADD COLUMN address text;
-- Until now the only site was GitHub, at github.com.
UPDATE code_host_sites SET address='https://github.com' WHERE address IS NULL;
ALTER TABLE code_host_sites ALTER COLUMN address SET NOT NULL;

CREATE OR REPLACE FUNCTION keep_app_host() RETURNS trigger
    LANGUAGE plpgsql
    AS $$
BEGIN
 UPDATE code_hosts SET address=NEW.address WHERE app AND kind=NEW.kind;
 IF NOT FOUND THEN
  INSERT INTO code_hosts(id,kind,name,address,login,encrypted_token,encrypted_secret,app)
  VALUES (gen_random_uuid(),NEW.kind,NEW.name,NEW.address,'','\x','\x',true);
 END IF;
 RETURN NULL;
END $$;

CREATE OR REPLACE TRIGGER keep_app_host AFTER INSERT OR UPDATE OF address ON code_host_sites FOR EACH ROW EXECUTE FUNCTION keep_app_host();
-- Every site, and one whose app went while items still link to it.
INSERT INTO code_hosts(id,kind,name,address,login,encrypted_token,encrypted_secret,app)
SELECT gen_random_uuid(),k.kind,coalesce(s.name,CASE k.kind WHEN 'github' THEN 'GitHub' ELSE k.kind END),
 coalesce(s.address,'https://github.com'),'','\x','\x',true
FROM (SELECT kind FROM code_host_sites UNION SELECT host FROM code_host_items UNION SELECT host FROM project_repositories
 UNION SELECT host FROM code_host_bots) k(kind) LEFT JOIN code_host_sites s ON s.kind=k.kind
WHERE k.kind !~ '^[0-9a-f]{8}-[0-9a-f]{4}-'
ON CONFLICT DO NOTHING;

-- What items link to moves from the site's kind to its host's ID. The links and activity follow their subject.
ALTER TABLE item_code_links DROP CONSTRAINT item_code_links_host_repository_id_number_fkey,
 ADD CONSTRAINT item_code_links_host_repository_id_number_fkey FOREIGN KEY (host, repository_id, number)
 REFERENCES code_host_items(host, repository_id, number) ON DELETE CASCADE ON UPDATE CASCADE;
ALTER TABLE item_code_activity DROP CONSTRAINT item_code_activity_host_repository_id_number_fkey,
 ADD CONSTRAINT item_code_activity_host_repository_id_number_fkey FOREIGN KEY (host, repository_id, number)
 REFERENCES code_host_items(host, repository_id, number) ON DELETE CASCADE ON UPDATE CASCADE;
UPDATE code_host_items i SET host=h.id::text FROM code_hosts h WHERE h.app AND i.host=h.kind;
UPDATE code_host_bots b SET host=h.id::text FROM code_hosts h WHERE h.app AND b.host=h.kind;

-- A project's repository at such a host is reached through the app's installation, so it has no webhook of its own.
ALTER TABLE project_repositories DROP CONSTRAINT project_repositories_site_check,
 DROP CONSTRAINT project_repositories_hook_fkey, DROP COLUMN host_id;
UPDATE project_repositories r SET host=h.id::text FROM code_hosts h WHERE h.app AND r.host=h.kind;
ALTER TABLE project_repositories ADD COLUMN host_id uuid GENERATED ALWAYS AS (
CASE WHEN installation_id IS NULL AND host ~ '^[0-9a-f]{8}-[0-9a-f]{4}-' THEN host::uuid END) STORED,
 ADD CONSTRAINT project_repositories_hook_fkey FOREIGN KEY (host_id, repository_id)
 REFERENCES code_host_repositories(host_id, repository_id) ON DELETE CASCADE,
 ADD CONSTRAINT project_repositories_reach_check CHECK (host ~ '^[0-9a-f]{8}-[0-9a-f]{4}-' AND (installation_id IS NOT NULL OR unreachable_at IS NULL));

-- A host reached through an app is on while the app has an installation.
CREATE OR REPLACE FUNCTION host_on(which text) RETURNS boolean
    LANGUAGE sql STABLE
    AS $$
 SELECT EXISTS(SELECT 1 FROM code_hosts h WHERE h.id::text=which
  AND (NOT h.app OR EXISTS(SELECT 1 FROM code_host_sites s WHERE s.kind=h.kind AND s.installation_id IS NOT NULL)))
$$;

-- migrate: down
CREATE OR REPLACE FUNCTION host_on(which text) RETURNS boolean
    LANGUAGE sql STABLE
    AS $$
 SELECT EXISTS(SELECT 1 FROM code_host_sites s WHERE s.kind=which AND s.installation_id IS NOT NULL)
  OR EXISTS(SELECT 1 FROM code_hosts h WHERE h.id::text=which)
$$;

ALTER TABLE project_repositories DROP CONSTRAINT project_repositories_reach_check,
 DROP CONSTRAINT project_repositories_hook_fkey, DROP COLUMN host_id;
UPDATE project_repositories r SET host=h.kind FROM code_hosts h WHERE h.app AND r.host=h.id::text;
ALTER TABLE project_repositories ADD COLUMN host_id uuid GENERATED ALWAYS AS (
CASE WHEN (host ~ '^[0-9a-f]{8}-[0-9a-f]{4}-') THEN (host)::uuid ELSE NULL::uuid END) STORED,
 ADD CONSTRAINT project_repositories_hook_fkey FOREIGN KEY (host_id, repository_id)
 REFERENCES code_host_repositories(host_id, repository_id) ON DELETE CASCADE,
 ADD CONSTRAINT project_repositories_site_check CHECK (((NOT (host ~ '^[0-9a-f]{8}-[0-9a-f]{4}-')) = (installation_id IS NOT NULL)) AND ((NOT (host ~ '^[0-9a-f]{8}-[0-9a-f]{4}-')) OR (unreachable_at IS NULL)));

UPDATE code_host_bots b SET host=h.kind FROM code_hosts h WHERE h.app AND b.host=h.id::text;
UPDATE code_host_items i SET host=h.kind FROM code_hosts h WHERE h.app AND i.host=h.id::text;
ALTER TABLE item_code_links DROP CONSTRAINT item_code_links_host_repository_id_number_fkey,
 ADD CONSTRAINT item_code_links_host_repository_id_number_fkey FOREIGN KEY (host, repository_id, number)
 REFERENCES code_host_items(host, repository_id, number) ON DELETE CASCADE;
ALTER TABLE item_code_activity DROP CONSTRAINT item_code_activity_host_repository_id_number_fkey,
 ADD CONSTRAINT item_code_activity_host_repository_id_number_fkey FOREIGN KEY (host, repository_id, number)
 REFERENCES code_host_items(host, repository_id, number) ON DELETE CASCADE;

DROP TRIGGER IF EXISTS keep_app_host ON code_host_sites;
DROP FUNCTION IF EXISTS keep_app_host;
DELETE FROM code_hosts WHERE app;
DROP INDEX IF EXISTS code_hosts_app_kind;
ALTER TABLE code_hosts DROP COLUMN app;
ALTER TABLE code_host_sites DROP COLUMN address;
